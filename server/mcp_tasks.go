package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// MCP Tasks extension (io.modelcontextprotocol/tasks), Beta, moving toward Core.
//
// Tasks let a long-running request answer with a durable handle instead of a result: the server
// returns a CreateTaskResult (resultType "task") carrying a taskId, and the client polls
// tasks/get until the task reaches a terminal status. Negotiation is per request, through the
// extensions framework in mcp_modern.go: the client declares the extension in its _meta
// clientCapabilities, and the server advertises it in server/discover's capabilities.extensions
// via the serverExtensions registration.
//
// Scope of this implementation (v1):
//
//   - Only tools/call is taskable, and only wiki_health (see taskWorkFor). Every other request,
//     from every client, follows the ordinary synchronous path.
//   - Everything the extension introduces is gated on the client's declaration. A client that
//     did not declare the extension never receives a CreateTaskResult — wiki_health stays
//     synchronous for it, byte-identically as before — and tasks/get|update|cancel answer
//     -32021 (Missing Required Client Capability) naming the extension, as the specification
//     requires.
//   - No notifications/tasks push. Polling is the specification's default, and the push path
//     would need the subscriptions/listen machinery for no v1 consumer.
//   - The retired initialize-based revisions are gone entirely: a tasks/* request carrying no
//     era signal is answered -32602 like any other malformed request, and one naming a retired
//     revision is answered -32022. Only a modern request can reach the extension.
//
// Durability: the registry is in-memory, so tasks die with the process and a restart makes
// tasks/get answer not-found for every prior id. The specification permits this — servers "are
// not required to retain tasks indefinitely", and purging an expired task followed by a not-found
// is named as compliant. Its durability mandate is that the task record exist before the
// CreateTaskResult is sent, which the registry guarantees: create inserts the record under the
// lock before returning, and the response is only written after that. Task ids carry crypto/rand
// entropy, so they cannot be guessed or enumerated as bearer tokens of another caller's tasks.

// extensionTasks is the extension's identifier, reserved by the specification for this extension.
const extensionTasks = "io.modelcontextprotocol/tasks"

// maxTasksInRegistry caps the registry so a burst of abandoned task calls cannot grow it without
// bound. Oldest finished tasks are evicted first; a running task is only evicted when nothing has
// finished, in which case its work still completes into a detached record that the TTL sweep and
// the cap together make harmless.
const maxTasksInRegistry = 256

// The task statuses the specification defines. completed, failed, and cancelled are terminal:
// once reached, the task's state never changes again.
const (
	taskStatusWorking       = "working"
	taskStatusInputRequired = "input_required"
	taskStatusCompleted     = "completed"
	taskStatusFailed        = "failed"
	taskStatusCancelled     = "cancelled"
)

func isTerminalTaskStatus(status string) bool {
	return status == taskStatusCompleted || status == taskStatusFailed || status == taskStatusCancelled
}

// taskWork is the unit of work behind a task: the function whose outcome the task carries. inputs
// are the responses collected for the task's inputRequests, empty when the task had none. The
// returned error is a JSON-RPC error, which is the only kind the specification lets a task carry
// as "failed" — a tool-level failure (isError: true) completes the task with its result instead.
type taskWork func(inputs map[string]json.RawMessage) (interface{}, *JSONRPCError)

// mcpTask is one task record. The identity fields (id, ttlMs, pollIntervalMs, createdAt) are set
// before the record is published and never change; everything else is guarded by mu.
type mcpTask struct {
	id             string
	ttlMs          int // <= 0: never expires (the schema's null)
	pollIntervalMs int // 0: not advertised
	createdAt      time.Time
	work           taskWork

	mu             sync.Mutex
	status         string
	statusMessage  string
	inputReqs      map[string]json.RawMessage // outstanding server-to-client requests, input_required only
	inputResponses map[string]json.RawMessage // responses collected so far
	started        bool                       // the work goroutine has been launched
	result         json.RawMessage            // completed payload, pre-marshalled
	taskErr        *JSONRPCError              // failed payload
	updatedAt      time.Time
}

// taskRegistry holds the live tasks for a Server. The zero value is ready to use: tasks is
// allocated lazily on first create so tests that construct &Server{} directly need no extra setup.
type taskRegistry struct {
	mu    sync.Mutex
	tasks map[string]*mcpTask

	// wg tracks every task's work goroutine, so tests and graceful shutdown can observe that no
	// goroutine outlives its task or touches storage after shutdown closes it.
	wg sync.WaitGroup
}

