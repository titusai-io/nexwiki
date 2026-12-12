package server

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Tests for the MCP extensions framework (modern era).
//
// The 2026-07-28 revision added extensions: capabilities beyond the core protocol, identified as
// {vendor-prefix}/{extension-name} and negotiated through an `extensions` field in the client and
// server capability declarations. Extensions are always opt-in — a peer that does not support one
// falls back to core behavior — so what these tests pin is the advertisement and the leniency the
// specification requires, not any extension's semantics.

// modernParamsWithCaps builds modern-era params carrying an arbitrary clientCapabilities value.
// The field's normal shape is an object, but the lenient cases deliberately send other shapes, so
// the helper takes interface{} rather than the map modernParams hard-codes.
func modernParamsWithCaps(t *testing.T, capabilities interface{}) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(map[string]interface{}{
		"_meta": map[string]interface{}{
			metaProtocolVersion:    ModernProtocolVersion,
			metaClientCapabilities: capabilities,
		},
	})
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	return raw
}

// TestDiscoverAdvertisesNexWikiOKF pins the server side of negotiation: server/discover reports
// capabilities.extensions seeded with the one approved vendor extension, and every other field of
// the discover result is exactly what it was before extensions existed.
func TestDiscoverAdvertisesNexWikiOKF(t *testing.T) {
	srv := conformanceServer(t)

	envelope, status := modernCall(t, srv, "server/discover", nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%v)", status, envelope)
	}
	if errObj, isErr := envelope["error"]; isErr {
		t.Fatalf("server/discover errored: %#v", errObj)
	}
	result, ok := envelope["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("result is %T, want an object", envelope["result"])
	}

	// The pre-existing discover contract, untouched by the new capability field: the envelope,
	// the caching hints, the identity, the versions, and the instructions.
	if result["resultType"] != "complete" {
		t.Errorf("resultType = %v, want \"complete\"", result["resultType"])
	}
	if result["ttlMs"] != float64(staticResultTTLMs) || result["cacheScope"] != cacheScopePublic {
		t.Errorf("caching hints changed: ttlMs=%v cacheScope=%v, want %d/%q",
			result["ttlMs"], result["cacheScope"], staticResultTTLMs, cacheScopePublic)
	}
	meta, ok := result["_meta"].(map[string]interface{})
	if !ok || meta[metaServerInfo] == nil {
		t.Errorf("result no longer identifies the server via %s: %v", metaServerInfo, result["_meta"])
	}
	if versions, ok := result["supportedVersions"].([]interface{}); !ok || len(versions) == 0 || versions[0] != ModernProtocolVersion {
		t.Errorf("supportedVersions = %v, want %q first", result["supportedVersions"], ModernProtocolVersion)
	}
	if result["instructions"] == nil || result["instructions"] == "" {
		t.Error("discover no longer carries instructions")
	}

	capabilities, ok := result["capabilities"].(map[string]interface{})
	if !ok {
		t.Fatalf("capabilities is %T, want an object", result["capabilities"])
	}
	for _, feature := range []string{"tools", "prompts", "completions", "resources"} {
		if _, declared := capabilities[feature]; !declared {
			t.Errorf("capabilities omits %q, which this server serves", feature)
		}
	}

	extensions, ok := capabilities["extensions"].(map[string]interface{})
	if !ok {
		t.Fatalf("capabilities.extensions is %T, want an object: %v", capabilities["extensions"], capabilities["extensions"])
	}

	// The owner-approved wire contract names the id as a literal, and the assertions below
	// index through the Go constant — so pin the literal too. Renaming the constant's value
	// must not silently change what goes on the wire while the constant-indexed checks stay
	// green; this is the assertion that fails when it does.
	const approvedExtensionID = "io.github.titusai-io/nexwiki-okf"
	literal, ok := extensions[approvedExtensionID].(map[string]interface{})
	if !ok {
		t.Fatalf("capabilities.extensions[%q] is %T, want a settings object", approvedExtensionID, extensions[approvedExtensionID])
	}
	if len(literal) != 1 || literal["okfVersion"] != "0.2" {
		t.Errorf("extensions[%q] = %v, want exactly {\"okfVersion\":\"0.2\"}", approvedExtensionID, literal)
	}

	settings, ok := extensions[extensionNexWikiOKF].(map[string]interface{})
	if !ok {
		t.Fatalf("extensions[%q] is %T, want a settings object", extensionNexWikiOKF, extensions[extensionNexWikiOKF])
	}
	// The approved contract pins okfVersion "0.2". If OKFVersion ever moves, this assertion is
	// the reminder to re-review the extension's claim before the advertisement follows it.
	if settings["okfVersion"] != "0.2" {
		t.Errorf("okfVersion = %v, want \"0.2\"", settings["okfVersion"])
	}

	// Discover mirrors the registry exactly. The map is the registration point, so any drift
	// between the two means the advertisement is not telling the truth about what NexWiki
	// supports — which is the one thing a capability must never do.
	if len(extensions) != len(serverExtensions) {
		t.Errorf("discover advertises %d extensions, the registry holds %d", len(extensions), len(serverExtensions))
	}
	for id := range serverExtensions {
		if _, advertised := extensions[id]; !advertised {
			t.Errorf("capabilities.extensions omits the registered extension %q", id)
		}
	}
}

