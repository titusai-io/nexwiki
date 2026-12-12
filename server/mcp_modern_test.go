package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// modernParams builds a params object carrying the required per-request protocol metadata.
func modernParams(t *testing.T, version string, extra map[string]interface{}) json.RawMessage {
	t.Helper()
	params := map[string]interface{}{
		"_meta": map[string]interface{}{
			metaProtocolVersion:    version,
			metaClientCapabilities: map[string]interface{}{},
			metaClientInfo:         map[string]interface{}{"name": "TestClient", "version": "1.0.0"},
		},
	}
	for k, v := range extra {
		params[k] = v
	}
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	return raw
}

// callModern dispatches a request through the full handler and returns the decoded envelope
// alongside the HTTP status the transport would apply.
func callModern(t *testing.T, srv *Server, method string, params json.RawMessage, headers http.Header) (map[string]interface{}, int) {
	t.Helper()
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
		Headers: headers,
	}
	var buf bytes.Buffer
	status := srv.handleRequest(&buf, req)

	var envelope map[string]interface{}
	if buf.Len() > 0 {
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("response is not valid JSON: %v\n%s", err, buf.String())
		}
	}
	return envelope, status
}

func errorCode(t *testing.T, envelope map[string]interface{}) int {
	t.Helper()
	errObj, ok := envelope["error"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected an error envelope, got %v", envelope)
	}
	code, ok := errObj["code"].(float64)
	if !ok {
		t.Fatalf("error has no numeric code: %v", errObj)
	}
	return int(code)
}

// TestModernRequestsAreDetectedByMeta pins the era-signal detection isModernRequest performs. It
// no longer selects between dispatch eras — there is only one — but the sidecar proxy still asks
// it (with nil headers, stdio having none) whether a forwarded message needs the mirrored headers
// synthesized.
func TestModernRequestsAreDetectedByMeta(t *testing.T) {
	modernHeader := http.Header{"Mcp-Protocol-Version": []string{ModernProtocolVersion}}

	modern := parseParamsEnvelope(modernParams(t, ModernProtocolVersion, nil))
	if !isModernRequest(nil, modern) {
		t.Error("a request carrying _meta protocolVersion must carry the era signal")
	}

	// An initialize-style body names its version under a different key; it is not a signal for a
	// request this server serves.
	retired := parseParamsEnvelope(json.RawMessage(`{"protocolVersion":"2025-06-18"}`))
	if isModernRequest(nil, retired) {
		t.Error("an initialize-style request must not carry the per-request-metadata signal")
	}

	if isModernRequest(nil, parseParamsEnvelope(nil)) {
		t.Error("a request with no params must not carry the signal")
	}

	// The header alone is a signal. A client that mis-builds its body is still recognized and
	// rejected as malformed (-32602), never served a guess.
	if !isModernRequest(modernHeader, parseParamsEnvelope(nil)) {
		t.Error("an MCP-Protocol-Version header naming a modern revision must be recognized")
	}

	// A retired revision named in the header is not a signal: rejectRetiredEra answers it -32022
	// before header mirroring is ever consulted.
	retiredHeader := http.Header{"Mcp-Protocol-Version": []string{"2025-06-18"}}
	if isModernRequest(retiredHeader, parseParamsEnvelope(nil)) {
		t.Error("a retired MCP-Protocol-Version must not be treated as the modern signal")
	}
}

// TestInitializeIsRejected pins the breaking change this unit exists to make: the initialize
// handshake is answered -32022 UnsupportedProtocolVersion — HTTP 400 — listing the revision the
// server does implement, so a client still speaking an initialize-based revision is told to
// upgrade instead of being served a plausible-looking answer.
func TestInitializeIsRejected(t *testing.T) {
	srv := newMCPServer(t)

	envelope, status := callModern(t, srv, "initialize", json.RawMessage(`{"protocolVersion":"2025-06-18"}`), nil)
	if status != http.StatusBadRequest {
		t.Errorf("retired initialize must be HTTP 400, got %d", status)
	}
	if code := errorCode(t, envelope); code != errCodeUnsupportedProtocolVersion {
		t.Errorf("expected code %d, got %d", errCodeUnsupportedProtocolVersion, code)
	}
	data := envelope["error"].(map[string]interface{})["data"].(map[string]interface{})
	if data["requested"] != "2025-06-18" {
		t.Errorf("error data should echo the requested version, got %v", data["requested"])
	}
	supported, ok := data["supported"].([]interface{})
	if !ok || len(supported) == 0 || supported[0] != ModernProtocolVersion {
		t.Errorf("error data must list the supported revision(s), got %v", data["supported"])
	}

	// The handshake is rejected whether or not it names a version; what it asks for is simply not
	// reported when it does not.
	envelope, status = callModern(t, srv, "initialize", nil, nil)
	if status != http.StatusBadRequest {
		t.Errorf("bare initialize must be HTTP 400, got %d", status)
	}
	if code := errorCode(t, envelope); code != errCodeUnsupportedProtocolVersion {
		t.Errorf("expected code %d, got %d", errCodeUnsupportedProtocolVersion, code)
	}
	data = envelope["error"].(map[string]interface{})["data"].(map[string]interface{})
	if _, present := data["requested"]; present {
		t.Errorf("no requested version should be reported when none was named, got %v", data["requested"])
	}
}

