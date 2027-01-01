package hubspot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// Pipeline represents a HubSpot CRM pipeline (for deals, tickets, or custom
// objects).
type Pipeline struct {
	// ID is the pipeline identifier.
	ID string `json:"id"`
	// Label is the human-readable pipeline name.
	Label string `json:"label"`
	// DisplayOrder controls the pipeline's position in the HubSpot UI.
	DisplayOrder int `json:"displayOrder"`
	// Stages holds the ordered stages belonging to this pipeline.
	Stages []PipelineStage `json:"stages"`
	// CreatedAt is when the pipeline was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the pipeline was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the pipeline is archived.
	Archived bool `json:"archived"`
	// ArchivedAt is when the pipeline was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Pipeline] while preserving unknown fields in
// [Pipeline.Extra].
func (p *Pipeline) UnmarshalJSON(data []byte) error {
	type alias Pipeline
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [Pipeline] including any unknown fields in
// [Pipeline.Extra].
func (p Pipeline) MarshalJSON() ([]byte, error) {
	type alias Pipeline
	return marshalWithExtra(alias(p), p.Extra)
}

// PipelineStage represents a single stage within a HubSpot CRM [Pipeline].
type PipelineStage struct {
	// ID is the stage identifier.
	ID string `json:"id"`
	// Label is the human-readable stage name.
	Label string `json:"label"`
	// DisplayOrder controls the stage's position in the pipeline.
	DisplayOrder int `json:"displayOrder"`
	// Metadata holds stage-specific attributes (such as probability or
	// isClosed).
	Metadata map[string]string `json:"metadata,omitzero"`
	// WritePermissions describes who can move records into this stage.
	WritePermissions string `json:"writePermissions,omitzero"`
	// CreatedAt is when the stage was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the stage was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the stage is archived.
	Archived bool `json:"archived"`
	// ArchivedAt is when the stage was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [PipelineStage] while preserving unknown fields in
// [PipelineStage.Extra].
func (s *PipelineStage) UnmarshalJSON(data []byte) error {
	type alias PipelineStage
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// MarshalJSON encodes a [PipelineStage] including any unknown fields in
// [PipelineStage.Extra].
func (s PipelineStage) MarshalJSON() ([]byte, error) {
	type alias PipelineStage
	return marshalWithExtra(alias(s), s.Extra)
}

// CreateStageParams carries the payload for creating a pipeline stage.
type CreateStageParams struct {
	// Label is the human-readable stage name.
	Label string `json:"label"`
	// DisplayOrder controls the stage's position in the pipeline.
	DisplayOrder int `json:"displayOrder"`
	// Metadata holds optional stage metadata (for example, probability).
	Metadata map[string]string `json:"metadata,omitzero"`
	// StageID optionally specifies a custom stage ID.
	StageID string `json:"stageId,omitzero"`
}

// CreatePipelineParams carries the payload for creating a CRM pipeline.
type CreatePipelineParams struct {
	// Label is the human-readable pipeline name.
	Label string `json:"label"`
	// DisplayOrder controls the pipeline's UI ordering.
	DisplayOrder int `json:"displayOrder"`
	// Stages defines the initial stages in the pipeline.
	Stages []CreateStageParams `json:"stages"`
	// PipelineID optionally specifies a custom pipeline ID.
	PipelineID string `json:"pipelineId,omitzero"`
}

// MarshalJSON encodes [CreatePipelineParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p CreatePipelineParams) MarshalJSON() ([]byte, error) {
	type alias CreatePipelineParams
	p.Stages = nonNilSlice(p.Stages)
	return json.Marshal(alias(p))
}

// UpdatePipelineParams carries the fields and validation flags for updating a
// CRM pipeline.
type UpdatePipelineParams struct {
	// Label optionally renames the pipeline.
	Label *string `json:"label,omitzero"`
	// DisplayOrder optionally changes the pipeline's UI ordering.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Archived optionally archives or unarchives the pipeline.
	Archived *bool `json:"archived,omitzero"`
	// ValidateReferencesBeforeDelete instructs HubSpot to check references
	// before applying destructive updates (query parameter).
	ValidateReferencesBeforeDelete bool `json:"-"`
	// ValidateDealStageUsagesBeforeDelete instructs HubSpot to check deal stage
	// usages before deleting stages (query parameter).
	ValidateDealStageUsagesBeforeDelete bool `json:"-"`
}

// DeletePipelineParams configures optional validation flags when deleting a
// CRM pipeline.
type DeletePipelineParams struct {
	// ValidateReferencesBeforeDelete checks references before deleting.
	ValidateReferencesBeforeDelete bool
	// ValidateDealStageUsagesBeforeDelete checks deal stage usages before
	// deleting.
	ValidateDealStageUsagesBeforeDelete bool
}

// UpdateStageParams carries the fields for updating a pipeline stage.
type UpdateStageParams struct {
	// Label optionally renames the stage.
	Label *string `json:"label,omitzero"`
	// DisplayOrder optionally changes the stage's position.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Archived optionally archives or unarchives the stage.
	Archived *bool `json:"archived,omitzero"`
	// Metadata optionally updates the stage metadata map.
	Metadata map[string]string `json:"metadata,omitzero"`
}

// DeleteStageParams configures optional validation flags when deleting a
// pipeline stage.
type DeleteStageParams struct {
	// ValidateReferencesBeforeDelete checks references before deleting.
	ValidateReferencesBeforeDelete bool
}

// pipelinesListResult is the wire envelope returned by listing pipelines.
type pipelinesListResult struct {
	// Results contains the pipelines returned by HubSpot.
	Results []Pipeline `json:"results"`
}

// stagesListResult is the wire envelope returned by listing pipeline stages.
type stagesListResult struct {
	// Results contains the pipeline stages returned by HubSpot.
	Results []PipelineStage `json:"results"`
}

// PipelinesService provides CRM Pipelines and Stages v3 operations.
type PipelinesService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// List returns all pipelines for objectType (for example, "deals" or
// "tickets").
func (s *PipelinesService) List(ctx context.Context, objectType string) ([]Pipeline, *Response, error) {
	var out pipelinesListResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Results, resp, nil
}

// Create creates a new pipeline for objectType. Create never retries
// automatically.
func (s *PipelinesService) Create(ctx context.Context, objectType string, params CreatePipelineParams) (Pipeline, *Response, error) {
	var out Pipeline
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType),
		body:         params,
	}, &out)
	if err != nil {
		return Pipeline{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves a single pipeline by ID.
func (s *PipelinesService) Get(ctx context.Context, objectType, pipelineID string) (Pipeline, *Response, error) {
	var out Pipeline
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType, pipelineID),
	}, &out)
	if err != nil {
		return Pipeline{}, resp, err
	}
	return out, resp, nil
}

