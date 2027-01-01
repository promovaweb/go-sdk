package tasks_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// newTestClient creates a Google Tasks client backed by a local composiotest server.
func newTestClient(t *testing.T, handler http.HandlerFunc) *tasks.Client {
	t.Helper()
	srv := composiotest.NewServer(t)
	srv.Handle("/api/v3.1/tools/execute/", handler)
	base := srv.Client()
	c, err := tasks.NewClient(base)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	return c
}

// writeExecOK writes a successful Composio tool execution JSON response.
func writeExecOK(w http.ResponseWriter, logID string, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"successful": true,
		"log_id":     logID,
		"data":       data,
	})
}

// writeExecErr writes a failed Composio tool execution JSON response.
func writeExecErr(w http.ResponseWriter, logID, msg string, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"successful": false,
		"log_id":     logID,
		"error":      msg,
		"data":       data,
	})
}

// TestNewClientAndOptions verifies client construction and option validation.
func TestNewClientAndOptions(t *testing.T) {
	t.Parallel()

	if tasks.Version == "" {
		t.Fatal("Version must not be empty")
	}

	if _, err := tasks.NewClient(nil); err == nil {
		t.Fatal("expected error for nil base client")
	}

	srv := composiotest.NewServer(t)
	base := srv.Client()

	if _, err := tasks.NewClient(base, nil); err == nil {
		t.Fatal("expected error for nil option")
	}
	if _, err := tasks.NewClient(base, tasks.WithVersion("  ")); err == nil {
		t.Fatal("expected error for empty version")
	}
	if _, err := tasks.NewClient(base, tasks.WithConnectedAccountID("  ")); err == nil {
		t.Fatal("expected error for empty connected account id")
	}
	if _, err := tasks.NewClient(base, tasks.WithUserID("  ")); err == nil {
		t.Fatal("expected error for empty user id")
	}

	c, err := tasks.NewClient(
		base,
		tasks.WithVersion("20261116_01"),
		tasks.WithConnectedAccountID("ca_123"),
		tasks.WithUserID("user_123"),
	)
	if err != nil {
		t.Fatalf("NewClient with options failed: %v", err)
	}
	if c.Version() != "20261116_01" {
		t.Fatalf("Version() = %q, want 20261116_01", c.Version())
	}
}

// TestNewClientFromEnv verifies environment-based client construction and overrides.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := tasks.NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is missing")
	}

	t.Setenv("COMPOSIO_API_KEY", "test-api-key")
	t.Setenv("COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID", "ca_env")
	t.Setenv("COMPOSIO_GOOGLETASKS_USER_ID", "user_env")
	t.Setenv("COMPOSIO_GOOGLETASKS_VERSION", "20261116_99")

	c, err := tasks.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv failed: %v", err)
	}
	if c.Version() != "20261116_99" {
		t.Fatalf("Version() = %q, want 20261116_99", c.Version())
	}

	cOverride, err := tasks.NewClientFromEnv(tasks.WithVersion("20261116_00"))
	if err != nil {
		t.Fatalf("NewClientFromEnv with override failed: %v", err)
	}
	if cOverride.Version() != "20261116_00" {
		t.Fatalf("override Version() = %q, want 20261116_00", cOverride.Version())
	}
}

// TestToolResultDecode verifies JSON object, quoted JSON, and plain string decoding.
func TestToolResultDecode(t *testing.T) {
	t.Parallel()

	var dst map[string]string
	if err := (tasks.ToolResult{}).Decode(&dst); err == nil {
		t.Fatal("expected error decoding empty ToolResult")
	}

	r := tasks.ToolResult{Data: json.RawMessage(`{"id":"t1"}`)}
	if err := r.Decode(&dst); err != nil || dst["id"] != "t1" {
		t.Fatalf("Decode object = %v, %v", dst, err)
	}

	// JSON serialized inside a JSON string.
	rStr := tasks.ToolResult{Data: json.RawMessage(`"{\"id\":\"t2\"}"`)}
	dst = nil
	if err := rStr.Decode(&dst); err != nil || dst["id"] != "t2" {
		t.Fatalf("Decode quoted JSON = %v, %v", dst, err)
	}

	// Plain non-JSON string stays as quoted string.
	var s string
	rPlain := tasks.ToolResult{Data: json.RawMessage(`"plain"`)}
	if err := rPlain.Decode(&s); err != nil || s != "plain" {
		t.Fatalf("Decode plain string = %q, %v", s, err)
	}
}

