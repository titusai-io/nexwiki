package server

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Multi Round-Trip Requests (MRTR), introduced by MCP revision 2026-07-28.
//
// Instead of failing a tools/call that lacks information the server needs, a modern server answers
// with an InputRequiredResult: a result of resultType "input_required" carrying the requests the
// client must fulfill. The client gathers the input — for NexWiki's tools that is always an
// elicitation form — and retries the original request with its answers in params.inputResponses.
//
// This server sends no requestState. Every input needed to resume is re-derived from the retry's
// own arguments and inputResponses, which the specification permits whenever inputRequests is
// present, and it removes every state concern MRTR would otherwise bring: nothing to key, nothing
// to replay, nothing for a client to tamper with. A retry that still lacks the input is asked
// again rather than failed; only a structurally malformed inputResponses is a JSON-RPC error.
//
// Two guards make the pattern safe to offer. The elicitation capability is read from the request's
// own _meta.clientCapabilities — never remembered from anywhere else — because the specification
// forbids sending an inputRequests entry a client has not declared support for. And the per-call
// MRTR context is injected into the tool's arguments by the modern tools/call path alone
// (modernToolCall), so a handler's decision to ask is driven by what the envelope declares. Any
// same-named member a client put in the arguments is removed on every path that does not inject
// one: modernToolCall strips it for clients that declared nothing, and the legacy dispatch in
// handleRequest strips it too — the legacy era has no declaration channel, so a legacy client can
// never reach the MRTR path at all.

// mrtrContextKey is the reserved member modernToolCall injects into a tool's arguments to carry the
// request's MRTR context. No tool schema declares it, so it never appears in a tools/list entry;
// the member is server-authored, and the modern path replaces whatever a client sent under it.
const mrtrContextKey = "_mrtr"

// The inputRequests keys NexWiki assigns. Keys are server-assigned identifiers, unique within one
// result, and they are what the client's inputResponses are keyed by on the retry.
const (
	// mrtrKeyConfirmBreakLinks asks delete_article's caller whether to delete anyway while other
	// documents link to the target.
	mrtrKeyConfirmBreakLinks = "confirm_break_links"
	// mrtrKeyRefreshVersion asks save_article/append_article's caller for the document's current
	// version after an optimistic-locking conflict.
	mrtrKeyRefreshVersion = "refresh_version"
)

// inputRequiredResult is the InputRequiredResult wire format: the result a tool returns when it
// needs more input before it can proceed. requestState is deliberately absent — see the file
// header — which the specification allows because inputRequests is present, and the result MUST
// carry at least one of the two.
type inputRequiredResult struct {
	ResultType    string                  `json:"resultType"`
	InputRequests map[string]inputRequest `json:"inputRequests"`
}

// inputRequest is one entry of an InputRequests map: a server-to-client request the client must
// fulfill before retrying. NexWiki only ever asks elicitation forms.
type inputRequest struct {
	Method string            `json:"method"`
	Params elicitationParams `json:"params"`
}

// elicitationParams is the params of an elicitation/create request. mode is always "form": that is
// the mode the specification's backwards-compatibility rule makes the default declaration (an
// empty elicitation capability object), the mode NexWiki's requestedSchema describes, and the only
// mode a form-based ask needs.
type elicitationParams struct {
	Mode            string                 `json:"mode"`
	Message         string                 `json:"message"`
	RequestedSchema map[string]interface{} `json:"requestedSchema"`
}

// newElicitationInputRequired builds the single-request InputRequiredResult a handler returns to
// ask one question. requestedSchema is the form's schema: an object whose required fields are the
// ones the accepted content must carry.
func newElicitationInputRequired(key, message string, requestedSchema map[string]interface{}) *inputRequiredResult {
	return &inputRequiredResult{
		ResultType: "input_required",
		InputRequests: map[string]inputRequest{
			key: {
				Method: "elicitation/create",
				Params: elicitationParams{
					Mode:            "form",
					Message:         message,
					RequestedSchema: requestedSchema,
				},
			},
		},
	}
}