// Update partially updates a pipeline. Update never retries automatically.
func (s *PipelinesService) Update(ctx context.Context, objectType, pipelineID string, params UpdatePipelineParams) (Pipeline, *Response, error) {
	q := url.Values{}
	if params.ValidateReferencesBeforeDelete {
		q.Set("validateReferencesBeforeDelete", "true")
	}
	if params.ValidateDealStageUsagesBeforeDelete {
		q.Set("validateDealStageUsagesBeforeDelete", "true")
	}
	var out Pipeline
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType, pipelineID),
		query:        q,
		body:         params,
	}, &out)
	if err != nil {
		return Pipeline{}, resp, err
	}
	return out, resp, nil
}

// Delete deletes a pipeline. Destructive operation: Delete never retries
// automatically.
func (s *PipelinesService) Delete(ctx context.Context, objectType, pipelineID string, params DeletePipelineParams) (*Response, error) {
	q := url.Values{}
	if params.ValidateReferencesBeforeDelete {
		q.Set("validateReferencesBeforeDelete", "true")
	}
	if params.ValidateDealStageUsagesBeforeDelete {
		q.Set("validateDealStageUsagesBeforeDelete", "true")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType, pipelineID),
		query:        q,
	}, nil)
}

// ListStages returns all stages of a pipeline.
func (s *PipelinesService) ListStages(ctx context.Context, objectType, pipelineID string) ([]PipelineStage, *Response, error) {
	var out stagesListResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType, pipelineID, "stages"),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Results, resp, nil
}

// CreateStage appends a new stage to a pipeline. CreateStage never retries
// automatically.
func (s *PipelinesService) CreateStage(ctx context.Context, objectType, pipelineID string, params CreateStageParams) (PipelineStage, *Response, error) {
	var out PipelineStage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType, pipelineID, "stages"),
		body:         params,
	}, &out)
	if err != nil {
		return PipelineStage{}, resp, err
	}
	return out, resp, nil
}

// UpdateStage partially updates a pipeline stage. UpdateStage never retries
// automatically.
func (s *PipelinesService) UpdateStage(ctx context.Context, objectType, pipelineID, stageID string, params UpdateStageParams) (PipelineStage, *Response, error) {
	var out PipelineStage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType, pipelineID, "stages", stageID),
		body:         params,
	}, &out)
	if err != nil {
		return PipelineStage{}, resp, err
	}
	return out, resp, nil
}

// DeleteStage deletes a stage from a pipeline. Destructive operation:
// DeleteStage never retries automatically.
func (s *PipelinesService) DeleteStage(ctx context.Context, objectType, pipelineID, stageID string, params DeleteStageParams) (*Response, error) {
	q := url.Values{}
	if params.ValidateReferencesBeforeDelete {
		q.Set("validateReferencesBeforeDelete", "true")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: crmPath(s.client.versions.Pipelines, "pipelines", objectType, pipelineID, "stages", stageID),
		query:        q,
	}, nil)
}
