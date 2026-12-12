package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strings"
)

// Modern-era (2026-07-28) MCP support.
//
// Revision 2026-07-28 reshaped the protocol: there is no `initialize` handshake and no session.
// Every request instead carries its protocol version and client capabilities in `_meta`, and the
// server answers each request independently. NexWiki serves this revision only: a request naming
// one of the retired initialize-based revisions, or the `initialize` method itself, is rejected
// with -32022 (see rejectRetiredEra). See mcp.go for the routing and docs/mcp_server.md for the
// user-facing view.

// ModernProtocolVersion is the revision NexWiki implements.
const ModernProtocolVersion = "2026-07-28"

// modernProtocolVersions lists the per-request-metadata revisions NexWiki accepts, newest first.
var modernProtocolVersions = []string{ModernProtocolVersion}

// Reserved `_meta` keys defined by the specification for per-request protocol fields.
const (
	metaProtocolVersion    = "io.modelcontextprotocol/protocolVersion"
	metaClientInfo         = "io.modelcontextprotocol/clientInfo"
	metaClientCapabilities = "io.modelcontextprotocol/clientCapabilities"
	metaServerInfo         = "io.modelcontextprotocol/serverInfo"
	metaSubscriptionID     = "io.modelcontextprotocol/subscriptionId"
)

// MCP-defined error codes in the specification's reserved -32020..-32099 sub-range, and the
// standard JSON-RPC codes.
const (
	errCodeHeaderMismatch             = -32020
	errCodeMissingClientCapability    = -32021
	errCodeUnsupportedProtocolVersion = -32022
	errCodeParseError                 = -32700
	errCodeInvalidRequest             = -32600
	errCodeMethodNotFound             = -32601
	errCodeInvalidParams              = -32602
	errCodeInternal                   = -32603
)

// requestMeta holds the per-request protocol fields a modern client sends in `params._meta`.
type requestMeta struct {
	ProtocolVersion    string          `json:"io.modelcontextprotocol/protocolVersion"`
	ClientInfo         json.RawMessage `json:"io.modelcontextprotocol/clientInfo"`
	ClientCapabilities json.RawMessage `json:"io.modelcontextprotocol/clientCapabilities"`
}

// paramsEnvelope is the subset of any request's params needed for era detection, header
// validation, and metadata extraction. Tool arguments are decoded separately by each handler.
type paramsEnvelope struct {
	Meta *requestMeta `json:"_meta"`
	Name string       `json:"name"`
	URI  string       `json:"uri"`
	// Cursor is the pagination position on the four list methods. Decoded here rather than in each
	// handler because it is protocol-level, exactly like Name and URI.
	Cursor string          `json:"cursor"`
	Raw    json.RawMessage `json:"-"`
}

// parseParamsEnvelope decodes the protocol-level fields of a request's params. Malformed params
// are reported as absent rather than fatal: the request is then answered as one carrying no
// protocol metadata (-32602), the answer every era-less request gets.
func parseParamsEnvelope(params json.RawMessage) paramsEnvelope {
	env := paramsEnvelope{Raw: params}
	if len(params) == 0 {
		return env
	}
	_ = json.Unmarshal(params, &env)
	return env
}

// clientExtensions returns the extensions the client advertised for this request, keyed by
// extension id, with each settings object kept as raw JSON for the consuming handler to decode.
// It is the accessor modern handlers use to consult per-request extension support (spec:
// Extensions → Negotiation).
//
// Parsing is deliberately lenient, because extensions are opt-in: a client that omits the field,
// or sends one this server cannot read, gets core behavior rather than an error. That covers a
// missing clientCapabilities, a clientCapabilities that is not an object, a missing or non-object
// extensions field, and an extensions value of null. Unknown extension ids are kept, never
// rejected — a server cannot know every client's vocabulary, and an id this server does not
// implement simply falls back to core behavior.
func (env paramsEnvelope) clientExtensions() map[string]json.RawMessage {
	if env.Meta == nil || len(env.Meta.ClientCapabilities) == 0 {
		return nil
	}
	var capabilities struct {
		Extensions json.RawMessage `json:"extensions"`
	}
	if json.Unmarshal(env.Meta.ClientCapabilities, &capabilities) != nil {
		return nil
	}
	var extensions map[string]json.RawMessage
	if err := json.Unmarshal(capabilities.Extensions, &extensions); err != nil {
		return nil
	}
	return extensions
}