// WaitTasks waits for every background MCP task started on this server to finish, or returns
// ctx.Err() if ctx expires first. Graceful shutdown calls this after HTTP and stdio have stopped
// accepting new requests, so no background task is left scanning storage or logging activity
// after those resources close.
func (srv *Server) WaitTasks(ctx context.Context) error {
	return srv.tasks.wait(ctx)
}

func (r *taskRegistry) wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		r.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// newTaskID returns a hex task id with enough entropy that one cannot be guessed or enumerated
// as a bearer token of another caller's task, as the specification's security section requires.
func newTaskID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// create registers a new task and returns it. The record is inserted before create returns, so a
// tasks/get for the id resolves the moment a CreateTaskResult carrying it is sent — the
// specification's "durably created before the response" requirement, which an in-process registry
// satisfies by ordering the insert before the reply.
//
// Non-empty inputRequests seeds the task in input_required with its work deferred: launch runs the
// work only once submitInputs has collected a response for every outstanding key. Keys are unique
// over the task's lifetime, as the specification requires, so a response key always refers to the
// request the client expects.
func (r *taskRegistry) create(ttlMs, pollIntervalMs int, inputRequests map[string]json.RawMessage, work taskWork) (*mcpTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.tasks == nil {
		r.tasks = map[string]*mcpTask{}
	}
	r.sweepLocked(time.Now())

	var id string
	var err error
	for {
		if id, err = newTaskID(); err != nil {
			return nil, err
		}
		if _, clash := r.tasks[id]; !clash {
			break
		}
	}

	now := time.Now()
	task := &mcpTask{
		id:             id,
		ttlMs:          ttlMs,
		pollIntervalMs: pollIntervalMs,
		createdAt:      now,
		updatedAt:      now,
		status:         taskStatusWorking,
		inputReqs:      inputRequests,
		inputResponses: map[string]json.RawMessage{},
		work:           work,
	}
	if len(inputRequests) > 0 {
		task.status = taskStatusInputRequired
	}

	r.evictLocked()
	r.tasks[id] = task
	return task, nil
}

// get returns the live task for id, dropping expired records on the way — the lazy sweep. An
// expired task is not-found, which the specification names as compliant behavior; expired records
// are removed rather than kept as tombstones, so expiry and unknown are indistinguishable to the
// caller and to the error message.
func (r *taskRegistry) get(id string) (*mcpTask, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweepLocked(time.Now())
	task, ok := r.tasks[id]
	return task, ok
}

// update applies inputResponses to the task and launches its work when this was the last response
// it needed. It reports whether the taskId resolved; responses for unknown or already-satisfied
// keys are ignored, as the specification directs.
func (r *taskRegistry) update(id string, responses map[string]json.RawMessage) bool {
	task, ok := r.get(id)
	if !ok {
		return false
	}
	if task.submitInputs(responses) {
		r.launch(task)
	}
	return true
}

// launch runs the task's work on its own goroutine and records the outcome. One goroutine per
// task, ending when the work ends: nothing here outlives its task, and wg lets that be observed.
func (r *taskRegistry) launch(task *mcpTask) {
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer func() {
			// A panicking tool would otherwise leave the task "working" until its TTL sweeps it
			// away, with the client polling a status that will never change. The failure it gets
			// instead is one it can act on.
			if p := recover(); p != nil {
				task.finish(nil, &JSONRPCError{Code: errCodeInternal, Message: fmt.Sprintf("Task failed: %v", p)})
			}
		}()
		if task.terminal() {
			return
		}
		result, rpcErr := task.work(task.collectedInputs())
		task.finish(result, rpcErr)
	}()
}

// sweepLocked drops tasks past their TTL. Called on every registry access, so an abandoned task
// costs one map entry until the next call rather than a goroutine or a timer.
func (r *taskRegistry) sweepLocked(now time.Time) {
	for id, task := range r.tasks {
		if task.expired(now) {
			delete(r.tasks, id)
		}
	}
}

