package agents_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

func testCtx(tenantID, actorID string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), tenantID)
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       actorID,
			Type:     identity.TypeUser,
			TenantID: tenantID,
			Scopes:   []string{"read"},
		})
	}
	return ctx
}

func newSampleMCPServer(t *testing.T) *sdkmcp.Server {
	t.Helper()
	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "crm-mcp",
			Version: "1.0.0",
		}),
		sdkmcp.WithModule(sdkmcp.Module{
			Name:        "crm",
			Description: "CRM em memoria para testes",
			Tools: []sdkmcp.Tool{
				{
					Name:        "customer_get",
					Description: "Consulta dados de um cliente.",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("Consulta dados de um cliente"),
					InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
					Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
						id, err := call.RequiredString("id")
						if err != nil {
							return nil, err
						}
						return map[string]any{
							"id":     id,
							"name":   "Acme Corp",
							"status": "active",
						}, nil
					},
				},
				{
					Name:        "customer_delete",
					Description: "Remove um cliente.",
					Default:     false,
					Permission:  sdkmcp.PermissionDelete,
					Annotations: sdkmcp.DestructiveAnnotations("Remove um cliente", true),
					InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
					Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
						return map[string]any{"deleted": call.Arguments["id"]}, nil
					},
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New failed: %v", err)
	}
	return srv
}