// TestNoEraSignalRejectedAsMalformed is what a bare request now gets: the per-request metadata is
// required, so a request carrying no protocol version — the shape every initialize-era client
// sends — is answered -32602 rather than served.
func TestNoEraSignalRejectedAsMalformed(t *testing.T) {
	srv := newMCPServer(t)

	envelope, status := callModern(t, srv, "tools/list", nil, nil)
	if status != http.StatusBadRequest {
		t.Errorf("a request with no era signal must be HTTP 400, got %d", status)
	}
	if code := errorCode(t, envelope); code != errCodeInvalidParams {
		t.Errorf("expected code %d, got %d", errCodeInvalidParams, code)
	}
	if _, present := envelope["result"]; present {
		t.Error("a rejected request must not carry a result")
	}
}

// TestModernResultsCarryResultTypeAndServerInfo pins the modern result envelope: every result
// MUST include resultType, and servers SHOULD identify themselves in the result's _meta.
func TestModernResultsCarryResultTypeAndServerInfo(t *testing.T) {
	srv := newMCPServer(t)

	envelope, status := callModern(t, srv, "tools/list", modernParams(t, ModernProtocolVersion, nil), nil)
	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	result, ok := envelope["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected a result, got %v", envelope)
	}
	if result["resultType"] != "complete" {
		t.Errorf(`expected resultType "complete", got %v`, result["resultType"])
	}
	meta, ok := result["_meta"].(map[string]interface{})
	if !ok {
		t.Fatalf("modern results should carry _meta, got %v", result)
	}
	if _, ok := meta[metaServerInfo]; !ok {
		t.Errorf("modern results should identify the server via %s", metaServerInfo)
	}
	tools, ok := result["tools"].([]interface{})
	if !ok || len(tools) != 7 {
		t.Errorf("expected 7 tools in the modern envelope, got %v", result["tools"])
	}
}

// TestServerDiscover covers the method modern servers MUST implement.
func TestServerDiscover(t *testing.T) {
	srv := newMCPServer(t)

	envelope, status := callModern(t, srv, "server/discover", modernParams(t, ModernProtocolVersion, nil), nil)
	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	result := envelope["result"].(map[string]interface{})

	versions, ok := result["supportedVersions"].([]interface{})
	if !ok || len(versions) == 0 {
		t.Fatalf("discover must list supportedVersions, got %v", result["supportedVersions"])
	}
	if versions[0] != ModernProtocolVersion {
		t.Errorf("expected %s in supportedVersions, got %v", ModernProtocolVersion, versions[0])
	}
	caps, ok := result["capabilities"].(map[string]interface{})
	if !ok {
		t.Fatalf("discover must report capabilities, got %v", result["capabilities"])
	}
	// completions joined this list when completion/complete was implemented. The rule has not
	// changed — a capability is advertised only when it is genuinely served — but what is served
	// has, and the assertion moved with it rather than being relaxed.
	for _, want := range []string{"tools", "prompts", "resources", "completions"} {
		if _, ok := caps[want]; !ok {
			t.Errorf("capabilities should advertise %q", want)
		}
	}
	// The resources sub-features are claimed only because they are genuinely served: articles
	// are created and deleted (listChanged) and edited (subscribe, via subscriptions/listen).
	resources, ok := caps["resources"].(map[string]interface{})
	if !ok {
		t.Fatalf("resources capability should be an object, got %T", caps["resources"])
	}
	if resources["listChanged"] != true || resources["subscribe"] != true {
		t.Errorf("resources capability should claim listChanged and subscribe, got %v", resources)
	}
	// Nothing unserved may be advertised. logging is the live example: 2026-07-28 deprecated it,
	// and NexWiki logs to stderr instead, so it must never appear here.
	for _, absent := range []string{"logging", "experimental"} {
		if _, ok := caps[absent]; ok {
			t.Errorf("capabilities must not advertise unimplemented %q", absent)
		}
	}
	if _, ok := result["instructions"].(string); !ok {
		t.Error("discover should carry instructions for the agent")
	}
}

