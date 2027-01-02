package tasksmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// fakeWriteState holds mutable in-memory Google Tasks state for write and
// delete confirmation tests.
type fakeWriteState struct {
	// mu protects all fields below.
	mu sync.Mutex
	// lists maps task list ID to title.
	lists map[string]string
	// tasks maps task ID to decodedTask.
	tasks map[string]decodedTask
	// writeCalls counts executed write/delete calls.
	writeCalls int
	// paginatedList, when true, appends nextPageToken to ListTasks responses.
	paginatedList bool
	// extraListTasks adds synthetic tasks to ListTasks for >5 sample truncation tests.
	extraListTasks int
	// failListTasks forces ListTasks to return an HTTP 500 error.
	failListTasks bool
}

// newFakeWriteServer creates a fakeComposioServer pre-wired for all Google Tasks
// read, write, and delete slugs backed by fakeWriteState.
func newFakeWriteServer(t *testing.T) (*fakeComposioServer, *fakeWriteState) {
	t.Helper()
	f := newFakeComposioServer(t)
	st := &fakeWriteState{
		lists: map[string]string{
			"list_main": "Pessoal",
			"list_work": "Trabalho",
		},
		tasks: map[string]decodedTask{
			"task_open": {
				ID:     "task_open",
				Title:  "Enviar proposta",
				Notes:  "Revisar valores\nAnexar PDF",
				Status: statusNeedsAction,
				Due:    "2027-02-10",
			},
			"task_done": {
				ID:     "task_done",
				Title:  "Pagar boleto",
				Notes:  "Comprovante salvo",
				Status: statusCompleted,
			},
			"task_parent": {
				ID:     "task_parent",
				Title:  "Projeto Alpha",
				Status: statusNeedsAction,
			},
			"task_prev": {
				ID:     "task_prev",
				Title:  "Etapa anterior",
				Status: statusNeedsAction,
			},
		},
	}

	resolveList := func(id string) (string, string, bool) {
		if id == tasks.DefaultTaskListID {
			id = "list_main"
		}
		title, ok := st.lists[id]
		return id, title, ok
	}

	f.setHandler(tasks.SlugGetTaskList, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		reqID, _ := args["tasklist_id"].(string)
		id, title, ok := resolveList(reqID)
		if !ok {
			return http.StatusNotFound, map[string]any{"successful": false, "error": "list not found"}
		}
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_get_list",
			"data":       map[string]any{"id": id, "title": title},
		}
	})

	f.setHandler(tasks.SlugGetTask, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		tid, _ := args["task_id"].(string)
		item, ok := st.tasks[tid]
		if !ok {
			return http.StatusNotFound, map[string]any{"successful": false, "error": "task not found"}
		}
		respData := map[string]any{
			"id":     item.ID,
			"title":  item.Title,
			"notes":  item.Notes,
			"status": item.Status,
			"due":    item.Due,
			"parent": item.Parent,
			"hidden": item.Hidden,
		}
		if item.Assigned {
			respData["assignmentInfo"] = map[string]any{"surfaceType": item.AssignmentSurface}
		}
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_get_task",
			"data":       respData,
		}
	})

	f.setHandler(tasks.SlugListTasks, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		if st.failListTasks {
			return http.StatusInternalServerError, map[string]any{"successful": false, "error": "list tasks failed"}
		}
		items := make([]map[string]any, 0, len(st.tasks)+st.extraListTasks)
		for _, id := range []string{"task_open", "task_done", "task_parent", "task_prev"} {
			if item, ok := st.tasks[id]; ok {
				items = append(items, map[string]any{
					"id":     item.ID,
					"title":  item.Title,
					"notes":  item.Notes,
					"status": item.Status,
					"due":    item.Due,
					"parent": item.Parent,
					"hidden": item.Hidden,
				})
			}
		}
		for i := range st.extraListTasks {
			items = append(items, map[string]any{
				"id":     "extra_" + string(rune('a'+i)),
				"title":  "Extra",
				"status": statusNeedsAction,
				"parent": "task_parent",
				"hidden": i == 0,
			})
		}
		data := map[string]any{"items": items}
		if st.paginatedList {
			data["nextPageToken"] = "page_2"
		}
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_list_tasks",
			"data":       data,
		}
	})

	f.setHandler(tasks.SlugInsertTask, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		title, _ := args["title"].(string)
		notes, _ := args["notes"].(string)
		due, _ := args["due"].(string)
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_insert_task",
			"data": map[string]any{
				"id":     "task_created_1",
				"title":  title,
				"notes":  notes,
				"due":    due,
				"status": statusNeedsAction,
			},
		}
	})

	f.setHandler(tasks.SlugEditTask, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		tid, _ := args["task_id"].(string)
		item := st.tasks[tid]
		if v, ok := args["title"].(string); ok && v != "" {
			item.Title = v
		}
		if v, ok := args["notes"].(string); ok && v != "" {
			item.Notes = v
		}
		if v, ok := args["due"].(string); ok && v != "" {
			item.Due = normalizeDueDate(v)
		}
		if v, ok := args["status"].(string); ok && v != "" {
			item.Status = v
		}
		st.tasks[tid] = item
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_edit_task",
			"data": map[string]any{
				"id":     item.ID,
				"title":  item.Title,
				"notes":  item.Notes,
				"status": item.Status,
				"due":    item.Due,
			},
		}
	})

	f.setHandler(tasks.SlugMoveTask, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		tid, _ := args["task"].(string)
		dest, _ := args["destinationTasklist"].(string)
		outID := tid
		if dest != "" && dest != "list_main" {
			outID = "task_moved_1"
		}
		item := st.tasks[tid]
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_move_task",
			"data": map[string]any{
				"id":     outID,
				"title":  item.Title,
				"status": item.Status,
			},
		}
	})

	f.setHandler(tasks.SlugCreateTaskList, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		title, _ := args["tasklist_title"].(string)
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_create_list",
			"data": map[string]any{
				"id":    "list_created_1",
				"title": title,
			},
		}
	})

	f.setHandler(tasks.SlugEditTaskList, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		lid, _ := args["tasklist_id"].(string)
		title, _ := args["updated_title"].(string)
		st.lists[lid] = title
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_rename_list",
			"data": map[string]any{
				"id":    lid,
				"title": title,
			},
		}
	})

	f.setHandler(tasks.SlugClearTasks, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_clear_tasks",
			"data":       map[string]any{},
		}
	})

	f.setHandler(tasks.SlugDeleteTask, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_delete_task",
			"data":       map[string]any{},
		}
	})

	f.setHandler(tasks.SlugDeleteTaskList, func(args map[string]any) (int, map[string]any) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.writeCalls++
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_delete_list",
			"data":       map[string]any{},
		}
	})

	return f, st
}

