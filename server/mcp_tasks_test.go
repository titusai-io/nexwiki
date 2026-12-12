package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Tests for the MCP Tasks extension (io.modelcontextprotocol/tasks), modern era.
//
// The extension lets a long-running request answer with a durable handle instead of a result:
// the server returns a CreateTaskResult and the client polls tasks/get until a terminal status.
// What these tests pin is the wire contract the specification states — the negotiation gate, the
// CreateTaskResult shape, the status-specific tasks/get rendering, the -32602 error for a taskId
// that does not resolve, the input/update and cooperative-cancel mechanics — and the one promise
// the extension makes about existing behavior: a client that did not declare it sees no change at
// all.

// tasksCaps is the per-request clientCapabilities a client declares the extension with: the empty
// settings object the extension's schema defines.
var tasksCaps = map[string]interface{}{
	"extensions": map[string]interface{}{extensionTasks: map[string]interface{}{}},
}

// taskParamsWithCaps builds modern-era params carrying an arbitrary clientCapabilities value
// plus the given top-level fields — the tasks-call builder that lets each case choose its own
// declaration, including the malformed ones.
func taskParamsWithCaps(t *testing.T, capabilities interface{}, fields map[string]interface{}) json.RawMessage {
	t.Helper()
	params := map[string]interface{}{
		"_meta": map[string]interface{}{
			metaProtocolVersion:    ModernProtocolVersion,
			metaClientCapabilities: capabilities,
			metaClientInfo:         map[string]interface{}{"name": "TestClient", "version": "1.0.0"},
		},
	}
	for k, v := range fields {
		params[k] = v
	}
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	return raw
}

// tasksGetParams builds the params of a tasks/get. The declaration gates the extension's methods
// themselves — a non-declaring client is answered -32021 — so these are built as a declaring
// client's request.
func tasksGetParams(t *testing.T, id string) json.RawMessage {
	t.Helper()
	return taskParamsWithCaps(t, tasksCaps, map[string]interface{}{"taskId": id})
}

// taskResult unwraps a successful tasks/get result, failing the test on an error envelope.
func taskResult(t *testing.T, srv *Server, id string) map[string]interface{} {
	t.Helper()
	envelope, status := callModern(t, srv, "tasks/get", tasksGetParams(t, id), nil)
	if status != http.StatusOK {
		t.Fatalf("tasks/get %s: status = %d, want 200", id, status)
	}
	if errObj, isErr := envelope["error"]; isErr {
		t.Fatalf("tasks/get %s errored: %#v", id, errObj)
	}
	result, ok := envelope["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("tasks/get %s carried no result object: %#v", id, envelope["result"])
	}
	return result
}

// tasksUpdateCall sends a tasks/update and returns its acknowledgement, failing on anything but
// an empty complete result.
func tasksUpdateCall(t *testing.T, srv *Server, id string, responses map[string]interface{}) map[string]interface{} {
	t.Helper()
	params := taskParamsWithCaps(t, tasksCaps, map[string]interface{}{
		"taskId":         id,
		"inputResponses": responses,
	})
	envelope, status := callModern(t, srv, "tasks/update", params, nil)
	if status != http.StatusOK {
		t.Fatalf("tasks/update %s: status = %d, want 200", id, status)
	}
	if errObj, isErr := envelope["error"]; isErr {
		t.Fatalf("tasks/update %s errored: %#v", id, errObj)
	}
	result, ok := envelope["result"].(map[string]interface{})
	if !ok || result["resultType"] != "complete" {
		t.Fatalf("tasks/update %s ack is not a complete envelope: %#v", id, envelope["result"])
	}
	return result
}

// tasksCancelCall sends a tasks/cancel and returns its acknowledgement.
func tasksCancelCall(t *testing.T, srv *Server, id string) map[string]interface{} {
	t.Helper()
	params := taskParamsWithCaps(t, tasksCaps, map[string]interface{}{"taskId": id})
	envelope, status := callModern(t, srv, "tasks/cancel", params, nil)
	if status != http.StatusOK {
		t.Fatalf("tasks/cancel %s: status = %d, want 200", id, status)
	}
	if errObj, isErr := envelope["error"]; isErr {
		t.Fatalf("tasks/cancel %s errored: %#v", id, errObj)
	}
	result, ok := envelope["result"].(map[string]interface{})
	if !ok || result["resultType"] != "complete" {
		t.Fatalf("tasks/cancel %s ack is not a complete envelope: %#v", id, envelope["result"])
	}
	return result
}

