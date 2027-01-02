package sdkmcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/core/identity"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestResourcesPromptsAndCompletion(t *testing.T) {
	t.Parallel()

	var gotResourceActor identity.Actor
	var gotResourceTenant string
	var gotPromptActor identity.Actor
	var gotPromptTenant string
	var gotCompleteActor identity.Actor
	var gotCompleteTenant string

	mod := sdkmcp.Module{
		Name: "notes",
		Tools: []sdkmcp.Tool{
			{
				Name:        "ping",
				Description: "Ping tool",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("Ping"),
				Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
					return map[string]any{"pong": true}, nil
				},
			},
		},
		Resources: []sdkmcp.Resource{
			{
				URI:         "notes://welcome",
				Name:        "welcome",
				Title:       "Welcome Note",
				Description: "Static welcome note",
				MIMEType:    "text/plain",
				Handler: func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
					gotResourceActor, _ = identity.FromContext(ctx)
					gotResourceTenant, _ = tenant.FromContext(ctx)
					return &mcp.ReadResourceResult{
						Contents: []*mcp.ResourceContents{
							{URI: req.Params.URI, MIMEType: "text/plain", Text: "hello world"},
						},
					}, nil
				},
			},
		},
		ResourceTemplates: []sdkmcp.ResourceTemplate{
			{
				URITemplate: "notes://items/{id}",
				Name:        "note-item",
				Description: "Dynamic note by ID",
				MIMEType:    "text/plain",
				Handler: func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
					return &mcp.ReadResourceResult{
						Contents: []*mcp.ResourceContents{
							{URI: req.Params.URI, MIMEType: "text/plain", Text: "item:" + req.Params.URI},
						},
					}, nil
				},
			},
		},
		Prompts: []sdkmcp.Prompt{
			{
				Name:        "summarize",
				Title:       "Summarize Note",
				Description: "Summarizes a note",
				Arguments: []sdkmcp.PromptArgument{
					{Name: "topic", Description: "Topic to summarize", Required: true},
				},
				Handler: func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
					gotPromptActor, _ = identity.FromContext(ctx)
					gotPromptTenant, _ = tenant.FromContext(ctx)
					return &mcp.GetPromptResult{
						Description: "Summary prompt",
						Messages: []*mcp.PromptMessage{
							{
								Role:    "user",
								Content: &mcp.TextContent{Text: "Summarize " + req.Params.Arguments["topic"]},
							},
						},
					}, nil
				},
			},
		},
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "notes-mcp", Version: "0.2.0"}),
		sdkmcp.WithModule(mod),
		sdkmcp.WithCompletionHandler(func(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
			gotCompleteActor, _ = identity.FromContext(ctx)
			gotCompleteTenant, _ = tenant.FromContext(ctx)
			return &mcp.CompleteResult{
				Completion: mcp.CompletionResultDetails{
					Values: []string{req.Params.Argument.Value + "-alpha", req.Params.Argument.Value + "-beta"},
				},
			}, nil
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}

	// Duplicate registration must fail.
	if err := srv.AddResource(sdkmcp.Resource{
		URI: "notes://welcome", Name: "dup", Handler: mod.Resources[0].Handler,
	}); err == nil {
		t.Fatal("expected error on duplicate resource URI")
	}
	if err := srv.AddPrompt(sdkmcp.Prompt{
		Name: "summarize", Handler: mod.Prompts[0].Handler,
	}); err == nil {
		t.Fatal("expected error on duplicate prompt name")
	}

	// Connect an in-memory client with an authenticated actor + tenant on context.
	ctx := identity.WithActor(context.Background(), identity.Actor{
		ID:       "user-42",
		Type:     identity.TypeUser,
		TenantID: "acme",
		Scopes:   []string{auth.ScopeRead},
	})
	ctx, err = tenant.WithTenant(ctx, "acme")
	if err != nil {
		t.Fatalf("tenant.WithTenant: %v", err)
	}

	ct, st := mcp.NewInMemoryTransports()
	ss, err := srv.MCPServer().Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	// Resources list & read.
	resList, err := cs.ListResources(ctx, &mcp.ListResourcesParams{})
	if err != nil {
		t.Fatalf("ListResources: %v", err)
	}
	if len(resList.Resources) != 1 || resList.Resources[0].URI != "notes://welcome" {
		t.Fatalf("unexpected resources: %+v", resList.Resources)
	}

	readRes, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "notes://welcome"})
	if err != nil {
		t.Fatalf("ReadResource: %v", err)
	}
	if len(readRes.Contents) != 1 || readRes.Contents[0].Text != "hello world" {
		t.Fatalf("unexpected resource content: %+v", readRes.Contents)
	}
	if gotResourceActor.ID != "user-42" || gotResourceTenant != "acme" {
		t.Fatalf("resource context mismatch: actor=%+v tenant=%q", gotResourceActor, gotResourceTenant)
	}

	// Resource templates list & read.
	tplList, err := cs.ListResourceTemplates(ctx, &mcp.ListResourceTemplatesParams{})
	if err != nil {
		t.Fatalf("ListResourceTemplates: %v", err)
	}
	if len(tplList.ResourceTemplates) != 1 || tplList.ResourceTemplates[0].URITemplate != "notes://items/{id}" {
		t.Fatalf("unexpected templates: %+v", tplList.ResourceTemplates)
	}
	tplRead, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "notes://items/99"})
	if err != nil {
		t.Fatalf("ReadResource template: %v", err)
	}
	if len(tplRead.Contents) != 1 || tplRead.Contents[0].Text != "item:notes://items/99" {
		t.Fatalf("unexpected template content: %+v", tplRead.Contents)
	}

	// Prompts list & get.
	promptList, err := cs.ListPrompts(ctx, &mcp.ListPromptsParams{})
	if err != nil {
		t.Fatalf("ListPrompts: %v", err)
	}
	if len(promptList.Prompts) != 1 || promptList.Prompts[0].Name != "summarize" {
		t.Fatalf("unexpected prompts: %+v", promptList.Prompts)
	}
	promptRes, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{
		Name:      "summarize",
		Arguments: map[string]string{"topic": "go-sdk"},
	})
	if err != nil {
		t.Fatalf("GetPrompt: %v", err)
	}
	if len(promptRes.Messages) != 1 {
		t.Fatalf("unexpected prompt messages: %+v", promptRes.Messages)
	}
	if gotPromptActor.ID != "user-42" || gotPromptTenant != "acme" {
		t.Fatalf("prompt context mismatch: actor=%+v tenant=%q", gotPromptActor, gotPromptTenant)
	}

	// Completion.
	compRes, err := cs.Complete(ctx, &mcp.CompleteParams{
		Ref:      &mcp.CompleteReference{Type: "ref/prompt", Name: "summarize"},
		Argument: mcp.CompleteParamsArgument{Name: "topic", Value: "sdk"},
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if len(compRes.Completion.Values) != 2 || compRes.Completion.Values[0] != "sdk-alpha" {
		t.Fatalf("unexpected completion values: %+v", compRes.Completion.Values)
	}
	if gotCompleteActor.ID != "user-42" || gotCompleteTenant != "acme" {
		t.Fatalf("completion context mismatch: actor=%+v tenant=%q", gotCompleteActor, gotCompleteTenant)
	}
}

func TestServerCatalog(t *testing.T) {
	t.Parallel()

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "catalog-srv", Version: "0.2.0"}),
		sdkmcp.WithModule(sdkmcp.Module{
			Name: "crm",
			Tools: []sdkmcp.Tool{
				{
					Name:        "list_contacts",
					Description: "List CRM contacts",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("List Contacts"),
					Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
						return map[string]any{"ok": true}, nil
					},
				},
			},
		}),
		sdkmcp.WithResource(sdkmcp.Resource{
			URI:         "crm://schema",
			Name:        "schema",
			Description: "CRM schema",
			MIMEType:    "application/json",
			Handler: func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
				return &mcp.ReadResourceResult{}, nil
			},
		}),
		sdkmcp.WithPrompt(sdkmcp.Prompt{
			Name:        "draft_email",
			Description: "Draft a contact email",
			Arguments:   []sdkmcp.PromptArgument{{Name: "contact_id", Required: true}},
			Handler: func(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
				return &mcp.GetPromptResult{}, nil
			},
		}),
		sdkmcp.WithCompletionHandler(func(_ context.Context, _ *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
			return &mcp.CompleteResult{}, nil
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}

	cat := srv.Catalog()
	if cat.Server.Name != "catalog-srv" || !cat.HasCompletion {
		t.Fatalf("unexpected catalog header: %+v", cat)
	}
	if len(cat.Tools) != 1 || cat.Tools[0].Name != "crm_list_contacts" || cat.Tools[0].LocalName != "list_contacts" {
		t.Fatalf("unexpected catalog tools: %+v", cat.Tools)
	}
	if len(cat.Resources) != 1 || cat.Resources[0].URI != "crm://schema" {
		t.Fatalf("unexpected catalog resources: %+v", cat.Resources)
	}
	if len(cat.Prompts) != 1 || cat.Prompts[0].Name != "draft_email" || len(cat.Prompts[0].Arguments) != 1 {
		t.Fatalf("unexpected catalog prompts: %+v", cat.Prompts)
	}

	raw, err := json.Marshal(cat)
	if err != nil || len(raw) == 0 {
		t.Fatalf("Catalog JSON marshal failed: err=%v", err)
	}
}