// TestUnsupportedProtocolVersion pins the -32022 shape: the error must list what the server does
// support so the client can retry with a mutually supported version instead of giving up.
func TestUnsupportedProtocolVersion(t *testing.T) {
	srv := newMCPServer(t)

	envelope, status := callModern(t, srv, "tools/list", modernParams(t, "1900-01-01", nil), nil)
	if status != http.StatusBadRequest {
		t.Errorf("unsupported version must be HTTP 400, got %d", status)
	}
	if code := errorCode(t, envelope); code != errCodeUnsupportedProtocolVersion {
		t.Errorf("expected code %d, got %d", errCodeUnsupportedProtocolVersion, code)
	}
	data := envelope["error"].(map[string]interface{})["data"].(map[string]interface{})
	if data["requested"] != "1900-01-01" {
		t.Errorf("error data should echo the requested version, got %v", data["requested"])
	}
	if supported, ok := data["supported"].([]interface{}); !ok || len(supported) == 0 {
		t.Errorf("error data must list supported versions, got %v", data["supported"])
	}
}

// TestMissingClientCapabilitiesRejected pins that a required _meta field cannot be omitted.
func TestMissingClientCapabilitiesRejected(t *testing.T) {
	srv := newMCPServer(t)

	params := json.RawMessage(`{"_meta":{"` + metaProtocolVersion + `":"` + ModernProtocolVersion + `"}}`)
	envelope, status := callModern(t, srv, "tools/list", params, nil)

	if status != http.StatusBadRequest {
		t.Errorf("missing clientCapabilities must be HTTP 400, got %d", status)
	}
	if code := errorCode(t, envelope); code != errCodeInvalidParams {
		t.Errorf("expected code %d, got %d", errCodeInvalidParams, code)
	}
}

// TestUnknownModernMethodIs404 pins the status that tells a client the endpoint exists and is
// speaking the revision it expects, but does not host the method it asked for.
func TestUnknownModernMethodIs404(t *testing.T) {
	srv := newMCPServer(t)

	envelope, status := callModern(t, srv, "does/notexist", modernParams(t, ModernProtocolVersion, nil), nil)
	if status != http.StatusNotFound {
		t.Errorf("unknown modern method must be HTTP 404, got %d", status)
	}
	if code := errorCode(t, envelope); code != errCodeMethodNotFound {
		t.Errorf("expected code %d, got %d", errCodeMethodNotFound, code)
	}
}

// TestHeaderBodyValidation covers the mirrored-header contract. Letting headers disagree with the
// body is a real security problem: an intermediary could route on one value while the server acts
// on another, so a mismatch is rejected rather than reconciled.
func TestHeaderBodyValidation(t *testing.T) {
	srv := newMCPServer(t)
	params := modernParams(t, ModernProtocolVersion, map[string]interface{}{
		"name":      "get_status_tags",
		"arguments": map[string]interface{}{},
	})

	good := http.Header{}
	good.Set("MCP-Protocol-Version", ModernProtocolVersion)
	good.Set("Mcp-Method", "tools/call")
	good.Set("Mcp-Name", "get_status_tags")

	if _, status := callModern(t, srv, "tools/call", params, good); status != http.StatusOK {
		t.Errorf("matching headers should succeed, got %d", status)
	}

	tests := []struct {
		name    string
		mutate  func(http.Header)
		wantErr int
	}{
		// A retired header value never reaches header mirroring: rejectRetiredEra answers it
		// -32022 first, telling the client which revision the server does implement.
		{"retired version", func(h http.Header) { h.Set("MCP-Protocol-Version", "2025-06-18") }, errCodeUnsupportedProtocolVersion},
		{"version missing", func(h http.Header) { h.Del("MCP-Protocol-Version") }, errCodeHeaderMismatch},
		{"method mismatch", func(h http.Header) { h.Set("Mcp-Method", "tools/list") }, errCodeHeaderMismatch},
		{"method missing", func(h http.Header) { h.Del("Mcp-Method") }, errCodeHeaderMismatch},
		{"name mismatch", func(h http.Header) { h.Set("Mcp-Name", "delete_wiki_article") }, errCodeHeaderMismatch},
		{"name missing", func(h http.Header) { h.Del("Mcp-Name") }, errCodeHeaderMismatch},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := good.Clone()
			tc.mutate(h)
			envelope, status := callModern(t, srv, "tools/call", params, h)
			if status != http.StatusBadRequest {
				t.Errorf("expected HTTP 400, got %d", status)
			}
			if code := errorCode(t, envelope); code != tc.wantErr {
				t.Errorf("expected code %d, got %d", tc.wantErr, code)
			}
		})
	}
}