// pollTaskUntilTerminal calls tasks/get until the task reaches a terminal status, failing the
// test at the deadline. It is how every test observes a task finish.
func pollTaskUntilTerminal(t *testing.T, srv *Server, id string) map[string]interface{} {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		result := taskResult(t, srv, id)
		if status, _ := result["status"].(string); isTerminalTaskStatus(status) {
			return result
		}
		if time.Now().After(deadline) {
			t.Fatalf("task %s never reached a terminal status (last: %v)", id, result["status"])
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// waitForTaskGoroutines blocks until every task work goroutine on srv has ended, failing at a
// deadline. It is how "no goroutine outlives its task" is asserted rather than hoped.
func waitForTaskGoroutines(t *testing.T, srv *Server) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.WaitTasks(ctx); err != nil {
		t.Fatalf("task work goroutines outlived their tasks: %v", err)
	}
}

// registryLen reports how many task records srv's registry holds.
func registryLen(srv *Server) int {
	srv.tasks.mu.Lock()
	defer srv.tasks.mu.Unlock()
	return len(srv.tasks.tasks)
}

// newSyntheticTask registers a task directly in srv's registry, standing in for a tool that needs
// client input mid-flight or work that must stay observable. wiki_health never enters
// input_required in v1, so the tasks/update mechanics are exercised here rather than through a
// real tool; the helper is test-only, not production surface.
func newSyntheticTask(t *testing.T, srv *Server, ttlMs, pollMs int, inputKeys []string, work taskWork) *mcpTask {
	t.Helper()
	requests := map[string]json.RawMessage{}
	for _, key := range inputKeys {
		requests[key] = json.RawMessage(`{"method":"elicitation/create","params":{"message":` +
			strconv.Quote("Provide "+key) + `}}`)
	}
	task, err := srv.tasks.create(ttlMs, pollMs, requests, work)
	if err != nil {
		t.Fatalf("create synthetic task: %v", err)
	}
	return task
}

// TestDiscoverAdvertisesTasksExtension pins the server side of negotiation: server/discover
// reports io.modelcontextprotocol/tasks with its empty settings object beside the vendor
// extension, and nothing else in the advertisement changed.
func TestDiscoverAdvertisesTasksExtension(t *testing.T) {
	srv := conformanceServer(t)

	result := modernResult(t, srv, "server/discover", nil)
	capabilities, ok := result["capabilities"].(map[string]interface{})
	if !ok {
		t.Fatalf("capabilities is %T, want an object", result["capabilities"])
	}
	extensions, ok := capabilities["extensions"].(map[string]interface{})
	if !ok {
		t.Fatalf("capabilities.extensions is %T: %v", capabilities["extensions"], capabilities["extensions"])
	}

	// The literal the specification reserves, and the constant the code indexes through, both
	// must carry the empty settings object the extension defines.
	for _, id := range []string{"io.modelcontextprotocol/tasks", extensionTasks} {
		settings, present := extensions[id]
		if !present {
			t.Errorf("capabilities.extensions omits %q", id)
			continue
		}
		object, ok := settings.(map[string]interface{})
		if !ok {
			t.Errorf("extensions[%q] is %T, want a settings object", id, settings)
			continue
		}
		if len(object) != 0 {
			t.Errorf("extensions[%q] = %v, want the empty settings object", id, object)
		}
	}

	// The vendor extension is untouched, and the advertisement still mirrors the registry.
	if _, present := extensions[extensionNexWikiOKF]; !present {
		t.Error("capabilities.extensions dropped the vendor extension")
	}
	if len(extensions) != len(serverExtensions) {
		t.Errorf("discover advertises %d extensions, the registry holds %d", len(extensions), len(serverExtensions))
	}
}

// TestWikiHealthTaskRoundTrip is the acceptance path end to end: a declaring client gets a
// CreateTaskResult instead of the audit, the audit actually runs, polling tasks/get to completion
// yields a result equal to what the synchronous call returned for the same arguments, and the
// terminal state is stable.
func TestWikiHealthTaskRoundTrip(t *testing.T) {
	srv := conformanceServer(t)

	// The synchronous baseline: same server, same arguments, no declaration.
	syncParams := modernParams(t, ModernProtocolVersion, map[string]interface{}{
		"name":      "wiki_health",
		"arguments": map[string]interface{}{},
	})
	syncEnvelope, status := callModern(t, srv, "tools/call", syncParams, nil)
	if status != http.StatusOK {
		t.Fatalf("synchronous wiki_health: status = %d, want 200", status)
	}
	if errObj, isErr := syncEnvelope["error"]; isErr {
		t.Fatalf("synchronous wiki_health errored: %#v", errObj)
	}
	syncResult, ok := syncEnvelope["result"].(map[string]interface{})
	if !ok || syncResult["resultType"] != "complete" {
		t.Fatalf("synchronous result is not a complete envelope: %#v", syncEnvelope["result"])
	}

	// The task path: the same call from a client declaring the extension.
	taskParams := taskParamsWithCaps(t, tasksCaps, map[string]interface{}{
		"name":      "wiki_health",
		"arguments": map[string]interface{}{},
	})
	envelope, status := callModern(t, srv, "tools/call", taskParams, nil)
	if status != http.StatusOK {
		t.Fatalf("tasked wiki_health: status = %d, want 200", status)
	}
	if errObj, isErr := envelope["error"]; isErr {
		t.Fatalf("tasked wiki_health errored: %#v", errObj)
	}
	result, ok := envelope["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("tasked wiki_health carried no result object: %#v", envelope["result"])
	}

	// The CreateTaskResult shape: the required fields, and nothing of the audit inline.
	if result["resultType"] != "task" {
		t.Errorf("resultType = %v, want \"task\"", result["resultType"])
	}
	if result["status"] != taskStatusWorking {
		t.Errorf("status = %v, want %q", result["status"], taskStatusWorking)
	}
	id, ok := result["taskId"].(string)
	if !ok || id == "" {
		t.Fatalf("taskId = %v, want a non-empty string", result["taskId"])
	}
	for _, field := range []string{"createdAt", "lastUpdatedAt"} {
		stamp, _ := result[field].(string)
		if _, err := time.Parse(time.RFC3339, stamp); err != nil {
			t.Errorf("%s = %v, want an RFC3339 timestamp", field, result[field])
		}
	}
	if result["ttlMs"] != float64(wikiHealthTaskTTLms) {
		t.Errorf("ttlMs = %v, want %d", result["ttlMs"], wikiHealthTaskTTLms)
	}
	if result["pollIntervalMs"] != float64(wikiHealthTaskPollMs) {
		t.Errorf("pollIntervalMs = %v, want %d", result["pollIntervalMs"], wikiHealthTaskPollMs)
	}
	for _, leaked := range []string{"content", "isError", "structuredContent"} {
		if _, present := result[leaked]; present {
			t.Errorf("CreateTaskResult leaks the synchronous result's %q field", leaked)
		}
	}
	if meta, ok := result["_meta"].(map[string]interface{}); !ok || meta[metaServerInfo] == nil {
		t.Errorf("CreateTaskResult does not identify the server via %s: %v", metaServerInfo, result["_meta"])
	}

	// Polling to completion: the audit ran, and its outcome is the task's result.
	completed := pollTaskUntilTerminal(t, srv, id)
	if completed["status"] != taskStatusCompleted {
		t.Fatalf("status = %v, want completed", completed["status"])
	}
	taskResultBody, ok := completed["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("completed task carries no result object: %#v", completed["result"])
	}

	// Observational equivalence: the task's result is exactly what the synchronous call
	// returned for the same arguments — the same content and the same structured payload.
	if !reflect.DeepEqual(taskResultBody["content"], syncResult["content"]) {
		t.Errorf("task content differs from the synchronous result:\n%#v\n%#v", taskResultBody["content"], syncResult["content"])
	}
	if !reflect.DeepEqual(taskResultBody["structuredContent"], syncResult["structuredContent"]) {
		t.Errorf("task structuredContent differs from the synchronous result:\n%#v\n%#v", taskResultBody["structuredContent"], syncResult["structuredContent"])
	}

	// Terminal states are stable: polling again serves the same task, unchanged.
	again := taskResult(t, srv, id)
	if again["status"] != taskStatusCompleted || !reflect.DeepEqual(again["result"], taskResultBody) {
		t.Errorf("terminal state changed: %#v", again)
	}

	waitForTaskGoroutines(t, srv)
}

// TestWikiHealthStaysSynchronousWithoutTheDeclaration pins the opt-in rule: a modern client that
// did not declare the extension gets the synchronous result exactly as before the extension
// existed, and one whose declaration is malformed falls back the same way.
func TestWikiHealthStaysSynchronousWithoutTheDeclaration(t *testing.T) {
	srv := conformanceServer(t)

	call := func(name string, params json.RawMessage) map[string]interface{} {
		t.Helper()
		envelope, status := callModern(t, srv, "tools/call", params, nil)
		if status != http.StatusOK {
			t.Fatalf("%s: status = %d, want 200", name, status)
		}
		if errObj, isErr := envelope["error"]; isErr {
			t.Fatalf("%s: errored: %#v", name, errObj)
		}
		result, ok := envelope["result"].(map[string]interface{})
		if !ok {
			t.Fatalf("%s: result is %T, want an object", name, envelope["result"])
		}
		if result["resultType"] != "complete" {
			t.Errorf("%s: resultType = %v, want \"complete\" — no task may be returned to this client", name, result["resultType"])
		}
		if _, present := result["taskId"]; present {
			t.Errorf("%s: result carries a taskId; task creation is not gated on the declaration", name)
		}
		return result
	}

	fields := map[string]interface{}{"name": "wiki_health", "arguments": map[string]interface{}{}}
	cases := []struct {
		name   string
		params json.RawMessage
	}{
		{"no declaration", modernParams(t, ModernProtocolVersion, fields)},
		{"declaration without the extensions field", taskParamsWithCaps(t, map[string]interface{}{}, fields)},
		{"malformed settings", taskParamsWithCaps(t,
			map[string]interface{}{"extensions": map[string]interface{}{extensionTasks: "not-an-object"}}, fields)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := call(tc.name, tc.params)
			// The audit ran inline: the ordinary CallToolResult, health report and all.
			content, ok := result["content"].([]interface{})
			if !ok || len(content) == 0 {
				t.Fatalf("no content in the synchronous result: %v", result["content"])
			}
			text, _ := content[0].(map[string]interface{})["text"].(string)
			if !strings.Contains(text, "Health Report") {
				t.Errorf("content is not the health report: %q", text)
			}
			if _, present := result["structuredContent"]; !present {
				t.Error("the synchronous result lost its structuredContent")
			}
		})
	}
}

