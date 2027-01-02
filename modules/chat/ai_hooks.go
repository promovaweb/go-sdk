package chat

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// ConversationSummary holds a structured summary of a conversation or a
// compacted batch of older messages.
type ConversationSummary struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	Summary        string    `json:"summary"`
	KeyPoints      []string  `json:"key_points,omitempty"`
	ActionItems    []string  `json:"action_items,omitempty"`
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	MessageCount   int       `json:"message_count"`
	Compacted      bool      `json:"compacted,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// Clone returns a deep copy of ConversationSummary.
func (s ConversationSummary) Clone() ConversationSummary {
	cp := s
	cp.KeyPoints = slices.Clone(s.KeyPoints)
	cp.ActionItems = slices.Clone(s.ActionItems)
	return cp
}

// SentimentEvent is published on EventSentimentUpdated when sentiment is analyzed.
type SentimentEvent struct {
	TenantID       string          `json:"tenant_id"`
	ConversationID string          `json:"conversation_id"`
	Sentiment      SentimentResult `json:"sentiment"`
}

// Analyzer is the pluggable AI hook for sentiment analysis and conversation
// summarization/compaction. Applications can wire it to modules/ai or offline mocks.
type Analyzer interface {
	AnalyzeSentiment(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error)
	Summarize(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error)
}

// FuncAnalyzer adapts plain functions into an Analyzer.
type FuncAnalyzer struct {
	AnalyzeSentimentFunc func(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error)
	SummarizeFunc        func(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error)
}

// AnalyzeSentiment delegates to AnalyzeSentimentFunc.
func (f FuncAnalyzer) AnalyzeSentiment(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error) {
	if f.AnalyzeSentimentFunc == nil {
		return SentimentResult{}, ErrAnalyzerNotConfigured
	}
	return f.AnalyzeSentimentFunc(ctx, conv, msgs)
}

// Summarize delegates to SummarizeFunc.
func (f FuncAnalyzer) Summarize(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error) {
	if f.SummarizeFunc == nil {
		return ConversationSummary{}, ErrAnalyzerNotConfigured
	}
	return f.SummarizeFunc(ctx, conv, msgs)
}

// AnalyzeConversationSentiment runs the configured Analyzer on a conversation's
// messages, stores the result on Conversation.Sentiment, and publishes EventSentimentUpdated.
func (s *Service) AnalyzeConversationSentiment(ctx context.Context, conversationID string) (SentimentResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return SentimentResult{}, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return SentimentResult{}, ErrInvalidInput
	}
	s.mu.RLock()
	analyzer := s.analyzer
	s.mu.RUnlock()
	if analyzer == nil {
		return SentimentResult{}, ErrAnalyzerNotConfigured
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return SentimentResult{}, err
	}
	msgs, err := s.store.ListMessages(ctx, tenantID, conversationID, MessageFilter{})
	if err != nil {
		return SentimentResult{}, err
	}

	res, err := analyzer.AnalyzeSentiment(ctx, conv, msgs)
	if err != nil {
		return SentimentResult{}, err
	}
	if !res.Label.Valid() {
		return SentimentResult{}, ErrInvalidInput
	}
	if res.AnalyzedAt.IsZero() {
		res.AnalyzedAt = s.clock()
	}

	conv.Sentiment = res.Clone()
	conv.UpdatedAt = s.clock()
	updated, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return SentimentResult{}, err
	}
	s.publish(ctx, EventSentimentUpdated, SentimentEvent{
		TenantID:       tenantID,
		ConversationID: updated.ID,
		Sentiment:      *res.Clone(),
	})
	s.publish(ctx, EventConversationUpdated, updated)
	return *res.Clone(), nil
}

// SummarizeConversation generates and persists a ConversationSummary using the configured Analyzer.
func (s *Service) SummarizeConversation(ctx context.Context, conversationID string) (ConversationSummary, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ConversationSummary{}, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return ConversationSummary{}, ErrInvalidInput
	}
	s.mu.RLock()
	analyzer := s.analyzer
	s.mu.RUnlock()
	if analyzer == nil {
		return ConversationSummary{}, ErrAnalyzerNotConfigured
	}
	ss, err := s.suiteStore()
	if err != nil {
		return ConversationSummary{}, err
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return ConversationSummary{}, err
	}
	msgs, err := s.store.ListMessages(ctx, tenantID, conversationID, MessageFilter{})
	if err != nil {
		return ConversationSummary{}, err
	}

	sum, err := analyzer.Summarize(ctx, conv, msgs)
	if err != nil {
		return ConversationSummary{}, err
	}
	now := s.clock()
	if sum.ID == "" {
		sum.ID = s.idGen("sum")
	}
	sum.TenantID = tenantID
	sum.ConversationID = conv.ID
	sum.MessageCount = len(msgs)
	if sum.PeriodStart.IsZero() && len(msgs) > 0 {
		sum.PeriodStart = msgs[0].SentAt
	}
	if sum.PeriodEnd.IsZero() && len(msgs) > 0 {
		sum.PeriodEnd = msgs[len(msgs)-1].SentAt
	}
	if sum.CreatedAt.IsZero() {
		sum.CreatedAt = now
	}
	return ss.SaveSummary(ctx, sum)
}

// ListSummaries returns all persisted summaries for a conversation.
func (s *Service) ListSummaries(ctx context.Context, conversationID string) ([]ConversationSummary, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return nil, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetConversation(ctx, tenantID, conversationID); err != nil {
		return nil, err
	}
	return ss.ListSummaries(ctx, tenantID, conversationID)
}

// CompactHistory consolidates non-compacted messages sent before `before` into a
// persisted ConversationSummary (Compacted: true) and marks each message in the
// batch as Compacted with CompactedSummaryID set.
func (s *Service) CompactHistory(ctx context.Context, conversationID string, before time.Time) (ConversationSummary, int, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ConversationSummary{}, 0, err
	}
	if strings.TrimSpace(conversationID) == "" || before.IsZero() {
		return ConversationSummary{}, 0, ErrInvalidInput
	}
	s.mu.RLock()
	analyzer := s.analyzer
	s.mu.RUnlock()
	if analyzer == nil {
		return ConversationSummary{}, 0, ErrAnalyzerNotConfigured
	}
	ss, err := s.suiteStore()
	if err != nil {
		return ConversationSummary{}, 0, err
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return ConversationSummary{}, 0, err
	}
	msgs, err := s.store.ListMessages(ctx, tenantID, conversationID, MessageFilter{})
	if err != nil {
		return ConversationSummary{}, 0, err
	}

	var batch []Message
	for _, m := range msgs {
		if m.Compacted || m.DeletedAt != nil {
			continue
		}
		if m.SentAt.Before(before) {
			batch = append(batch, m)
		}
	}
	if len(batch) == 0 {
		return ConversationSummary{}, 0, nil
	}

	sum, err := analyzer.Summarize(ctx, conv, batch)
	if err != nil {
		return ConversationSummary{}, 0, err
	}
	now := s.clock()
	if sum.ID == "" {
		sum.ID = s.idGen("sum")
	}
	sum.TenantID = tenantID
	sum.ConversationID = conv.ID
	sum.MessageCount = len(batch)
	sum.Compacted = true
	if sum.PeriodStart.IsZero() {
		sum.PeriodStart = batch[0].SentAt
	}
	if sum.PeriodEnd.IsZero() {
		sum.PeriodEnd = batch[len(batch)-1].SentAt
	}
	if sum.CreatedAt.IsZero() {
		sum.CreatedAt = now
	}

	savedSum, err := ss.SaveSummary(ctx, sum)
	if err != nil {
		return ConversationSummary{}, 0, err
	}

	for _, m := range batch {
		m.Compacted = true
		m.CompactedSummaryID = savedSum.ID
		if _, err := ss.UpdateMessage(ctx, m); err != nil {
			return savedSum, 0, err
		}
	}
	return savedSum, len(batch), nil
}