// TestProviderErrorAndClassification verifies ProviderError formatting and error classification.
func TestProviderErrorAndClassification(t *testing.T) {
	t.Parallel()

	// Nil receiver / nil Err Unwrap.
	var nilPE *tasks.ProviderError
	if nilPE.Unwrap() != nil {
		t.Fatal("nil ProviderError.Unwrap must be nil")
	}
	emptyPE := &tasks.ProviderError{}
	if emptyPE.Unwrap() != nil {
		t.Fatal("empty ProviderError.Unwrap must be nil")
	}
	if !errors.Is(emptyPE, tasks.ErrProviderAPI) || !errors.Is(emptyPE, composio.ErrProviderError) {
		t.Fatal("ProviderError.Is failed")
	}
	if got := emptyPE.Error(); got != "tasks: tool failed [tasks]" {
		t.Fatalf("empty ProviderError.Error() = %q", got)
	}

	// Status-only formatting, whitespace/control sanitization, and truncation.
	longMsg := strings.Repeat("a", 600) + "\n\t\x00tail"
	pe := &tasks.ProviderError{
		ToolSlug: "GOOGLETASKS_LIST_TASKS",
		Status:   429,
		Message:  longMsg,
		LogID:    "log_" + strings.Repeat("9", 100),
		Err:      &composio.ToolExecutionError{ToolSlug: "GOOGLETASKS_LIST_TASKS"},
	}
	if !errors.Is(pe.Unwrap(), pe.Err) {
		t.Fatal("ProviderError.Unwrap did not return underlying error")
	}
	errStr := pe.Error()
	if len(errStr) > 512 {
		t.Fatalf("ProviderError.Error() exceeded 512 bytes: %d", len(errStr))
	}
	if strings.ContainsAny(errStr, "\n\r\t\x00") {
		t.Fatalf("ProviderError.Error() contains control chars: %q", errStr)
	}

	// Multi-byte UTF-8 truncation boundary (odd prefix forces cut mid-rune).
	for _, prefix := range []string{"", "a"} {
		utf8PE := &tasks.ProviderError{
			ToolSlug: "GOOGLETASKS_GET_TASK",
			Code:     "RATE_LIMIT",
			Message:  prefix + strings.Repeat("é", 300),
			LogID:    "log_1",
		}
		if len(utf8PE.Error()) > 512 {
			t.Fatalf("UTF-8 truncated error exceeded 512 bytes")
		}
	}

	// Short message with spaces and code.
	shortPE := &tasks.ProviderError{
		ToolSlug: "GOOGLETASKS_GET_TASK",
		Code:     "NOT_FOUND",
		Message:  "task   not\tfound",
		LogID:    "log_short",
	}
	if got := shortPE.Error(); got != "tasks: GOOGLETASKS_GET_TASK failed [tasks NOT_FOUND]: task not found (log_id=log_short)" {
		t.Fatalf("shortPE.Error() = %q", got)
	}

	// Composio platform error stays *composio.ToolExecutionError (not ProviderError).
	cPlatform := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_plat", "connected account not active", nil)
	})
	tr, _, err := cPlatform.ListTaskLists(context.Background(), tasks.ListTaskListsParams{})
	if err == nil {
		t.Fatal("expected platform error")
	}
	if errors.Is(err, tasks.ErrProviderAPI) {
		t.Fatalf("platform error must not match ErrProviderAPI: %v", err)
	}
	if tr.LogID != "log_plat" {
		t.Fatalf("expected LogID on error, got %q", tr.LogID)
	}

	// Non-provider generic execution error stays *composio.ToolExecutionError.
	cGeneric := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_gen", "unexpected internal glitch", map[string]any{"code": nil})
	})
	if _, _, genErr := cGeneric.ListTaskLists(context.Background(), tasks.ListTaskListsParams{}); genErr == nil || errors.Is(genErr, tasks.ErrProviderAPI) {
		t.Fatalf("generic error classification unexpected: %v", genErr)
	}

	// Upstream provider error with nested error.code and error.status.
	cNested := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_nested", "Quota Exhausted", map[string]any{
			"error": map[string]any{
				"code":   429,
				"status": "RESOURCE_EXHAUSTED",
			},
		})
	})
	tr, _, err = cNested.ListTaskLists(context.Background(), tasks.ListTaskListsParams{})
	if !errors.Is(err, tasks.ErrProviderAPI) || !errors.Is(err, composio.ErrProviderError) {
		t.Fatalf("expected ProviderError, got %v", err)
	}
	var gotPE *tasks.ProviderError
	if !errors.As(err, &gotPE) || gotPE.Status != 429 || gotPE.Code != "429" {
		t.Fatalf("unexpected ProviderError fields: %+v", gotPE)
	}
	if tr.LogID != "log_nested" || len(tr.Data) == 0 {
		t.Fatalf("expected LogID and Data preserved on provider error")
	}

	// Upstream provider error with status_code and error.status string only.
	cStatusCode := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_sc", "forbidden", map[string]any{
			"status_code": 403,
			"error": map[string]any{
				"status": "PERMISSION_DENIED",
			},
		})
	})
	if _, _, err := cStatusCode.ListTaskLists(context.Background(), tasks.ListTaskListsParams{}); !errors.Is(err, tasks.ErrProviderAPI) {
		t.Fatalf("expected ProviderError for status_code 403, got %v", err)
	}

	// Upstream provider error with string code.
	cStrCode := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_str", "not found", map[string]any{
			"code": "NOT_FOUND",
		})
	})
	if _, _, err := cStrCode.ListTaskLists(context.Background(), tasks.ListTaskListsParams{}); !errors.Is(err, tasks.ErrProviderAPI) {
		t.Fatalf("expected ProviderError for string code, got %v", err)
	}

	// HTTP-level error (non-ToolExecutionError) passes through untouched.
	cHTTP := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"bad key"}`))
	})
	if _, _, err := cHTTP.ListTaskLists(context.Background(), tasks.ListTaskListsParams{}); err == nil || errors.Is(err, tasks.ErrProviderAPI) {
		t.Fatalf("HTTP 401 should not be ProviderError, got %v", err)
	}
}

// TestAllGeneratedToolsAndValidation exercises all 18 generated toolkit methods and required checks.
func TestAllGeneratedToolsAndValidation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var calledSlugs []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) >= 2 {
			calledSlugs = append(calledSlugs, parts[len(parts)-2])
		}
		writeExecOK(w, "log_tool", map[string]any{"ok": true})
	})

	// 1. BatchExecute
	if _, _, err := c.BatchExecute(ctx, tasks.BatchExecuteParams{}); err == nil {
		t.Fatal("BatchExecute should require requests")
	}
	if _, _, err := c.BatchExecute(ctx, tasks.BatchExecuteParams{Requests: []json.RawMessage{json.RawMessage(`{"op":"insert"}`)}}); err != nil {
		t.Fatalf("BatchExecute failed: %v", err)
	}
	// Invalid json.RawMessage triggers json.Marshal error in execute().
	if _, _, err := c.BatchExecute(ctx, tasks.BatchExecuteParams{Requests: []json.RawMessage{json.RawMessage(`{invalid`)}}); err == nil {
		t.Fatal("BatchExecute with invalid JSON raw message should fail to marshal")
	}

	// 2. BulkInsertTasks (Deprecated)
	if _, _, err := c.BulkInsertTasks(ctx, tasks.BulkInsertTasksParams{}); err == nil {
		t.Fatal("BulkInsertTasks should require tasks")
	}
	if _, _, err := c.BulkInsertTasks(ctx, tasks.BulkInsertTasksParams{Tasks: []json.RawMessage{json.RawMessage(`{"title":"a"}`)}}); err == nil {
		t.Fatal("BulkInsertTasks should require tasklist_id")
	}
	if _, _, err := c.BulkInsertTasks(ctx, tasks.BulkInsertTasksParams{Tasks: []json.RawMessage{json.RawMessage(`{"title":"a"}`)}, TasklistID: "l1"}); err != nil {
		t.Fatalf("BulkInsertTasks failed: %v", err)
	}

	// 3. ClearTasks
	if _, _, err := c.ClearTasks(ctx, tasks.ClearTasksParams{}); err == nil {
		t.Fatal("ClearTasks should require tasklist")
	}
	if _, _, err := c.ClearTasks(ctx, tasks.ClearTasksParams{Tasklist: "@default"}); err != nil {
		t.Fatalf("ClearTasks failed: %v", err)
	}

	// 4. CreateTaskList
	if _, _, err := c.CreateTaskList(ctx, tasks.CreateTaskListParams{}); err == nil {
		t.Fatal("CreateTaskList should require tasklist_title")
	}
	if _, _, err := c.CreateTaskList(ctx, tasks.CreateTaskListParams{TasklistTitle: "Work"}); err != nil {
		t.Fatalf("CreateTaskList failed: %v", err)
	}

	// 5. DeleteTask
	if _, _, err := c.DeleteTask(ctx, tasks.DeleteTaskParams{}); err == nil {
		t.Fatal("DeleteTask should require task_id")
	}
	if _, _, err := c.DeleteTask(ctx, tasks.DeleteTaskParams{TaskID: "t1"}); err == nil {
		t.Fatal("DeleteTask should require tasklist_id")
	}
	if _, _, err := c.DeleteTask(ctx, tasks.DeleteTaskParams{TaskID: "t1", TasklistID: "@default"}); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}

	// 6. DeleteTaskList
	if _, _, err := c.DeleteTaskList(ctx, tasks.DeleteTaskListParams{}); err == nil {
		t.Fatal("DeleteTaskList should require tasklist_id")
	}
	if _, _, err := c.DeleteTaskList(ctx, tasks.DeleteTaskListParams{TasklistID: "l1"}); err != nil {
		t.Fatalf("DeleteTaskList failed: %v", err)
	}

	// 7. GetTask
	if _, _, err := c.GetTask(ctx, tasks.GetTaskParams{}); err == nil {
		t.Fatal("GetTask should require task_id")
	}
	if _, _, err := c.GetTask(ctx, tasks.GetTaskParams{TaskID: "t1"}); err == nil {
		t.Fatal("GetTask should require tasklist_id")
	}
	if _, _, err := c.GetTask(ctx, tasks.GetTaskParams{TaskID: "t1", TasklistID: "@default"}); err != nil {
		t.Fatalf("GetTask failed: %v", err)
	}

	// 8. GetTaskList
	if _, _, err := c.GetTaskList(ctx, tasks.GetTaskListParams{}); err == nil {
		t.Fatal("GetTaskList should require tasklist_id")
	}
	if _, _, err := c.GetTaskList(ctx, tasks.GetTaskListParams{TasklistID: "l1"}); err != nil {
		t.Fatalf("GetTaskList failed: %v", err)
	}

	// 9. InsertTask
	if _, _, err := c.InsertTask(ctx, tasks.InsertTaskParams{}); err == nil {
		t.Fatal("InsertTask should require title")
	}
	if _, _, err := c.InsertTask(ctx, tasks.InsertTaskParams{Title: "A"}); err == nil {
		t.Fatal("InsertTask should require tasklist_id")
	}
	if _, _, err := c.InsertTask(ctx, tasks.InsertTaskParams{Title: "A", TasklistID: "@default"}); err != nil {
		t.Fatalf("InsertTask failed: %v", err)
	}

	// 10. ListAllTasks
	if _, _, err := c.ListAllTasks(ctx, tasks.ListAllTasksParams{}); err != nil {
		t.Fatalf("ListAllTasks failed: %v", err)
	}

	// 11. ListTaskLists
	if _, _, err := c.ListTaskLists(ctx, tasks.ListTaskListsParams{}); err != nil {
		t.Fatalf("ListTaskLists failed: %v", err)
	}

	// 12. ListTasks
	if _, _, err := c.ListTasks(ctx, tasks.ListTasksParams{}); err == nil {
		t.Fatal("ListTasks should require tasklist_id")
	}
	if _, _, err := c.ListTasks(ctx, tasks.ListTasksParams{TasklistID: "@default"}); err != nil {
		t.Fatalf("ListTasks failed: %v", err)
	}

	// 13. MoveTask
	if _, _, err := c.MoveTask(ctx, tasks.MoveTaskParams{}); err == nil {
		t.Fatal("MoveTask should require task")
	}
	if _, _, err := c.MoveTask(ctx, tasks.MoveTaskParams{Task: "t1"}); err == nil {
		t.Fatal("MoveTask should require tasklist")
	}
	if _, _, err := c.MoveTask(ctx, tasks.MoveTaskParams{Task: "t1", Tasklist: "l1", DestinationTasklist: "l2"}); err != nil {
		t.Fatalf("MoveTask failed: %v", err)
	}

	// 14. EditTask
	if _, _, err := c.EditTask(ctx, tasks.EditTaskParams{}); err == nil {
		t.Fatal("EditTask should require task_id")
	}
	if _, _, err := c.EditTask(ctx, tasks.EditTaskParams{TaskID: "t1"}); err == nil {
		t.Fatal("EditTask should require tasklist_id")
	}
	if _, _, err := c.EditTask(ctx, tasks.EditTaskParams{TaskID: "t1", TasklistID: "@default", Status: "completed"}); err != nil {
		t.Fatalf("EditTask failed: %v", err)
	}

	// 15. EditTaskList
	if _, _, err := c.EditTaskList(ctx, tasks.EditTaskListParams{}); err == nil {
		t.Fatal("EditTaskList should require tasklist_id")
	}
	if _, _, err := c.EditTaskList(ctx, tasks.EditTaskListParams{TasklistID: "l1", UpdatedTitle: "New"}); err != nil {
		t.Fatalf("EditTaskList failed: %v", err)
	}

	// 16. UpdateTask (Deprecated)
	if _, _, err := c.UpdateTask(ctx, tasks.UpdateTaskParams{}); err == nil {
		t.Fatal("UpdateTask should require task_id")
	}
	if _, _, err := c.UpdateTask(ctx, tasks.UpdateTaskParams{TaskID: "t1"}); err == nil {
		t.Fatal("UpdateTask should require tasklist_id")
	}
	if _, _, err := c.UpdateTask(ctx, tasks.UpdateTaskParams{TaskID: "t1", TasklistID: "@default"}); err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}

	// 17. UpdateTaskFull
	if _, _, err := c.UpdateTaskFull(ctx, tasks.UpdateTaskFullParams{}); err == nil {
		t.Fatal("UpdateTaskFull should require id")
	}
	if _, _, err := c.UpdateTaskFull(ctx, tasks.UpdateTaskFullParams{ID: "t1"}); err == nil {
		t.Fatal("UpdateTaskFull should require title")
	}
	if _, _, err := c.UpdateTaskFull(ctx, tasks.UpdateTaskFullParams{ID: "t1", Title: "T"}); err == nil {
		t.Fatal("UpdateTaskFull should require task_id")
	}
	if _, _, err := c.UpdateTaskFull(ctx, tasks.UpdateTaskFullParams{ID: "t1", Title: "T", TaskID: "t1"}); err == nil {
		t.Fatal("UpdateTaskFull should require tasklist_id")
	}
	if _, _, err := c.UpdateTaskFull(ctx, tasks.UpdateTaskFullParams{ID: "t1", Title: "T", TaskID: "t1", TasklistID: "@default"}); err != nil {
		t.Fatalf("UpdateTaskFull failed: %v", err)
	}

	// 18. UpdateTaskList
	if _, _, err := c.UpdateTaskList(ctx, tasks.UpdateTaskListParams{}); err == nil {
		t.Fatal("UpdateTaskList should require title")
	}
	if _, _, err := c.UpdateTaskList(ctx, tasks.UpdateTaskListParams{Title: "L"}); err == nil {
		t.Fatal("UpdateTaskList should require tasklist_id")
	}
	if _, _, err := c.UpdateTaskList(ctx, tasks.UpdateTaskListParams{Title: "L", TasklistID: "l1"}); err != nil {
		t.Fatalf("UpdateTaskList failed: %v", err)
	}

	if len(calledSlugs) != 18 {
		t.Fatalf("expected 18 tool calls, got %d", len(calledSlugs))
	}
}