// isModernRequest reports whether a message carries the per-request-metadata signal: the body's
// `_meta["io.modelcontextprotocol/protocolVersion"]`, or — over HTTP, where it is mirrored and
// required — an MCP-Protocol-Version header naming a revision this server implements.
//
// It used to select between two dispatch eras; now that the initialize-based revisions are
// retired there is only one, but the question still has a consumer: the sidecar proxy asks it
// (with nil headers, stdio having none) to decide whether a forwarded message needs the mirrored
// headers synthesized. A message carrying no signal is forwarded as-is and the primary answers it
// as a malformed request; one naming a retired revision is answered -32022.
func isModernRequest(headers http.Header, env paramsEnvelope) bool {
	if env.Meta != nil && env.Meta.ProtocolVersion != "" {
		return true
	}
	return headers != nil && supportsModernVersion(headers.Get("MCP-Protocol-Version"))
}

// supportsModernVersion reports whether NexWiki implements the requested revision.
func supportsModernVersion(version string) bool {
	for _, v := range modernProtocolVersions {
		if v == version {
			return true
		}
	}
	return false
}

// unsupportedProtocolVersion builds the -32022 rejection: the revision the client asked for, when
// one was asked for, and the revisions this server implements — the same list server/discover
// reports as supportedVersions — so the client can retry with a supported one instead of giving up.
func unsupportedProtocolVersion(requested string) *JSONRPCError {
	data := map[string]interface{}{"supported": modernProtocolVersions}
	if requested != "" {
		data["requested"] = requested
	}
	return &JSONRPCError{
		Code:    errCodeUnsupportedProtocolVersion,
		Message: "Unsupported protocol version",
		Data:    data,
	}
}

// rejectRetiredEra answers the two ways a request can ask for an era this server no longer serves:
// the `initialize` handshake itself, and an MCP-Protocol-Version header naming a revision that is
// not one this server implements when the body does not carry a supported modern revision. Both
// are -32022 UnsupportedProtocolVersion, the rejection that tells a client still speaking an
// initialize-based revision to upgrade.
//
// When the body *does* name a supported modern revision and the header disagrees with it, the
// request is left to validateModernHeaders so a genuine header/body mismatch answers -32020
// HeaderMismatch rather than being masked as an unsupported protocol version.
//
// A retired revision named in the body's `_meta` is deliberately not handled here:
// validateModernMeta already answers it, and both produce this same error shape.
func rejectRetiredEra(req *JSONRPCRequest, env paramsEnvelope) *JSONRPCError {
	if req.Method == "initialize" {
		var initParams struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		requested := ""
		if len(req.Params) > 0 && json.Unmarshal(req.Params, &initParams) == nil {
			requested = initParams.ProtocolVersion
		}
		return unsupportedProtocolVersion(requested)
	}
	if req.Headers != nil {
		bodySupported := env.Meta != nil && supportsModernVersion(env.Meta.ProtocolVersion)
		if version := req.Headers.Get("MCP-Protocol-Version"); version != "" && !supportsModernVersion(version) && !bodySupported {
			return unsupportedProtocolVersion(version)
		}
	}
	return nil
}

// validateModernMeta enforces the required per-request protocol fields. protocolVersion must name
// a revision we implement; clientCapabilities must be present so the server never relies on a
// capability the client did not declare.
func validateModernMeta(env paramsEnvelope) *JSONRPCError {
	// Reachable when the MCP-Protocol-Version header named a revision this server implements but
	// the body never carried the field the header mirrors.
	if env.Meta == nil || env.Meta.ProtocolVersion == "" {
		return &JSONRPCError{
			Code:    errCodeInvalidParams,
			Message: "Missing required _meta field: " + metaProtocolVersion,
		}
	}
	if !supportsModernVersion(env.Meta.ProtocolVersion) {
		return unsupportedProtocolVersion(env.Meta.ProtocolVersion)
	}
	// clientCapabilities is a required field; an explicit empty object is valid, a missing one is not.
	if len(env.Meta.ClientCapabilities) == 0 {
		return &JSONRPCError{
			Code:    errCodeInvalidParams,
			Message: "Missing required _meta field: " + metaClientCapabilities,
		}
	}
	return nil
}

