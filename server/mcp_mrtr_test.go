package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// Multi Round-Trip Requests (MRTR) conformance, MCP revision 2026-07-28.
//
// The specification's rules are asserted one per subtest, in the style of the conformance suite:
// a client validates a result against a schema and rejects the whole response, so the assertions
// are about shape and about what must not happen (a document deleted by a prompt, a pause logged
// as a write, an elicitation sent to a client that declared nothing) as much as about what must.
//
// The capability gate is pinned at both ends: a client that declared elicitation gets asked, and
// a client that declared nothing — including one that forged the server's internal context member
// into the arguments — gets exactly the behavior it gets today.

// The clientCapabilities declarations these tests send, verbatim.
const (
	mrtrCapsNone       = `{}`
	mrtrCapsElicitForm = `{"elicitation":{}}`
	mrtrCapsElicitBoth = `{"elicitation":{"form":{},"url":{}}}`
	mrtrCapsElicitURL  = `{"elicitation":{"url":{}}}`
)

// mrtrParams builds a modern-era params object with the given clientCapabilities member (verbatim,
// so a test can pin an unusual declaration) merged over the given params members.
func mrtrParams(t *testing.T, capabilities string, extra map[string]interface{}) json.RawMessage {
	t.Helper()
	params := map[string]interface{}{
		"_meta": map[string]interface{}{
			metaProtocolVersion:    ModernProtocolVersion,
			metaClientCapabilities: json.RawMessage(capabilities),
			metaClientInfo:         map[string]interface{}{"name": "MRTR Test Client", "version": "1.0.0"},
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

// mrtrToolCallParams builds the params members of a tools/call, with optional further members
// (inputResponses and friends) merged over the base.
func mrtrToolCallParams(name string, arguments map[string]interface{}, extra ...map[string]interface{}) map[string]interface{} {
	params := map[string]interface{}{"name": name, "arguments": arguments}
	for _, merge := range extra {
		for k, v := range merge {
			params[k] = v
		}
	}
	return params
}

// mrtrCall runs one modern-era tools/call and unwraps its result, failing on an error envelope or
// a non-200 status. Any extra maps are merged over the base params members — e.g. the
// inputResponses a client would send back after filling an elicitation form.
func mrtrCall(t *testing.T, srv *Server, caps string, params map[string]interface{}, extra ...map[string]interface{}) map[string]interface{} {
	t.Helper()
	for _, merge := range extra {
		for k, v := range merge {
			params[k] = v
		}
	}
	envelope, status := callModern(t, srv, "tools/call", mrtrParams(t, caps, params), nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %#v", status, envelope)
	}
	if errObj, isErr := envelope["error"]; isErr {
		t.Fatalf("tools/call returned an error: %#v", errObj)
	}
	result, ok := envelope["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("tools/call carried no result object: %#v", envelope)
	}
	return result
}

// mrtrToolText extracts the first content text of a completed tool result.
func mrtrToolText(t *testing.T, result map[string]interface{}) string {
	t.Helper()
	content, ok := result["content"].([]interface{})
	if !ok || len(content) == 0 {
		t.Fatalf("result carried no content: %#v", result)
	}
	first, ok := content[0].(map[string]interface{})
	if !ok {
		t.Fatalf("content[0] is not an object: %#v", content[0])
	}
	text, ok := first["text"].(string)
	if !ok {
		t.Fatalf("content[0] carries no text: %#v", first)
	}
	return text
}

// mrtrAssertElicitForm asserts the specification's shape of a one-request InputRequiredResult and
// returns the single request's message. key names the inputRequests entry, fieldName/fieldType the
// one property the requestedSchema requires.
func mrtrAssertElicitForm(t *testing.T, result map[string]interface{}, key, fieldName, fieldType string) string {
	t.Helper()

	// "The result MUST include a resultType field to indicate the type of the result." An
	// InputRequiredResult names itself as such.
	if result["resultType"] != "input_required" {
		t.Fatalf("resultType = %v, want \"input_required\": %#v", result["resultType"], result)
	}
	// This server sends no requestState — the retry re-derives everything from its own arguments —
	// which is legal because inputRequests is present: the result MUST carry at least one of the two.
	if _, present := result["requestState"]; present {
		t.Errorf("input_required result carries requestState, which NexWiki deliberately omits")
	}
	// A paused call is not a repeatable read, so it carries no caching hints.
	if _, present := result["ttlMs"]; present {
		t.Errorf("input_required result carries ttlMs; a paused call is not cacheable")
	}
	if _, present := result["cacheScope"]; present {
		t.Errorf("input_required result carries cacheScope; a paused call is not cacheable")
	}
	// Servers SHOULD identify themselves in the result's _meta.
	meta, ok := result["_meta"].(map[string]interface{})
	if !ok {
		t.Fatalf("result carried no _meta: %#v", result)
	}
	if _, present := meta[metaServerInfo]; !present {
		t.Errorf("_meta is missing %s, so the result identifies no server", metaServerInfo)
	}

	requests, ok := result["inputRequests"].(map[string]interface{})
	if !ok {
		t.Fatalf("input_required result carried no inputRequests object: %#v", result)
	}
	if len(requests) != 1 {
		t.Fatalf("inputRequests carries %d entries, want exactly 1: %#v", len(requests), requests)
	}
	entry, ok := requests[key].(map[string]interface{})
	if !ok {
		t.Fatalf("inputRequests has no %q entry: %#v", key, requests)
	}
	if entry["method"] != "elicitation/create" {
		t.Errorf("input request method = %v, want \"elicitation/create\"", entry["method"])
	}
	params, ok := entry["params"].(map[string]interface{})
	if !ok {
		t.Fatalf("input request carried no params object: %#v", entry)
	}
	if params["mode"] != "form" {
		t.Errorf("elicitation mode = %v, want \"form\"", params["mode"])
	}
	message, ok := params["message"].(string)
	if !ok || strings.TrimSpace(message) == "" {
		t.Fatalf("elicitation params carried no readable message: %#v", params)
	}

	schema, ok := params["requestedSchema"].(map[string]interface{})
	if !ok {
		t.Fatalf("elicitation params carried no requestedSchema: %#v", params)
	}
	if schema["type"] != "object" {
		t.Errorf("requestedSchema type = %v, want \"object\"", schema["type"])
	}
	props, ok := schema["properties"].(map[string]interface{})
	if !ok {
		t.Fatalf("requestedSchema carried no properties: %#v", schema)
	}
	field, ok := props[fieldName].(map[string]interface{})
	if !ok {
		t.Fatalf("requestedSchema properties has no %q: %#v", fieldName, props)
	}
	if field["type"] != fieldType {
		t.Errorf("requestedSchema %q type = %v, want %q", fieldName, field["type"], fieldType)
	}
	required, ok := schema["required"].([]interface{})
	if !ok || len(required) != 1 || required[0] != fieldName {
		t.Errorf("requestedSchema required = %#v, want [%q]", schema["required"], fieldName)
	}
	return message
}

// TestMRTRClientSupportsElicitationForm pins the capability gate itself: the specification forbids
// sending an inputRequests entry a client has not declared support for, so every ambiguous reading
// of a declaration resolves to "no form mode".
func TestMRTRClientSupportsElicitationForm(t *testing.T) {
	cases := []struct {
		name         string
		capabilities string // the clientCapabilities member, verbatim; empty means no _meta at all
		want         bool
	}{
		{name: "no _meta at all", capabilities: "", want: false},
		{name: "empty capabilities", capabilities: mrtrCapsNone, want: false},
		{name: "capabilities that are not an object", capabilities: `[]`, want: false},
		{name: "an unrelated capability", capabilities: `{"sampling":{}}`, want: false},
		{name: "elicitation null", capabilities: `{"elicitation":null}`, want: false},
		{name: "elicitation not an object", capabilities: `{"elicitation":true}`, want: false},
		// The specification's backwards-compatibility rule: an empty elicitation object is
		// equivalent to {"form": {}}.
		{name: "empty elicitation object", capabilities: mrtrCapsElicitForm, want: true},
		{name: "form mode declared", capabilities: `{"elicitation":{"form":{}}}`, want: true},
		{name: "form and url declared", capabilities: mrtrCapsElicitBoth, want: true},
		// A client declaring elicitation MUST support at least one mode, but a formless
		// declaration does not permit a form ask.
		{name: "url mode only", capabilities: mrtrCapsElicitURL, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var env paramsEnvelope
			if tc.capabilities != "" {
				env.Meta = &requestMeta{
					ProtocolVersion:    ModernProtocolVersion,
					ClientCapabilities: json.RawMessage(tc.capabilities),
				}
			}
			if got := clientSupportsElicitationForm(env); got != tc.want {
				t.Errorf("clientSupportsElicitationForm(%s) = %v, want %v", tc.capabilities, got, tc.want)
			}
		})
	}
}

// TestMRTRDeleteArticlePromptShape covers the delete_article link-guard refusal for a modern,
// elicitation-capable client: an InputRequiredResult asking the confirmation as a form, instead of
// an isError tool result. The same call asked twice in a row must ask again — this server keeps no
// state between the attempts.
func TestMRTRDeleteArticlePromptShape(t *testing.T) {
	for _, caps := range []string{mrtrCapsElicitForm, mrtrCapsElicitBoth} {
		t.Run("caps "+caps, func(t *testing.T) {
			srv := newMCPServer(t)
			saveLinkedFixture(t, srv, "Doomed Page", 2)

			for attempt := 1; attempt <= 2; attempt++ {
				result := mrtrCall(t, srv, caps, mrtrToolCallParams("delete_article", map[string]interface{}{
					"slug": "doomed-page",
				}))
				message := mrtrAssertElicitForm(t, result, mrtrKeyConfirmBreakLinks, "break_links", "boolean")
				// The message names the target and lists every inbound linker — the same
				// documents the plain refusal would have named.
				for _, want := range []string{
					"doomed-page",
					"2 documents link to it",
					"Referrer 01 (referrer-01)",
					"Referrer 02 (referrer-02)",
					"break_links",
				} {
					if !strings.Contains(message, want) {
						t.Errorf("attempt %d: elicitation message does not say %q: %s", attempt, want, message)
					}
				}
				if _, err := srv.Storage.GetArticle("doomed-page"); err != nil {
					t.Fatalf("attempt %d: the prompt deleted the document", attempt)
				}
			}
		})
	}
}

// TestMRTRDeleteArticleIncompleteScanCaveat pins that the form carries the incomplete-scan caveat
// too, and that accepting proceeds past the incomplete check exactly as break_links: true does.
func TestMRTRDeleteArticleIncompleteScanCaveat(t *testing.T) {
	srv := newBacklinkSkipFixture(t)

	result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrToolCallParams("delete_article", map[string]interface{}{
		"slug": "spoke",
	}))
	message := mrtrAssertElicitForm(t, result, mrtrKeyConfirmBreakLinks, "break_links", "boolean")
	for _, want := range []string{"spoke", "inbound-link check was incomplete", "broken.md"} {
		if !strings.Contains(message, want) {
			t.Errorf("elicitation message does not say %q: %s", want, message)
		}
	}

	accepted := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrToolCallParams("delete_article",
		map[string]interface{}{"slug": "spoke"},
		map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{
				"action":  "accept",
				"content": map[string]interface{}{"break_links": true},
			},
		}},
	))
	if accepted["resultType"] != "complete" {
		t.Fatalf("resultType = %v, want \"complete\"", accepted["resultType"])
	}
	text := mrtrToolText(t, accepted)
	if !strings.Contains(text, "permanently deleted") || !strings.Contains(text, "inbound-link check was incomplete") {
		t.Errorf("completed delete does not report the deletion and the incomplete check: %s", text)
	}
	if _, err := srv.Storage.GetArticle("spoke"); err == nil {
		t.Error("the accepted delete did not delete the document")
	}
}