// TestModernClientExtensionsAreParsedAndReachable pins the client side: an extensions object in
// the per-request clientCapabilities is accepted whatever the ids, and what a handler would read
// is exactly what the client sent.
func TestModernClientExtensionsAreParsedAndReachable(t *testing.T) {
	srv := conformanceServer(t)

	cases := []struct {
		name       string
		extensions map[string]interface{}
		want       []string // extension ids a handler must be able to consult afterwards
	}{
		{
			name:       "known id with empty settings",
			extensions: map[string]interface{}{extensionNexWikiOKF: map[string]interface{}{}},
			want:       []string{extensionNexWikiOKF},
		},
		{
			name:       "unknown id is kept, never rejected",
			extensions: map[string]interface{}{"com.example/custom-thing": map[string]interface{}{"setting": "value"}},
			want:       []string{"com.example/custom-thing"},
		},
		{
			name: "several ids at once",
			extensions: map[string]interface{}{
				extensionNexWikiOKF:             map[string]interface{}{},
				"io.modelcontextprotocol/tasks": map[string]interface{}{},
			},
			want: []string{extensionNexWikiOKF, "io.modelcontextprotocol/tasks"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			params := modernParamsWithCaps(t, map[string]interface{}{"extensions": tc.extensions})

			// The request is processed normally: extensions are opt-in metadata, not a
			// precondition for any core method.
			envelope, status := callModern(t, srv, "tools/list", params, nil)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200", status)
			}
			if errObj, isErr := envelope["error"]; isErr {
				t.Fatalf("tools/list errored: %#v", errObj)
			}
			result, ok := envelope["result"].(map[string]interface{})
			if !ok || result["resultType"] != "complete" {
				t.Fatalf("result is not a complete envelope: %v", envelope["result"])
			}

			// The parsed extensions are reachable the way a modern handler reaches them: from
			// the request's params envelope. Settings survive as raw JSON, ready for the
			// consuming extension to decode against its own schema.
			got := parseParamsEnvelope(params).clientExtensions()
			if len(got) != len(tc.want) {
				t.Fatalf("clientExtensions() returned %d ids (%v), want %d", len(got), got, len(tc.want))
			}
			for _, id := range tc.want {
				settings, present := got[id]
				if !present {
					t.Errorf("extension %q is missing from the parsed capabilities", id)
					continue
				}
				var decoded map[string]interface{}
				if err := json.Unmarshal(settings, &decoded); err != nil {
					t.Errorf("settings for %q are not a JSON object: %v", id, err)
				}
			}
		})
	}

	// One case over the real HTTP transport, to pin that nothing between the wire and the
	// dispatcher strips or rejects the field.
	t.Run("over streamable http", func(t *testing.T) {
		body, err := json.Marshal(map[string]interface{}{
			"jsonrpc": "2.0", "id": 1, "method": "tools/list",
			"params": map[string]interface{}{
				"_meta": map[string]interface{}{
					metaProtocolVersion: ModernProtocolVersion,
					metaClientCapabilities: map[string]interface{}{
						"extensions": map[string]interface{}{extensionNexWikiOKF: map[string]interface{}{}},
					},
				},
			},
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		status, out := postJSONRPC(t, srv, string(body), modernHeaders("tools/list"))
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200 (%s)", status, out)
		}
		var envelope map[string]interface{}
		if err := json.Unmarshal([]byte(out), &envelope); err != nil {
			t.Fatalf("response is not JSON: %v", err)
		}
		if errObj, isErr := envelope["error"]; isErr {
			t.Errorf("request errored: %#v", errObj)
		}
	})
}