// evictLocked keeps the registry at its cap: oldest finished tasks go first, and only when none
// has finished is a running task evicted. Its work then completes into a detached record, which
// is unreachable by id and so cannot surprise anyone.
func (r *taskRegistry) evictLocked() {
	if len(r.tasks) < maxTasksInRegistry {
		return
	}
	var victim *mcpTask
	var victimAt time.Time
	for _, task := range r.tasks {
		if !task.terminal() {
			continue
		}
		if victim == nil || task.createdAt.Before(victimAt) {
			victim, victimAt = task, task.createdAt
		}
	}
	if victim == nil {
		for _, task := range r.tasks {
			if victim == nil || task.createdAt.Before(victimAt) {
				victim, victimAt = task, task.createdAt
			}
		}
	}
	if victim != nil {
		delete(r.tasks, victim.id)
	}
}

// expired reports whether the task is past its TTL. A non-positive TTL is the schema's null: the
// task is kept until the cap evicts it.
func (t *mcpTask) expired(now time.Time) bool {
	if t.ttlMs <= 0 {
		return false
	}
	return now.After(t.createdAt.Add(time.Duration(t.ttlMs) * time.Millisecond))
}

// terminal reports whether the task has reached a status it will never leave.
func (t *mcpTask) terminal() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return isTerminalTaskStatus(t.status)
}

// snapshot renders the task for the wire: the common Task fields plus whatever the current status
// requires — inputRequests while input_required, result once completed, error once failed. The
// same rendering serves CreateTaskResult (which adds resultType "task") and tasks/get (which
// wraps it in the complete envelope).
func (t *mcpTask) snapshot() map[string]interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()

	out := map[string]interface{}{
		"taskId":        t.id,
		"status":        t.status,
		"createdAt":     t.createdAt.Format(time.RFC3339),
		"lastUpdatedAt": t.updatedAt.Format(time.RFC3339),
	}
	if t.ttlMs > 0 {
		out["ttlMs"] = t.ttlMs
	} else {
		out["ttlMs"] = nil
	}
	if t.pollIntervalMs > 0 {
		out["pollIntervalMs"] = t.pollIntervalMs
	}
	if t.statusMessage != "" {
		out["statusMessage"] = t.statusMessage
	}

	switch t.status {
	case taskStatusInputRequired:
		requests := make(map[string]interface{}, len(t.inputReqs))
		for key, raw := range t.inputReqs {
			var decoded interface{}
			if json.Unmarshal(raw, &decoded) == nil {
				requests[key] = decoded
			}
		}
		out["inputRequests"] = requests
	case taskStatusCompleted:
		var decoded interface{}
		if json.Unmarshal(t.result, &decoded) == nil {
			out["result"] = decoded
		}
	case taskStatusFailed:
		out["error"] = t.taskErr
	}
	return out
}

// finish records the work's outcome. A task already in a terminal status keeps the status it
// reached: cancellation is cooperative, and a result arriving after the client cancelled is
// discarded rather than resurrecting the task.
func (t *mcpTask) finish(result interface{}, rpcErr *JSONRPCError) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if isTerminalTaskStatus(t.status) {
		return
	}
	t.updatedAt = time.Now()

	if rpcErr != nil {
		t.status = taskStatusFailed
		t.taskErr = rpcErr
		t.statusMessage = rpcErr.Message
		return
	}
	// The result is pre-marshalled so tasks/get can serve the exact payload the synchronous call
	// would have returned, and so a work value that cannot be encoded fails the task honestly
	// instead of poisoning every later poll.
	encoded, err := json.Marshal(result)
	if err != nil {
		t.status = taskStatusFailed
		t.taskErr = &JSONRPCError{Code: errCodeInternal, Message: "Task result could not be encoded: " + err.Error()}
		return
	}
	t.status = taskStatusCompleted
	t.result = encoded
}

// cancel marks a non-terminal task cancelled, which is v1's cooperative semantics: the
// acknowledgement and the cancelled status are immediate, and the work still running is discarded
// when it finishes — the audit is not interrupted mid-scan, and a task that already reached a
// terminal status stays as it is, since terminal states never change.
func (t *mcpTask) cancel() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if isTerminalTaskStatus(t.status) {
		return
	}
	t.status = taskStatusCancelled
	t.statusMessage = "Cancelled at the client's request."
	t.updatedAt = time.Now()
}

