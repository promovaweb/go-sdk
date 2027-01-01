package brevo

import (
	"context"
	"errors"
	"net/http"
)

// ConversationsService provides operations for Brevo live chat conversations and messages.
type ConversationsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// AgentOnlinePing executes POST /conversations/agentOnlinePing: Sets agent's status to online for 2-3 minutes.
func (s *ConversationsService) AgentOnlinePing(ctx context.Context, req ConversationAgentOnlinePingParams) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"conversations", "agentOnlinePing"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// CreateMessage executes POST /conversations/messages: Send a message as an agent.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) CreateMessage(ctx context.Context, req ConversationCreateMessageParams) (ConversationMessage, *Response, error) {
	var zero ConversationMessage
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"conversations", "messages"},
		body:         req,
	}
	var out ConversationMessage
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetMessage executes GET /conversations/messages/{id}: Get a message.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) GetMessage(ctx context.Context, id string) (ConversationMessage, *Response, error) {
	var zero ConversationMessage
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"conversations", "messages", id},
	}
	var out ConversationMessage
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateMessage executes PUT /conversations/messages/{id}: Update a message sent by an agent.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) UpdateMessage(ctx context.Context, id string, req ConversationUpdateMessageParams) (ConversationMessage, *Response, error) {
	var zero ConversationMessage
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"conversations", "messages", id},
		body:         req,
	}
	var out ConversationMessage
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteMessage executes DELETE /conversations/messages/{id}: Delete a message sent by an agent.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) DeleteMessage(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"conversations", "messages", id},
	}
	return s.client.do(ctx, ro, nil)
}

// CreatePushedMessage executes POST /conversations/pushedMessages: Send an automated message to a visitor.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) CreatePushedMessage(ctx context.Context, req ConversationCreatePushedMessageParams) (ConversationMessage, *Response, error) {
	var zero ConversationMessage
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"conversations", "pushedMessages"},
		body:         req,
	}
	var out ConversationMessage
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetPushedMessage executes GET /conversations/pushedMessages/{id}: Get an automated message.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) GetPushedMessage(ctx context.Context, id string) (ConversationMessage, *Response, error) {
	var zero ConversationMessage
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"conversations", "pushedMessages", id},
	}
	var out ConversationMessage
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdatePushedMessage executes PUT /conversations/pushedMessages/{id}: Update an automated message.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) UpdatePushedMessage(ctx context.Context, id string, req ConversationUpdatePushedMessageParams) (ConversationMessage, *Response, error) {
	var zero ConversationMessage
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"conversations", "pushedMessages", id},
		body:         req,
	}
	var out ConversationMessage
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeletePushedMessage executes DELETE /conversations/pushedMessages/{id}: Delete an automated message.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ConversationsService) DeletePushedMessage(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"conversations", "pushedMessages", id},
	}
	return s.client.do(ctx, ro, nil)
}

// AssignVisitorGroup executes PUT /conversations/visitorGroup: Set visitor group assignment.
func (s *ConversationsService) AssignVisitorGroup(ctx context.Context, req ConversationAssignVisitorGroupParams) (ConversationAssignVisitorGroupResult, *Response, error) {
	var zero ConversationAssignVisitorGroupResult
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"conversations", "visitorGroup"},
		body:         req,
	}
	var out ConversationAssignVisitorGroupResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