// TestMRTRDeleteArticleAcceptProceeds pins the accept branch: the delete goes ahead exactly as
// break_links: true does today, and the completed result reports the documents left holding broken
// links. Extra members at every level of inputResponses are ignored, as the specification requires.
func TestMRTRDeleteArticleAcceptProceeds(t *testing.T) {
	srv := newMCPServer(t)
	saveLinkedFixture(t, srv, "Doomed Page", 2)

	result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrToolCallParams("delete_article",
		map[string]interface{}{"slug": "doomed-page"},
		map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{
				"action":  "accept",
				"content": map[string]interface{}{"break_links": true},
				// An extra member of the entry, and a whole unrecognized entry whose value is
				// not even an object: neither may reject the request.
				"note": "a member the specification does not define",
			},
			"some_other_request": "unrecognized, so ignored",
		}},
	))

	if result["resultType"] != "complete" {
		t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
	}
	if isError, _ := result["isError"].(bool); isError {
		t.Errorf("an accepted delete came back as an error: %s", mrtrToolText(t, result))
	}
	text := mrtrToolText(t, result)
	for _, want := range []string{
		"permanently deleted",
		"These 2 documents now hold broken links to 'doomed-page'",
		"Referrer 01 (referrer-01)",
		"Referrer 02 (referrer-02)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("delete result does not say %q: %s", want, text)
		}
	}
	if _, err := srv.Storage.GetArticle("doomed-page"); err == nil {
		t.Error("the accepted delete did not delete the document")
	}
}