// submitInputs records client responses against the task's outstanding inputRequests and reports
// whether the task's work may start now: only an input_required task whose every outstanding key
// has been answered transitions, and only once. Responses for keys that were never issued or are
// already satisfied are ignored.
func (t *mcpTask) submitInputs(responses map[string]json.RawMessage) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.status != taskStatusInputRequired || t.started {
		return false
	}
	for key, response := range responses {
		if _, outstanding := t.inputReqs[key]; !outstanding {
			continue
		}
		delete(t.inputReqs, key)
		t.inputResponses[key] = response
	}
	if len(t.inputReqs) > 0 {
		return false
	}
	t.started = true
	t.status = taskStatusWorking
	t.statusMessage = ""
	t.updatedAt = time.Now()
	return true
}

// collectedInputs copies the responses gathered so far for the work to consume.
func (t *mcpTask) collectedInputs() map[string]json.RawMessage {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make(map[string]json.RawMessage, len(t.inputResponses))
	for key, response := range t.inputResponses {
		out[key] = response
	}
	return out
}

// clientDeclaresExtension reports whether this request's clientCapabilities declared the named
// extension. The tasks extension's settings object is empty ({}); a settings value that is not a
// JSON object is not a usable declaration, and the request falls back to core behavior — the
// leniency the extensions framework documents.
func (env paramsEnvelope) clientDeclaresExtension(id string) bool {
	settings, ok := env.clientExtensions()[id]
	if !ok {
		return false
	}
	var object map[string]interface{}
	// A null settings value decodes without error into a nil map, but it is not a declaration:
	// the extension defines an empty settings object, and an empty object decodes to a non-nil
	// empty map. Anything else — a string, a number, null — falls back to core behavior.
	if json.Unmarshal(settings, &object) != nil || object == nil {
		return false
	}
	return true
}

// taskWorkFor returns the work a task for tool would run, with the task's TTL and suggested poll
// interval, or nil work when the tool is not taskable. Per-tool pacing and closures live with the
// tools themselves (see mcp_tools_health.go); this is the dispatcher's lookup table, and v1 has
// exactly one taskable tool.
func taskWorkFor(tool string, params json.RawMessage, srv *Server, req *JSONRPCRequest, env paramsEnvelope) (taskWork, int, int) {
	switch tool {
	case "wiki_health":
		return wikiHealthTaskWork(params, srv, req, env), wikiHealthTaskTTLms, wikiHealthTaskPollMs
	}
	return nil, 0, 0
}

// routeTasksExtension claims the tasks extension's share of the modern dispatcher: the three
// tasks/* methods, and a tools/call for a taskable tool from a client that declared the
// extension. handled is false for everything else, which the caller dispatches normally.
//
// It runs inside dispatchModern, after the era's metadata and header validation, so the standard
// modern header contract applies to tasks/* unchanged: Mcp-Protocol-Version and Mcp-Method are
// required and checked, and Mcp-Name is not — the extension's methods carry no name or URI, so
// methodsWithNameHeader deliberately does not list them.
func (srv *Server) routeTasksExtension(req *JSONRPCRequest, env paramsEnvelope) (result interface{}, rpcErr *JSONRPCError, handled bool) {
	switch req.Method {
	case "tasks/get", "tasks/update", "tasks/cancel":
		// The declaration gates the methods themselves, not only task creation: a client that
		// never opted into the extension is told so with -32021 naming the capability, rather
		// than served a task protocol it did not ask for. The gate runs before the taskId is
		// resolved, so a real id does not slip a non-declaring client past it.
		if !env.clientDeclaresExtension(extensionTasks) {
			return nil, missingTasksCapability(), true
		}
		payload, rpcErr := srv.handleTasksMethod(req.Method, env.Raw)
		if rpcErr != nil {
			return nil, rpcErr, true
		}
		// The envelope every modern result carries: resultType "complete" and the server's
		// identity in _meta. The task's own fields are inlined by the payload, per the
		// specification's DetailedTask shape.
		return srv.completeResult(req.Method, payload), nil, true

	case "tools/call":
		return srv.maybeTaskToolCall(req, env)
	}
	return nil, nil, false
}

