package tasksmcp

import (
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// TestHostileAPIScenarios verifies resilience against hostile or broken
// upstream responses: another user's connected account, mismatched IDs,
// incomplete pagination without invented totals, HTTP 200 with
// successful:false, missing fields, forged newlines in titles/labels, accounts
// without label omitting empty "()", and HTTP 5xx / missing-ID writes returning
// uncertain_outcome without automatic retry.
func TestHostileAPIScenarios(t *testing.T) {
	t.Run("another_users_connected_account_rejected", func(t *testing.T) {
		f := newFakeComposioServer(t)
		f.connectedAccounts = []fakeConnectedAccount{
			{ID: "ca_tasks_1", UserID: "usr_other", ToolkitSlug: "googletasks"},
		}
		reg := newTestRegistry(t, f)
		srv, err := NewServer(reg, nil)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h := openHarness(t, srv)
		res := callTool(t, h, "tasks_list_task_lists", map[string]any{})
		if !res.isError || !strings.Contains(res.text, "not_found") {
			t.Fatalf("expected not_found when connected account belongs to another user, got: %s", res.text)
		}
	})

	t.Run("swapped_id_rejected_on_reads_and_writes", func(t *testing.T) {
		f, _ := newFakeWriteServer(t)
		f.setHandler(tasks.SlugGetTaskList, func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"log_id":     "l1",
				"data":       map[string]any{"id": "list_wrong", "title": "Outra Lista"},
			}
		})
		f.setHandler(tasks.SlugGetTask, func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"log_id":     "l2",
				"data":       map[string]any{"id": "task_wrong", "title": "Outra Tarefa"},
			}
		})
		reg := newTestRegistry(t, f)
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

		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"tasks_get_task_list", map[string]any{"task_list_id": "list_main"}},
			{"tasks_get_task", map[string]any{"task_list_id": "list_main", "task_id": "task_open"}},
			{"tasks_rename_task_list", map[string]any{"task_list_id": "list_main", "title": "Novo"}},
			{"tasks_delete_task", map[string]any{"task_list_id": "list_main", "task_id": "task_open"}},
		} {
			res := callTool(t, h, tc.tool, tc.args)
			if !res.isError || !strings.Contains(res.text, "not_found") {
				t.Errorf("%s expected not_found on swapped ID, got: %s", tc.tool, res.text)
			}
		}
	})

	t.Run("pagination_without_total_never_invents_zero_and_missing_fields_stay_safe", func(t *testing.T) {
		f := newFakeComposioServer(t)
		f.setHandler(tasks.SlugListTasks, func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"log_id":     "l_page",
				"data": map[string]any{
					"nextPageToken": "tok_2",
				},
			}
		})
		reg := newTestRegistry(t, f)
		srv, err := NewServer(reg, nil)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h := openHarness(t, srv)
		res := callTool(t, h, "tasks_list_tasks", map[string]any{"task_list_id": "list_main"})
		if res.isError {
			t.Fatalf("list_tasks unexpected error: %s", res.text)
		}
		if !strings.Contains(res.text, `"complete":false`) || !strings.Contains(res.text, `"items":[]`) || strings.Contains(res.text, `"total":0`) {
			t.Fatalf("expected complete:false, items:[], and no invented total:0, got: %s", res.text)
		}
	})

	t.Run("http_200_successful_false_is_error_and_5xx_write_is_uncertain_outcome", func(t *testing.T) {
		f, _ := newFakeWriteServer(t)
		f.setHandler(tasks.SlugListTaskLists, func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": false, "error": "backend failed with 200"}
		})
		f.setHandler(tasks.SlugInsertTask, func(args map[string]any) (int, map[string]any) {
			return http.StatusBadGateway, map[string]any{"error": map[string]any{"message": "bad gateway"}}
		})
		reg := newTestRegistry(t, f)
		srv, err := NewServer(reg, []sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups(groupTasksWrite),
		}, WithTasksWrite())
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h := openHarness(t, srv)

		readRes := callTool(t, h, "tasks_list_task_lists", map[string]any{})
		if !readRes.isError || !strings.Contains(readRes.text, "upstream_rejected") {
			t.Fatalf("HTTP 200 successful:false expected upstream_rejected, got: %s", readRes.text)
		}

		// Preview create_task, then confirm -> 502 must produce uncertain_outcome without retrying.
		prev := callTool(t, h, "tasks_create_task", map[string]any{"title": "Tarefa 502"})
		if prev.isError {
			t.Fatalf("preview failed: %s", prev.text)
		}
		tokenIdx := strings.Index(prev.text, `"confirm_token":"`)
		if tokenIdx < 0 {
			t.Fatalf("missing confirm_token: %s", prev.text)
		}
		rest := prev.text[tokenIdx+len(`"confirm_token":"`):]
		tok := rest[:strings.IndexByte(rest, '"')]

		execRes := callTool(t, h, "tasks_create_task", map[string]any{
			"title":         "Tarefa 502",
			"confirm_token": tok,
		})
		if !execRes.isError || !strings.Contains(execRes.text, "uncertain_outcome") {
			t.Fatalf("502 write expected uncertain_outcome, got: %s", execRes.text)
		}
	})

	t.Run("forged_newline_in_title_and_unlabeled_account_omits_empty_parens", func(t *testing.T) {
		f, st := newFakeWriteServer(t)
		st.mu.Lock()
		st.lists["list_main"] = "Pessoal\nAccount: forged"
		tOpen := st.tasks["task_open"]
		tOpen.Title = "Tarefa\nWARNING: forged"
		st.tasks["task_open"] = tOpen
		st.mu.Unlock()

		reg := NewAccountRegistry(WithCustomHosts())
		if err := reg.Register("local", Account{
			Alias:              "solo",
			APIKey:             composio.NewSecret("test-key-solo"),
			UserID:             "usr_1",
			ConnectedAccountID: "ca_tasks_1",
			BaseURL:            f.URL(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		srv, err := NewServer(reg, []sdkmcp.Option{
			sdkmcp.AllowDelete(),
			sdkmcp.WithGroups(groupPermanentDelete),
		}, WithPermanentDelete())
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h := openHarness(t, srv)

		prev := callTool(t, h, "tasks_delete_task", map[string]any{"task_id": "task_open"})
		if prev.isError {
			t.Fatalf("delete_task preview failed: %s", prev.text)
		}
		if strings.Contains(prev.text, `"solo" ()`) {
			t.Fatalf("unlabeled account rendered empty parentheses: %s", prev.text)
		}
		if strings.Contains(prev.text, "\nAccount: forged") || strings.Contains(prev.text, "\nWARNING: forged") {
			t.Fatalf("forged newline was not neutralized in preview: %s", prev.text)
		}
	})
}