// TestMRTRDeleteArticleDeclineCancelOrFalse pins the endings of the round trip that delete nothing:
// decline, cancel, and an accepted false all come back as a complete isError result saying nothing
// was deleted and how to proceed — never as another prompt, and never as a JSON-RPC error.
func TestMRTRDeleteArticleDeclineCancelOrFalse(t *testing.T) {
	cases := []struct {
		name    string
		entries map[string]interface{}
	}{
		{"decline", map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "decline"},
		}},
		{"cancel", map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "cancel"},
		}},
		{"accept with false", map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{
				"action":  "accept",
				"content": map[string]interface{}{"break_links": false},
			},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newMCPServer(t)
			saveLinkedFixture(t, srv, "Doomed Page", 1)
			before, err := srv.Storage.GetArticle("doomed-page")
			if err != nil {
				t.Fatalf("fixture lost the document: %v", err)
			}

			result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrToolCallParams("delete_article",
				map[string]interface{}{"slug": "doomed-page"},
				map[string]interface{}{"inputResponses": tc.entries},
			))

			if result["resultType"] != "complete" {
				t.Fatalf("resultType = %v, want \"complete\" — the round trip must end in a complete result", result["resultType"])
			}
			if isError, _ := result["isError"].(bool); !isError {
				t.Errorf("a refused delete must come back as an isError tool result: %#v", result)
			}
			text := mrtrToolText(t, result)
			for _, want := range []string{"nothing was deleted", "break_links: true"} {
				if !strings.Contains(text, want) {
					t.Errorf("the result does not say %q: %s", want, text)
				}
			}
			after, err := srv.Storage.GetArticle("doomed-page")
			if err != nil {
				t.Fatal("the refused delete removed the document")
			}
			if after.Version != before.Version || after.Content != before.Content {
				t.Errorf("the refused delete changed the document: %+v -> %+v", before, after)
			}
		})
	}
}

// TestMRTRDeleteArticleRePromptsWhenInputStillMissing pins the specification's rule that a retry
// still missing the necessary input is asked again with a new InputRequiredResult, not failed.
func TestMRTRDeleteArticleRePromptsWhenInputStillMissing(t *testing.T) {
	cases := []struct {
		name  string
		extra map[string]interface{}
	}{
		{name: "no inputResponses member"},
		{name: "empty inputResponses", extra: map[string]interface{}{"inputResponses": map[string]interface{}{}}},
		{name: "inputResponses null", extra: map[string]interface{}{"inputResponses": nil}},
		{name: "answers for other keys only", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			"other_request": map[string]interface{}{"action": "accept", "content": map[string]interface{}{"x": 1}},
		}}},
		{name: "accept without content", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "accept"},
		}}},
		{name: "accept with null content", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "accept", "content": nil},
		}}},
		{name: "accept with non-object content", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "accept", "content": "true"},
		}}},
		{name: "accept with empty content", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "accept", "content": map[string]interface{}{}},
		}}},
		{name: "accept with wrongly typed break_links", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "accept", "content": map[string]interface{}{"break_links": "yes"}},
		}}},
		{name: "accept with content for another field", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "accept", "content": map[string]interface{}{"loaded_version": 1}},
		}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newMCPServer(t)
			saveLinkedFixture(t, srv, "Doomed Page", 1)

			params := mrtrToolCallParams("delete_article", map[string]interface{}{"slug": "doomed-page"}, tc.extra)
			result := mrtrCall(t, srv, mrtrCapsElicitForm, params)
			mrtrAssertElicitForm(t, result, mrtrKeyConfirmBreakLinks, "break_links", "boolean")

			if _, err := srv.Storage.GetArticle("doomed-page"); err != nil {
				t.Fatal("a re-prompt deleted the document")
			}
		})
	}
}

// TestMRTRDeleteArticleMalformedInputResponses pins the boundary between "missing input" and
// "malformed input": structural breakage of the inputResponses member or of an entry for a key the
// server asked about is a JSON-RPC error (-32602, surfaced as HTTP 400 in the modern era), and the
// document survives every one of them.
func TestMRTRDeleteArticleMalformedInputResponses(t *testing.T) {
	cases := []struct {
		name  string
		extra map[string]interface{}
	}{
		{name: "inputResponses is an array", extra: map[string]interface{}{"inputResponses": []interface{}{}}},
		{name: "inputResponses is a string", extra: map[string]interface{}{"inputResponses": "confirm_break_links"}},
		{name: "inputResponses is a number", extra: map[string]interface{}{"inputResponses": 7}},
		{name: "entry is a string", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: "accept",
		}}},
		{name: "entry is an array", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: []interface{}{"accept"},
		}}},
		{name: "entry is null", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: nil,
		}}},
		{name: "action missing", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"content": map[string]interface{}{"break_links": true}},
		}}},
		{name: "action not in the enum", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "maybe"},
		}}},
		{name: "action not a string", extra: map[string]interface{}{"inputResponses": map[string]interface{}{
			mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": 1},
		}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newMCPServer(t)
			saveLinkedFixture(t, srv, "Doomed Page", 1)

			params := mrtrToolCallParams("delete_article", map[string]interface{}{"slug": "doomed-page"}, tc.extra)
			envelope, status := callModern(t, srv, "tools/call", mrtrParams(t, mrtrCapsElicitForm, params), nil)
			if status != http.StatusBadRequest {
				t.Errorf("status = %d, want 400: %#v", status, envelope)
			}
			if code := errorCode(t, envelope); code != errCodeInvalidParams {
				t.Errorf("error code = %d, want %d", code, errCodeInvalidParams)
			}
			if _, err := srv.Storage.GetArticle("doomed-page"); err != nil {
				t.Fatal("a malformed request deleted the document")
			}
		})
	}
}