// TestMalformedClientExtensionsAreIgnored pins the lenient half of opt-in: a malformed extensions
// field is ignored and the request proceeds with core behavior. Failing such a request would turn
// one bad optional field into a broken connection for a client that never needed the extension.
func TestMalformedClientExtensionsAreIgnored(t *testing.T) {
	srv := conformanceServer(t)

	cases := []struct {
		name         string
		capabilities interface{} // the whole clientCapabilities value
	}{
		{"extensions is a string", map[string]interface{}{"extensions": "io.modelcontextprotocol/tasks"}},
		{"extensions is an array", map[string]interface{}{"extensions": []interface{}{"io.modelcontextprotocol/tasks"}}},
		{"extensions is a number", map[string]interface{}{"extensions": 7}},
		{"extensions is null", map[string]interface{}{"extensions": nil}},
		{"clientCapabilities is a string", "whatever"},
		{"clientCapabilities is an array", []interface{}{"extensions"}},
		{"clientCapabilities is a number", 42},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			params := modernParamsWithCaps(t, tc.capabilities)

			envelope, status := callModern(t, srv, "tools/list", params, nil)
			if status != http.StatusOK {
				t.Fatalf("status = %d, want 200 — a malformed optional field must not fail the request", status)
			}
			if errObj, isErr := envelope["error"]; isErr {
				t.Fatalf("tools/list errored: %#v", errObj)
			}
			result, ok := envelope["result"].(map[string]interface{})
			if !ok || result["resultType"] != "complete" {
				t.Fatalf("result is not a complete envelope: %v", envelope["result"])
			}

			if got := parseParamsEnvelope(params).clientExtensions(); len(got) != 0 {
				t.Errorf("clientExtensions() = %v, want nothing usable", got)
			}
		})
	}
}

// TestMalformedExtensionSettingsDoNotFailTheRequest pins the one malformed shape the parser
// keeps: a settings value that is not an object. The id is well-formed and dropping the whole
// field over one bad entry would punish the well-formed extensions next to it, so the entry is
// carried as raw JSON and the consumer — which owns the extension's settings schema — is the one
// that decides the id is unusable and falls back to core behavior.
func TestMalformedExtensionSettingsDoNotFailTheRequest(t *testing.T) {
	srv := conformanceServer(t)

	params := modernParamsWithCaps(t, map[string]interface{}{
		"extensions": map[string]interface{}{
			"io.modelcontextprotocol/tasks": "not-an-object",
			extensionNexWikiOKF:             map[string]interface{}{},
		},
	})

	envelope, status := callModern(t, srv, "tools/list", params, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if errObj, isErr := envelope["error"]; isErr {
		t.Fatalf("tools/list errored: %#v", errObj)
	}

	got := parseParamsEnvelope(params).clientExtensions()
	if len(got) != 2 {
		t.Fatalf("clientExtensions() returned %d ids (%v), want both entries kept", len(got), got)
	}
	var settings map[string]interface{}
	if err := json.Unmarshal(got["io.modelcontextprotocol/tasks"], &settings); err == nil {
		t.Error("a string settings value must not decode as a settings object; the consumer should reject the id")
	}
	if _, present := got[extensionNexWikiOKF]; !present {
		t.Error("the well-formed entry beside a malformed one must survive")
	}
}

// TestExtensionsAreOptInAndLegacyUnaffected is the graceful-degradation guarantee from both
// directions: a modern client that sends no extensions field sees no change, and the legacy era
// — where extensions were never part of the published schemas — keeps exactly the capabilities it
// always advertised.
func TestExtensionsAreOptInAndLegacyUnaffected(t *testing.T) {
	srv := conformanceServer(t)

	t.Run("modern request without the field is unaffected", func(t *testing.T) {
		params := modernParams(t, ModernProtocolVersion, nil) // clientCapabilities {}
		envelope, status := callModern(t, srv, "tools/list", params, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		if errObj, isErr := envelope["error"]; isErr {
			t.Fatalf("tools/list errored: %#v", errObj)
		}
		if got := parseParamsEnvelope(params).clientExtensions(); len(got) != 0 {
			t.Errorf("clientExtensions() = %v, want nothing", got)
		}
	})

	t.Run("legacy initialize advertises no extensions", func(t *testing.T) {
		envelope, status := callModern(t, srv, "initialize", json.RawMessage(`{"protocolVersion":"2025-06-18"}`), nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		result, ok := envelope["result"].(map[string]interface{})
		if !ok {
			t.Fatalf("result is %T, want an object", envelope["result"])
		}
		capabilities, ok := result["capabilities"].(map[string]interface{})
		if !ok {
			t.Fatalf("capabilities is %T, want an object", result["capabilities"])
		}
		// Extensions entered the protocol with 2026-07-28; in the initialize-based revisions the
		// field was never in the published schemas, and the dual-era rule is that each era is
		// told only what is true for it.
		if _, present := capabilities["extensions"]; present {
			t.Error("the legacy initialize result must not advertise extensions")
		}
		for _, feature := range []string{"tools", "prompts", "completions", "resources"} {
			if _, declared := capabilities[feature]; !declared {
				t.Errorf("legacy capabilities omits %q", feature)
			}
		}
	})
}