// TestTasksRetiredEraRequests pins the retirement side of the extension: with the initialize-based
// era gone there is no surface where tasks/* answers Method not found — a request that carries no
// era signal is malformed for tasks/* exactly like any other method.
func TestTasksRetiredEraRequests(t *testing.T) {
	srv := conformanceServer(t)

	for _, method := range []string{"tasks/get", "tasks/update", "tasks/cancel"} {
		envelope, _ := callModern(t, srv, method, json.RawMessage(`{"taskId":"deadbeef"}`), nil)
		errObj, isErr := envelope["error"].(map[string]interface{})
		if !isErr {
			t.Errorf("%s without an era signal returned a result: %v", method, envelope)
			continue
		}
		if int(errObj["code"].(float64)) != errCodeInvalidParams {
			t.Errorf("%s without an era signal: error code = %v, want %d", method, errObj["code"], errCodeInvalidParams)
		}
	}
}

// TestTasksUnknownTaskIdIsInvalidParams covers the error the specification names for a taskId
// that does not resolve: -32602 on all three methods, plus the missing-member cases. The modern
// era surfaces -32602 as an HTTP 400, like every other invalid-params failure. The requests are
// sent by a declaring client — the declaration gate is -32021's business, pinned separately.
func TestTasksUnknownTaskIdIsInvalidParams(t *testing.T) {
	srv := conformanceServer(t)

	const unknownID = "deadbeefdeadbeefdeadbeefdeadbeef"
	cases := []struct {
		name   string
		method string
		params map[string]interface{}
	}{
		{"tasks/get unknown id", "tasks/get", map[string]interface{}{"taskId": unknownID}},
		{"tasks/update unknown id", "tasks/update", map[string]interface{}{"taskId": unknownID, "inputResponses": map[string]interface{}{}}},
		{"tasks/cancel unknown id", "tasks/cancel", map[string]interface{}{"taskId": unknownID}},
		{"tasks/get missing taskId", "tasks/get", map[string]interface{}{}},
		{"tasks/update missing taskId", "tasks/update", map[string]interface{}{"inputResponses": map[string]interface{}{}}},
		{"tasks/update missing inputResponses", "tasks/update", map[string]interface{}{"taskId": unknownID}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			envelope, status := callModern(t, srv, tc.method, taskParamsWithCaps(t, tasksCaps, tc.params), nil)
			if code := errorCode(t, envelope); code != errCodeInvalidParams {
				t.Errorf("error code = %d, want %d", code, errCodeInvalidParams)
			}
			if status != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", status)
			}
		})
	}
}

