package herdrcore

import (
	"context"
	"encoding/json"
	"errors"
)

// TemplatesService exposes template listing operations (`templates.*`).
type TemplatesService struct {
	// client is the owning SDK client.
	client *Client
}

// TemplateInfo describes one launch template configured in herdr-core.
type TemplateInfo struct {
	// Name is the template identifier passed as argv[0] in terminal.run.
	Name string `json:"name"`
	// Description is the human-readable description of the template role.
	Description string `json:"description"`
	// Command is the command line configured in the template.
	Command string `json:"command"`
	// Error is non-nil when the template file is malformed and cannot be used.
	Error *string `json:"error,omitempty"`
}

// TemplatesResult is returned by [TemplatesService.List] (`templates.list`).
type TemplatesResult struct {
	// Templates lists all discovered templates.
	Templates []TemplateInfo `json:"templates"`
}

// List returns the templates configured in herdr-core (`templates.list`).
func (s *TemplatesService) List(ctx context.Context) (TemplatesResult, error) {
	var out TemplatesResult
	if err := s.client.callWithOptions(ctx, "templates.list", struct{}{}, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.Templates == nil {
				return errors.New("missing templates array in templates.list result")
			}
			return nil
		},
	}); err != nil {
		return TemplatesResult{}, err
	}
	return out, nil
}