// clientSupportsElicitationForm reports whether the request's own clientCapabilities declare
// support for elicitation in form mode — the one mode NexWiki asks in.
//
// The declaration is read per request, from _meta, because that is where the modern revision
// carries it. The specification's rules, applied exactly: an "elicitation" member with an empty
// object is equivalent to {"form": {}}; any other object counts as form support only when it
// carries a "form" key; a client declaring elicitation MUST support at least one mode, but a
// formless declaration ({"url": {}} alone) still does not permit a form ask. Everything ambiguous
// — a missing member, a non-object, null — resolves to "no", because the specification is explicit
// that a server MUST NOT send an inputRequests entry the client has not declared support for.
func clientSupportsElicitationForm(env paramsEnvelope) bool {
	if env.Meta == nil || len(env.Meta.ClientCapabilities) == 0 {
		return false
	}
	var caps map[string]json.RawMessage
	if json.Unmarshal(env.Meta.ClientCapabilities, &caps) != nil {
		return false
	}
	raw, declared := caps["elicitation"]
	if !declared || len(raw) == 0 || string(raw) == "null" {
		return false
	}
	var elicitation map[string]json.RawMessage
	if json.Unmarshal(raw, &elicitation) != nil {
		return false
	}
	_, hasForm := elicitation["form"]
	return len(elicitation) == 0 || hasForm
}

// mrtrContext is the MRTR state of one tools/call request as seen by a tool handler. Handlers
// receive only their arguments, so the context rides in them under a reserved key the modern
// tools/call path owns; a handler that finds no context behaves exactly as it always has.
type mrtrContext struct {
	// Elicitation reports that the client declared form-mode elicitation support in this request's
	// clientCapabilities. It is always true in a context that decodes: the injecting path writes
	// one only for declaring clients, and mrtrContextFromArgs drops anything else.
	Elicitation bool `json:"elicitation"`
	// InputResponses are the client's answers to a previous InputRequiredResult, keyed by the
	// server-assigned request keys. Empty on the first attempt, or on a retry that omitted them.
	InputResponses map[string]json.RawMessage `json:"inputResponses"`
}

// modernToolCall runs a modern-era tools/call: it parses the MRTR fields the envelope may carry,
// hands the tool the context it needs to ask for missing input, and applies the hooks every
// completed tool call gets.
func (srv *Server) modernToolCall(req *JSONRPCRequest, env paramsEnvelope) (interface{}, *JSONRPCError) {
	agent := srv.resolveAgent(req, env)

	// The capability gate runs first: inputResponses is only ever a member of a conversation with a
	// client that declared elicitation support, so for anyone else it stays the unknown member it
	// has always been — ignored, even when malformed, exactly as pre-MRTR code ignored unknown
	// params members. Only a declaring client's malformed answers are a protocol error.
	params := env.Raw
	if clientSupportsElicitationForm(env) {
		inputResponses, rpcErr := parseInputResponses(env.Raw)
		if rpcErr != nil {
			return nil, rpcErr
		}
		params = withMRTRContext(params, inputResponses)
	} else {
		// A client that declared nothing must get exactly the behavior it gets today, which
		// includes never seeing an MRTR decision: a same-named member in the arguments is removed
		// rather than honoured, so this path is the only source of the context.
		params = withoutMRTRContext(params)
	}

	result, rpcErr := srv.executeToolCallInternal(params)
	if rpcErr != nil || isToolError(result) {
		return result, rpcErr
	}
	if _, paused := result.(*inputRequiredResult); paused {
		// The tool asked a question instead of completing: nothing was written or deleted, so
		// neither the activity log nor the damper may see the call. executeToolCall is not used
		// here because it would log the pause as a completed write; the hooks below are the ones
		// it applies to a completed call — keep them in step if it changes.
		return result, nil
	}

	var call struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(params, &call)
	if resp, ok := result.(ToolResponse); ok && resp.bulk != nil {
		srv.publishBulkChanges("mcp", call.Name, agent, resp.bulk.docs)
	} else {
		srv.logMCPToolCall(params, agent)
	}
	return srv.applyLookupDamper(params, agent, result), nil
}

// parseInputResponses extracts the params.inputResponses member: the client's answers to a previous
// InputRequiredResult, keyed by server-assigned request keys.
//
// Only the member's shape is checked here. The values are decoded per key — by the tool that asked,
// and only for keys it actually requested — because the specification says a server ignores
// information it does not recognize: a malformed value under an unknown key must not reject the
// request. Params that are not an object are not this function's problem; the tool-call decoder
// reports those as -32602 exactly as it always has.
func parseInputResponses(params json.RawMessage) (map[string]json.RawMessage, *JSONRPCError) {
	if len(params) == 0 {
		return nil, nil
	}
	var members struct {
		InputResponses json.RawMessage `json:"inputResponses"`
	}
	if json.Unmarshal(params, &members) != nil {
		return nil, nil
	}
	if len(members.InputResponses) == 0 || string(members.InputResponses) == "null" {
		return nil, nil
	}
	var responses map[string]json.RawMessage
	if err := json.Unmarshal(members.InputResponses, &responses); err != nil {
		return nil, &JSONRPCError{
			Code:    errCodeInvalidParams,
			Message: "Invalid inputResponses: " + describeDecodeError(err),
		}
	}
	return responses, nil
}

