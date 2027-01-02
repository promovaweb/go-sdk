package agents

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// StreamEventKind identifica o tipo de evento emitido por Runner.RunStream.
type StreamEventKind string

const (
	StreamThinking   StreamEventKind = "thinking"
	StreamToolCall   StreamEventKind = "tool_call"
	StreamToolResult StreamEventKind = "tool_result"
	StreamDelta      StreamEventKind = "delta"
	StreamHandoff    StreamEventKind = "handoff"
	StreamDone       StreamEventKind = "done"
	StreamError      StreamEventKind = "error"
)

// StreamEvent representa um evento estruturado emitido em tempo real durante a
// execucao de um agente via RunStream (e opcionalmente publicado no runtime/events.Bus).
type StreamEvent struct {
	Kind          StreamEventKind `json:"kind"`
	TenantID      string          `json:"tenant_id,omitempty"`
	AgentID       string          `json:"agent_id,omitempty"`
	SessionID     string          `json:"session_id,omitempty"`
	Step          int             `json:"step,omitempty"`
	Delta         string          `json:"delta,omitempty"`
	ToolName      string          `json:"tool_name,omitempty"`
	ServerName    string          `json:"server_name,omitempty"`
	Arguments     string          `json:"arguments,omitempty"`
	Result        string          `json:"result,omitempty"`
	HandoffReason string          `json:"handoff_reason,omitempty"`
	Usage         *ai.Usage       `json:"usage,omitempty"`
	RunResult     *RunResult      `json:"run_result,omitempty"`
	Error         string          `json:"error,omitempty"`
	Err           error           `json:"-"`
	Timestamp     time.Time       `json:"timestamp"`
}

// RunStream executa o agente informado emitindo eventos estruturados em tempo real
// ('thinking', 'tool_call', 'tool_result', 'delta', 'handoff', 'done', 'error').
//
// Quando o ai.Provider implementa ai.StreamProvider, utiliza streaming nativo
// emitindo deltas incrementais; caso contrario faz fallback limpo para Chat
// emitindo eventos por passo e o delta final.
//
// Se WithEventBus estiver configurado, cada evento tambem e publicado no
// runtime/events.Bus no topico "agent.stream.<kind>".
func (r *Runner) RunStream(ctx context.Context, req RunRequest) (<-chan StreamEvent, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if r.provider == nil {
		return nil, ErrNilProvider
	}

	agentDef, err := r.GetAgent(ctx, req.AgentID)
	if err != nil {
		return nil, err
	}
	if !agentDef.Active {
		return nil, fmt.Errorf("%w: %s", ErrAgentInactive, agentDef.ID)
	}

	ch := make(chan StreamEvent, 32)

	go func() {
		defer close(ch)

		emit := func(ev StreamEvent) {
			ev.TenantID = tenantID
			ev.AgentID = agentDef.ID
			ev.SessionID = req.SessionID
			if ev.Timestamp.IsZero() {
				ev.Timestamp = r.clock()
			}
			if r.eventBus != nil {
				topic := "agent.stream." + string(ev.Kind)
				_, _ = r.eventBus.Publish(ctx, topic, ev, events.WithEventType(topic))
			}
			select {
			case ch <- ev:
			case <-ctx.Done():
			}
		}

		res, runErr := r.runInternal(ctx, tenantID, agentDef, req, true, emit)
		if runErr != nil {
			emit(StreamEvent{
				Kind:  StreamError,
				Error: runErr.Error(),
				Err:   runErr,
			})
			return
		}
		resCopy := res
		usageCopy := res.TotalUsage
		emit(StreamEvent{
			Kind:      StreamDone,
			Step:      res.Steps,
			Usage:     &usageCopy,
			RunResult: &resCopy,
		})
	}()

	return ch, nil
}

// callModelStreaming executa uma chamada ao modelo usando ai.StreamProvider quando
// disponivel ou fallback para ai.Provider.Chat, emitindo StreamDelta.
func (r *Runner) callModelStreaming(
	ctx context.Context,
	chatReq ai.ChatRequest,
	step int,
	emit func(StreamEvent),
) (ai.ChatResponse, error) {
	sp, ok := r.provider.(ai.StreamProvider)
	if !ok {
		resp, err := r.provider.Chat(ctx, chatReq)
		if err != nil {
			return ai.ChatResponse{}, err
		}
		if text := resp.Message.Text(); text != "" && len(resp.Message.ToolCalls) == 0 && emit != nil {
			emit(StreamEvent{
				Kind:  StreamDelta,
				Step:  step,
				Delta: text,
			})
		}
		return resp, nil
	}

	streamCh, err := sp.Stream(ctx, chatReq)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	var (
		sb           strings.Builder
		toolCalls    []ai.ToolCall
		finishReason string
		usage        ai.Usage
	)

	for chunk := range streamCh {
		if chunk.Err != nil {
			return ai.ChatResponse{}, chunk.Err
		}
		if chunk.Delta != "" {
			sb.WriteString(chunk.Delta)
			if emit != nil {
				emit(StreamEvent{
					Kind:  StreamDelta,
					Step:  step,
					Delta: chunk.Delta,
				})
			}
		}
		if len(chunk.ToolCalls) > 0 {
			for _, tc := range chunk.ToolCalls {
				toolCalls = append(toolCalls, tc.Clone())
			}
		}
		if chunk.FinishReason != "" {
			finishReason = chunk.FinishReason
		}
		if chunk.Usage != nil {
			usage = usage.Add(*chunk.Usage)
		}
	}

	return ai.ChatResponse{
		Model:        chatReq.Model,
		Provider:     r.provider.Name(),
		FinishReason: finishReason,
		Usage:        usage,
		Message: ai.Message{
			Role:      ai.RoleAssistant,
			Content:   sb.String(),
			ToolCalls: toolCalls,
		},
	}, nil
}

// helper para evitar import nao usado de identity caso necessario.
var _ = identity.FromContext
