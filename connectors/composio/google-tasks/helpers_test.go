package tasks_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// decodeRequestArgs extracts the arguments map from a Composio execute request body.
func decodeRequestArgs(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	var body struct {
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	return body.Arguments
}

// TestCreateTaskAndSubtasks verifies task and subtask creation with verbatim user text and date-only due dates.
func TestCreateTaskAndSubtasks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Preserves user title and notes verbatim without TrimSpace, and sends date-only due.
	var received []map[string]any
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		args := decodeRequestArgs(t, r)
		received = append(received, args)
		n := calls.Add(1)
		switch n {
		case 1:
			writeExecOK(w, "log_parent", map[string]any{
				"response_data": map[string]any{
					"id":     "t_parent",
					"title":  args["title"],
					"notes":  args["notes"],
					"due":    "2027-01-15T00:00:00.000Z",
					"status": "needsAction",
				},
			})
		case 2:
			writeExecOK(w, "log_sub1", map[string]any{
				"id":     "t_sub1",
				"title":  args["title"],
				"parent": args["task_parent"],
				"status": "needsAction",
			})
		default:
			writeExecOK(w, "log_sub2", map[string]any{
				"id":     "t_sub2",
				"title":  args["title"],
				"parent": args["task_parent"],
				"status": "needsAction",
			})
		}
	})

	due := tasks.Date{Year: 2027, Month: time.January, Day: 15}
	subDue := tasks.Date{Year: 2027, Month: time.January, Day: 14}
	res, err := c.CreateTask(ctx, tasks.CreateTaskRequest{
		Title: "  Launch checklist  ",
		Notes: "\n  keep leading and trailing whitespace  \n",
		Due:   &due,
		Subtasks: []tasks.SubtaskInput{
			{Title: " Step 1 ", Notes: "  note 1  ", Due: &subDue},
			{Title: "Step 2"},
		},
	})
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if res.Task.ID != "t_parent" || res.Task.Title != "  Launch checklist  " {
		t.Fatalf("parent task mismatch: %+v", res.Task)
	}
	if res.Task.Notes != "\n  keep leading and trailing whitespace  \n" {
		t.Fatalf("parent notes were altered: %q", res.Task.Notes)
	}
	if res.Task.Due == nil || res.Task.Due.String() != "2027-01-15" {
		t.Fatalf("parent due = %v, want 2027-01-15", res.Task.Due)
	}
	if res.Task.TaskListID != tasks.DefaultTaskListID {
		t.Fatalf("default TaskListID = %q", res.Task.TaskListID)
	}
	if len(res.Subtasks) != 2 || res.Subtasks[0].ID != "t_sub1" || res.Subtasks[1].ID != "t_sub2" {
		t.Fatalf("unexpected subtasks: %+v", res.Subtasks)
	}
	if len(res.LogIDs) != 3 || res.LogID != "log_sub2" || len(res.Raws) != 3 {
		t.Fatalf("unexpected LogIDs/Raws: logIDs=%v, last=%q, raws=%d", res.LogIDs, res.LogID, len(res.Raws))
	}
	if received[0]["due"] != "2027-01-15T00:00:00Z" {
		t.Fatalf("sent due = %v, want 2027-01-15T00:00:00Z", received[0]["due"])
	}
	if received[1]["task_parent"] != "t_parent" || received[2]["task_previous"] != "t_sub1" {
		t.Fatalf("subtask hierarchy mismatch: %+v %+v", received[1], received[2])
	}
}