// TestTasksMethodsWithoutTheDeclarationAreRefused pins the specification's negotiation rule on
// the tasks methods themselves: a client that did not declare the extension is answered -32021
// naming the required capability, on all three methods. The gate runs before the taskId is
// resolved, which the real task id here proves: even a task that exists and is servable is
// refused to a client that never opted in.
func TestTasksMethodsWithoutTheDeclarationAreRefused(t *testing.T) {
	srv := conformanceServer(t)

	task, err := srv.tasks.create(60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		return map[string]interface{}{"unreachable": true}, nil
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	cases := []struct {
		name   string
		method string
		params map[string]interface{}
	}{
		{"tasks/get", "tasks/get", map[string]interface{}{"taskId": task.id}},
		{"tasks/update", "tasks/update", map[string]interface{}{"taskId": task.id, "inputResponses": map[string]interface{}{}}},
		{"tasks/cancel", "tasks/cancel", map[string]interface{}{"taskId": task.id}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			envelope, status := callModern(t, srv, tc.method, modernParams(t, ModernProtocolVersion, tc.params), nil)
			if code := errorCode(t, envelope); code != errCodeMissingClientCapability {
				t.Errorf("error code = %d, want %d", code, errCodeMissingClientCapability)
			}
			if status != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", status)
			}
			// The error names the capability the client must add, in the shape the
			// specification's example gives.
			errObj, _ := envelope["error"].(map[string]interface{})
			data, _ := errObj["data"].(map[string]interface{})
			required, _ := data["requiredCapabilities"].(map[string]interface{})
			extensions, _ := required["extensions"].(map[string]interface{})
			settings, present := extensions[extensionTasks]
			if !present {
				t.Fatalf("error data does not name the extension: %#v", errObj)
			}
			object, ok := settings.(map[string]interface{})
			if !ok || len(object) != 0 {
				t.Errorf("requiredCapabilities.extensions[%q] = %v, want an empty settings object", extensionTasks, settings)
			}
		})
	}
}