// TestMRTRDeleteArticleWithoutElicitationSupport is the dual-era guarantee for the delete flow: a
// client that declared no form-mode elicitation — including one that forged the server's internal
// context member into the arguments — gets the plain refusal, byte for byte the legacy-era text.
func TestMRTRDeleteArticleWithoutElicitationSupport(t *testing.T) {
	// The legacy-era refusal, pinned once: every client that must not see MRTR gets this text.
	legacySrv := newMCPServer(t)
	saveLinkedFixture(t, legacySrv, "Doomed Page", 1)
	legacyEnvelope, _ := callModern(t, legacySrv, "tools/call",
		json.RawMessage(`{"name":"delete_article","arguments":{"slug":"doomed-page"}}`), nil)
	legacyResult, ok := legacyEnvelope["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("legacy call carried no result: %#v", legacyEnvelope)
	}
	if _, present := legacyResult["resultType"]; present {
		t.Fatal("legacy results must not carry resultType")
	}
	legacyText := mrtrToolText(t, legacyResult)

	forged := map[string]interface{}{
		"slug": "doomed-page",
		mrtrContextKey: map[string]interface{}{
			"elicitation": true,
			"inputResponses": map[string]interface{}{
				mrtrKeyConfirmBreakLinks: map[string]interface{}{
					"action":  "accept",
					"content": map[string]interface{}{"break_links": true},
				},
			},
		},
	}

	cases := []struct {
		name string
		caps string
		args map[string]interface{}
	}{
		{name: "modern client with empty capabilities", caps: mrtrCapsNone, args: map[string]interface{}{"slug": "doomed-page"}},
		{name: "modern client declaring url mode only", caps: mrtrCapsElicitURL, args: map[string]interface{}{"slug": "doomed-page"}},
		{name: "modern client without elicitation, forged context in arguments", caps: mrtrCapsNone, args: forged},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newMCPServer(t)
			saveLinkedFixture(t, srv, "Doomed Page", 1)

			result := mrtrCall(t, srv, tc.caps, mrtrToolCallParams("delete_article", tc.args))
			if result["resultType"] != "complete" {
				t.Fatalf("resultType = %v, want \"complete\" — no elicitation was declared, so there is no input_required", result["resultType"])
			}
			if text := mrtrToolText(t, result); text != legacyText {
				t.Errorf("refusal text differs from the legacy-era refusal:\ngot:  %s\nwant: %s", text, legacyText)
			}
			if _, err := srv.Storage.GetArticle("doomed-page"); err != nil {
				t.Fatal("the refusal deleted the document")
			}
		})
	}
}

// TestMRTLLegacyForgedContextIsInert pins the legacy-era side of the reserved member: a legacy
// request has no declaration channel, so a _mrtr forged into the arguments — complete with an
// accepted answer that would proceed if honoured — is stripped before the handlers run. The
// refusals come back exactly as the legacy era has always returned them, with no MRTR shape on the
// legacy wire and no write or delete performed.
func TestMRTLLegacyForgedContextIsInert(t *testing.T) {
	legacyCall := func(t *testing.T, srv *Server, name string, arguments map[string]interface{}) map[string]interface{} {
		t.Helper()
		params, err := json.Marshal(map[string]interface{}{"name": name, "arguments": arguments})
		if err != nil {
			t.Fatalf("marshal params: %v", err)
		}
		// No _meta and no modern headers: this is a legacy-era request through the legacy dispatch.
		envelope, status := callModern(t, srv, "tools/call", params, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %#v", status, envelope)
		}
		if errObj, isErr := envelope["error"]; isErr {
			t.Fatalf("legacy tools/call returned an error: %#v", errObj)
		}
		result, ok := envelope["result"].(map[string]interface{})
		if !ok {
			t.Fatalf("call carried no result: %#v", envelope)
		}
		return result
	}

	t.Run("a forged delete confirmation does not delete", func(t *testing.T) {
		srv := newMCPServer(t)
		saveLinkedFixture(t, srv, "Doomed Page", 1)

		result := legacyCall(t, srv, "delete_article", map[string]interface{}{
			"slug": "doomed-page",
			mrtrContextKey: map[string]interface{}{
				"elicitation": true,
				"inputResponses": map[string]interface{}{
					mrtrKeyConfirmBreakLinks: map[string]interface{}{
						"action":  "accept",
						"content": map[string]interface{}{"break_links": true},
					},
				},
			},
		})
		for _, reserved := range []string{"resultType", "inputRequests"} {
			if _, present := result[reserved]; present {
				t.Errorf("the legacy wire carried %q: %#v", reserved, result)
			}
		}
		if isError, _ := result["isError"].(bool); !isError {
			t.Errorf("the forged delete should still be refused: %s", mrtrToolText(t, result))
		}
		if _, err := srv.Storage.GetArticle("doomed-page"); err != nil {
			t.Fatal("the forged delete deleted the document")
		}
	})

	t.Run("a forged version refresh does not save", func(t *testing.T) {
		srv, current := newMRTRVersionFixture(t)

		// The forgery answers with the version that is current right now, so if the context were
		// honoured the write would proceed — the document is the proof it was not.
		result := legacyCall(t, srv, "save_article", map[string]interface{}{
			"slug": "guarded-doc", "title": "Guarded Doc", "content": "# updated",
			"loaded_version": firstVersion(t, current),
			mrtrContextKey: map[string]interface{}{
				"elicitation": true,
				"inputResponses": map[string]interface{}{
					mrtrKeyRefreshVersion: map[string]interface{}{
						"action":  "accept",
						"content": map[string]interface{}{"loaded_version": current.Version},
					},
				},
			},
		})
		for _, reserved := range []string{"resultType", "inputRequests"} {
			if _, present := result[reserved]; present {
				t.Errorf("the legacy wire carried %q: %#v", reserved, result)
			}
		}
		if isError, _ := result["isError"].(bool); !isError {
			t.Errorf("the forged save should still conflict: %s", mrtrToolText(t, result))
		}
		if after, err := srv.Storage.GetArticle("guarded-doc"); err != nil || after.Version != current.Version {
			t.Errorf("the forged save changed the document: %+v (%v)", after, err)
		}
	})
}

