package tasksmcp

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// tasksPreviewSamples defines deterministic arguments for every confirmed tool
// so mcp/docs/tools.pt.json records real live confirmation previews.
func tasksPreviewSamples() map[string]mcptest.PreviewSample {
	const acc = "pessoal"
	return map[string]mcptest.PreviewSample{
		"tasks_create_task": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_main",
				"title":        "Revisar contrato 2027",
				"notes":        "Conferir cláusula de renovação",
				"due":          "2027-02-20",
			},
		},
		"tasks_update_task": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_main",
				"task_id":      "task_open",
				"title":        "Enviar proposta final",
				"due":          "2027-02-25",
			},
		},
		"tasks_complete_task": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_main",
				"task_id":      "task_open",
			},
		},
		"tasks_reopen_task": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_main",
				"task_id":      "task_done",
			},
		},
		"tasks_move_task": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id":             "list_main",
				"task_id":                  "task_open",
				"destination_task_list_id": "list_work",
			},
		},
		"tasks_create_task_list": {
			Account: acc,
			Arguments: map[string]any{
				"title": "Projeto Q2",
			},
		},
		"tasks_rename_task_list": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_work",
				"title":        "Projetos Equipe",
			},
		},
		"tasks_clear_completed_tasks": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_main",
			},
		},
		"tasks_delete_task": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_main",
				"task_id":      "task_open",
			},
		},
		"tasks_delete_task_list": {
			Account: acc,
			Arguments: map[string]any{
				"task_list_id": "list_work",
			},
		},
	}
}

// TestToolDocsUpToDate verifies R9: mcp/docs/tools.md, mcp/docs/tools.json,
// and every real confirmation_example in mcp/docs/tools.pt.json match the live
// Google Tasks MCP module.
func TestToolDocsUpToDate(t *testing.T) {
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
	mod := Module(reg, WithTasksWrite(), WithPermanentDelete())

	previews, err := mcptest.RecordPreviews(context.Background(), mod, tasksPreviewSamples(), nil)
	if err != nil {
		t.Fatalf("mcptest.RecordPreviews: %v", err)
	}

	cfg := tooldocs.Config{
		Version:          Version,
		Title:            "Ferramentas do servidor MCP do Google Tarefas",
		ExpectedPreviews: previews,
	}

	const (
		ptPath   = "docs/tools.pt.json"
		mdPath   = "docs/tools.md"
		jsonPath = "docs/tools.json"
	)

	if os.Getenv("UPDATE_TOOLDOCS") == "1" {
		if err := mcptest.UpdateCatalogPreviews(ptPath, previews); err != nil {
			t.Fatalf("mcptest.UpdateCatalogPreviews: %v", err)
		}
		if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
			t.Fatalf("tooldocs.WriteFiles: %v", err)
		}
	}

	tooldocs.AssertUpToDate(t, mod, cfg, ptPath, mdPath, jsonPath)
}