// decodeHeaderValue reverses the specification's Base64 sentinel encoding, which clients use when
// a value cannot be represented as a plain ASCII header (non-ASCII, control characters, or
// surrounding whitespace). Values without the sentinel are returned unchanged.
func decodeHeaderValue(value string) string {
	const prefix, suffix = "=?base64?", "?="
	if !strings.HasPrefix(value, prefix) || !strings.HasSuffix(value, suffix) {
		return value
	}
	encoded := value[len(prefix) : len(value)-len(suffix)]
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return value // leave it alone; the mismatch check will reject it
	}
	return string(decoded)
}

// methodsWithNameHeader maps the methods that must mirror a name/URI into the Mcp-Name header to
// the params field that supplies it.
var methodsWithNameHeader = map[string]func(paramsEnvelope) string{
	"tools/call":     func(e paramsEnvelope) string { return e.Name },
	"prompts/get":    func(e paramsEnvelope) string { return e.Name },
	"resources/read": func(e paramsEnvelope) string { return e.URI },
}

// validateModernHeaders checks the HTTP headers a modern client mirrors from the request body.
// The body is the source of truth; the headers exist so intermediaries can route without parsing
// it. Allowing them to disagree is a real security problem — a proxy could route on one value
// while the server executes another — so a mismatch is rejected rather than reconciled.
//
// Requests arriving over stdio have no headers; pass a nil header set to skip the check.
func validateModernHeaders(headers http.Header, method string, env paramsEnvelope) *JSONRPCError {
	if headers == nil {
		return nil
	}

	mismatch := func(format string, args ...interface{}) *JSONRPCError {
		return &JSONRPCError{Code: errCodeHeaderMismatch, Message: fmt.Sprintf(format, args...)}
	}

	version := headers.Get("MCP-Protocol-Version")
	if version == "" {
		return mismatch("Missing required header: MCP-Protocol-Version")
	}
	if version != env.Meta.ProtocolVersion {
		return mismatch("Header mismatch: MCP-Protocol-Version header value %q does not match body value %q",
			version, env.Meta.ProtocolVersion)
	}

	headerMethod := headers.Get("Mcp-Method")
	if headerMethod == "" {
		return mismatch("Missing required header: Mcp-Method")
	}
	if headerMethod != method {
		return mismatch("Header mismatch: Mcp-Method header value %q does not match body value %q",
			headerMethod, method)
	}

	if extract, needsName := methodsWithNameHeader[method]; needsName {
		bodyName := extract(env)
		// A body with no name to mirror is a malformed request, not a header failure. Reporting it
		// as -32020 sent the client looking for a header problem it could not fix, because the
		// header it was told to add has no value to carry.
		if bodyName == "" {
			return &JSONRPCError{
				Code:    errCodeInvalidParams,
				Message: fmt.Sprintf("Missing or invalid name in params for %s", method),
			}
		}
		headerName := decodeHeaderValue(headers.Get("Mcp-Name"))
		if headerName == "" {
			return mismatch("Missing required header: Mcp-Name")
		}
		if headerName != bodyName {
			return mismatch("Header mismatch: Mcp-Name header value %q does not match body value %q",
				headerName, bodyName)
		}
	}

	return nil
}

// Cacheable-result TTLs. The tool, prompt, and resource-template lists are compiled into the
// binary and cannot change while the process runs, so they stay fresh for an hour. Article data is
// the user's own content and changes the moment a page is edited, so it gets a short TTL — and
// clients holding a subscriptions/listen stream are told immediately, which invalidates the entry
// well before it expires.
const (
	staticResultTTLMs  = 3600000 // 1 hour
	articleResultTTLMs = 30000   // 30 seconds
)

// The two cache scopes the specification defines, mirroring HTTP Cache-Control.
const (
	cacheScopePublic  = "public"
	cacheScopePrivate = "private"
)

// cachingHints returns the caching metadata a complete result MUST carry for the given method,
// and whether that method is cacheable at all.
//
// The 2026-07-28 revision requires ttlMs and cacheScope on every `resultType: "complete"` result
// for the six methods below (spec: Server Utilities -> Caching, SEP-2549). Omitting them is not a
// soft failure. A conformant client validates the result against a schema in which both fields
// are required, so a missing ttlMs rejects the entire response: the client reports the server
// connected and healthy, then lists zero tools.
//
// tools/call and prompts/get are deliberately absent. The spec does not list them as cacheable,
// and a tool call is by definition not a repeatable read.
func cachingHints(method string) (ttlMs int, scope string, cacheable bool) {
	switch method {
	case "server/discover", "tools/list", "prompts/list", "resources/templates/list":
		// Identical for every caller and free of user data, so a shared gateway may serve one
		// cached copy to anyone.
		return staticResultTTLMs, cacheScopePublic, true

	case "resources/list", "resources/read":
		// Article slugs, titles, and bodies are the user's knowledge base. Never reuse one
		// caller's cache entry for another authorization context.
		return articleResultTTLMs, cacheScopePrivate, true

	default:
		return 0, "", false
	}
}