// TestMcpNameBase64Sentinel covers the encoding clients must use when a name cannot be carried as
// a plain ASCII header value. The server has to decode before comparing, or every non-ASCII tool
// name would look like a mismatch.
func TestMcpNameBase64Sentinel(t *testing.T) {
	name := "search_wiki"
	encoded := "=?base64?" + base64.StdEncoding.EncodeToString([]byte(name)) + "?="

	if got := decodeHeaderValue(encoded); got != name {
		t.Errorf("decodeHeaderValue(%q) = %q, want %q", encoded, got, name)
	}
	if got := decodeHeaderValue(name); got != name {
		t.Errorf("plain values must pass through unchanged, got %q", got)
	}
	if got := decodeHeaderValue("=?base64?not-valid-base64!?="); got != "=?base64?not-valid-base64!?=" {
		t.Errorf("undecodable sentinel should be left alone for the mismatch check, got %q", got)
	}

	srv := newMCPServer(t)
	params := modernParams(t, ModernProtocolVersion, map[string]interface{}{
		"name": name, "arguments": map[string]interface{}{"query": "test"},
	})
	h := http.Header{}
	h.Set("MCP-Protocol-Version", ModernProtocolVersion)
	h.Set("Mcp-Method", "tools/call")
	h.Set("Mcp-Name", encoded)

	if _, status := callModern(t, srv, "tools/call", params, h); status != http.StatusOK {
		t.Errorf("a Base64-encoded Mcp-Name matching the body should be accepted, got %d", status)
	}
}

// TestStdioSkipsHeaderValidation pins that the header contract is HTTP-only — stdio requests have
// no headers and must not be rejected for lacking them.
func TestStdioSkipsHeaderValidation(t *testing.T) {
	srv := newMCPServer(t)
	params := modernParams(t, ModernProtocolVersion, nil)

	if _, status := callModern(t, srv, "tools/list", params, nil); status != http.StatusOK {
		t.Errorf("stdio modern request should succeed without headers, got %d", status)
	}
}

// TestModernToolCallExecutes proves the modern envelope reaches the shared tool registry rather
// than a parallel implementation.
func TestModernToolCallExecutes(t *testing.T) {
	srv := newMCPServer(t)
	params := modernParams(t, ModernProtocolVersion, map[string]interface{}{
		"name": "get_status_tags", "arguments": map[string]interface{}{},
	})

	envelope, status := callModern(t, srv, "tools/call", params, nil)
	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	result := envelope["result"].(map[string]interface{})
	if result["resultType"] != "complete" {
		t.Errorf("tool results need resultType, got %v", result["resultType"])
	}
	content, ok := result["content"].([]interface{})
	if !ok || len(content) == 0 {
		t.Fatalf("tool result content missing: %v", result)
	}
}

// TestModernPromptsShareDefinitions pins that the prompt registry serves the modern envelope:
// one era means one definition, and the registry is what the prompts must come from.
func TestModernPromptsShareDefinitions(t *testing.T) {
	srv := newMCPServer(t)

	envelope, status := callModern(t, srv, "prompts/list", modernParams(t, ModernProtocolVersion, nil), nil)
	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	prompts, ok := envelope["result"].(map[string]interface{})["prompts"].([]interface{})
	if !ok {
		t.Fatalf("expected a prompts list, got %v", envelope["result"])
	}
	if len(prompts) != 2 {
		t.Errorf("expected 2 prompts, got %d", len(prompts))
	}
}