// TestTasksExpireWithTheirTTL pins the retention contract: an expired task stops being served,
// and the lazy sweep removes its record rather than letting it age forever.
func TestTasksExpireWithTheirTTL(t *testing.T) {
	srv := conformanceServer(t)

	task := newSyntheticTask(t, srv, 200, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		return map[string]interface{}{"never": "served"}, nil
	})

	// Inside the TTL the task resolves.
	if result := taskResult(t, srv, task.id); result["status"] != taskStatusWorking {
		t.Errorf("status = %v, want working", result["status"])
	}

	// Past it, the same id is not-found — and the registry no longer holds it.
	time.Sleep(300 * time.Millisecond)
	envelope, _ := callModern(t, srv, "tasks/get", tasksGetParams(t, task.id), nil)
	if code := errorCode(t, envelope); code != errCodeInvalidParams {
		t.Errorf("expired task: error code = %d, want %d", code, errCodeInvalidParams)
	}
	srv.tasks.mu.Lock()
	_, present := srv.tasks.tasks[task.id]
	srv.tasks.mu.Unlock()
	if present {
		t.Error("the expired record was not swept from the registry")
	}
}

// TestTasksUpdateMechanics exercises tasks/update against a synthetic input_required task —
// wiki_health never enters that state in v1, so the mechanics live here. It covers the
// acknowledgement, the tolerance for unknown and already-satisfied keys, the work starting only
// when the last response arrives, and the empty response object being a valid ack.
func TestTasksUpdateMechanics(t *testing.T) {
	srv := conformanceServer(t)

	var received map[string]json.RawMessage
	work := func(inputs map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		received = inputs
		return map[string]interface{}{"received": len(inputs)}, nil
	}
	task := newSyntheticTask(t, srv, 60000, 500, []string{"first", "second"}, work)

	// The task waits in input_required, surfacing both requests.
	result := taskResult(t, srv, task.id)
	if result["status"] != taskStatusInputRequired {
		t.Fatalf("status = %v, want input_required", result["status"])
	}
	requests, ok := result["inputRequests"].(map[string]interface{})
	if !ok || len(requests) != 2 {
		t.Fatalf("inputRequests = %v, want both keys", result["inputRequests"])
	}

	// A partial response set plus an unknown key: ack, and the task stays input_required with
	// the one outstanding key.
	tasksUpdateCall(t, srv, task.id, map[string]interface{}{
		"first":   map[string]interface{}{"action": "accept"},
		"unknown": map[string]interface{}{"action": "accept"},
	})
	result = taskResult(t, srv, task.id)
	if result["status"] != taskStatusInputRequired {
		t.Fatalf("status = %v, want still input_required", result["status"])
	}
	requests, _ = result["inputRequests"].(map[string]interface{})
	if _, present := requests["first"]; present {
		t.Error("the satisfied key is still outstanding")
	}
	if _, present := requests["second"]; !present {
		t.Error("the unanswered key vanished")
	}

	// An already-satisfied key is ignored, not rejected: ack, no state change.
	tasksUpdateCall(t, srv, task.id, map[string]interface{}{"first": map[string]interface{}{"action": "accept"}})
	if result = taskResult(t, srv, task.id); result["status"] != taskStatusInputRequired {
		t.Errorf("status = %v, want still input_required", result["status"])
	}

	// An empty response object is valid and acks without changing anything either.
	tasksUpdateCall(t, srv, task.id, map[string]interface{}{})
	if result = taskResult(t, srv, task.id); result["status"] != taskStatusInputRequired {
		t.Errorf("status = %v, want still input_required", result["status"])
	}

	// The last response starts the work, which completes with its result.
	tasksUpdateCall(t, srv, task.id, map[string]interface{}{"second": map[string]interface{}{"action": "accept"}})
	completed := pollTaskUntilTerminal(t, srv, task.id)
	if completed["status"] != taskStatusCompleted {
		t.Fatalf("status = %v, want completed", completed["status"])
	}
	body, ok := completed["result"].(map[string]interface{})
	if !ok || body["received"] != float64(2) {
		t.Errorf("task result = %v, want both responses counted", completed["result"])
	}
	if len(received) != 2 {
		t.Errorf("the work received %d inputs, want 2", len(received))
	}

	waitForTaskGoroutines(t, srv)
}