// completeResult wraps a handler's payload in the modern result envelope. Every modern result
// MUST carry a resultType, servers SHOULD identify themselves in the result's `_meta`, and a
// cacheable method's result MUST carry the caching hints cachingHints supplies for it.
func (srv *Server) completeResult(method string, payload interface{}) map[string]interface{} {
	// A tool that paused for more input answers with an InputRequiredResult instead of a completed
	// result (MRTR, see mcp_mrtr.go). It is a result in its own right — resultType
	// "input_required" — and it deliberately carries no caching hints: a paused call is not a
	// repeatable read. The server identity still belongs in the result's _meta.
	if ir, ok := payload.(*inputRequiredResult); ok {
		return map[string]interface{}{
			"resultType":    ir.ResultType,
			"inputRequests": ir.InputRequests,
			"_meta":         map[string]interface{}{metaServerInfo: srv.implementation()},
		}
	}

	result := map[string]interface{}{}

	// Merge the handler's own fields in, so callers keep returning plain maps/structs.
	switch typed := payload.(type) {
	case map[string]interface{}:
		for k, v := range typed {
			result[k] = v
		}
	case nil:
		// nothing to merge
	default:
		// Non-map payloads (e.g. ToolResponse) round-trip through JSON so their fields land at
		// the top level of the result object, as the schema expects.
		if encoded, err := json.Marshal(typed); err == nil {
			var fields map[string]interface{}
			if json.Unmarshal(encoded, &fields) == nil {
				for k, v := range fields {
					result[k] = v
				}
			}
		}
	}

	result["resultType"] = "complete"
	if ttlMs, scope, cacheable := cachingHints(method); cacheable {
		result["ttlMs"] = ttlMs
		result["cacheScope"] = scope
	}
	result["_meta"] = map[string]interface{}{
		metaServerInfo: srv.implementation(),
	}
	return result
}

// implementation is NexWiki's self-reported identity, shared by discover and result metadata.
func (srv *Server) implementation() map[string]interface{} {
	return map[string]interface{}{
		"name":    "NexWiki MCP Server",
		"version": srv.Version,
	}
}

// Capabilities are what server/discover advertises, and a capability is a promise: every entry
// claims a feature this server genuinely serves.
//
// `resources.subscribe` is the reason that rule is spelled out. In the 2026-07-28 revision it
// means the server honours `resourceSubscriptions` on a subscriptions/listen stream, which NexWiki
// does. The initialize-based revisions read the same word as the `resources/subscribe` RPC — a
// method the 2026-07-28 revision replaced with subscriptions/listen and that NexWiki therefore
// does not implement; advertising it to those clients sent them to a -32601. Those revisions are
// retired, so only the modern promise remains.
//
// `tools` and `prompts` stay bare: the registry is compiled into the binary and cannot change
// while the process runs, so claiming listChanged would promise a notification that can never
// arrive.

// extensionNexWikiOKF is NexWiki's vendor extension for its document format. Extension ids follow
// the specification's `{vendor-prefix}/{extension-name}` convention, and a vendor prefix outside
// io.modelcontextprotocol is a reversed domain the publisher owns — here, the project's own.
const extensionNexWikiOKF = "io.github.titusai-io/nexwiki-okf"

// serverExtensions is the registration point for extension support: one entry per extension
// advertised in server/discover's capabilities.extensions, mapped to the settings object the
// extension defines. Supporting another extension starts by adding an entry here; nothing else
// in the advertisement path needs to change.
//
// NexWiki currently advertises two. The vendor entry asserts that every NexWiki document is an
// OKF v0.2 concept document at rest — real YAML front matter — of one of the types Wiki,
// AI-Agent-Memory, AI-Agent-Plan, AI-Agent-Skill, or Attested Computation (AGENTS.md, "Document
// types and system tags"). Its settings carry the version so a peer can tell which format it is
// talking to; it tracks OKFVersion so the claim cannot drift from what the server writes. The
// tasks entry (mcp_tasks.go) claims the io.modelcontextprotocol/tasks extension, whose settings
// object the extension defines as empty. Extensions are opt-in on both sides: a peer that does
// not know an id ignores it, and no NexWiki method requires an extension, so a peer without one
// simply gets core behavior.
var serverExtensions = map[string]interface{}{
	extensionNexWikiOKF: map[string]interface{}{"okfVersion": OKFVersion},
	extensionTasks:      map[string]interface{}{},
}