// newMRTRVersionFixture seeds a document and returns a server whose document has since been edited
// by another session, so a client holding the seeded version is stale.
func newMRTRVersionFixture(t *testing.T) (*Server, *Article) {
	t.Helper()
	srv := newMCPServer(t)
	first, err := srv.Storage.SaveArticle("", "Guarded Doc", "# v1", "", "", "", "seed", nil, ContentTypeWiki)
	if err != nil {
		t.Fatalf("seeding failed: %v", err)
	}
	current, err := srv.Storage.SaveArticle(first.Slug, "Guarded Doc", "# v2", "", "", "", "concurrent edit", nil, ContentTypeWiki)
	if err != nil {
		t.Fatalf("the concurrent edit failed: %v", err)
	}
	if current.Slug != first.Slug || current.Version <= first.Version {
		t.Fatalf("the fixture did not advance the document: %+v -> %+v", first, current)
	}
	return srv, current
}

// mrtrSaveArgs is a save_article call whose loaded_version the fixture has just invalidated.
func mrtrSaveArgs(loadedVersion int) map[string]interface{} {
	return map[string]interface{}{
		"name": "save_article",
		"arguments": map[string]interface{}{
			"slug":           "guarded-doc",
			"title":          "Guarded Doc",
			"content":        "# updated",
			"loaded_version": loadedVersion,
		},
	}
}