// splitToolCallArguments decodes a tools/call params object and its arguments object. ok is false
// when either is missing or not a JSON object, which leaves the MRTR context nothing to ride in —
// the tool's own argument decoding then reports those shapes exactly as it always has.
func splitToolCallArguments(params json.RawMessage) (map[string]json.RawMessage, map[string]json.RawMessage, bool) {
	var members map[string]json.RawMessage
	if len(params) == 0 || json.Unmarshal(params, &members) != nil {
		return nil, nil, false
	}
	rawArgs, present := members["arguments"]
	if !present || len(rawArgs) == 0 || string(rawArgs) == "null" {
		return nil, nil, false
	}
	var args map[string]json.RawMessage
	if json.Unmarshal(rawArgs, &args) != nil {
		return nil, nil, false
	}
	return members, args, true
}

// withMRTRContext returns the tools/call params with the MRTR context injected into the tool's
// arguments, replacing anything the client put there: the context must come from the envelope's own
// metadata, never from arguments a client controls.
func withMRTRContext(params json.RawMessage, inputResponses map[string]json.RawMessage) json.RawMessage {
	members, args, ok := splitToolCallArguments(params)
	if !ok {
		return params
	}
	delete(args, mrtrContextKey)
	encoded, err := json.Marshal(mrtrContext{Elicitation: true, InputResponses: inputResponses})
	if err != nil {
		return params
	}
	args[mrtrContextKey] = encoded
	reEncoded, err := json.Marshal(args)
	if err != nil {
		return params
	}
	members["arguments"] = reEncoded
	final, err := json.Marshal(members)
	if err != nil {
		return params
	}
	return final
}

// withoutMRTRContext returns the tools/call params with any client-supplied MRTR context removed
// from the tool's arguments. It runs on every path that cannot inject a context of its own: a
// modern request from a client that declared no elicitation support, and the legacy dispatch, which
// has no declaration channel at all — so on those paths a request is indistinguishable, to the tool
// as well as on the wire, from one that carried nothing under the reserved member.
func withoutMRTRContext(params json.RawMessage) json.RawMessage {
	members, args, ok := splitToolCallArguments(params)
	if !ok {
		return params
	}
	if _, present := args[mrtrContextKey]; !present {
		return params
	}
	delete(args, mrtrContextKey)
	reEncoded, err := json.Marshal(args)
	if err != nil {
		return params
	}
	members["arguments"] = reEncoded
	final, err := json.Marshal(members)
	if err != nil {
		return params
	}
	return final
}

// mrtrContextFromArgs recovers the MRTR context modernToolCall injected into a tool's arguments.
// It returns nil when the arguments carry no context — the legacy era, or a modern client that did
// not declare elicitation support — which is a handler's signal to behave exactly as it always
// has.
func mrtrContextFromArgs(args json.RawMessage) *mrtrContext {
	if len(args) == 0 {
		return nil
	}
	var members map[string]json.RawMessage
	if json.Unmarshal(args, &members) != nil {
		return nil
	}
	raw, present := members[mrtrContextKey]
	if !present || len(raw) == 0 {
		return nil
	}
	var ctx mrtrContext
	if json.Unmarshal(raw, &ctx) != nil {
		return nil
	}
	if !ctx.Elicitation {
		return nil
	}
	return &ctx
}

// InputResponse returns the client's answer to the request under key, if the retry carried one.
func (c *mrtrContext) InputResponse(key string) (json.RawMessage, bool) {
	if c == nil || c.InputResponses == nil {
		return nil, false
	}
	raw, ok := c.InputResponses[key]
	return raw, ok
}

// The outcomes of reading one entry of a client's inputResponses.
type elicitAction int

const (
	// elicitNoResponse means the retry carried no entry for the key: the first attempt, or a retry
	// that omitted the answer. The specification says to ask again, not to fail.
	elicitNoResponse elicitAction = iota
	elicitAccept
	elicitDecline
	elicitCancel
)

// elicitResult is a parsed ElicitResult. Content is the accepted content object, or nil when the
// accept carried none — which callers treat as still-missing input and ask for again, never as an
// error.
type elicitResult struct {
	Action  elicitAction
	Content map[string]interface{}
}