// TestTasksCancelIsCooperative pins v1's cancellation semantics: the ack is immediate and the
// task reaches the terminal cancelled status, the work still running has its result discarded
// when it finishes, and a task that already completed stays completed — terminal states never
// change.
func TestTasksCancelIsCooperative(t *testing.T) {
	srv := conformanceServer(t)

	release := make(chan struct{})
	task := newSyntheticTask(t, srv, 60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		<-release
		return map[string]interface{}{"discarded": true}, nil
	})
	srv.tasks.launch(task)

	if result := taskResult(t, srv, task.id); result["status"] != taskStatusWorking {
		t.Fatalf("status = %v, want working while the work runs", result["status"])
	}

	// The cancel acks immediately, with an empty result — no task state in place of the ack...
	ack := tasksCancelCall(t, srv, task.id)
	if _, unexpected := ack["status"]; unexpected {
		t.Errorf("cancel ack carries task state: %v", ack)
	}
	if _, unexpected := ack["result"]; unexpected {
		t.Errorf("cancel ack carries a result: %v", ack)
	}

	// ...and the task is cancelled, with no result in sight.
	result := taskResult(t, srv, task.id)
	if result["status"] != taskStatusCancelled {
		t.Fatalf("status = %v, want cancelled", result["status"])
	}
	if _, present := result["result"]; present {
		t.Error("a cancelled task serves a result")
	}

	// The work finishes after the cancellation and its result is discarded: the task stays
	// cancelled, and no goroutine outlives it.
	close(release)
	waitForTaskGoroutines(t, srv)
	if result = taskResult(t, srv, task.id); result["status"] != taskStatusCancelled {
		t.Errorf("status = %v after the work finished, want still cancelled", result["status"])
	}
	if _, present := result["result"]; present {
		t.Error("the cancelled task's work result was served instead of discarded")
	}

	// A task that already completed is not resurrected by a cancellation.
	done := newSyntheticTask(t, srv, 60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		return map[string]interface{}{"done": true}, nil
	})
	srv.tasks.launch(done)
	waitForTaskGoroutines(t, srv)
	tasksCancelCall(t, srv, done.id)
	result = taskResult(t, srv, done.id)
	if result["status"] != taskStatusCompleted {
		t.Errorf("status = %v, want completed — terminal states never change", result["status"])
	}
	if _, present := result["result"]; !present {
		t.Error("the completed task lost its result to the cancellation")
	}
}

