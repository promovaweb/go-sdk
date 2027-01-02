package notionmcp_test

import (
	"context"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	notionmcp "github.com/promovaweb/go-sdk/connectors/composio/notion/mcp"
)

// TestAllWriteAndDeletePreviewsCoverInputSchema proves that every write and
// archive tool surfaces every InputSchema property in its confirmation preview.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	t.Parallel()

	fake := newFakeNotionServer()
	defer fake.Close()

	reg := notionmcp.NewAccountRegistry(notionmcp.WithCustomHosts())
	if err := reg.Register("local", notionmcp.Account{
		Alias:              "workspace",
		Label:              "Notion Equipe",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_notion",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := notionmcp.Module(reg, notionmcp.WithArchive())

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_page": {{
				Account: "workspace",
				Arguments: map[string]any{
					"parent_id": "pg_root",
					"title":     "Guia Novo",
					"markdown":  "# Secao 1",
					"icon":      "📘",
				},
				AlternateArguments: map[string]any{"title": "Outro Guia"},
				Expect: map[string]string{
					"parent_id": "pg_root",
					"title":     "Guia Novo",
					"markdown":  "# Secao 1",
					"icon":      "📘",
				},
			}},
			"append_content": {{
				Account: "workspace",
				Arguments: map[string]any{
					"parent_id": "pg_1",
					"text":      "Paragrafo extra",
				},
				AlternateArguments: map[string]any{"text": "Outro texto"},
				Expect: map[string]string{
					"parent_id": "pg_1",
					"text":      "Paragrafo extra",
				},
			}},
			"update_page_markdown": {{
				Account: "workspace",
				Arguments: map[string]any{
					"page_id":  "pg_1",
					"markdown": "# Conteudo Novo",
				},
				AlternateArguments: map[string]any{"markdown": "# Outro"},
				Expect: map[string]string{
					"page_id":  "pg_1",
					"markdown": "# Conteudo Novo",
				},
			}},
			"create_database_item": {{
				Account: "workspace",
				Arguments: map[string]any{
					"database_id": "db_1",
					"title_name":  "Nome",
					"title_value": "Entrega X",
					"content":     "Detalhes da entrega",
				},
				AlternateArguments: map[string]any{"title_value": "Outra Entrega"},
				Expect: map[string]string{
					"database_id": "db_1",
					"title_name":  "Nome",
					"title_value": "Entrega X",
					"content":     "Detalhes da entrega",
				},
			}},
			"create_comment": {{
				Account: "workspace",
				Arguments: map[string]any{
					"parent_page_id": "pg_1",
					"discussion_id":  "disc_1",
					"text":           "Aprovado!",
				},
				AlternateArguments: map[string]any{"text": "Revisar"},
				Expect: map[string]string{
					"parent_page_id": "pg_1",
					"discussion_id":  "disc_1",
					"text":           "Aprovado!",
				},
			}},
			"duplicate_page": {{
				Account: "workspace",
				Arguments: map[string]any{
					"page_id":   "pg_1",
					"parent_id": "pg_root",
					"title":     "Copia Q1",
				},
				AlternateArguments: map[string]any{"title": "Outra Copia"},
				Expect: map[string]string{
					"page_id":   "pg_1",
					"parent_id": "pg_root",
					"title":     "Copia Q1",
				},
			}},
			"move_page": {{
				Account: "workspace",
				Arguments: map[string]any{
					"page_id": "pg_1",
					"parent":  "pg_dest",
				},
				AlternateArguments: map[string]any{"parent": "pg_other"},
				Expect: map[string]string{
					"page_id": "pg_1",
					"parent":  "pg_dest",
				},
			}},
			"archive_page": {{
				Account:   "workspace",
				Arguments: map[string]any{"page_id": "pg_1"},
				Expect:    map[string]string{"page_id": "pg_1"},
			}},
			"restore_page": {{
				Account:            "workspace",
				Arguments:          map[string]any{"page_id": "pg_archived"},
				AlternateArguments: map[string]any{"page_id": "pg_trash_2"},
				Expect:             map[string]string{"page_id": "pg_archived"},
			}},
			"delete_block": {{
				Account:   "workspace",
				Arguments: map[string]any{"block_id": "blk_1"},
				Expect:    map[string]string{"block_id": "blk_1"},
			}},
		},
	})
}