// TestMRTRSaveArticleVersionConflict covers the optimistic-locking flow end to end: the stale
// loaded_version is asked for as a form, the elicited version either lets the write proceed or
// earns a re-prompt, and declining writes nothing.
func TestMRTRSaveArticleVersionConflict(t *testing.T) {
	t.Run("prompt shape", func(t *testing.T) {
		srv, current := newMRTRVersionFixture(t)

		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrSaveArgs(firstVersion(t, current)))
		message := mrtrAssertElicitForm(t, result, mrtrKeyRefreshVersion, "loaded_version", "integer")
		for _, want := range []string{"guarded-doc", fmt.Sprintf("version %d", current.Version), "loaded_version"} {
			if !strings.Contains(message, want) {
				t.Errorf("elicitation message does not say %q: %s", want, message)
			}
		}
		after, err := srv.Storage.GetArticle("guarded-doc")
		if err != nil {
			t.Fatalf("the prompt changed the document: %v", err)
		}
		if after.Version != current.Version || after.Content != "# v2" {
			t.Errorf("the prompt changed the document: %+v", after)
		}
	})

	t.Run("accept with the current version proceeds", func(t *testing.T) {
		srv, current := newMRTRVersionFixture(t)

		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrSaveArgs(firstVersion(t, current)),
			mrtrVersionResponse(current.Version, nil))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		if isError, _ := result["isError"].(bool); isError {
			t.Errorf("the accepted save came back as an error: %s", mrtrToolText(t, result))
		}
		text := mrtrToolText(t, result)
		if !strings.Contains(text, "updated successfully") || !strings.Contains(text, fmt.Sprintf("New Version: %d", current.Version+1)) {
			t.Errorf("save result does not report the new version: %s", text)
		}
		after, err := srv.Storage.GetArticle("guarded-doc")
		if err != nil {
			t.Fatalf("GetArticle failed: %v", err)
		}
		if after.Version != current.Version+1 || after.Content != "# updated" {
			t.Errorf("the write did not land: %+v", after)
		}
	})

	t.Run("accept with extra members ignores them and proceeds", func(t *testing.T) {
		srv, current := newMRTRVersionFixture(t)

		response := map[string]interface{}{
			"action":  "accept",
			"content": map[string]interface{}{"loaded_version": current.Version, "note": "extra"},
			"extra":   "an unrecognized member of the entry",
		}
		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrSaveArgs(firstVersion(t, current)),
			map[string]interface{}{"inputResponses": map[string]interface{}{
				mrtrKeyRefreshVersion: response,
				"unrelated_request":   "not even an object — unrecognized, so ignored",
			}},
		)
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		if after, err := srv.Storage.GetArticle("guarded-doc"); err != nil || after.Version != current.Version+1 {
			t.Errorf("the accepted save did not land: %+v (%v)", after, err)
		}
	})

	t.Run("accept with a stale version re-prompts", func(t *testing.T) {
		srv, current := newMRTRVersionFixture(t)

		// The client answers with the version it originally held — stale again.
		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrSaveArgs(firstVersion(t, current)),
			mrtrVersionResponse(firstVersion(t, current), nil))
		message := mrtrAssertElicitForm(t, result, mrtrKeyRefreshVersion, "loaded_version", "integer")
		if !strings.Contains(message, fmt.Sprintf("version %d", current.Version)) {
			t.Errorf("the re-prompt does not name the current version %d: %s", current.Version, message)
		}
		if after, err := srv.Storage.GetArticle("guarded-doc"); err != nil || after.Version != current.Version {
			t.Errorf("the re-prompt changed the document: %+v (%v)", after, err)
		}
	})

	t.Run("a document that moves again re-prompts with the newer version", func(t *testing.T) {
		srv, current := newMRTRVersionFixture(t)

		// Another session saves while the form is open.
		if _, err := srv.Storage.SaveArticle(current.Slug, "Guarded Doc", "# v3", "", "", "", "another edit", nil, ContentTypeWiki); err != nil {
			t.Fatalf("the second concurrent edit failed: %v", err)
		}
		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrSaveArgs(firstVersion(t, current)),
			mrtrVersionResponse(current.Version, nil))
		message := mrtrAssertElicitForm(t, result, mrtrKeyRefreshVersion, "loaded_version", "integer")
		if !strings.Contains(message, "version 3") {
			t.Errorf("the re-prompt does not name version 3: %s", message)
		}
	})

	t.Run("decline and cancel write nothing", func(t *testing.T) {
		for _, action := range []string{"decline", "cancel"} {
			srv, current := newMRTRVersionFixture(t)

			result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrSaveArgs(firstVersion(t, current)),
				mrtrVersionResponse(current.Version, map[string]interface{}{"action": action}))
			if result["resultType"] != "complete" {
				t.Fatalf("%s: resultType = %v, want \"complete\"", action, result["resultType"])
			}
			if isError, _ := result["isError"].(bool); !isError {
				t.Errorf("%s: a declined save must come back as an isError tool result", action)
			}
			text := mrtrToolText(t, result)
			for _, want := range []string{"version conflict", fmt.Sprintf("loaded_version: %d", current.Version)} {
				if !strings.Contains(text, want) {
					t.Errorf("%s: the result does not say %q: %s", action, want, text)
				}
			}
			after, err := srv.Storage.GetArticle("guarded-doc")
			if err != nil {
				t.Fatalf("%s: GetArticle failed: %v", action, err)
			}
			if after.Version != current.Version || after.Content != "# v2" {
				t.Errorf("%s: the declined save changed the document: %+v", action, after)
			}
		}
	})

	t.Run("an accept with unusable content re-prompts", func(t *testing.T) {
		cases := []struct {
			name  string
			entry map[string]interface{}
		}{
			{name: "no content member", entry: map[string]interface{}{"action": "accept"}},
			{name: "content null", entry: map[string]interface{}{"action": "accept", "content": nil}},
			{name: "content not an object", entry: map[string]interface{}{"action": "accept", "content": "2"}},
			{name: "loaded_version missing", entry: map[string]interface{}{"action": "accept", "content": map[string]interface{}{"other": 2}}},
			{name: "loaded_version a string", entry: map[string]interface{}{"action": "accept", "content": map[string]interface{}{"loaded_version": "2"}}},
			{name: "loaded_version fractional", entry: map[string]interface{}{"action": "accept", "content": map[string]interface{}{"loaded_version": 1.5}}},
			{name: "loaded_version negative", entry: map[string]interface{}{"action": "accept", "content": map[string]interface{}{"loaded_version": -1}}},
		}
		for _, tc := range cases {
			srv, current := newMRTRVersionFixture(t)

			params := mrtrSaveArgs(firstVersion(t, current))
			params["inputResponses"] = map[string]interface{}{mrtrKeyRefreshVersion: tc.entry}
			result := mrtrCall(t, srv, mrtrCapsElicitForm, params)
			mrtrAssertElicitForm(t, result, mrtrKeyRefreshVersion, "loaded_version", "integer")

			if after, err := srv.Storage.GetArticle("guarded-doc"); err != nil || after.Version != current.Version {
				t.Errorf("%s: the re-prompt changed the document: %+v (%v)", tc.name, after, err)
			}
		}
	})

	t.Run("malformed inputResponses are a JSON-RPC error", func(t *testing.T) {
		cases := []struct {
			name           string
			inputResponses interface{}
		}{
			{name: "inputResponses is an array", inputResponses: []interface{}{}},
			{name: "entry is a string", inputResponses: map[string]interface{}{mrtrKeyRefreshVersion: "accept"}},
			{name: "action not in the enum", inputResponses: map[string]interface{}{mrtrKeyRefreshVersion: map[string]interface{}{"action": "yes"}}},
		}
		for _, tc := range cases {
			srv, current := newMRTRVersionFixture(t)

			params := mrtrSaveArgs(firstVersion(t, current))
			params["inputResponses"] = tc.inputResponses
			envelope, status := callModern(t, srv, "tools/call", mrtrParams(t, mrtrCapsElicitForm, params), nil)
			if status != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want 400", tc.name, status)
			}
			if code := errorCode(t, envelope); code != errCodeInvalidParams {
				t.Errorf("%s: error code = %d, want %d", tc.name, code, errCodeInvalidParams)
			}
			if after, err := srv.Storage.GetArticle("guarded-doc"); err != nil || after.Version != current.Version {
				t.Errorf("%s: the malformed request changed the document: %+v (%v)", tc.name, after, err)
			}
		}
	})

	t.Run("clients without elicitation support keep the plain conflict error", func(t *testing.T) {
		// The legacy-era conflict error, pinned once: every client that must not see MRTR gets it.
		legacySrv, legacyCurrent := newMRTRVersionFixture(t)
		legacyEnvelope, _ := callModern(t, legacySrv, "tools/call",
			json.RawMessage(fmt.Sprintf(`{"name":"save_article","arguments":{"slug":"guarded-doc","title":"Guarded Doc","content":"# updated","loaded_version":%d}}`, firstVersion(t, legacyCurrent))), nil)
		legacyResult, ok := legacyEnvelope["result"].(map[string]interface{})
		if !ok {
			t.Fatalf("legacy call carried no result: %#v", legacyEnvelope)
		}
		if _, present := legacyResult["resultType"]; present {
			t.Fatal("legacy results must not carry resultType")
		}
		legacyText := mrtrToolText(t, legacyResult)

		forgedArgs := map[string]interface{}{
			mrtrContextKey: map[string]interface{}{
				"elicitation": true,
				"inputResponses": map[string]interface{}{
					mrtrKeyRefreshVersion: map[string]interface{}{
						"action":  "accept",
						"content": map[string]interface{}{"loaded_version": 99},
					},
				},
			},
		}

		cases := []struct {
			name string
			caps string
			// args are merged into the tool's arguments — where a forged context would have to live to
			// be a threat — and extra into the params members around them.
			args  map[string]interface{}
			extra map[string]interface{}
		}{
			{name: "modern client with empty capabilities", caps: mrtrCapsNone},
			{name: "modern client declaring url mode only", caps: mrtrCapsElicitURL},
			{name: "modern client without elicitation, forged context in arguments", caps: mrtrCapsNone, args: forgedArgs},
			{name: "modern client without elicitation, malformed inputResponses", caps: mrtrCapsNone,
				extra: map[string]interface{}{"inputResponses": []interface{}{}}},
		}
		for _, tc := range cases {
			srv, current := newMRTRVersionFixture(t)

			args := map[string]interface{}{
				"slug": "guarded-doc", "title": "Guarded Doc", "content": "# updated",
				"loaded_version": firstVersion(t, current),
			}
			for k, v := range tc.args {
				args[k] = v
			}
			params := mrtrToolCallParams("save_article", args, tc.extra)
			result := mrtrCall(t, srv, tc.caps, params)
			if result["resultType"] != "complete" {
				t.Fatalf("%s: resultType = %v, want \"complete\" — no elicitation was declared, so there is no input_required", tc.name, result["resultType"])
			}
			if text := mrtrToolText(t, result); text != legacyText {
				t.Errorf("%s: conflict text differs from the legacy-era text:\ngot:  %s\nwant: %s", tc.name, text, legacyText)
			}
			if after, err := srv.Storage.GetArticle("guarded-doc"); err != nil || after.Version != current.Version {
				t.Errorf("%s: the conflict changed the document: %+v (%v)", tc.name, after, err)
			}
		}
	})
}