// resolveElicitation reads the client's answer to one inputRequests key. A structurally broken
// entry — not an object, or an action outside accept/decline/cancel — is a protocol error the
// caller reports as -32602; an accept whose content is absent or not an object is not: the caller
// treats it as still-missing input and prompts again. Unknown extra members are ignored, as the
// specification requires, and a content the handler's own schema check rejects is left for the
// handler to re-prompt over.
func resolveElicitation(ctx *mrtrContext, key string) (elicitResult, *JSONRPCError) {
	raw, ok := ctx.InputResponse(key)
	if !ok {
		return elicitResult{Action: elicitNoResponse}, nil
	}
	var entry struct {
		Action  string          `json:"action"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &entry) != nil {
		return elicitResult{}, &JSONRPCError{
			Code:    errCodeInvalidParams,
			Message: fmt.Sprintf("Invalid inputResponses[%q]: expected an object with an \"action\" field", key),
		}
	}
	var result elicitResult
	switch entry.Action {
	case "accept":
		result.Action = elicitAccept
	case "decline":
		result.Action = elicitDecline
	case "cancel":
		result.Action = elicitCancel
	default:
		return elicitResult{}, &JSONRPCError{
			Code:    errCodeInvalidParams,
			Message: fmt.Sprintf("Invalid inputResponses[%q]: action %q is not one of accept, decline, cancel", key, entry.Action),
		}
	}
	if result.Action == elicitAccept && len(entry.Content) > 0 {
		// A content that is not an object fails to decode and leaves Content nil: the accepted
		// answer is unusable, which is missing input to ask for again, not a malformed request.
		_ = json.Unmarshal(entry.Content, &result.Content)
	}
	return result, nil
}

// elicitBoolField reads a required boolean field from an accepted content object, reporting whether
// it was present and of the right type.
func elicitBoolField(content map[string]interface{}, name string) (bool, bool) {
	v, ok := content[name].(bool)
	return v, ok
}

// elicitIntField reads a required integer field from an accepted content object, reporting whether
// it was present, of the right type, and in range. JSON numbers arrive as float64, so an integer is
// one without a fractional part; a value too large for int does not name a real version.
func elicitIntField(content map[string]interface{}, name string) (int, bool) {
	f, ok := content[name].(float64)
	if !ok || f != math.Trunc(f) || f < 0 || f > float64(math.MaxInt32) {
		return 0, false
	}
	return int(f), true
}

// breakLinksRequestedSchema is the requestedSchema of the delete_article confirmation form: the
// accepted content must carry break_links.
func breakLinksRequestedSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"break_links": map[string]interface{}{"type": "boolean"},
		},
		"required": []string{"break_links"},
	}
}

// deleteBreakLinksElicitation asks delete_article's caller whether to delete a document other
// pages link to anyway. The message carries everything the plain refusal would have said — the
// target, every inbound linker, and the incomplete-scan caveat when the check could not see every
// document — because the form is the whole context a form-based client gets.
func deleteBreakLinksElicitation(slug string, linkers []string, incomplete string) *inputRequiredResult {
	var msg strings.Builder
	fmt.Fprintf(&msg, "Document '%s' cannot be deleted while other documents link to it.", slug)
	if len(linkers) > 0 {
		fmt.Fprintf(&msg, " %d %s link to it, and deleting it would break those links:\n%s\n",
			len(linkers), plural(len(linkers), "document", "documents"), strings.Join(linkers, "\n"))
	}
	if incomplete != "" {
		msg.WriteString(incomplete + "\n")
	}
	msg.WriteString("Accept break_links to delete it anyway — the links listed above become broken — or decline to keep the document and fix the links first (wiki_health reports unreadable and misplaced entries in detail).")
	return newElicitationInputRequired(mrtrKeyConfirmBreakLinks, msg.String(), breakLinksRequestedSchema())
}

// versionRequestedSchema is the requestedSchema of the optimistic-locking form: the accepted
// content must carry loaded_version.
func versionRequestedSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"loaded_version": map[string]interface{}{"type": "integer"},
		},
		"required": []string{"loaded_version"},
	}
}

// versionRefreshElicitation asks for the document's current version after an optimistic-locking
// conflict: the one input that lets the pending write proceed. Naming the current version lets the
// client answer without a re-read; re-reading stays available for the case that needs the content
// before overwriting it.
func versionRefreshElicitation(doc *Article) *inputRequiredResult {
	message := fmt.Sprintf(
		"The document changed since it was read: '%s' is now at version %d. Provide the current loaded_version to apply this change on top of it, or decline to leave the document untouched.",
		doc.Slug, doc.Version)
	return newElicitationInputRequired(mrtrKeyRefreshVersion, message, versionRequestedSchema())
}
