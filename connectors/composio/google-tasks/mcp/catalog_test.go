package tasksmcp

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// TestOperationCatalogExhaustiveAndContract verifies R8: every exported
// context-accepting method on *tasks.Client is classified in OperationCatalog()
// and every exposed operation hits its real Composio Google Tasks route.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	ctx := context.Background()
	f, _ := newFakeWriteServer(t)
	f.setHandler(tasks.SlugListTaskLists, func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"log_id":     "log_list_lists",
			"data": map[string]any{
				"items": []map[string]any{
					{"id": "list_main", "title": "Pessoal"},
					{"id": "list_work", "title": "Trabalho"},
				},
			},
		}
	})

	reg := newTestRegistry(t, f)

	// Record HTTP method + path on every Composio tool call.
	var rec mcptest.RequestRecorder
	origHandler := f.server.Config.Handler
	f.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		origHandler.ServeHTTP(w, r)
	})

	cat := OperationCatalog()
	seen := make(map[string]CatalogEntry, len(cat))
	mcEntries := make([]mcptest.CatalogEntry, 0, len(cat))
	for _, e := range cat {
		if e.SDKMethod == "" {
			t.Fatal("catalog entry with empty SDKMethod")
		}
		if _, dup := seen[e.SDKMethod]; dup {
			t.Fatalf("duplicate catalog entry: %s", e.SDKMethod)
		}
		seen[e.SDKMethod] = e
		switch e.Status {
		case StatusExposed:
			if e.ToolName == "" || e.Group == "" {
				t.Fatalf("exposed entry %s missing ToolName or Group", e.SDKMethod)
			}
			mcEntries = append(mcEntries, mcptest.CatalogEntry{
				Operation: e.SDKMethod,
				Group:     e.Group,
				Tool:      e.ToolName,
			})
		case StatusExcluded:
			if strings.TrimSpace(e.Reason) == "" {
				t.Fatalf("excluded entry %s missing Reason", e.SDKMethod)
			}
			mcEntries = append(mcEntries, mcptest.CatalogEntry{
				Operation:      e.SDKMethod,
				ExcludedReason: e.Reason,
			})
		default:
			t.Fatalf("unknown catalog status %q for %s", e.Status, e.SDKMethod)
		}
	}

	ctxType := reflect.TypeFor[context.Context]()
	cliType := reflect.TypeFor[*tasks.Client]()
	var discovered []string
	for i := range cliType.NumMethod() {
		m := cliType.Method(i)
		if m.Type.NumIn() < 2 || !m.Type.In(1).Implements(ctxType) {
			continue
		}
		name := "Client." + m.Name
		discovered = append(discovered, name)
		if _, ok := seen[name]; !ok {
			t.Errorf("SDK method %s is missing from OperationCatalog()", name)
		}
	}

	srv, err := NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
		sdkmcp.WithGroups(groupTasksWrite, groupPermanentDelete),
	}, WithTasksWrite(), WithPermanentDelete())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := openHarness(t, srv)

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          mcEntries,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
		Probes: map[string]mcptest.RouteProbe{
			"Client.ListTaskLists": {
				Arguments:    map[string]any{},
				Method:       http.MethodPost,
				PathContains: tasks.SlugListTaskLists,
			},
			"Client.GetTaskList": {
				Arguments:    map[string]any{"task_list_id": "list_main"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugGetTaskList,
			},
			"Client.ListTasks": {
				Arguments:    map[string]any{"task_list_id": "list_main"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugListTasks,
			},
			"Client.GetTask": {
				Arguments:    map[string]any{"task_list_id": "list_main", "task_id": "task_open"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugGetTask,
			},
			"Client.InsertTask": {
				Arguments:    map[string]any{"task_list_id": "list_main", "title": "Tarefa contrato"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugInsertTask,
				Confirmed:    true,
			},
			"Client.EditTask": {
				Arguments:    map[string]any{"task_list_id": "list_main", "task_id": "task_open", "title": "Editada contrato"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugEditTask,
				Confirmed:    true,
			},
			"Client.MoveTask": {
				Arguments:    map[string]any{"task_list_id": "list_main", "task_id": "task_open", "destination_task_list_id": "list_work"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugMoveTask,
				Confirmed:    true,
			},
			"Client.CreateTaskList": {
				Arguments:    map[string]any{"title": "Lista contrato"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugCreateTaskList,
				Confirmed:    true,
			},
			"Client.EditTaskList": {
				Arguments:    map[string]any{"task_list_id": "list_work", "title": "Trabalho contrato"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugEditTaskList,
				Confirmed:    true,
			},
			"Client.ClearTasks": {
				Arguments:    map[string]any{"task_list_id": "list_main"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugClearTasks,
				Confirmed:    true,
			},
			"Client.DeleteTask": {
				Arguments:    map[string]any{"task_list_id": "list_main", "task_id": "task_open"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugDeleteTask,
				Confirmed:    true,
			},
			"Client.DeleteTaskList": {
				Arguments:    map[string]any{"task_list_id": "list_work"},
				Method:       http.MethodPost,
				PathContains: tasks.SlugDeleteTaskList,
				Confirmed:    true,
			},
		},
	})
}