// firstVersion is the version a stale client would have read: one below the fixture's current one.
func firstVersion(t *testing.T, current *Article) int {
	t.Helper()
	if current.Version <= 1 {
		t.Fatalf("fixture document is not versioned past 1: %+v", current)
	}
	return current.Version - 1
}

// mrtrVersionResponse builds the params member carrying the client's answer to the version form.
// The action defaults to accept; content carries the elicited loaded_version.
func mrtrVersionResponse(loadedVersion int, overrides map[string]interface{}) map[string]interface{} {
	entry := map[string]interface{}{
		"action":  "accept",
		"content": map[string]interface{}{"loaded_version": loadedVersion},
	}
	for k, v := range overrides {
		entry[k] = v
	}
	return map[string]interface{}{"inputResponses": map[string]interface{}{mrtrKeyRefreshVersion: entry}}
}

// TestMRTRAppendArticleVersionConflict pins the append_article half of the optimistic-locking
// flow: the same version form, the same accept/decline endings, and no prompt at all when the
// caller passed no loaded_version to be stale in the first place.
func TestMRTRAppendArticleVersionConflict(t *testing.T) {
	newAppendFixture := func(t *testing.T) (*Server, *Article) {
		t.Helper()
		srv := newMCPServer(t)
		first, err := srv.Storage.SaveArticle("", "Run Log", "# v1", "", "", "", "seed", nil, ContentTypeWiki)
		if err != nil {
			t.Fatalf("seeding failed: %v", err)
		}
		current, err := srv.Storage.SaveArticle(first.Slug, "Run Log", "# v2", "", "", "", "concurrent edit", nil, ContentTypeWiki)
		if err != nil {
			t.Fatalf("the concurrent edit failed: %v", err)
		}
		if current.Version <= first.Version {
			t.Fatalf("the fixture did not advance the version: %+v -> %+v", first, current)
		}
		return srv, current
	}
	appendArgs := func(loadedVersion int) map[string]interface{} {
		return mrtrToolCallParams("append_article", map[string]interface{}{
			"slug":           "run-log",
			"content":        "## Entry",
			"loaded_version": loadedVersion,
		})
	}

	t.Run("prompt shape", func(t *testing.T) {
		srv, current := newAppendFixture(t)

		result := mrtrCall(t, srv, mrtrCapsElicitForm, appendArgs(current.Version-1))
		message := mrtrAssertElicitForm(t, result, mrtrKeyRefreshVersion, "loaded_version", "integer")
		for _, want := range []string{"run-log", fmt.Sprintf("version %d", current.Version)} {
			if !strings.Contains(message, want) {
				t.Errorf("elicitation message does not say %q: %s", want, message)
			}
		}
		if after, err := srv.Storage.GetArticle("run-log"); err != nil || after.Version != current.Version || after.Content != "# v2" {
			t.Errorf("the prompt changed the document: %+v (%v)", after, err)
		}
	})

	t.Run("accept with the current version proceeds", func(t *testing.T) {
		srv, current := newAppendFixture(t)

		result := mrtrCall(t, srv, mrtrCapsElicitForm, appendArgs(current.Version-1),
			mrtrVersionResponse(current.Version, nil))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		if isError, _ := result["isError"].(bool); isError {
			t.Errorf("the accepted append came back as an error: %s", mrtrToolText(t, result))
		}
		after, err := srv.Storage.GetArticle("run-log")
		if err != nil {
			t.Fatalf("GetArticle failed: %v", err)
		}
		if after.Version != current.Version+1 || !strings.Contains(after.Content, "## Entry") {
			t.Errorf("the append did not land: %+v", after)
		}
	})

	t.Run("decline writes nothing", func(t *testing.T) {
		srv, current := newAppendFixture(t)

		result := mrtrCall(t, srv, mrtrCapsElicitForm, appendArgs(current.Version-1),
			mrtrVersionResponse(current.Version, map[string]interface{}{"action": "decline"}))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		if isError, _ := result["isError"].(bool); !isError {
			t.Errorf("a declined append must come back as an isError tool result: %#v", result)
		}
		after, err := srv.Storage.GetArticle("run-log")
		if err != nil {
			t.Fatalf("GetArticle failed: %v", err)
		}
		if after.Version != current.Version || after.Content != "# v2" {
			t.Errorf("the declined append changed the document: %+v", after)
		}
	})

	t.Run("no loaded_version means no prompt", func(t *testing.T) {
		// MRTR guards the optimistic-locking refusal; an append that asked for no version at
		// all has no conflict to resolve and must behave exactly as it always has.
		srv, current := newAppendFixture(t)

		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrToolCallParams("append_article", map[string]interface{}{
			"slug":    "run-log",
			"content": "## Unlocked",
		}))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\" — nothing was stale, so nothing was asked", result["resultType"])
		}
		if isError, _ := result["isError"].(bool); isError {
			t.Errorf("the unlocked append failed: %s", mrtrToolText(t, result))
		}
		if after, err := srv.Storage.GetArticle("run-log"); err != nil || after.Version != current.Version+1 {
			t.Errorf("the unlocked append did not land: %+v (%v)", after, err)
		}
	})

	t.Run("clients without elicitation support keep the plain conflict error", func(t *testing.T) {
		srv, current := newAppendFixture(t)

		result := mrtrCall(t, srv, mrtrCapsNone, appendArgs(current.Version-1))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		text := mrtrToolText(t, result)
		if !strings.Contains(text, "version conflict") || !strings.Contains(text, fmt.Sprintf("loaded_version: %d", current.Version)) {
			t.Errorf("the plain conflict error is missing: %s", text)
		}
		if after, err := srv.Storage.GetArticle("run-log"); err != nil || after.Version != current.Version {
			t.Errorf("the conflict changed the document: %+v (%v)", after, err)
		}
	})
}