func TestCallToolInProcess(t *testing.T) {
	t.Parallel()

	var deletedID string
	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "inproc-srv", Version: "0.2.0"}),
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithModule(sdkmcp.Module{
			Name: "items",
			Tools: []sdkmcp.Tool{
				{
					Name:        "whoami",
					Description: "Returns caller actor and tenant",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("Who Am I"),
					Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
						actor, okA := identity.FromContext(ctx)
						tid, okT := tenant.FromContext(ctx)
						return map[string]any{
							"actor_id":     actor.ID,
							"actor_ok":     okA,
							"call_actor":   call.Actor.ID,
							"tenant_id":    tid,
							"tenant_ok":    okT,
							"call_tenant":  call.TenantID,
							"identity_sub": call.Identity.Subject,
						}, nil
					},
				},
				{
					Name:        "delete",
					Description: "Deletes an item with confirmation",
					Default:     true,
					Permission:  sdkmcp.PermissionDelete,
					InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
					Annotations: sdkmcp.DestructiveAnnotations("Delete Item", false),
					Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
						deletedID, _ = call.Arguments["id"].(string)
						return map[string]any{"deleted": deletedID}, nil
					},
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}

	// 1. Unknown tool returns ToolError with CodeNotFound.
	if _, err := srv.CallTool(context.Background(), "items_missing", nil); err == nil {
		t.Fatal("expected error for unknown tool")
	} else {
		var te *sdkmcp.ToolError
		if !errors.As(err, &te) || te.Code != sdkmcp.CodeNotFound {
			t.Fatalf("expected CodeNotFound, got %v", err)
		}
	}

	// 2. Unauthenticated call is denied.
	unauthRes, err := srv.CallTool(context.Background(), "items_whoami", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !unauthRes.IsError {
		t.Fatal("expected IsError for unauthenticated CallTool")
	}

	// 3. Authenticated via identity.Actor + tenant.WithTenant.
	ctx := identity.WithActor(context.Background(), identity.Actor{
		ID:       "actor-99",
		Type:     identity.TypeUser,
		TenantID: "tenant-alpha",
		Scopes:   []string{auth.ScopeRead},
	})
	ctx = tenant.MustWithTenant(ctx, "tenant-alpha")

	res, err := srv.CallTool(ctx, "items_whoami", nil)
	if err != nil {
		t.Fatalf("CallTool whoami: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected tool error: %+v", res)
	}
	payload, ok := res.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected map StructuredContent, got %T", res.StructuredContent)
	}
	if payload["actor_id"] != "actor-99" || payload["call_actor"] != "actor-99" ||
		payload["tenant_id"] != "tenant-alpha" || payload["call_tenant"] != "tenant-alpha" {
		t.Fatalf("unexpected whoami payload: %+v", payload)
	}

	// 4. Caller without delete scope is denied on delete tool.
	deniedRes, err := srv.CallTool(ctx, "items_delete", map[string]any{"id": "42"})
	if err != nil {
		t.Fatalf("CallTool delete denied: %v", err)
	}
	if !deniedRes.IsError {
		t.Fatal("expected permission denial without delete scope")
	}

	// 5. Caller with delete scope goes through preview -> confirm_token -> execute.
	deleteCtx := identity.WithActor(context.Background(), identity.Actor{
		ID:       "admin-1",
		Type:     identity.TypeUser,
		TenantID: "tenant-alpha",
		Scopes:   []string{auth.ScopeRead, auth.ScopeDelete},
	})
	previewRes, err := srv.CallTool(deleteCtx, "items_delete", map[string]any{"id": "42"})
	if err != nil {
		t.Fatalf("CallTool delete preview: %v", err)
	}
	if previewRes.IsError {
		t.Fatalf("expected preview result, got error: %+v", previewRes)
	}
	previewMap, ok := previewRes.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected map preview payload, got %T", previewRes.StructuredContent)
	}
	token, _ := previewMap["confirm_token"].(string)
	if token == "" {
		t.Fatalf("expected confirm_token in preview payload: %+v", previewMap)
	}
	if deletedID != "" {
		t.Fatalf("handler must not execute before confirmation, deletedID=%q", deletedID)
	}

	execRes, err := srv.CallTool(deleteCtx, "items_delete", map[string]any{
		"id":            "42",
		"confirm_token": token,
	})
	if err != nil {
		t.Fatalf("CallTool delete confirm: %v", err)
	}
	if execRes.IsError {
		t.Fatalf("expected confirmed execution to succeed, got: %+v", execRes)
	}
	if deletedID != "42" {
		t.Fatalf("expected deletedID=42, got %q", deletedID)
	}
}