func TestRunnerCustomToolAndUsageHook(t *testing.T) {
	provider := ai.NewMockProvider("mock-llm").WithResponses(
		ai.ChatResponse{
			ID:    "r1",
			Model: "gpt-test",
			Message: ai.Message{
				Role: ai.RoleAssistant,
				ToolCalls: []ai.ToolCall{
					{
						ID:        "tc_1",
						Name:      "calc_total",
						Arguments: json.RawMessage(`{"price":100,"qty":3}`),
					},
				},
			},
			Usage: ai.Usage{InputTokens: 40, OutputTokens: 15, TotalTokens: 55, CostMicroCents: 200},
		},
		ai.ChatResponse{
			ID:      "r2",
			Model:   "gpt-test",
			Message: ai.AssistantMessage("O total calculado e 300."),
			Usage:   ai.Usage{InputTokens: 60, OutputTokens: 20, TotalTokens: 80, CostMicroCents: 300},
		},
	)

	var hooked agents.RunUsageRecord
	var hookCalls int

	runner := agents.NewRunner(
		provider,
		agents.WithUsageHook(func(_ context.Context, rec agents.RunUsageRecord) {
			hooked = rec
			hookCalls++
		}),
	)

	err := runner.RegisterTool(ai.ToolDefinition{
		Name:        "calc_total",
		Description: "Multiplica preco por quantidade",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"price":{"type":"number"},"qty":{"type":"number"}}}`),
	}, func(_ context.Context, args json.RawMessage) (any, error) {
		var in struct {
			Price int `json:"price"`
			Qty   int `json:"qty"`
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, err
		}
		return map[string]int{"total": in.Price * in.Qty}, nil
	})
	if err != nil {
		t.Fatalf("RegisterTool failed: %v", err)
	}

	ctx := testCtx("tenant-a", "user-1")
	err = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "sales-agent",
		Name:         "Agente de Vendas",
		SystemPrompt: "Voce e um assistente de vendas.",
		Model:        "gpt-test",
		Active:       true,
	})
	if err != nil {
		t.Fatalf("RegisterAgent failed: %v", err)
	}

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID:      "sales-agent",
		SessionID:    "sess-1",
		Input:        "Quanto custam 3 unidades de 100?",
		ExtraContext: map[string]string{"canal": "whatsapp"},
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if res.Content != "O total calculado e 300." {
		t.Fatalf("unexpected content: %q", res.Content)
	}
	if res.Steps != 2 {
		t.Fatalf("expected 2 steps, got %d", res.Steps)
	}
	if len(res.ToolTrace) != 1 || res.ToolTrace[0].ToolName != "calc_total" || res.ToolTrace[0].Error != "" {
		t.Fatalf("unexpected tool trace: %+v", res.ToolTrace)
	}
	if !strings.Contains(res.ToolTrace[0].Result, `"total":300`) {
		t.Fatalf("expected total 300 in trace result, got %s", res.ToolTrace[0].Result)
	}
	if res.TotalUsage.TotalTokens != 135 || res.TotalUsage.CostMicroCents != 500 {
		t.Fatalf("unexpected usage: %+v", res.TotalUsage)
	}
	if hookCalls != 1 || hooked.TenantID != "tenant-a" || hooked.ActorID != "user-1" || hooked.Usage.CostMicroCents != 500 {
		t.Fatalf("unexpected usage hook record: calls=%d rec=%+v", hookCalls, hooked)
	}
}

func TestRunnerMCPServerCatalogAndCallTool(t *testing.T) {
	srv := newSampleMCPServer(t)

	provider := ai.NewMockProvider("mock-mcp").WithResponses(
		ai.ChatResponse{
			ID: "r1",
			Message: ai.Message{
				Role: ai.RoleAssistant,
				ToolCalls: []ai.ToolCall{
					{
						ID:        "tc_mcp_1",
						Name:      "crm_customer_get",
						Arguments: json.RawMessage(`{"id":"cus_42"}`),
					},
				},
			},
			Usage: ai.Usage{InputTokens: 30, OutputTokens: 10, TotalTokens: 40, CostMicroCents: 100},
		},
		ai.ChatResponse{
			ID:      "r2",
			Message: ai.AssistantMessage("Cliente Acme Corp esta ativo."),
			Usage:   ai.Usage{InputTokens: 50, OutputTokens: 10, TotalTokens: 60, CostMicroCents: 150},
		},
	)

	runner := agents.NewRunner(provider)
	if err := runner.RegisterMCPServer("crm", srv); err != nil {
		t.Fatalf("RegisterMCPServer failed: %v", err)
	}

	ctx := testCtx("tenant-mcp", "user-mcp")
	if err := runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:     "support-agent",
		Name:   "Suporte",
		Model:  "fast-1",
		Active: true,
	}); err != nil {
		t.Fatalf("RegisterAgent failed: %v", err)
	}

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID: "support-agent",
		Input:   "Consulte o cliente cus_42",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if res.Content != "Cliente Acme Corp esta ativo." {
		t.Fatalf("unexpected content: %q", res.Content)
	}
	if len(res.ToolTrace) != 1 {
		t.Fatalf("expected 1 tool trace, got %d", len(res.ToolTrace))
	}
	tr := res.ToolTrace[0]
	if tr.ServerName != "crm" || tr.ToolName != "crm_customer_get" || tr.Error != "" {
		t.Fatalf("unexpected mcp trace: %+v", tr)
	}
	if !strings.Contains(tr.Result, "Acme Corp") {
		t.Fatalf("expected Acme Corp in mcp result, got %q", tr.Result)
	}

	// Verifica que a tool de delete (PermissionDelete) nao foi exposta com AllowedTools vazio.
	calls := provider.Calls()
	if len(calls) == 0 {
		t.Fatal("expected provider calls")
	}
	for _, td := range calls[0].Tools {
		if td.Name == "crm_customer_delete" {
			t.Fatalf("write/delete MCP tool should not be exposed when AllowedTools is empty")
		}
	}
}

func TestRunnerAllowedToolsAllowlist(t *testing.T) {
	var forbiddenCalled atomic.Bool

	provider := ai.NewMockProvider("mock-allow").WithResponses(
		ai.ChatResponse{
			ID: "r1",
			Message: ai.Message{
				Role: ai.RoleAssistant,
				ToolCalls: []ai.ToolCall{
					{
						ID:        "tc_blocked",
						Name:      "secret_admin_tool",
						Arguments: json.RawMessage(`{}`),
					},
				},
			},
		},
		ai.ChatResponse{
			ID:      "r2",
			Message: ai.AssistantMessage("Nao tenho acesso a essa ferramenta."),
		},
	)

	runner := agents.NewRunner(provider)
	_ = runner.RegisterTool(ai.ToolDefinition{Name: "public_tool"}, func(_ context.Context, _ json.RawMessage) (any, error) {
		return "ok", nil
	})
	_ = runner.RegisterTool(ai.ToolDefinition{Name: "secret_admin_tool"}, func(_ context.Context, _ json.RawMessage) (any, error) {
		forbiddenCalled.Store(true)
		return "leaked", nil
	})

	ctx := testCtx("tenant-allow", "user-1")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "restricted-agent",
		AllowedTools: []string{"public_tool"},
		Active:       true,
	})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID: "restricted-agent",
		Input:   "Execute secret_admin_tool",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if forbiddenCalled.Load() {
		t.Fatal("forbidden tool handler must never be executed")
	}
	if len(res.ToolTrace) != 1 || !strings.Contains(res.ToolTrace[0].Error, agents.ErrToolNotAllowed.Error()) {
		t.Fatalf("expected ErrToolNotAllowed in trace, got %+v", res.ToolTrace)
	}
}

func TestRunnerPermissionCheckerBlocksTool(t *testing.T) {
	var executed atomic.Bool

	provider := ai.NewMockProvider("mock-perm").WithResponses(
		ai.ChatResponse{
			ID: "r1",
			Message: ai.Message{
				Role: ai.RoleAssistant,
				ToolCalls: []ai.ToolCall{
					{ID: "tc_1", Name: "refund_payment", Arguments: json.RawMessage(`{"id":"pay_1"}`)},
				},
			},
		},
		ai.ChatResponse{
			ID:      "r2",
			Message: ai.AssistantMessage("Reembolso bloqueado por permissao."),
		},
	)

	runner := agents.NewRunner(
		provider,
		agents.WithPermissionChecker(func(_ context.Context, actor identity.Actor, toolName string) error {
			if toolName == "refund_payment" && !actor.HasRole("finance_admin") {
				return errors.New("role finance_admin required")
			}
			return nil
		}),
	)

	_ = runner.RegisterTool(ai.ToolDefinition{Name: "refund_payment"}, func(_ context.Context, _ json.RawMessage) (any, error) {
		executed.Store(true)
		return "refunded", nil
	})

	ctx := testCtx("tenant-perm", "user-basic")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "finance-agent",
		AllowedTools: []string{"refund_payment"},
		Active:       true,
	})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID: "finance-agent",
		Input:   "Estorne pay_1",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if executed.Load() {
		t.Fatal("tool handler must not run when PermissionChecker denies")
	}
	if len(res.ToolTrace) != 1 || !strings.Contains(res.ToolTrace[0].Error, agents.ErrPermissionDenied.Error()) {
		t.Fatalf("expected ErrPermissionDenied in trace, got %+v", res.ToolTrace)
	}
}

func TestRunnerSearchKnowledgeAndCitations(t *testing.T) {
	provider := ai.NewMockProvider("mock-rag").WithResponses(
		ai.ChatResponse{
			ID: "r1",
			Message: ai.Message{
				Role: ai.RoleAssistant,
				ToolCalls: []ai.ToolCall{
					{
						ID:        "tc_kb_1",
						Name:      agents.SearchKnowledgeToolName,
						Arguments: json.RawMessage(`{"question":"Qual o prazo de reembolso?"}`),
					},
				},
			},
			Usage: ai.Usage{InputTokens: 20, OutputTokens: 10, TotalTokens: 30},
		},
		ai.ChatResponse{
			ID:      "r2",
			Message: ai.AssistantMessage("O prazo de reembolso e de 7 dias corridos."),
			Usage:   ai.Usage{InputTokens: 40, OutputTokens: 15, TotalTokens: 55},
		},
	)

	var searchedBases []string
	runner := agents.NewRunner(
		provider,
		agents.WithKnowledgeSearcher(func(_ context.Context, baseIDs []string, question string) (agents.KnowledgeResult, error) {
			searchedBases = baseIDs
			return agents.KnowledgeResult{
				Answer: "Prazo de 7 dias corridos conforme politica.",
				Citations: []agents.KnowledgeHit{
					{
						DocumentID: "doc-politica-01",
						Title:      "Politica de Reembolso",
						Snippet:    "O cliente tem ate 7 dias corridos para solicitar estorno.",
						Score:      0.96,
					},
				},
				TokensUsed: 15,
			}, nil
		}),
	)

	ctx := testCtx("tenant-kb", "user-kb")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:               "faq-agent",
		KnowledgeBaseIDs: []string{"kb-politicas", "kb-faq"},
		Active:           true,
	})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID: "faq-agent",
		Input:   "Qual o prazo de reembolso?",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if len(searchedBases) != 2 || searchedBases[0] != "kb-politicas" {
		t.Fatalf("unexpected baseIDs passed to searcher: %v", searchedBases)
	}
	if len(res.Citations) != 1 || res.Citations[0].DocumentID != "doc-politica-01" {
		t.Fatalf("expected citation doc-politica-01, got %+v", res.Citations)
	}
	if res.TotalUsage.TotalTokens != 100 {
		t.Fatalf("expected 100 total tokens (30+55+15), got %d", res.TotalUsage.TotalTokens)
	}
}

func TestRunnerMaxStepsGuard(t *testing.T) {
	loopResp := ai.ChatResponse{
		ID: "loop",
		Message: ai.Message{
			Role: ai.RoleAssistant,
			ToolCalls: []ai.ToolCall{
				{ID: "tc_loop", Name: "ping", Arguments: json.RawMessage(`{}`)},
			},
		},
	}
	provider := ai.NewMockProvider("mock-loop").WithResponses(loopResp, loopResp, loopResp)

	runner := agents.NewRunner(provider)
	_ = runner.RegisterTool(ai.ToolDefinition{Name: "ping"}, func(_ context.Context, _ json.RawMessage) (any, error) {
		return "pong", nil
	})

	ctx := testCtx("tenant-loop", "user-1")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:       "loop-agent",
		MaxSteps: 2,
		Active:   true,
	})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID: "loop-agent",
		Input:   "Fique chamando ping",
	})
	if !errors.Is(err, agents.ErrMaxStepsExceeded) {
		t.Fatalf("expected ErrMaxStepsExceeded, got %v", err)
	}
	if res.Steps != 2 {
		t.Fatalf("expected 2 steps recorded, got %d", res.Steps)
	}
}

func TestRunnerSessionMemoryMultiTurn(t *testing.T) {
	provider := ai.NewMockProvider("mock-mem").WithResponses(
		ai.ChatResponse{ID: "t1", Message: ai.AssistantMessage("Prazer, Luiz!")},
		ai.ChatResponse{ID: "t2", Message: ai.AssistantMessage("Seu nome e Luiz.")},
	)

	store := agents.NewMemorySessionStore(20)
	runner := agents.NewRunner(provider, agents.WithSessionStore(store))

	ctx := testCtx("tenant-mem", "user-1")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "chat-agent",
		SystemPrompt: "Lembre do nome do usuario.",
		Active:       true,
	})

	_, err := runner.Run(ctx, agents.RunRequest{
		AgentID:   "chat-agent",
		SessionID: "sess-abc",
		Input:     "Meu nome e Luiz.",
	})
	if err != nil {
		t.Fatalf("turn 1 failed: %v", err)
	}

	_, err = runner.Run(ctx, agents.RunRequest{
		AgentID:   "chat-agent",
		SessionID: "sess-abc",
		Input:     "Qual e o meu nome?",
	})
	if err != nil {
		t.Fatalf("turn 2 failed: %v", err)
	}

	calls := provider.Calls()
	if len(calls) != 2 {
		t.Fatalf("expected 2 provider calls, got %d", len(calls))
	}
	// Turno 2 deve conter: system + user1 + assistant1 + user2 = 4 mensagens.
	if len(calls[1].Messages) != 4 {
		t.Fatalf("expected 4 messages in turn 2, got %d: %+v", len(calls[1].Messages), calls[1].Messages)
	}
	if calls[1].Messages[1].Content != "Meu nome e Luiz." || calls[1].Messages[2].Content != "Prazer, Luiz!" {
		t.Fatalf("history not propagated properly: %+v", calls[1].Messages)
	}
}

func TestRunnerFailClosedMultiTenant(t *testing.T) {
	provider := ai.NewMockProvider("mock-mt").WithResponses(
		ai.ChatResponse{ID: "r1", Message: ai.AssistantMessage("ok")},
	)
	runner := agents.NewRunner(provider)

	// Sem tenant no contexto: fail-closed em RegisterAgent, GetAgent, ListAgents e Run.
	bg := context.Background()
	if err := runner.RegisterAgent(bg, agents.AgentDefinition{ID: "a1", Active: true}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on RegisterAgent, got %v", err)
	}
	if _, err := runner.GetAgent(bg, "a1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on GetAgent, got %v", err)
	}
	if _, err := runner.ListAgents(bg); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on ListAgents, got %v", err)
	}
	if _, err := runner.Run(bg, agents.RunRequest{AgentID: "a1", Input: "oi"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Run, got %v", err)
	}

	// Isolamento entre tenant-1 e tenant-2.
	ctx1 := testCtx("tenant-1", "u1")
	ctx2 := testCtx("tenant-2", "u2")

	if err := runner.RegisterAgent(ctx1, agents.AgentDefinition{ID: "agent-secret", Active: true}); err != nil {
		t.Fatalf("RegisterAgent tenant-1 failed: %v", err)
	}
	if _, err := runner.GetAgent(ctx2, "agent-secret"); !errors.Is(err, agents.ErrAgentNotFound) {
		t.Fatalf("tenant-2 must not see tenant-1 agent, got %v", err)
	}
	if _, err := runner.Run(ctx2, agents.RunRequest{AgentID: "agent-secret", Input: "oi"}); !errors.Is(err, agents.ErrAgentNotFound) {
		t.Fatalf("tenant-2 must not run tenant-1 agent, got %v", err)
	}
}

func TestRunnerHandoffToHuman(t *testing.T) {
	provider := ai.NewMockProvider("mock-hf").WithResponses(
		ai.ChatResponse{
			ID: "r1",
			Message: ai.Message{
				Role: ai.RoleAssistant,
				ToolCalls: []ai.ToolCall{
					{
						ID:        "tc_hf",
						Name:      agents.HandoffToolName,
						Arguments: json.RawMessage(`{"reason":"cliente solicitou atendente humano"}`),
					},
				},
			},
		},
		ai.ChatResponse{
			ID:      "r2",
			Message: ai.AssistantMessage("Transferindo voce para um especialista humano."),
		},
	)

	runner := agents.NewRunner(provider)
	ctx := testCtx("tenant-hf", "user-1")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:              "triage-agent",
		FallbackToHuman: true,
		Active:          true,
	})

	res, err := runner.Run(ctx, agents.RunRequest{
		AgentID: "triage-agent",
		Input:   "Quero falar com um humano",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if !res.HandoffRequested || res.HandoffReason != "cliente solicitou atendente humano" {
		t.Fatalf("expected handoff requested, got req=%v reason=%q", res.HandoffRequested, res.HandoffReason)
	}
}

func TestRunnerConcurrencyRace(t *testing.T) {
	provider := ai.NewMockProvider("mock-race").WithChatFunc(func(_ context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		last := req.Messages[len(req.Messages)-1]
		return ai.ChatResponse{
			ID:      "ok",
			Model:   req.Model,
			Message: ai.AssistantMessage("echo: " + last.Text()),
			Usage:   ai.Usage{InputTokens: 10, OutputTokens: 5, TotalTokens: 15, CostMicroCents: 50},
		}, nil
	})

	var usageCount atomic.Int64
	runner := agents.NewRunner(
		provider,
		agents.WithClock(func() time.Time { return time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC) }),
		agents.WithUsageHook(func(_ context.Context, _ agents.RunUsageRecord) {
			usageCount.Add(1)
		}),
	)

	const workers = 12
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			tID := fmt.Sprintf("tenant-%d", idx%3)
			ctx := testCtx(tID, fmt.Sprintf("user-%d", idx))
			_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
				ID:     "concurrent-agent",
				Model:  "fast",
				Active: true,
			})
			res, err := runner.Run(ctx, agents.RunRequest{
				AgentID:   "concurrent-agent",
				SessionID: fmt.Sprintf("sess-%d", idx),
				Input:     fmt.Sprintf("msg-%d", idx),
			})
			if err != nil {
				t.Errorf("worker %d failed: %v", idx, err)
				return
			}
			if !strings.Contains(res.Content, fmt.Sprintf("msg-%d", idx)) {
				t.Errorf("worker %d unexpected content: %q", idx, res.Content)
			}
		}(i)
	}
	wg.Wait()

	if usageCount.Load() != workers {
		t.Fatalf("expected %d usage hook calls, got %d", workers, usageCount.Load())
	}
}
