package n8n

import (
	"context"
	"net/http"
	"net/url"
)

// SourceControlService provides Git source control status, pull, and push
// operations. Requires a paid n8n Enterprise license.
type SourceControlService struct {
	// client is the owning SDK client.
	client *Client
}

// SourceControlPullRequest holds parameters for [SourceControlService.Pull].
type SourceControlPullRequest struct {
	// Force overwrites local changes when true.
	Force *bool `json:"force,omitempty"`
	// AutoPublish controls automatic workflow publishing after pull
	// ("none", "all", or "published").
	AutoPublish string `json:"autoPublish,omitempty"`
}

// SourceControlPushFile identifies a single file to push in
// [SourceControlPushRequest].
type SourceControlPushFile struct {
	// ID is the resource identifier.
	ID string `json:"id"`
	// Type is the resource kind ("credential", "workflow", "tags", "variables",
	// "file", "folders", "project", "datatable").
	Type string `json:"type"`
}

// SourceControlPushRequest holds parameters for [SourceControlService.Push].
type SourceControlPushRequest struct {
	// CommitMessage is the Git commit message for the push.
	CommitMessage string `json:"commitMessage"`
	// FileNames lists the resources to include in the push.
	FileNames []SourceControlPushFile `json:"fileNames"`
	// Force forces the push when true.
	Force *bool `json:"force,omitempty"`
}

// SourceControlOwner identifies the project owning a source control entry.
type SourceControlOwner struct {
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId"`
	// ProjectName is the owning project display name.
	ProjectName string `json:"projectName"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type"`
}

// SourceControlPublishingErrorDetails describes why automatic publishing
// failed during a source control operation.
type SourceControlPublishingErrorDetails struct {
	// Reason is the failure reason (for example, "review_pending", "insufficient_permissions").
	Reason string `json:"reason"`
	// VersionID is the workflow version identifier, if any.
	VersionID string `json:"versionId,omitempty"`
	// WorkflowReviewRequestID is the review request identifier, if any.
	WorkflowReviewRequestID string `json:"workflowReviewRequestId,omitempty"`
}

// ContentImportPolicyCheckError represents a policy check error encountered
// during source control pull or push.
type ContentImportPolicyCheckError struct {
	// CheckID identifies the failed policy check.
	CheckID string `json:"checkId"`
	// CorrelationID correlates the check error with server logs.
	CorrelationID string `json:"correlationId,omitempty"`
}

// ContentImportPolicyViolation represents a single governance policy violation
// encountered during source control or package import.
type ContentImportPolicyViolation struct {
	// CheckID identifies the policy check.
	CheckID string `json:"checkId,omitempty"`
	// Kind is the violation category.
	Kind string `json:"kind,omitempty"`
	// Limit is the policy limit value when applicable.
	Limit float64 `json:"limit,omitempty"`
	// MatchedRuleID is the identifier of the matched policy rule.
	MatchedRuleID string `json:"matchedRuleId,omitempty"`
	// Message describes the policy violation.
	Message string `json:"message,omitempty"`
	// OptInAvailable reports whether an opt-in override is available.
	OptInAvailable bool `json:"optInAvailable,omitempty"`
	// PolicyID is the governing policy identifier.
	PolicyID string `json:"policyId,omitempty"`
	// PolicyName is the governing policy display name.
	PolicyName string `json:"policyName,omitempty"`
	// ProjectID is the affected project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// ResetsAt is the quota reset timestamp string, if applicable.
	ResetsAt string `json:"resetsAt,omitempty"`
	// Scope is the policy scope.
	Scope string `json:"scope,omitempty"`
	// Subject identifies the violating resource or type.
	Subject string `json:"subject,omitempty"`
	// SubjectType is the kind of subject.
	SubjectType string `json:"subjectType,omitempty"`
	// Usage is the current usage count when applicable.
	Usage float64 `json:"usage,omitempty"`
}

// ContentImportPolicyResult groups policy check errors and violations.
type ContentImportPolicyResult struct {
	// CheckErrors holds policy evaluation errors.
	CheckErrors []ContentImportPolicyCheckError `json:"checkErrors,omitempty"`
	// Violations holds policy violations.
	Violations []ContentImportPolicyViolation `json:"violations,omitempty"`
}

// SourceControlFileStatus represents a single changed file returned by source
// control status, pull, or push operations.
type SourceControlFileStatus struct {
	// ID is the resource identifier.
	ID string `json:"id"`
	// Name is the resource display name.
	Name string `json:"name"`
	// File is the repository file path.
	File string `json:"file"`
	// Type is the resource kind.
	Type string `json:"type"`
	// Status is the Git change status ("new", "modified", "deleted", etc.).
	Status string `json:"status"`
	// Location indicates whether the change is "local" or "remote".
	Location string `json:"location"`
	// Conflict reports whether a merge conflict exists.
	Conflict bool `json:"conflict"`
	// Pushed reports whether the file was pushed.
	Pushed bool `json:"pushed,omitempty"`
	// IsLocalPublished reports whether the local workflow is published.
	IsLocalPublished bool `json:"isLocalPublished,omitempty"`
	// IsRemoteArchived reports whether the remote workflow is archived.
	IsRemoteArchived bool `json:"isRemoteArchived,omitempty"`
	// Owner identifies the owning project.
	Owner *SourceControlOwner `json:"owner,omitempty"`
	// ParentFolderID is the parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// FolderPath lists the local folder path segments.
	FolderPath []string `json:"folderPath,omitempty"`
	// RemoteFolderPath lists the remote folder path segments.
	RemoteFolderPath []string `json:"remoteFolderPath,omitempty"`
	// TransferTo is the destination project ID if a transfer is pending.
	TransferTo string `json:"transferTo,omitempty"`
	// PublishingError holds a publishing error message, if any.
	PublishingError string `json:"publishingError,omitempty"`
	// PublishingErrorDetails holds structured publishing error details.
	PublishingErrorDetails *SourceControlPublishingErrorDetails `json:"publishingErrorDetails,omitempty"`
	// ContentImportPolicy holds policy check results, if any.
	ContentImportPolicy *ContentImportPolicyResult `json:"contentImportPolicy,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// SourceControlStatusResponse wraps the list of file statuses returned by
// [SourceControlService.Status] and [SourceControlService.Push].
type SourceControlStatusResponse struct {
	// Data holds the list of file status entries.
	Data []SourceControlFileStatus `json:"data"`
}

// Status returns pending source control changes for direction ("push" or
// "pull"). Requires a paid n8n Enterprise license.
func (s *SourceControlService) Status(ctx context.Context, direction string) (*SourceControlStatusResponse, *Response, error) {
	var q url.Values
	if direction != "" {
		q = url.Values{"direction": {direction}}
	}
	var out SourceControlStatusResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"source-control", "status"}, q, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Pull pulls changes from the configured Git repository into the n8n instance.
// Requires a paid n8n Enterprise license. Because pull may overwrite local
// workflows and publish triggers, it is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *SourceControlService) Pull(ctx context.Context, in *SourceControlPullRequest, opts ...CallOption) ([]SourceControlFileStatus, *Response, error) {
	var body any
	if in != nil {
		body = *in
	}
	var out []SourceControlFileStatus
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"source-control", "pull"}, nil, body, &out, opts...)
	return out, resp, err
}

// Push commits and pushes local changes to the configured Git repository.
// Requires a paid n8n Enterprise license.
func (s *SourceControlService) Push(ctx context.Context, in SourceControlPushRequest, opts ...CallOption) (*SourceControlStatusResponse, *Response, error) {
	var out SourceControlStatusResponse
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"source-control", "push"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