// modernServerCapabilities is what server/discover reports.
func modernServerCapabilities() map[string]interface{} {
	return map[string]interface{}{
		"tools":       map[string]interface{}{},
		"prompts":     map[string]interface{}{},
		"completions": map[string]interface{}{},
		"resources":   modernResourceCapability(),
		// maps.Clone is shallow: the outer map is copied so a caller cannot add or remove
		// entries through a result, while the settings objects inside stay shared with the
		// registry — nothing here mutates them.
		"extensions": maps.Clone(serverExtensions),
	}
}

// agentInstructions is the connect-time hint MCP clients surface as a system-prompt-style nudge,
// so an agent reaches for NexWiki as a second brain without being told to every session. The
// discover result carries it.
//
// It carries only the universal rules, and names no document: the operator's own conventions are
// ordinary user and feedback memories, which get_wiki_overview returns as pinned_memories, and the
// rules a single tool enforces live in that tool's description. Keep it short — every client
// injects it into every session.
func agentInstructions() string {
	return "NexWiki is the user's persistent second brain: keep plans, durable facts and prior knowledge " +
		"here, not only in chat. At session start call get_wiki_overview once — its pinned_memories are " +
		"the operator's standing preferences and corrections; follow them. Search with search_wiki (no " +
		"query lists the index) before writing. Save multi-step work as save_article(type: \"AI-Agent-Plan\", " +
		"project_context) and durable facts as save_article(type: \"AI-Agent-Memory\") with memory_kind, " +
		"description and source. Session discipline: run each orientation call once; a \"not found\" is " +
		"an answer, not a reason to search again; on a version conflict, retry once with the version " +
		"the error names."
}

// handleModernMethod dispatches one request that passed era validation: the retired-era gate and
// the metadata and header checks have already run. An unknown method answers -32601, which the
// transport surfaces as HTTP 404.
func (srv *Server) handleModernMethod(req *JSONRPCRequest, env paramsEnvelope) (interface{}, *JSONRPCError) {
	switch req.Method {
	case "server/discover":
		// MUST be implemented by modern servers: it lets a client learn supported versions,
		// capabilities, and identity in one request before sending anything else.
		return map[string]interface{}{
			"supportedVersions": modernProtocolVersions,
			"capabilities":      modernServerCapabilities(),
			"instructions":      agentInstructions(),
		}, nil

	case "tools/list":
		return listTools(env.Cursor)

	case "tools/call":
		// The modern era carries clientInfo in _meta on every request, so attribution needs no
		// handshake and no session — the identity is right here in the envelope. The envelope also
		// carries what tools/call may need beyond the arguments — the client's declared capabilities
		// and any MRTR inputResponses — so the call goes through the MRTR-aware path, which hands a
		// tool that needs more input a way to ask for it (see mcp_mrtr.go).
		return srv.modernToolCall(req, env)

	case "prompts/list":
		return listPrompts(env.Cursor)

	case "prompts/get":
		return srv.getPrompt(env.Raw)

	case "resources/list":
		return srv.listResources(env.Cursor)

	case "resources/templates/list":
		return srv.listResourceTemplates(env.Cursor)

	case "resources/read":
		return srv.readResource(env.Raw)

	case "completion/complete":
		return srv.complete(env.Raw)

	default:
		return nil, &JSONRPCError{
			Code:    errCodeMethodNotFound,
			Message: fmt.Sprintf("Method not found: %s", req.Method),
		}
	}
}

// modernErrorStatus maps a JSON-RPC error to its required HTTP status. The specification is
// explicit that protocol failures surface as HTTP failures, not as 200 responses carrying an
// error body: the body carries the JSON-RPC error, the status tells the transport what happened.
func modernErrorStatus(err *JSONRPCError) int {
	switch err.Code {
	case errCodeMethodNotFound:
		return http.StatusNotFound
	case errCodeHeaderMismatch, errCodeMissingClientCapability,
		errCodeUnsupportedProtocolVersion, errCodeInvalidParams:
		return http.StatusBadRequest
	default:
		return http.StatusOK
	}
}