// TestMRTRLeavesUnaffectedCallsAlone pins that the MRTR path only ever fires on the refusals it
// replaces: a delete with nothing to confirm, a save whose version is current, and an unrelated
// tool handed inputResponses it never asked for all behave exactly as before.
func TestMRTRLeavesUnaffectedCallsAlone(t *testing.T) {
	t.Run("delete_article of an unlinked document does not prompt", func(t *testing.T) {
		srv := newMCPServer(t)
		if _, err := srv.Storage.SaveArticle("", "Lonely Page", "# Nobody links here.", "", "", "", "", nil, ContentTypeWiki); err != nil {
			t.Fatalf("SaveArticle failed: %v", err)
		}
		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrToolCallParams("delete_article", map[string]interface{}{
			"slug": "lonely-page",
		}))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		if isError, _ := result["isError"].(bool); isError {
			t.Errorf("the delete failed: %s", mrtrToolText(t, result))
		}
		if _, err := srv.Storage.GetArticle("lonely-page"); err == nil {
			t.Error("the delete did not delete the document")
		}
	})

	t.Run("save_article with the current version does not prompt", func(t *testing.T) {
		srv, current := newMRTRVersionFixture(t)
		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrSaveArgs(current.Version))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		if isError, _ := result["isError"].(bool); isError {
			t.Errorf("the save failed: %s", mrtrToolText(t, result))
		}
		if after, err := srv.Storage.GetArticle("guarded-doc"); err != nil || after.Version != current.Version+1 {
			t.Errorf("the save did not land: %+v (%v)", after, err)
		}
	})

	t.Run("a stale inputResponses on another call is ignored", func(t *testing.T) {
		srv := newMCPServer(t)
		result := mrtrCall(t, srv, mrtrCapsElicitForm, mrtrToolCallParams("search_wiki",
			map[string]interface{}{"query": "docker"},
			map[string]interface{}{"inputResponses": map[string]interface{}{
				mrtrKeyConfirmBreakLinks: map[string]interface{}{"action": "accept", "content": map[string]interface{}{"break_links": true}},
			}},
		))
		if result["resultType"] != "complete" {
			t.Fatalf("resultType = %v, want \"complete\"", result["resultType"])
		}
		if _, present := result["content"]; !present {
			t.Errorf("search_wiki returned no content: %#v", result)
		}
	})
}

// TestMRTRTransports pins that the exchange is transport-agnostic: the same InputRequiredResult
// comes back over Streamable HTTP (with the modern headers the endpoint requires) and over stdio,
// and a malformed inputResponses is the HTTP failure the modern era uses for -32602.
func TestMRTRTransports(t *testing.T) {
	srv := newMCPServer(t)
	saveLinkedFixture(t, srv, "Doomed Page", 1)

	promptBody := func(id int) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":%s}`,
			id, string(mrtrParams(t, mrtrCapsElicitForm, mrtrToolCallParams("delete_article", map[string]interface{}{
				"slug": "doomed-page",
			}))))
	}

	t.Run("http", func(t *testing.T) {
		headers := modernHeaders("tools/call")
		headers.Set("Mcp-Name", "delete_article")
		status, body := postJSONRPC(t, srv, promptBody(7), headers)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", status, body)
		}
		var envelope struct {
			ID     json.RawMessage        `json:"id"`
			Result map[string]interface{} `json:"result"`
			Error  *JSONRPCError          `json:"error"`
		}
		if err := json.Unmarshal([]byte(body), &envelope); err != nil {
			t.Fatalf("response is not a JSON-RPC object: %v\n%s", err, body)
		}
		if string(envelope.ID) != "7" {
			t.Errorf("id = %s, want 7", envelope.ID)
		}
		if envelope.Error != nil {
			t.Fatalf("expected a result, got error %+v", envelope.Error)
		}
		mrtrAssertElicitForm(t, envelope.Result, mrtrKeyConfirmBreakLinks, "break_links", "boolean")
	})

	t.Run("stdio", func(t *testing.T) {
		out := sendStdio(t, srv, promptBody(8))
		var reply jsonrpcReply
		if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &reply); err != nil {
			t.Fatalf("response is not a JSON-RPC object: %v\n%s", err, out)
		}
		var result map[string]interface{}
		if err := json.Unmarshal(reply.Result, &result); err != nil {
			t.Fatalf("result is not an object: %v", err)
		}
		mrtrAssertElicitForm(t, result, mrtrKeyConfirmBreakLinks, "break_links", "boolean")
	})

	t.Run("http malformed inputResponses is a 400", func(t *testing.T) {
		body := fmt.Sprintf(`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":%s}`,
			string(mrtrParams(t, mrtrCapsElicitForm, mrtrToolCallParams("delete_article",
				map[string]interface{}{"slug": "doomed-page"},
				map[string]interface{}{"inputResponses": []interface{}{}}))))
		headers := modernHeaders("tools/call")
		headers.Set("Mcp-Name", "delete_article")
		status, out := postJSONRPC(t, srv, body, headers)
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", status, out)
		}
		var reply jsonrpcReply
		if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &reply); err != nil {
			t.Fatalf("response is not a JSON-RPC object: %v\n%s", err, out)
		}
		if reply.Error == nil || reply.Error.Code != errCodeInvalidParams {
			t.Fatalf("expected -32602, got %+v", reply.Error)
		}
	})
}