// findTasksTool locates a tool by unprefixed name in list.
func findTasksTool(t *testing.T, list []sdkmcp.Tool, name string) sdkmcp.Tool {
	t.Helper()
	for _, tl := range list {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("tool %q not found", name)
	return sdkmcp.Tool{}
}

// makeTasksCall builds an authenticated sdkmcp.ToolCall for direct unit testing.
func makeTasksCall(args map[string]any) sdkmcp.ToolCall {
	return sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: args,
	}
}

// confirmAndCall executes a two-step preview -> confirm call via mcptest.Harness.
func confirmAndCall(t *testing.T, h *mcptest.Harness, tool string, args map[string]any) (string, string) {
	t.Helper()
	prev := callTool(t, h, tool, args)
	if prev.isError {
		t.Fatalf("preview %s returned error: %s", tool, prev.text)
	}
	var parsed struct {
		ConfirmToken string `json:"confirm_token"`
		Preview      struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	if err := json.Unmarshal([]byte(prev.text), &parsed); err != nil || parsed.ConfirmToken == "" {
		t.Fatalf("preview %s missing confirm_token in %s", tool, prev.text)
	}

	execArgs := make(map[string]any, len(args)+1)
	for k, v := range args {
		execArgs[k] = v
	}
	execArgs["confirm_token"] = parsed.ConfirmToken
	res := callTool(t, h, tool, execArgs)
	if res.isError {
		t.Fatalf("confirm %s returned error: %s", tool, res.text)
	}
	return parsed.Preview.Summary, res.text
}

// TestIsolatedGroupsAndConfirmedWrites verifies R5, R6, and R7: isolated
// tasks_write and permanent_delete groups disabled by default, full previews
// covering every input schema property, AssertRejectsChangedPreview and
// AssertElicitationShowsFullPreview on both groups, before/after diffs,
// hiding-only notice in clear_completed_tasks, and confirmed executions.
func TestIsolatedGroupsAndConfirmedWrites(t *testing.T) {
	ctx := context.Background()
	f, st := newFakeWriteServer(t)
	reg := newTestRegistry(t, f)

	// 1. Default profile (even with sdkmcp.WithAllGroups()) must NOT expose tasks_write or permanent_delete.
	defaultSrv, err := NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
	})
	if err != nil {
		t.Fatalf("NewServer default: %v", err)
	}
	hDef, err := mcptest.NewHarness(ctx, defaultSrv)
	if err != nil {
		t.Fatalf("NewHarness default: %v", err)
	}
	defer func() { _ = hDef.Close() }()
	defTools, err := hDef.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools default: %v", err)
	}
	if len(defTools) != 7 {
		t.Fatalf("default profile expected 7 read-only tools, got %d", len(defTools))
	}

	// 2. Preview covers every input schema property across all 10 write/delete tools.
	modAll := Module(reg, WithTasksWrite(), WithPermanentDelete())
	mcptest.AssertPreviewCoversInputSchema(ctx, t, modAll, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_task": {
				{
					Name:    "full",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id":     "list_main",
						"title":            "Nova tarefa",
						"notes":            "Detalhes iniciais",
						"due":              "2027-03-01",
						"parent_task_id":   "task_parent",
						"previous_task_id": "task_prev",
					},
					AlternateArguments: map[string]any{
						"task_list_id":     "list_work",
						"due":              "2027-04-15",
						"parent_task_id":   "task_open",
						"previous_task_id": "task_done",
					},
					Expect: map[string]string{
						"task_list_id":     "list_main",
						"title":            "Nova tarefa",
						"notes":            "Detalhes iniciais",
						"due":              "2027-03-01",
						"parent_task_id":   "Projeto Alpha",
						"previous_task_id": "Etapa anterior",
					},
				},
			},
			"update_task": {
				{
					Name:    "all_fields",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id": "list_main",
						"task_id":      "task_open",
						"title":        "Enviar proposta revisada",
						"notes":        "Valores atualizados",
						"due":          "2027-03-10",
					},
					AlternateArguments: map[string]any{
						"task_list_id": "list_work",
						"task_id":      "task_done",
						"due":          "2027-04-20",
					},
					Expect: map[string]string{
						"task_list_id": "list_main",
						"task_id":      "task_open",
						"title":        "Enviar proposta revisada",
						"notes":        "Valores atualizados",
						"due":          "2027-03-10",
					},
				},
			},
			"complete_task": {
				{
					Name:    "complete",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id": "list_main",
						"task_id":      "task_open",
					},
					AlternateArguments: map[string]any{
						"task_list_id": "list_work",
						"task_id":      "task_parent",
					},
					Expect: map[string]string{
						"task_list_id": "list_main",
						"task_id":      "task_open",
					},
				},
			},
			"reopen_task": {
				{
					Name:    "reopen",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id": "list_main",
						"task_id":      "task_done",
					},
					AlternateArguments: map[string]any{
						"task_list_id": "list_work",
					},
					SkipProperties: map[string]string{
						"task_id": "task_done is the only completed fixture task",
					},
					Expect: map[string]string{
						"task_list_id": "list_main",
						"task_id":      "task_done",
					},
				},
			},
			"move_task": {
				{
					Name:    "to_list",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id":             "list_main",
						"task_id":                  "task_open",
						"destination_task_list_id": "list_work",
						"previous_task_id":         "task_prev",
					},
					AlternateArguments: map[string]any{
						"task_list_id":             "list_work",
						"task_id":                  "task_done",
						"destination_task_list_id": "list_main",
						"previous_task_id":         "task_parent",
					},
					SkipProperties: map[string]string{
						"parent_task_id": "cannot be combined with destination_task_list_id; covered in reparent variant",
					},
					Expect: map[string]string{
						"task_list_id":             `"Pessoal" (list_main)`,
						"task_id":                  "task_open",
						"destination_task_list_id": `"Trabalho" (list_work)`,
						"previous_task_id":         "Etapa anterior",
					},
				},
				{
					Name:    "reparent",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id":   "list_main",
						"task_id":        "task_open",
						"parent_task_id": "task_parent",
					},
					AlternateArguments: map[string]any{
						"task_list_id":   "list_work",
						"task_id":        "task_done",
						"parent_task_id": "task_prev",
					},
					SkipProperties: map[string]string{
						"destination_task_list_id": "covered in to_list variant",
						"previous_task_id":         "covered in to_list variant",
					},
					Expect: map[string]string{
						"task_list_id":   "list_main",
						"task_id":        "task_open",
						"parent_task_id": "Projeto Alpha",
					},
				},
			},
			"create_task_list": {
				{
					Name:      "create",
					Account:   "pessoal",
					Arguments: map[string]any{"title": "Compras"},
					Expect:    map[string]string{"title": "Compras"},
				},
			},
			"rename_task_list": {
				{
					Name:    "rename",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id": "list_work",
						"title":        "Projetos",
					},
					AlternateArguments: map[string]any{
						"task_list_id": "list_main",
					},
					Expect: map[string]string{
						"task_list_id": "list_work",
						"title":        "Projetos",
					},
				},
			},
			"clear_completed_tasks": {
				{
					Name:      "clear",
					Account:   "pessoal",
					Arguments: map[string]any{"task_list_id": "list_main"},
					AlternateArguments: map[string]any{
						"task_list_id": "list_work",
					},
					Expect: map[string]string{"task_list_id": "list_main"},
				},
			},
			"delete_task": {
				{
					Name:    "delete",
					Account: "pessoal",
					Arguments: map[string]any{
						"task_list_id": "list_main",
						"task_id":      "task_open",
					},
					AlternateArguments: map[string]any{
						"task_list_id": "list_work",
						"task_id":      "task_done",
					},
					Expect: map[string]string{
						"task_list_id": "list_main",
						"task_id":      "task_open",
					},
				},
			},
			"delete_task_list": {
				{
					Name:      "delete_list",
					Account:   "pessoal",
					Arguments: map[string]any{"task_list_id": "list_work"},
					AlternateArguments: map[string]any{
						"task_list_id": "list_main",
					},
					Expect: map[string]string{"task_list_id": "list_work"},
				},
			},
		},
	})

	// 3. Full server with both isolated groups enabled.
	srv, err := NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
		sdkmcp.WithGroups(groupTasksWrite, groupPermanentDelete),
	}, WithTasksWrite(), WithPermanentDelete())
	if err != nil {
		t.Fatalf("NewServer all: %v", err)
	}

	// 4. AssertElicitationShowsFullPreview + AssertRejectsChangedPreview on tasks_write.
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "tasks_update_task",
		Arguments: map[string]any{
			"task_list_id": "list_main",
			"task_id":      "task_open",
			"title":        "Proposta final",
		},
		ExpectedSubstrings: []string{
			`"Pessoal" (list_main)`,
			"Enviar proposta",
			"Proposta final",
		},
		VerifyNotExecuted: func() {
			st.mu.Lock()
			defer st.mu.Unlock()
			if st.writeCalls != 0 {
				t.Fatalf("update_task executed during cancelled elicitation")
			}
		},
	})
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "tasks_update_task",
		Arguments: map[string]any{
			"task_list_id": "list_main",
			"task_id":      "task_open",
			"title":        "Proposta final",
		},
		Mutate: func() {
			st.mu.Lock()
			cur := st.tasks["task_open"]
			cur.Title = "Titulo alterado concorrentemente"
			st.tasks["task_open"] = cur
			st.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			st.mu.Lock()
			defer st.mu.Unlock()
			if st.writeCalls != 0 {
				t.Fatalf("update_task executed despite changed preview")
			}
		},
	})

	// Restore title before permanent_delete checks.
	st.mu.Lock()
	curOpen := st.tasks["task_open"]
	curOpen.Title = "Enviar proposta"
	st.tasks["task_open"] = curOpen
	st.mu.Unlock()

	// 5. AssertElicitationShowsFullPreview + AssertRejectsChangedPreview on permanent_delete.
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool: "tasks_delete_task_list",
		Arguments: map[string]any{
			"task_list_id": "list_work",
		},
		ExpectedSubstrings: []string{
			`"Trabalho" (list_work)`,
			"4 task(s) (including 0 hidden) will be permanently deleted",
			"Assigned tasks: unknown",
			"cannot be undone",
		},
		VerifyNotExecuted: func() {
			st.mu.Lock()
			defer st.mu.Unlock()
			if st.writeCalls != 0 {
				t.Fatalf("delete_task_list executed during cancelled elicitation")
			}
		},
	})
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "tasks_delete_task_list",
		Arguments: map[string]any{
			"task_list_id": "list_work",
		},
		Mutate: func() {
			st.mu.Lock()
			st.lists["list_work"] = "Trabalho Renomeado"
			st.mu.Unlock()
		},
		VerifyNotExecuted: func() {
			st.mu.Lock()
			defer st.mu.Unlock()
			if st.writeCalls != 0 {
				t.Fatalf("delete_task_list executed despite changed preview")
			}
		},
	})

	// 6. End-to-end confirmed execution of all 10 tools.
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness all: %v", err)
	}
	defer func() { _ = h.Close() }()

	_, out := confirmAndCall(t, h, "tasks_create_task", map[string]any{
		"title":            "Ligar para cliente",
		"notes":            "Linha 1\nLinha 2",
		"due":              "2027-02-20",
		"parent_task_id":   "task_parent",
		"previous_task_id": "task_prev",
	})
	if !strings.Contains(out, "task_created_1") {
		t.Fatalf("create_task output: %s", out)
	}

	prev, out := confirmAndCall(t, h, "tasks_update_task", map[string]any{
		"task_id": "task_open",
		"title":   "Enviar proposta v2",
		"notes":   "Novo resumo",
		"due":     "2027-02-25",
	})
	if !strings.Contains(prev, "Enviar proposta") || !strings.Contains(prev, "Enviar proposta v2") || !strings.Contains(out, "task_open") {
		t.Fatalf("update_task prev=%s out=%s", prev, out)
	}

	prev, _ = confirmAndCall(t, h, "tasks_complete_task", map[string]any{"task_id": "task_open"})
	if !strings.Contains(prev, "needsAction -> completed") {
		t.Fatalf("complete_task preview: %s", prev)
	}

	prev, _ = confirmAndCall(t, h, "tasks_reopen_task", map[string]any{"task_id": "task_open"})
	if !strings.Contains(prev, "completed -> needsAction") {
		t.Fatalf("reopen_task preview: %s", prev)
	}

	prev, out = confirmAndCall(t, h, "tasks_move_task", map[string]any{
		"task_id":                  "task_open",
		"destination_task_list_id": "list_work",
	})
	if !strings.Contains(prev, `"Pessoal" (list_main) ->`) || !strings.Contains(out, "task_moved_1") {
		t.Fatalf("move_task prev=%s out=%s", prev, out)
	}

	_, out = confirmAndCall(t, h, "tasks_create_task_list", map[string]any{"title": "Estudos"})
	if !strings.Contains(out, "list_created_1") {
		t.Fatalf("create_task_list out: %s", out)
	}

	prev, _ = confirmAndCall(t, h, "tasks_rename_task_list", map[string]any{
		"task_list_id": "list_work",
		"title":        "Equipe",
	})
	if !strings.Contains(prev, "-> \"Equipe\"") {
		t.Fatalf("rename_task_list prev: %s", prev)
	}

	prev, out = confirmAndCall(t, h, "tasks_clear_completed_tasks", map[string]any{})
	if !strings.Contains(prev, "only hides completed tasks") || !strings.Contains(out, `"permanently_deleted":false`) {
		t.Fatalf("clear_completed_tasks prev=%s out=%s", prev, out)
	}

	prev, out = confirmAndCall(t, h, "tasks_delete_task", map[string]any{"task_id": "task_open"})
	if !strings.Contains(prev, "WARNING: Permanent deletion cannot be undone") || !strings.Contains(out, `"deleted":true`) {
		t.Fatalf("delete_task prev=%s out=%s", prev, out)
	}

	prev, out = confirmAndCall(t, h, "tasks_delete_task_list", map[string]any{"task_list_id": "list_work"})
	if !strings.Contains(prev, "will be permanently deleted with this list") || !strings.Contains(out, `"deleted":true`) {
		t.Fatalf("delete_task_list prev=%s out=%s", prev, out)
	}
}