// TestCreateTaskValidationAndErrors verifies pre-flight validation, partial subtask errors, and unrecognized payloads.
func TestCreateTaskValidationAndErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var called atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		called.Add(1)
		writeExecOK(w, "log_1", map[string]any{"id": "t1"})
	})

	if _, err := c.CreateTask(ctx, tasks.CreateTaskRequest{Title: "   "}); err == nil {
		t.Fatal("expected error for blank title")
	}
	badDate := tasks.Date{Year: 2027, Month: time.February, Day: 30}
	if _, err := c.CreateTask(ctx, tasks.CreateTaskRequest{Title: "OK", Due: &badDate}); !errors.Is(err, tasks.ErrInvalidDate) {
		t.Fatalf("expected ErrInvalidDate, got %v", err)
	}
	if _, err := c.CreateTask(ctx, tasks.CreateTaskRequest{
		Title:    "OK",
		Subtasks: []tasks.SubtaskInput{{Title: "  "}},
	}); err == nil {
		t.Fatal("expected error for blank subtask title")
	}
	if _, err := c.CreateTask(ctx, tasks.CreateTaskRequest{
		Title:    "OK",
		Subtasks: []tasks.SubtaskInput{{Title: "Sub", Due: &badDate}},
	}); !errors.Is(err, tasks.ErrInvalidDate) {
		t.Fatalf("expected ErrInvalidDate for subtask, got %v", err)
	}
	if called.Load() != 0 {
		t.Fatalf("validation failures must not call API, got %d calls", called.Load())
	}

	// API error preserves LogID and Raw.
	cErr := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_fail", "quota exceeded", map[string]any{"code": 429})
	})
	res, err := cErr.CreateTask(ctx, tasks.CreateTaskRequest{Title: "X"})
	if !errors.Is(err, tasks.ErrProviderAPI) || res.LogID != "log_fail" || len(res.Raw) == 0 {
		t.Fatalf("expected ProviderError with LogID and Raw, got %+v, %v", res, err)
	}

	// Unrecognized response shape.
	cUnrec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecOK(w, "log_unrec", map[string]any{"unexpected": true})
	})
	res, err = cUnrec.CreateTask(ctx, tasks.CreateTaskRequest{Title: "X"})
	if !errors.Is(err, tasks.ErrUnrecognizedResponse) || res.LogID != "log_unrec" {
		t.Fatalf("expected ErrUnrecognizedResponse, got %+v, %v", res, err)
	}

	// Missing id in task response -> ErrTaskResultUncertain.
	cNoID := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecOK(w, "log_noid", map[string]any{"title": "X"})
	})
	res, err = cNoID.CreateTask(ctx, tasks.CreateTaskRequest{Title: "X"})
	if !errors.Is(err, tasks.ErrTaskResultUncertain) || res.LogID != "log_noid" {
		t.Fatalf("expected ErrTaskResultUncertain, got %+v, %v", res, err)
	}

	// Partial failure on subtask 1: API error, decode error, and missing ID.
	for _, mode := range []string{"api_err", "unrec", "no_id"} {
		var step atomic.Int32
		cPartial := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			if step.Add(1) == 1 {
				writeExecOK(w, "log_p", map[string]any{"id": "p1", "title": "Parent"})
				return
			}
			switch mode {
			case "api_err":
				writeExecErr(w, "log_s_err", "forbidden", map[string]any{"status": 403})
			case "unrec":
				writeExecOK(w, "log_s_unrec", map[string]any{"foo": "bar"})
			case "no_id":
				writeExecOK(w, "log_s_noid", map[string]any{"title": "Sub"})
			}
		})
		partRes, partErr := cPartial.CreateTask(ctx, tasks.CreateTaskRequest{
			Title:    "Parent",
			Subtasks: []tasks.SubtaskInput{{Title: "Sub"}},
		})
		if partErr == nil || partRes.Task.ID != "p1" || len(partRes.LogIDs) != 2 {
			t.Fatalf("mode %s: expected partial result with parent and error, got %+v, %v", mode, partRes, partErr)
		}
	}
}