// TestTasksRunConcurrently covers the registry under load: several tasks run at once, each
// completing with its own result, and every work goroutine ends with its task.
func TestTasksRunConcurrently(t *testing.T) {
	srv := conformanceServer(t)

	const count = 4
	release := make(chan struct{})
	ids := make([]string, 0, count)
	for i := 0; i < count; i++ {
		marker := fmt.Sprintf("task-%d", i)
		task, err := srv.tasks.create(60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
			<-release
			return map[string]interface{}{"marker": marker}, nil
		})
		if err != nil {
			t.Fatalf("create task %d: %v", i, err)
		}
		ids = append(ids, task.id)
		srv.tasks.launch(task)
	}

	// All run at once: none of them has finished before the release.
	for _, id := range ids {
		if result := taskResult(t, srv, id); result["status"] != taskStatusWorking {
			t.Errorf("task %s: status = %v, want working", id, result["status"])
		}
	}

	close(release)

	// All complete, each with its own result.
	for i, id := range ids {
		completed := pollTaskUntilTerminal(t, srv, id)
		body, ok := completed["result"].(map[string]interface{})
		if !ok || body["marker"] != fmt.Sprintf("task-%d", i) {
			t.Errorf("task %s: result = %v, want marker %q", id, completed["result"], fmt.Sprintf("task-%d", i))
		}
	}

	// No goroutine outlives its task.
	waitForTaskGoroutines(t, srv)
}

// TestTasksRegistryIsCapBounded pins the size cap: the registry never grows past its bound, no
// matter how many tasks are created, because the oldest records are evicted to make room.
func TestTasksRegistryIsCapBounded(t *testing.T) {
	srv := conformanceServer(t)

	for i := 0; i < maxTasksInRegistry+8; i++ {
		if _, err := srv.tasks.create(3600000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
			return nil, nil
		}); err != nil {
			t.Fatalf("create task %d: %v", i, err)
		}
		if n := registryLen(srv); n > maxTasksInRegistry {
			t.Fatalf("registry holds %d tasks after %d creations, cap is %d", n, i+1, maxTasksInRegistry)
		}
	}
	if n := registryLen(srv); n != maxTasksInRegistry {
		t.Errorf("registry holds %d tasks, want exactly the cap %d", n, maxTasksInRegistry)
	}
}

// TestTaskWorkFailuresAreFailedTasks pins the failed status: a work that answers with a JSON-RPC
// error fails the task with that error inlined, per the specification's separation of protocol
// faults (failed) from tool-level ones (completed, which the round-trip test covers).
func TestTaskWorkFailuresAreFailedTasks(t *testing.T) {
	srv := conformanceServer(t)

	task := newSyntheticTask(t, srv, 60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		return nil, &JSONRPCError{Code: errCodeInternal, Message: "the audit exploded"}
	})
	srv.tasks.launch(task)

	completed := pollTaskUntilTerminal(t, srv, task.id)
	if completed["status"] != taskStatusFailed {
		t.Fatalf("status = %v, want failed", completed["status"])
	}
	errObj, ok := completed["error"].(map[string]interface{})
	if !ok {
		t.Fatalf("failed task carries no error object: %#v", completed)
	}
	if int(errObj["code"].(float64)) != errCodeInternal {
		t.Errorf("error code = %v, want %d", errObj["code"], errCodeInternal)
	}
	if msg, _ := errObj["message"].(string); msg != "the audit exploded" {
		t.Errorf("error message = %q", msg)
	}

	waitForTaskGoroutines(t, srv)
}