// TestWriteAndDeleteErrorAndEdgeBranches exercises every validation, no-op,
// pagination, label formatting, successful:false, and uncertain_outcome branch
// across tools_write.go, tools_delete.go, and security.go.
func TestWriteAndDeleteErrorAndEdgeBranches(t *testing.T) {
	ctx := context.Background()
	f, st := newFakeWriteServer(t)
	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "sem_label",
		APIKey:             composio.NewSecret("test-key-123"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_tasks_1",
		BaseURL:            f.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	// Account without label must not render empty "()", untitled items render "(untitled)".
	acc, err := reg.Resolve("local", "sem_label")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := formatAccountDisplay(acc); strings.Contains(got, "()") {
		t.Fatalf("account without label rendered empty parens: %q", got)
	}
	if got := formatTaskListLabel(decodedTaskList{ID: "l1"}); !strings.Contains(got, "(untitled)") {
		t.Fatalf("untitled list: %q", got)
	}
	if got := formatTaskLabel(decodedTask{ID: "t1"}); !strings.Contains(got, "(untitled)") {
		t.Fatalf("untitled task: %q", got)
	}
	if got := formatPreviewField("Notes", ""); got != "Notes: (none)" {
		t.Fatalf("empty preview field: %q", got)
	}

	// mapWriteError direct coverage for all error categories.
	if mapWriteError(nil) != nil {
		t.Fatal("mapWriteError(nil) expected nil")
	}
	te := sdkmcp.NewToolError("custom", "m", "h")
	if !errors.Is(mapWriteError(te), te) {
		t.Fatal("mapWriteError should pass through *ToolError")
	}
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"unreadable", composio.ErrWriteResponseUnreadable, "uncertain_outcome"},
		{"provider_500", &tasks.ProviderError{Status: 503, Message: "down"}, "uncertain_outcome"},
		{"provider_404", &tasks.ProviderError{Status: 404, Message: "missing"}, "not_found"},
		{"api_500", &composio.APIError{StatusCode: 502, Message: "bad gw"}, "uncertain_outcome"},
		{"api_403", &composio.APIError{StatusCode: 403, Message: "denied"}, "permission_denied"},
		{"tool_exec", &composio.ToolExecutionError{Message: "successful false"}, "upstream_rejected"},
		{"network", errors.New("connection reset"), "uncertain_outcome"},
	} {
		got := mapWriteError(tc.err)
		if got == nil || !strings.Contains(got.Error(), tc.want) {
			t.Errorf("mapWriteError(%s) = %v, want %q", tc.name, got, tc.want)
		}
	}

	// validateTaskWriteResult / validateTaskListWriteResult missing & mismatched IDs.
	if _, err := validateTaskWriteResult(json.RawMessage(`{}`), "", "create_task"); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
		t.Fatalf("missing task ID expected uncertain_outcome, got %v", err)
	}
	if _, err := validateTaskWriteResult(json.RawMessage(`{"id":"other"}`), "expected", "update_task"); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
		t.Fatalf("mismatched task ID expected uncertain_outcome, got %v", err)
	}
	if _, err := validateTaskListWriteResult(json.RawMessage(`{}`), "", "create_task_list"); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
		t.Fatalf("missing list ID expected uncertain_outcome, got %v", err)
	}
	if _, err := validateTaskListWriteResult(json.RawMessage(`{"id":"other"}`), "expected", "rename_task_list"); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
		t.Fatalf("mismatched list ID expected uncertain_outcome, got %v", err)
	}

	allTools := append(writeTools(reg), deleteTools(reg)...)
	createTask := findTasksTool(t, allTools, "create_task")
	updateTask := findTasksTool(t, allTools, "update_task")
	completeTask := findTasksTool(t, allTools, "complete_task")
	reopenTask := findTasksTool(t, allTools, "reopen_task")
	moveTask := findTasksTool(t, allTools, "move_task")
	createList := findTasksTool(t, allTools, "create_task_list")
	renameList := findTasksTool(t, allTools, "rename_task_list")
	clearTasks := findTasksTool(t, allTools, "clear_completed_tasks")
	deleteTask := findTasksTool(t, allTools, "delete_task")
	deleteList := findTasksTool(t, allTools, "delete_task_list")

	// Argument validation errors rejected in BOTH Preview and Handler.
	badCases := []struct {
		tool sdkmcp.Tool
		args map[string]any
	}{
		// account resolution errors
		{createTask, map[string]any{"account": "missing", "title": "x"}},
		{updateTask, map[string]any{"account": "missing", "task_id": "task_open", "title": "x"}},
		{completeTask, map[string]any{"account": "missing", "task_id": "task_open"}},
		{moveTask, map[string]any{"account": "missing", "task_id": "task_open", "parent_task_id": "task_parent"}},
		{createList, map[string]any{"account": "missing", "title": "x"}},
		{renameList, map[string]any{"account": "missing", "task_list_id": "list_main", "title": "x"}},
		{clearTasks, map[string]any{"account": "missing"}},
		{deleteTask, map[string]any{"account": "missing", "task_id": "task_open"}},
		{deleteList, map[string]any{"account": "missing", "task_list_id": "list_main"}},
		// create_task invalid inputs
		{createTask, map[string]any{"task_list_id": "../bad", "title": "x"}},
		{createTask, map[string]any{"title": "   "}},
		{createTask, map[string]any{"title": 123}},
		{createTask, map[string]any{"title": "x", "notes": 123}},
		{createTask, map[string]any{"title": "x", "due": "not-a-date"}},
		{createTask, map[string]any{"title": "x", "parent_task_id": "../bad"}},
		{createTask, map[string]any{"title": "x", "parent_task_id": 123}},
		{createTask, map[string]any{"title": "x", "previous_task_id": "../bad"}},
		{createTask, map[string]any{"title": "x", "task_list_id": "missing_list"}},
		{createTask, map[string]any{"title": "x", "parent_task_id": "missing_parent"}},
		{createTask, map[string]any{"title": "x", "previous_task_id": "missing_prev"}},
		// update_task invalid inputs & no-op
		{updateTask, map[string]any{"task_list_id": "../bad", "task_id": "task_open", "title": "x"}},
		{updateTask, map[string]any{"task_id": 123, "title": "x"}},
		{updateTask, map[string]any{"task_id": "../bad", "title": "x"}},
		{updateTask, map[string]any{"task_id": "task_open", "title": "  "}},
		{updateTask, map[string]any{"task_id": "task_open", "notes": 123}},
		{updateTask, map[string]any{"task_id": "task_open", "due": "bad"}},
		{updateTask, map[string]any{"task_id": "task_open", "due": ""}},
		{updateTask, map[string]any{"task_id": "task_open"}},
		{updateTask, map[string]any{"task_list_id": "missing_list", "task_id": "task_open", "title": "x"}},
		{updateTask, map[string]any{"task_id": "missing_task", "title": "x"}},
		{updateTask, map[string]any{"task_id": "task_open", "title": "Enviar proposta"}},
		// complete/reopen invalid & no-op
		{completeTask, map[string]any{"task_list_id": "../bad", "task_id": "task_open"}},
		{completeTask, map[string]any{"task_id": 123}},
		{completeTask, map[string]any{"task_id": "../bad"}},
		{completeTask, map[string]any{"task_list_id": "missing_list", "task_id": "task_open"}},
		{completeTask, map[string]any{"task_id": "missing_task"}},
		{completeTask, map[string]any{"task_id": "task_done"}},
		{reopenTask, map[string]any{"task_id": "task_open"}},
		// move_task invalid inputs
		{moveTask, map[string]any{"task_list_id": "../bad", "task_id": "task_open", "parent_task_id": "task_parent"}},
		{moveTask, map[string]any{"task_id": 123, "parent_task_id": "task_parent"}},
		{moveTask, map[string]any{"task_id": "../bad", "parent_task_id": "task_parent"}},
		{moveTask, map[string]any{"task_id": "task_open", "destination_task_list_id": "../bad"}},
		{moveTask, map[string]any{"task_id": "task_open", "parent_task_id": "../bad"}},
		{moveTask, map[string]any{"task_id": "task_open", "previous_task_id": "../bad"}},
		{moveTask, map[string]any{"task_id": "task_open"}},
		{moveTask, map[string]any{"task_id": "task_open", "destination_task_list_id": "list_work", "parent_task_id": "task_parent"}},
		{moveTask, map[string]any{"task_list_id": "missing_list", "task_id": "task_open", "destination_task_list_id": "list_work"}},
		{moveTask, map[string]any{"task_id": "missing_task", "destination_task_list_id": "list_work"}},
		{moveTask, map[string]any{"task_id": "task_open", "destination_task_list_id": "missing_dest"}},
		{moveTask, map[string]any{"task_id": "task_open", "parent_task_id": "missing_parent"}},
		{moveTask, map[string]any{"task_id": "task_open", "previous_task_id": "missing_prev"}},
		// create_task_list / rename_task_list / clear_completed_tasks / delete_task / delete_task_list
		{createList, map[string]any{"title": ""}},
		{renameList, map[string]any{"task_list_id": "", "title": "x"}},
		{renameList, map[string]any{"task_list_id": "list_main", "title": ""}},
		{renameList, map[string]any{"task_list_id": "missing_list", "title": "x"}},
		{renameList, map[string]any{"task_list_id": "list_main", "title": "Pessoal"}},
		{clearTasks, map[string]any{"task_list_id": "../bad"}},
		{clearTasks, map[string]any{"task_list_id": "missing_list"}},
		{deleteTask, map[string]any{"task_list_id": "../bad", "task_id": "task_open"}},
		{deleteTask, map[string]any{"task_id": 123}},
		{deleteTask, map[string]any{"task_id": "../bad"}},
		{deleteTask, map[string]any{"task_list_id": "missing_list", "task_id": "task_open"}},
		{deleteTask, map[string]any{"task_id": "missing_task"}},
		{deleteList, map[string]any{"task_list_id": ""}},
		{deleteList, map[string]any{"task_list_id": "missing_list"}},
	}
	for _, tc := range badCases {
		_, prevErr := tc.tool.Preview(ctx, makeTasksCall(tc.args))
		_, handErr := tc.tool.Handler(ctx, makeTasksCall(tc.args))
		// parent/previous lookup is preview-only for create_task and move_task.
		if prevErr == nil {
			t.Errorf("%s preview(%v) expected error", tc.tool.Name, tc.args)
		}
		if handErr == nil && tc.args["parent_task_id"] != "missing_parent" && tc.args["previous_task_id"] != "missing_prev" {
			t.Errorf("%s handler(%v) expected error", tc.tool.Name, tc.args)
		}
	}

	// Paginated & >5 tasks & unreadable list on clear_completed_tasks and delete_task_list.
	st.mu.Lock()
	st.paginatedList = true
	st.extraListTasks = 3
	st.mu.Unlock()
	if prev, err := clearTasks.Preview(ctx, makeTasksCall(map[string]any{})); err != nil || !strings.Contains(prev.Summary, "paginated") {
		t.Fatalf("clear paginated preview: %v %v", prev.Summary, err)
	}
	if prev, err := deleteList.Preview(ctx, makeTasksCall(map[string]any{"task_list_id": "list_work"})); err != nil || !strings.Contains(prev.Summary, "at least") || !strings.Contains(prev.Summary, ", ...") {
		t.Fatalf("delete_task_list paginated preview: %v %v", prev.Summary, err)
	}
	st.mu.Lock()
	st.failListTasks = true
	st.mu.Unlock()
	if prev, err := clearTasks.Preview(ctx, makeTasksCall(map[string]any{})); err != nil || !strings.Contains(prev.Summary, "unknown") {
		t.Fatalf("clear unreadable preview: %v %v", prev.Summary, err)
	}
	if _, err := deleteList.Preview(ctx, makeTasksCall(map[string]any{"task_list_id": "list_work"})); err == nil {
		t.Fatal("delete_task_list must refuse when ListTasks fails")
	}
	st.mu.Lock()
	st.failListTasks = false
	st.paginatedList = false
	st.extraListTasks = 0
	st.mu.Unlock()

	// Write failure (successful:false) and missing-ID write responses -> error / uncertain_outcome.
	for _, slug := range []string{
		tasks.SlugInsertTask, tasks.SlugEditTask, tasks.SlugMoveTask,
		tasks.SlugCreateTaskList, tasks.SlugEditTaskList, tasks.SlugClearTasks,
		tasks.SlugDeleteTask, tasks.SlugDeleteTaskList,
	} {
		f.setHandler(slug, func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": false, "error": "upstream rejected"}
		})
	}
	for _, tc := range []struct {
		tool sdkmcp.Tool
		args map[string]any
	}{
		{createTask, map[string]any{"title": "T"}},
		{updateTask, map[string]any{"task_id": "task_open", "title": "Novo"}},
		{completeTask, map[string]any{"task_id": "task_open"}},
		{moveTask, map[string]any{"task_id": "task_open", "parent_task_id": "task_parent"}},
		{createList, map[string]any{"title": "Nova"}},
		{renameList, map[string]any{"task_list_id": "list_work", "title": "Renomeada"}},
		{clearTasks, map[string]any{}},
		{deleteTask, map[string]any{"task_id": "task_open"}},
		{deleteList, map[string]any{"task_list_id": "list_work"}},
	} {
		if _, err := tc.tool.Handler(ctx, makeTasksCall(tc.args)); err == nil {
			t.Errorf("%s handler on successful:false expected error", tc.tool.Name)
		}
	}

	// Empty data (missing ID) on task & list writes -> uncertain_outcome.
	for _, slug := range []string{
		tasks.SlugInsertTask, tasks.SlugEditTask, tasks.SlugMoveTask,
		tasks.SlugCreateTaskList, tasks.SlugEditTaskList,
	} {
		f.setHandler(slug, func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "log_id": "l", "data": map[string]any{}}
		})
	}
	for _, tc := range []struct {
		tool sdkmcp.Tool
		args map[string]any
	}{
		{createTask, map[string]any{"title": "T"}},
		{updateTask, map[string]any{"task_id": "task_open", "title": "Novo"}},
		{completeTask, map[string]any{"task_id": "task_open"}},
		{moveTask, map[string]any{"task_id": "task_open", "parent_task_id": "task_parent"}},
		{createList, map[string]any{"title": "Nova"}},
		{renameList, map[string]any{"task_list_id": "list_work", "title": "Renomeada"}},
	} {
		if _, err := tc.tool.Handler(ctx, makeTasksCall(tc.args)); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
			t.Errorf("%s handler missing ID expected uncertain_outcome, got %v", tc.tool.Name, err)
		}
	}

	// fetchTaskListStrict / fetchTaskStrict reject mismatched returned IDs.
	f.setHandler(tasks.SlugGetTaskList, func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "log_id": "l", "data": map[string]any{"id": "wrong_list", "title": "Wrong"}}
	})
	if _, err := fetchTaskListStrict(ctx, acc.Client.tasks, "list_main"); err == nil || !strings.Contains(err.Error(), "not_found") {
		t.Fatalf("fetchTaskListStrict mismatch expected not_found, got %v", err)
	}
	f.setHandler(tasks.SlugGetTask, func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "log_id": "l", "data": map[string]any{"id": "wrong_task", "title": "Wrong"}}
	})
	if _, err := fetchTaskStrict(ctx, acc.Client.tasks, "list_main", "task_open"); err == nil || !strings.Contains(err.Error(), "not_found") {
		t.Fatalf("fetchTaskStrict mismatch expected not_found, got %v", err)
	}
}