// TestListDueTasksAllListsAndPagination verifies today/overdue classification across all lists and paginated lists.
func TestListDueTasksAllListsAndPagination(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ref := tasks.Date{Year: 2027, Month: time.January, Day: 10}

	// 1. All lists mode (ListAllTasks): verify explicit showCompleted=false, dueMax, showAssigned, list ID/title, and Raws.
	var allArgs map[string]any
	cAll := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		allArgs = decodeRequestArgs(t, r)
		writeExecOK(w, "log_all", map[string]any{
			"is_truncated": true,
			"tasks": []map[string]any{
				{"id": "t_today", "title": "Due today", "due": "2027-01-10T00:00:00.000Z", "status": "needsAction", "tasklist_id": "l1", "tasklist_title": "Inbox"},
				{"id": "t_over", "title": "Overdue", "due": "2027-01-09T00:00:00.000Z", "status": "needsAction", "task_list_id": "l2", "task_list_title": "Work"},
				{"id": "t_future", "title": "Future", "due": "2027-01-11T00:00:00.000Z", "status": "needsAction"},
				{"id": "t_done", "title": "Done", "due": "2027-01-08T00:00:00.000Z", "status": "completed", "completed": "2027-01-08T14:00:00Z"},
				{"id": "t_nodue", "title": "No due", "status": "needsAction"},
				{"id": "t_del", "title": "Deleted", "due": "2027-01-05T00:00:00.000Z", "deleted": true},
			},
		})
	})

	dueRes, err := cAll.ListDueTasks(ctx, tasks.ListDueRequest{
		ReferenceDate:   &ref,
		IncludeAssigned: true,
		MaxTasksTotal:   500,
	})
	if err != nil {
		t.Fatalf("ListDueTasks all lists failed: %v", err)
	}
	if showComp, ok := allArgs["showCompleted"]; !ok || showComp != false {
		t.Fatalf("ListAllTasks must send explicit showCompleted=false, got present=%v val=%v", ok, showComp)
	}
	if allArgs["dueMax"] != "2027-01-10T23:59:59Z" {
		t.Fatalf("ListAllTasks dueMax = %v, want 2027-01-10T23:59:59Z", allArgs["dueMax"])
	}
	if showAss, ok := allArgs["showAssigned"]; !ok || showAss != true {
		t.Fatalf("ListAllTasks must send showAssigned=true when IncludeAssigned is set, got present=%v val=%v", ok, showAss)
	}
	if !dueRes.Truncated || dueRes.PagesRead != 1 || len(dueRes.Raws) != 1 {
		t.Fatalf("unexpected metadata: %+v", dueRes)
	}
	if len(dueRes.Today) != 1 || dueRes.Today[0].ID != "t_today" || dueRes.Today[0].TaskListID != "l1" || dueRes.Today[0].TaskListTitle != "Inbox" {
		t.Fatalf("unexpected Today: %+v", dueRes.Today)
	}
	if len(dueRes.Overdue) != 1 || dueRes.Overdue[0].ID != "t_over" || dueRes.Overdue[0].TaskListID != "l2" || dueRes.Overdue[0].TaskListTitle != "Work" {
		t.Fatalf("unexpected Overdue: %+v", dueRes.Overdue)
	}

	// Default ReferenceDate (nil), invalid ReferenceDate, and rejected unsupported options (never ignored silently).
	if _, nilRefErr := cAll.ListDueTasks(ctx, tasks.ListDueRequest{}); nilRefErr != nil {
		t.Fatalf("ListDueTasks with nil ReferenceDate failed: %v", nilRefErr)
	}
	badRef := tasks.Date{Year: 2027, Month: time.February, Day: 30}
	if _, badRefErr := cAll.ListDueTasks(ctx, tasks.ListDueRequest{ReferenceDate: &badRef}); !errors.Is(badRefErr, tasks.ErrInvalidDate) {
		t.Fatalf("expected ErrInvalidDate, got %v", badRefErr)
	}
	invalidReqs := []tasks.ListDueRequest{
		{MaxPages: -1},
		{PageSize: -1},
		{MaxTasksTotal: -1},
		{MaxPages: 5},
		{PageSize: 20},
		{TaskListID: "l1", IncludeAssigned: true},
		{TaskListID: "l1", MaxTasksTotal: 100},
	}
	for i, badReq := range invalidReqs {
		if _, optErr := cAll.ListDueTasks(ctx, badReq); optErr == nil {
			t.Errorf("invalidReq[%d] (%+v) should be rejected before calling API", i, badReq)
		}
	}

	// 2. Single list pagination (2 pages, then done): verify explicit showCompleted=false, dueMax, and Raws of all pages.
	var pageNum atomic.Int32
	var listArgs []map[string]any
	cPaged := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		listArgs = append(listArgs, decodeRequestArgs(t, r))
		if pageNum.Add(1) == 1 {
			writeExecOK(w, "log_p1", map[string]any{
				"items":         []map[string]any{{"id": "p1", "title": "P1", "due": "2027-01-10T00:00:00Z", "status": "needsAction"}},
				"nextPageToken": "tok2",
			})
			return
		}
		writeExecOK(w, "log_p2", map[string]any{
			"items": []map[string]any{{"id": "p2", "title": "P2", "due": "2027-01-01T00:00:00Z", "status": "needsAction"}},
		})
	})
	pagedRes, err := cPaged.ListDueTasks(ctx, tasks.ListDueRequest{
		TaskListID:    "list_1",
		ReferenceDate: &ref,
		PageSize:      50,
	})
	if err != nil {
		t.Fatalf("paginated ListDueTasks failed: %v", err)
	}
	if pagedRes.PagesRead != 2 || pagedRes.Truncated || len(pagedRes.Today) != 1 || len(pagedRes.Overdue) != 1 || len(pagedRes.Raws) != 2 {
		t.Fatalf("unexpected paged result: %+v", pagedRes)
	}
	for i, args := range listArgs {
		if showComp, ok := args["showCompleted"]; !ok || showComp != false {
			t.Fatalf("page %d: ListTasks must send explicit showCompleted=false, got present=%v val=%v", i, ok, showComp)
		}
		if args["dueMax"] != "2027-01-10T23:59:59Z" {
			t.Fatalf("page %d: ListTasks dueMax = %v, want 2027-01-10T23:59:59Z", i, args["dueMax"])
		}
	}

	// 3. Repeated cursor stops with ErrRepeatedPageToken and preserves already-read tasks.
	cLoop := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecOK(w, "log_loop", map[string]any{
			"items":         []map[string]any{{"id": "l1", "title": "Loop", "due": "2027-01-10", "status": "needsAction"}},
			"nextPageToken": "same_token",
		})
	})
	loopRes, err := cLoop.ListDueTasks(ctx, tasks.ListDueRequest{
		TaskListID:    "list_loop",
		ReferenceDate: &ref,
		MaxPages:      5,
	})
	if !errors.Is(err, tasks.ErrRepeatedPageToken) {
		t.Fatalf("expected ErrRepeatedPageToken, got %v", err)
	}
	if len(loopRes.Today) != 2 || loopRes.PagesRead != 2 {
		t.Fatalf("expected partial results preserved on repeated cursor, got %+v", loopRes)
	}

	// 4. MaxPages cap marks Truncated = true.
	var capStep atomic.Int32
	cCap := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		n := capStep.Add(1)
		writeExecOK(w, "log_cap", map[string]any{
			"items":         []map[string]any{{"id": "c1", "title": "Cap", "due": "2027-01-10", "status": "needsAction"}},
			"nextPageToken": "tok_" + string('a'+n),
		})
	})
	capRes, err := cCap.ListDueTasks(ctx, tasks.ListDueRequest{
		TaskListID:    "list_cap",
		ReferenceDate: &ref,
		MaxPages:      1,
	})
	if err != nil || !capRes.Truncated || capRes.PagesRead != 1 {
		t.Fatalf("expected MaxPages truncation, got %+v, %v", capRes, err)
	}
}