// maybeTaskToolCall starts a task for a taskable tools/call when the client declared the
// extension, and reports handled=false otherwise — the request then runs synchronously, exactly
// as it would without the extension. Creation is gated on the declaration because the
// specification forbids returning a CreateTaskResult to a client that did not ask for one.
func (srv *Server) maybeTaskToolCall(req *JSONRPCRequest, env paramsEnvelope) (interface{}, *JSONRPCError, bool) {
	if !env.clientDeclaresExtension(extensionTasks) {
		return nil, nil, false
	}
	var call struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(env.Raw, &call) != nil {
		// Malformed params are the synchronous path's problem to report, identically for
		// taskable and non-taskable tools.
		return nil, nil, false
	}
	work, ttlMs, pollMs := taskWorkFor(call.Name, req.Params, srv, req, env)
	if work == nil {
		return nil, nil, false
	}

	task, err := srv.tasks.create(ttlMs, pollMs, nil, work)
	if err != nil {
		return nil, &JSONRPCError{Code: errCodeInternal, Message: "Could not create task: " + err.Error()}, true
	}
	// Snapshot the newly created record before launching its goroutine: otherwise fast-completing
	// or fast-failing work can finish before snapshot runs and leak status "completed"/"failed"
	// (and an inline result/error) into CreateTaskResult. The record is already in the registry,
	// so any subsequent tasks/get resolves it immediately.
	result := task.snapshot()
	result["resultType"] = "task"
	result["_meta"] = map[string]interface{}{metaServerInfo: srv.implementation()}

	srv.tasks.launch(task)
	return result, nil, true
}

// handleTasksMethod serves the three methods the extension introduces. Every failure to address a
// task is -32602, the code the specification names for an invalid or nonexistent taskId.
func (srv *Server) handleTasksMethod(method string, params json.RawMessage) (interface{}, *JSONRPCError) {
	var p struct {
		TaskID         string                     `json:"taskId"`
		InputResponses map[string]json.RawMessage `json:"inputResponses"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, invalidTaskParams(method, "taskId")
	}
	if p.TaskID == "" {
		return nil, invalidTaskParams(method, "taskId")
	}
	if method == "tasks/update" && p.InputResponses == nil {
		// Required by the schema; an explicit {} is valid and acks, a missing or null member
		// does not.
		return nil, invalidTaskParams(method, "inputResponses")
	}

	switch method {
	case "tasks/get":
		task, ok := srv.tasks.get(p.TaskID)
		if !ok {
			return nil, taskNotFoundError(p.TaskID)
		}
		return task.snapshot(), nil

	case "tasks/update":
		if !srv.tasks.update(p.TaskID, p.InputResponses) {
			return nil, taskNotFoundError(p.TaskID)
		}
		return nil, nil // empty acknowledgement

	case "tasks/cancel":
		task, ok := srv.tasks.get(p.TaskID)
		if !ok {
			return nil, taskNotFoundError(p.TaskID)
		}
		task.cancel()
		return nil, nil // empty acknowledgement
	}
	return nil, &JSONRPCError{Code: errCodeMethodNotFound, Message: fmt.Sprintf("Method not found: %s", method)}
}

// invalidTaskParams reports a missing or malformed params member.
func invalidTaskParams(method, member string) *JSONRPCError {
	return &JSONRPCError{
		Code:    errCodeInvalidParams,
		Message: fmt.Sprintf("Invalid params for %s: missing required member %q", method, member),
	}
}

// missingTasksCapability is the error the specification names for a client issuing a tasks/*
// method without declaring the extension: -32021, with the required capability spelled out in
// data.requiredCapabilities so the client knows exactly what to add.
func missingTasksCapability() *JSONRPCError {
	return &JSONRPCError{
		Code:    errCodeMissingClientCapability,
		Message: "Missing required client capability",
		Data: map[string]interface{}{
			"requiredCapabilities": map[string]interface{}{
				"extensions": map[string]interface{}{extensionTasks: map[string]interface{}{}},
			},
		},
	}
}

// taskNotFoundError is the error the specification names for a taskId that does not resolve:
// -32602, with example messages "Failed to retrieve task: Task not found" and "Task has expired".
// Expired tasks are swept away rather than kept as tombstones, so expiry and unknown are
// indistinguishable here and one message covers both.
func taskNotFoundError(id string) *JSONRPCError {
	return &JSONRPCError{
		Code:    errCodeInvalidParams,
		Message: fmt.Sprintf("Failed to retrieve task: Task not found (%s)", id),
	}
}