// TestLimitsSubtasksAssignedTasksDueTimeAndVerifiedActions verifies R10:
// Unicode character limits (1,024 title, 8,192 notes) at exact limit and +1,
// due date with time rejection, empty notes refusal and applied-field check on
// update_task, subtask summaries on delete_task/complete_task/move_task,
// assigned task warnings (Docs/Chat), hidden/assigned reporting on
// delete_task_list, and verifyActionConfirmation on delete/clear.
func TestLimitsSubtasksAssignedTasksDueTimeAndVerifiedActions(t *testing.T) {
	ctx := context.Background()
	f, st := newFakeWriteServer(t)
	reg := newTestRegistry(t, f)

	allTools := append(writeTools(reg), deleteTools(reg)...)
	createTask := findTasksTool(t, allTools, "create_task")
	updateTask := findTasksTool(t, allTools, "update_task")
	completeTask := findTasksTool(t, allTools, "complete_task")
	moveTask := findTasksTool(t, allTools, "move_task")
	createList := findTasksTool(t, allTools, "create_task_list")
	renameList := findTasksTool(t, allTools, "rename_task_list")
	clearTasks := findTasksTool(t, allTools, "clear_completed_tasks")
	deleteTask := findTasksTool(t, allTools, "delete_task")
	deleteList := findTasksTool(t, allTools, "delete_task_list")

	// 1. Exact Unicode character limits with accents (2-byte) and emojis (4-byte) PASS; +1 FAILS.
	exactTitle := strings.Repeat("ç🚀", maxTaskTitleChars/2)
	overTitle := exactTitle + "é"
	exactNotes := strings.Repeat("ã🔥", maxTaskNotesChars/2)
	overNotes := exactNotes + "ó"
	if utf8.RuneCountInString(exactTitle) != maxTaskTitleChars || len(exactTitle) <= maxTaskTitleChars {
		t.Fatalf("exactTitle sanity failed")
	}
	if utf8.RuneCountInString(exactNotes) != maxTaskNotesChars || len(exactNotes) <= maxTaskNotesChars {
		t.Fatalf("exactNotes sanity failed")
	}
	if _, err := createTask.Preview(ctx, makeTasksCall(map[string]any{"title": exactTitle, "notes": exactNotes})); err != nil {
		t.Fatalf("exact title & notes preview failed: %v", err)
	}
	if _, err := createTask.Handler(ctx, makeTasksCall(map[string]any{"title": exactTitle, "notes": exactNotes})); err != nil {
		t.Fatalf("exact title & notes handler failed: %v", err)
	}
	for _, tc := range []struct {
		tl   sdkmcp.Tool
		args map[string]any
	}{
		{createTask, map[string]any{"title": overTitle}},
		{createTask, map[string]any{"title": "ok", "notes": overNotes}},
		{updateTask, map[string]any{"task_id": "task_open", "title": overTitle}},
		{updateTask, map[string]any{"task_id": "task_open", "notes": overNotes}},
		{createList, map[string]any{"title": overTitle}},
		{renameList, map[string]any{"task_list_id": "list_work", "title": overTitle}},
	} {
		if _, err := tc.tl.Preview(ctx, makeTasksCall(tc.args)); err == nil {
			t.Errorf("%s preview over-limit expected error", tc.tl.Name)
		}
		if _, err := tc.tl.Handler(ctx, makeTasksCall(tc.args)); err == nil {
			t.Errorf("%s handler over-limit expected error", tc.tl.Name)
		}
	}

	// 2. Due date with time-of-day is rejected with explicit explanation.
	for _, dueWithTime := range []string{"2027-02-10T14:30:00Z", "2027-02-10 09:00"} {
		if _, err := createTask.Preview(ctx, makeTasksCall(map[string]any{"title": "T", "due": dueWithTime})); err == nil || !strings.Contains(err.Error(), "calendar date") {
			t.Errorf("due=%q expected calendar date explanation, got %v", dueWithTime, err)
		}
	}

	// 3. update_task with empty notes is refused clearly (omitzero in SDK).
	if _, err := updateTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_open", "notes": ""})); err == nil || !strings.Contains(err.Error(), "Clearing \"notes\"") {
		t.Errorf("empty notes preview expected clear refusal, got %v", err)
	}
	if _, err := updateTask.Handler(ctx, makeTasksCall(map[string]any{"task_id": "task_open", "notes": "   "})); err == nil || !strings.Contains(err.Error(), "Clearing \"notes\"") {
		t.Errorf("empty notes handler expected clear refusal, got %v", err)
	}

	// 4. Subtasks in delete_task, complete_task, and move_task (exact, >5, paginated, unknown).
	st.mu.Lock()
	st.extraListTasks = 6
	st.mu.Unlock()
	if prev, err := deleteTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_parent"})); err != nil || !strings.Contains(prev.Summary, "6 subtask(s)") || !strings.Contains(prev.Summary, ", ...") {
		t.Fatalf("delete_task >5 subtasks preview: %v %s", err, prev.Summary)
	}
	if prev, err := completeTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_parent"})); err != nil || !strings.Contains(prev.Summary, "6 subtask(s)") || !strings.Contains(prev.Summary, "marks its subtasks as completed") {
		t.Fatalf("complete_task subtasks preview: %v %s", err, prev.Summary)
	}
	if prev, err := moveTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_parent", "destination_task_list_id": "list_work"})); err != nil || !strings.Contains(prev.Summary, "6 subtask(s)") || !strings.Contains(prev.Summary, "moves its subtasks") {
		t.Fatalf("move_task subtasks preview: %v %s", err, prev.Summary)
	}
	// Exact <=5 subtasks.
	st.mu.Lock()
	st.extraListTasks = 2
	st.mu.Unlock()
	if prev, err := deleteTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_parent"})); err != nil || !strings.Contains(prev.Summary, "2 subtask(s)") || strings.Contains(prev.Summary, ", ...") {
		t.Fatalf("delete_task 2 subtasks preview: %v %s", err, prev.Summary)
	}
	// Paginated subtasks.
	st.mu.Lock()
	st.paginatedList = true
	st.mu.Unlock()
	if prev, err := deleteTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_parent"})); err != nil || !strings.Contains(prev.Summary, "at least 2 subtask(s) (paginated") {
		t.Fatalf("delete_task paginated subtasks preview: %v %s", err, prev.Summary)
	}
	// Unreadable subtasks -> unknown.
	st.mu.Lock()
	st.failListTasks = true
	st.mu.Unlock()
	if prev, err := deleteTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_parent"})); err != nil || !strings.Contains(prev.Summary, "Subtasks: unknown") {
		t.Fatalf("delete_task unknown subtasks preview: %v %s", err, prev.Summary)
	}
	st.mu.Lock()
	st.failListTasks = false
	st.paginatedList = false
	st.extraListTasks = 1
	st.mu.Unlock()

	// 5. Assigned task warning (DOCUMENT -> Google Docs, SPACE -> Google Chat, other -> external assignment surface).
	for _, tc := range []struct {
		surface string
		want    string
	}{
		{"DOCUMENT", "Google Docs"},
		{"SPACE", "Google Chat"},
		{"", "external assignment surface"},
	} {
		st.mu.Lock()
		tOpen := st.tasks["task_open"]
		tOpen.Assigned = true
		tOpen.AssignmentSurface = tc.surface
		st.tasks["task_open"] = tOpen
		st.mu.Unlock()
		if prev, err := deleteTask.Preview(ctx, makeTasksCall(map[string]any{"task_id": "task_open"})); err != nil || !strings.Contains(prev.Summary, tc.want) || !strings.Contains(prev.Summary, "original task") {
			t.Fatalf("assigned task (%q) preview: err=%v summary=%s", tc.surface, err, prev.Summary)
		}
	}

	// 6. delete_task_list refuses @default and counts hidden tasks + warns assigned=unknown.
	if _, err := deleteList.Preview(ctx, makeTasksCall(map[string]any{"task_list_id": "@default"})); err == nil || !strings.Contains(err.Error(), "@default") {
		t.Fatalf("delete_task_list @default preview expected error, got %v", err)
	}
	if _, err := deleteList.Handler(ctx, makeTasksCall(map[string]any{"task_list_id": "@default"})); err == nil || !strings.Contains(err.Error(), "@default") {
		t.Fatalf("delete_task_list @default handler expected error, got %v", err)
	}
	if prev, err := deleteList.Preview(ctx, makeTasksCall(map[string]any{"task_list_id": "list_work"})); err != nil || !strings.Contains(prev.Summary, "including 1 hidden") || !strings.Contains(prev.Summary, "Assigned tasks: unknown") {
		t.Fatalf("delete_task_list hidden+assigned preview: err=%v summary=%s", err, prev.Summary)
	}

	// 7. update_task returns uncertain_outcome when API ignores a requested field change.
	f.setHandler(tasks.SlugEditTask, func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_ignored",
			"data":       map[string]any{"id": "task_open", "title": "Enviar proposta", "status": statusNeedsAction},
		}
	})
	if _, err := updateTask.Handler(ctx, makeTasksCall(map[string]any{"task_id": "task_open", "title": "Novo Titulo"})); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
		t.Fatalf("update_task unapplied field expected uncertain_outcome, got %v", err)
	}

	// 8. verifyActionConfirmation on delete_task, delete_task_list, clear_completed_tasks.
	for _, tc := range []struct {
		name string
		res  tasks.ToolResult
		want string
	}{
		{"success_false", tasks.ToolResult{LogID: "l1", Data: json.RawMessage(`{"success":false}`)}, "uncertain_outcome"},
		{"error_field", tasks.ToolResult{LogID: "l1", Data: json.RawMessage(`{"error":"failed"}`)}, "uncertain_outcome"},
		{"id_mismatch", tasks.ToolResult{LogID: "l1", Data: json.RawMessage(`{"id":"other"}`)}, "uncertain_outcome"},
		{"no_confirmation", tasks.ToolResult{Data: json.RawMessage(`{}`)}, "uncertain_outcome"},
	} {
		if err := verifyActionConfirmation(tc.res, "expected_id", "delete_task"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("verifyActionConfirmation(%s) = %v, want %q", tc.name, err, tc.want)
		}
	}
	if err := verifyActionConfirmation(tasks.ToolResult{Data: json.RawMessage(`{"deleted":true}`)}, "expected_id", "delete_task"); err != nil {
		t.Errorf("verifyActionConfirmation(deleted:true) expected nil, got %v", err)
	}

	// End-to-end unconfirmed responses on delete_task, delete_task_list, clear_completed_tasks.
	for _, slug := range []string{tasks.SlugDeleteTask, tasks.SlugDeleteTaskList, tasks.SlugClearTasks} {
		f.setHandler(slug, func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"success": false}}
		})
	}
	for _, tc := range []struct {
		tl   sdkmcp.Tool
		args map[string]any
	}{
		{deleteTask, map[string]any{"task_id": "task_open"}},
		{deleteList, map[string]any{"task_list_id": "list_work"}},
		{clearTasks, map[string]any{}},
	} {
		if _, err := tc.tl.Handler(ctx, makeTasksCall(tc.args)); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
			t.Errorf("%s unconfirmed response expected uncertain_outcome, got %v", tc.tl.Name, err)
		}
	}
}