// TestCreateTaskResultAlwaysSnapshotsWorkingBeforeLaunch pins the race fix in maybeTaskToolCall:
// even when work fails immediately (e.g., invalid wiki_health arguments failing argument decode
// in microseconds), CreateTaskResult must always report the initial "working" state with no
// leaked inline result or error, and the failure surfaces on tasks/get instead.
func TestCreateTaskResultAlwaysSnapshotsWorkingBeforeLaunch(t *testing.T) {
	srv := conformanceServer(t)

	badParams := taskParamsWithCaps(t, tasksCaps, map[string]interface{}{
		"name":      "wiki_health",
		"arguments": map[string]interface{}{"stale_days": "not-an-integer"},
	})
	for i := 0; i < 20; i++ {
		envelope, status := callModern(t, srv, "tools/call", badParams, nil)
		if status != http.StatusOK {
			t.Fatalf("iter %d: status = %d, want 200", i, status)
		}
		result, ok := envelope["result"].(map[string]interface{})
		if !ok {
			t.Fatalf("iter %d: missing result: %#v", i, envelope)
		}
		if result["resultType"] != "task" {
			t.Fatalf("iter %d: resultType = %v, want \"task\"", i, result["resultType"])
		}
		if result["status"] != taskStatusWorking {
			t.Fatalf("iter %d: CreateTaskResult status = %v, want %q (goroutine raced snapshot)", i, result["status"], taskStatusWorking)
		}
		if _, leaked := result["error"]; leaked {
			t.Fatalf("iter %d: CreateTaskResult leaked inline error: %#v", i, result)
		}
		if _, leaked := result["result"]; leaked {
			t.Fatalf("iter %d: CreateTaskResult leaked inline result: %#v", i, result)
		}
		id, _ := result["taskId"].(string)
		terminal := pollTaskUntilTerminal(t, srv, id)
		if terminal["status"] != taskStatusFailed {
			t.Fatalf("iter %d: terminal status = %v, want %q", i, terminal["status"], taskStatusFailed)
		}
	}
	waitForTaskGoroutines(t, srv)
}

// TestTasksAreIsolatedPerServer pins that task registries live on each Server rather than in
// package-global state: a task created on one Server is never visible to another.
func TestTasksAreIsolatedPerServer(t *testing.T) {
	srvA := conformanceServer(t)
	srvB := conformanceServer(t)

	task := newSyntheticTask(t, srvA, 60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		return map[string]interface{}{"ok": true}, nil
	})
	if res := taskResult(t, srvA, task.id); res["status"] != taskStatusWorking {
		t.Fatalf("srvA status = %v, want working", res["status"])
	}
	envelope, status := callModern(t, srvB, "tasks/get", tasksGetParams(t, task.id), nil)
	if status != http.StatusBadRequest {
		t.Fatalf("srvB status = %d, want 400", status)
	}
	if code := errorCode(t, envelope); code != errCodeInvalidParams {
		t.Errorf("srvB error code = %d, want %d", code, errCodeInvalidParams)
	}
}

// TestWaitTasksDrainsAndRespectsContext pins the shutdown drain hook: WaitTasks blocks until
// running background tasks finish and returns ctx.Err() if the deadline expires first.
func TestWaitTasksDrainsAndRespectsContext(t *testing.T) {
	srv := conformanceServer(t)

	release := make(chan struct{})
	task := newSyntheticTask(t, srv, 60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		<-release
		return map[string]interface{}{"done": true}, nil
	})
	srv.tasks.launch(task)

	shortCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := srv.WaitTasks(shortCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("WaitTasks with running task: err = %v, want DeadlineExceeded", err)
	}

	close(release)
	drainCtx, drainCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer drainCancel()
	if err := srv.WaitTasks(drainCtx); err != nil {
		t.Fatalf("WaitTasks after release: err = %v, want nil", err)
	}
}

// TestCancelledBeforeLaunchSkipsWork pins that a task cancelled before its goroutine runs never
// invokes its work function.
func TestCancelledBeforeLaunchSkipsWork(t *testing.T) {
	srv := conformanceServer(t)

	var ran atomic.Bool
	task := newSyntheticTask(t, srv, 60000, 0, nil, func(map[string]json.RawMessage) (interface{}, *JSONRPCError) {
		ran.Store(true)
		return map[string]interface{}{"ran": true}, nil
	})
	task.cancel()
	srv.tasks.launch(task)
	waitForTaskGoroutines(t, srv)

	if ran.Load() {
		t.Error("work ran for a task that was already cancelled before launch")
	}
}