// TestListDueTasksErrorAndShapeCases verifies empty list handling, malformed items, and unrecognized shapes.
func TestListDueTasksErrorAndShapeCases(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ref := tasks.Date{Year: 2027, Month: time.January, Day: 10}

	// API errors in both modes preserve LogIDs and Raw.
	cErr := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_e", "rate limit", map[string]any{"status": 429})
	})
	if r, err := cErr.ListDueTasks(ctx, tasks.ListDueRequest{ReferenceDate: &ref}); !errors.Is(err, tasks.ErrProviderAPI) || len(r.LogIDs) != 1 {
		t.Fatalf("all lists error mismatch: %+v, %v", r, err)
	}
	if r, err := cErr.ListDueTasks(ctx, tasks.ListDueRequest{TaskListID: "l1", ReferenceDate: &ref}); !errors.Is(err, tasks.ErrProviderAPI) || len(r.LogIDs) != 1 {
		t.Fatalf("single list error mismatch: %+v, %v", r, err)
	}

	// Recognized empty lists (null items, kind-only, direct empty array, wrapped response_data).
	emptyPayloads := []any{
		map[string]any{"items": nil, "nextPageToken": nil},
		map[string]any{"kind": "tasks#tasks"},
		[]any{},
		map[string]any{"response_data": map[string]any{"tasks": []any{}}},
	}
	for i, payload := range emptyPayloads {
		cEmpty := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(w, "log_empty", payload)
		})
		res, err := cEmpty.ListDueTasks(ctx, tasks.ListDueRequest{ReferenceDate: &ref})
		if err != nil || len(res.Today) != 0 || len(res.Overdue) != 0 {
			t.Fatalf("empty payload %d failed: %+v, %v", i, res, err)
		}
	}

	// Error payloads: empty data, non-object/non-array, unrecognized object, bad nextPageToken,
	// bad truncated, non-array items, malformed item, invalid due, invalid completed, direct array malformed.
	badPayloads := []struct {
		name    string
		payload any
		wantErr error
	}{
		{"empty_data", nil, tasks.ErrUnrecognizedResponse},
		{"scalar", "hello", tasks.ErrUnrecognizedResponse},
		{"unrecognized_obj", map[string]any{"foo": "bar"}, tasks.ErrUnrecognizedResponse},
		{"bad_next_token", map[string]any{"nextPageToken": 123, "items": []any{}}, nil},
		{"bad_truncated", map[string]any{"truncated": "yes", "tasks": []any{}}, nil},
		{"non_array_items", map[string]any{"items": "oops"}, nil},
		{"malformed_item", map[string]any{"items": []any{"not-an-object"}}, nil},
		{"bad_due", map[string]any{"items": []any{map[string]any{"id": "1", "due": "2027-02-30"}}}, tasks.ErrInvalidDate},
		{"bad_completed", map[string]any{"items": []any{map[string]any{"id": "1", "completed": "not-a-ts"}}}, nil},
		{"bad_direct_array", []any{123}, nil},
	}
	for _, tc := range badPayloads {
		cBad := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeExecOK(w, "log_bad", tc.payload)
		})
		_, err := cBad.ListDueTasks(ctx, tasks.ListDueRequest{ReferenceDate: &ref})
		if err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
		if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, tc.wantErr)
		}
	}

	// Empty data field and empty log_id (covers appendLogID empty branch and empty raw payload).
	cOmitted := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true}`))
	})
	if _, err := cOmitted.ListDueTasks(ctx, tasks.ListDueRequest{ReferenceDate: &ref}); !errors.Is(err, tasks.ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for omitted data, got %v", err)
	}
	if _, err := cOmitted.ReopenTask(ctx, tasks.ReopenTaskRequest{TaskID: "t1"}); !errors.Is(err, tasks.ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse for omitted task data, got %v", err)
	}

	// Single list decode error branch.
	cBadList := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecOK(w, "log_bl", map[string]any{"unknown": 1})
	})
	if _, err := cBadList.ListDueTasks(ctx, tasks.ListDueRequest{TaskListID: "l1", ReferenceDate: &ref}); !errors.Is(err, tasks.ErrUnrecognizedResponse) {
		t.Fatalf("expected ErrUnrecognizedResponse in paged mode, got %v", err)
	}
}

// TestCompleteReopenMoveAndDestructiveHelpers verifies task status updates, moving, and explicit confirmation guards.
func TestCompleteReopenMoveAndDestructiveHelpers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// CompleteTask & ReopenTask
	cTask := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		args := decodeRequestArgs(t, r)
		writeExecOK(w, "log_op", map[string]any{
			"id":        args["task_id"],
			"status":    args["status"],
			"completed": args["completed"],
		})
	})

	if _, err := cTask.CompleteTask(ctx, tasks.CompleteTaskRequest{}); err == nil {
		t.Fatal("CompleteTask should require task id")
	}
	ts := time.Date(2027, time.January, 1, 15, 30, 0, 0, time.UTC)
	compRes, err := cTask.CompleteTask(ctx, tasks.CompleteTaskRequest{
		TaskID:      "t1",
		CompletedAt: &ts,
	})
	if err != nil || compRes.Task.Status != "completed" || compRes.Task.CompletedAt == nil {
		t.Fatalf("CompleteTask unexpected result: %+v, %v", compRes, err)
	}

	if _, reopenReqErr := cTask.ReopenTask(ctx, tasks.ReopenTaskRequest{}); reopenReqErr == nil {
		t.Fatal("ReopenTask should require task id")
	}
	reopenRes, err := cTask.ReopenTask(ctx, tasks.ReopenTaskRequest{TaskListID: "l1", TaskID: "t1"})
	if err != nil || reopenRes.Task.Status != "needsAction" || reopenRes.Task.TaskListID != "l1" {
		t.Fatalf("ReopenTask unexpected result: %+v, %v", reopenRes, err)
	}

	// PatchTask error and decode error branches.
	cPatchErr := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecErr(w, "log_pe", "not found", map[string]any{"status": 404})
	})
	if r, compErr := cPatchErr.CompleteTask(ctx, tasks.CompleteTaskRequest{TaskID: "t1"}); !errors.Is(compErr, tasks.ErrProviderAPI) || r.LogID != "log_pe" {
		t.Fatalf("CompleteTask error mismatch: %+v, %v", r, compErr)
	}
	cPatchUnrec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecOK(w, "log_pu", "not-an-object")
	})
	if _, unrecErr := cPatchUnrec.ReopenTask(ctx, tasks.ReopenTaskRequest{TaskID: "t1"}); !errors.Is(unrecErr, tasks.ErrUnrecognizedResponse) {
		t.Fatalf("ReopenTask unrecognized mismatch: %v", unrecErr)
	}

	// Nested wrapper decode error (e.g., invalid JSON inside wrapper isn't possible if outer valid,
	// so test empty data and non-task wrapper).
	cEmptyTask := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeExecOK(w, "log_et", nil)
	})
	if _, emptyErr := cEmptyTask.ReopenTask(ctx, tasks.ReopenTaskRequest{TaskID: "t1"}); !errors.Is(emptyErr, tasks.ErrUnrecognizedResponse) {
		t.Fatalf("ReopenTask empty data mismatch: %v", emptyErr)
	}

	// MoveTaskToList
	cMove := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		args := decodeRequestArgs(t, r)
		writeExecOK(w, "log_move", map[string]any{
			"task": map[string]any{
				"id":       args["task"],
				"parent":   args["parent"],
				"position": "00000000000000000001",
			},
		})
	})
	if _, checkErr := cMove.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{}); checkErr == nil {
		t.Fatal("MoveTaskToList should require source list")
	}
	if _, checkErr := cMove.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{SourceTaskListID: "l1"}); checkErr == nil {
		t.Fatal("MoveTaskToList should require task id")
	}
	if _, checkErr := cMove.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{SourceTaskListID: "l1", TaskID: "t1"}); checkErr == nil {
		t.Fatal("MoveTaskToList should require destination list")
	}
	mvRes, err := cMove.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{
		SourceTaskListID:      "l1",
		TaskID:                "t1",
		DestinationTaskListID: "l2",
		ParentTaskID:          "p2",
		PreviousTaskID:        "prev2",
	})
	if err != nil || mvRes.Task.ID != "t1" || mvRes.Task.TaskListID != "l2" || mvRes.Task.Parent != "p2" {
		t.Fatalf("MoveTaskToList mismatch: %+v, %v", mvRes, err)
	}
	if _, checkErr := cPatchErr.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{SourceTaskListID: "l1", TaskID: "t1", DestinationTaskListID: "l2"}); !errors.Is(checkErr, tasks.ErrProviderAPI) {
		t.Fatalf("MoveTaskToList API error mismatch: %v", checkErr)
	}
	if _, checkErr := cPatchUnrec.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{SourceTaskListID: "l1", TaskID: "t1", DestinationTaskListID: "l2"}); !errors.Is(checkErr, tasks.ErrUnrecognizedResponse) {
		t.Fatalf("MoveTaskToList decode error mismatch: %v", checkErr)
	}

	// ClearCompletedTasks
	if _, checkErr := cMove.ClearCompletedTasks(ctx, tasks.ClearCompletedRequest{TaskListID: "l1"}); !errors.Is(checkErr, tasks.ErrConfirmationRequired) {
		t.Fatalf("ClearCompletedTasks must require ConfirmClear, got %v", checkErr)
	}
	if _, checkErr := cMove.ClearCompletedTasks(ctx, tasks.ClearCompletedRequest{ConfirmClear: true}); checkErr == nil {
		t.Fatal("ClearCompletedTasks should require TaskListID")
	}
	clrRes, err := cMove.ClearCompletedTasks(ctx, tasks.ClearCompletedRequest{TaskListID: "l1", ConfirmClear: true})
	if err != nil || clrRes.TaskListID != "l1" || clrRes.LogID != "log_move" {
		t.Fatalf("ClearCompletedTasks mismatch: %+v, %v", clrRes, err)
	}
	if r, checkErr := cPatchErr.ClearCompletedTasks(ctx, tasks.ClearCompletedRequest{TaskListID: "l1", ConfirmClear: true}); !errors.Is(checkErr, tasks.ErrProviderAPI) || r.LogID != "log_pe" {
		t.Fatalf("ClearCompletedTasks error mismatch: %+v, %v", r, checkErr)
	}

	// RemoveTaskList
	if _, checkErr := cMove.RemoveTaskList(ctx, tasks.RemoveTaskListRequest{TaskListID: "l1"}); !errors.Is(checkErr, tasks.ErrConfirmationRequired) {
		t.Fatalf("RemoveTaskList must require ConfirmDelete, got %v", checkErr)
	}
	if _, checkErr := cMove.RemoveTaskList(ctx, tasks.RemoveTaskListRequest{ConfirmDelete: true}); checkErr == nil {
		t.Fatal("RemoveTaskList should require TaskListID")
	}
	rmRes, err := cMove.RemoveTaskList(ctx, tasks.RemoveTaskListRequest{TaskListID: "l1", ConfirmDelete: true})
	if err != nil || rmRes.TaskListID != "l1" || rmRes.LogID != "log_move" {
		t.Fatalf("RemoveTaskList mismatch: %+v, %v", rmRes, err)
	}
	if r, checkErr := cPatchErr.RemoveTaskList(ctx, tasks.RemoveTaskListRequest{TaskListID: "l1", ConfirmDelete: true}); !errors.Is(checkErr, tasks.ErrProviderAPI) || r.LogID != "log_pe" {
		t.Fatalf("RemoveTaskList error mismatch: %+v, %v", r, checkErr)
	}
}