// TestStreamableHTTPPropagatesModernStatus is the end-to-end check that a protocol failure
// surfaces as a real HTTP status through the transport, not a 200 with an error body.
func TestStreamableHTTPPropagatesModernStatus(t *testing.T) {
	srv := newMCPServer(t)

	body, err := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0", "id": 1, "method": "tools/list",
		"params": map[string]interface{}{
			"_meta": map[string]interface{}{
				metaProtocolVersion:    "1900-01-01",
				metaClientCapabilities: map[string]interface{}{},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("MCP-Protocol-Version", "1900-01-01")
	req.Header.Set("Mcp-Method", "tools/list")
	w := httptest.NewRecorder()

	srv.HandleStreamableHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("unsupported version over HTTP must be 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Unsupported protocol version") {
		t.Errorf("expected an UnsupportedProtocolVersion body, got %s", w.Body.String())
	}
}

// TestCacheableResultsCarryCachingHints pins the 2026-07-28 caching contract: every
// `resultType: "complete"` result for a cacheable method MUST carry both ttlMs and cacheScope.
//
// This is the regression that made NexWiki look healthy and empty at the same time. A conformant
// client validates list results against a schema in which both fields are required, so omitting
// them rejected the whole tools/list payload — the client connected, reported the server up, and
// then showed zero of the twenty-nine tools.
func TestCacheableResultsCarryCachingHints(t *testing.T) {
	srv := newMCPServer(t)
	if _, err := srv.Storage.SaveArticle("", "Cache Me", "# Body\n\ncontent here", "", "", "",
		"seed", nil, ""); err != nil {
		t.Fatalf("SaveArticle failed: %v", err)
	}

	cases := []struct {
		method    string
		extra     map[string]interface{}
		wantTTL   float64
		wantScope string
	}{
		{"server/discover", nil, staticResultTTLMs, cacheScopePublic},
		{"tools/list", nil, staticResultTTLMs, cacheScopePublic},
		{"prompts/list", nil, staticResultTTLMs, cacheScopePublic},
		{"resources/templates/list", nil, staticResultTTLMs, cacheScopePublic},
		{"resources/list", nil, articleResultTTLMs, cacheScopePrivate},
		{"resources/read", map[string]interface{}{"uri": resourceURIPrefix + "cache-me"},
			articleResultTTLMs, cacheScopePrivate},
	}

	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) {
			envelope, status := callModern(t, srv, tc.method,
				modernParams(t, ModernProtocolVersion, tc.extra), nil)
			if status != http.StatusOK {
				t.Fatalf("expected 200, got %d (%v)", status, envelope)
			}
			result, ok := envelope["result"].(map[string]interface{})
			if !ok {
				t.Fatalf("expected a result, got %v", envelope)
			}

			ttl, ok := result["ttlMs"].(float64)
			if !ok {
				t.Fatalf("%s must carry a numeric ttlMs, got %v", tc.method, result["ttlMs"])
			}
			if ttl != tc.wantTTL {
				t.Errorf("%s ttlMs = %v, want %v", tc.method, ttl, tc.wantTTL)
			}
			// The spec allows 0 but never a negative TTL.
			if ttl < 0 {
				t.Errorf("%s ttlMs must be >= 0, got %v", tc.method, ttl)
			}
			if got := result["cacheScope"]; got != tc.wantScope {
				t.Errorf("%s cacheScope = %v, want %q", tc.method, got, tc.wantScope)
			}
		})
	}
}

// TestNonCacheableResultsOmitCachingHints is the other half of the contract. The spec lists
// exactly six cacheable methods; a tool call is not a repeatable read, and handing a client
// permission to cache one would let it serve a stale write back as a fresh result.
func TestNonCacheableResultsOmitCachingHints(t *testing.T) {
	srv := newMCPServer(t)

	cases := []struct {
		method string
		extra  map[string]interface{}
	}{
		{"tools/call", map[string]interface{}{
			"name": "get_status_tags", "arguments": map[string]interface{}{},
		}},
		{"prompts/get", map[string]interface{}{
			"name":      "article_creation_workflow",
			"arguments": map[string]interface{}{"title": "Caching"},
		}},
	}

	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) {
			envelope, status := callModern(t, srv, tc.method,
				modernParams(t, ModernProtocolVersion, tc.extra), nil)
			if status != http.StatusOK {
				t.Fatalf("expected 200, got %d (%v)", status, envelope)
			}
			result := envelope["result"].(map[string]interface{})
			// Still a complete result — it just is not cacheable.
			if result["resultType"] != "complete" {
				t.Errorf("expected resultType complete, got %v", result["resultType"])
			}
			if _, present := result["ttlMs"]; present {
				t.Errorf("%s must not carry ttlMs, got %v", tc.method, result["ttlMs"])
			}
			if _, present := result["cacheScope"]; present {
				t.Errorf("%s must not carry cacheScope, got %v", tc.method, result["cacheScope"])
			}
		})
	}
}
