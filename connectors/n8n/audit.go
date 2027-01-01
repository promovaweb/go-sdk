package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

// AuditService provides security audit report generation for the n8n instance.
type AuditService struct {
	// client is the owning SDK client.
	client *Client
}

// AuditCategory identifies a security audit report category.
type AuditCategory string

// Documented security audit categories.
const (
	AuditCategoryCredentials AuditCategory = "credentials"
	AuditCategoryDatabase    AuditCategory = "database"
	AuditCategoryNodes       AuditCategory = "nodes"
	AuditCategoryFilesystem  AuditCategory = "filesystem"
	AuditCategoryInstance    AuditCategory = "instance"
)

// AuditAdditionalOptions configures which categories and abandonment threshold
// are included in [AuditRequest].
type AuditAdditionalOptions struct {
	// DaysAbandonedWorkflow sets the inactivity threshold in days for flagging
	// abandoned workflows.
	DaysAbandonedWorkflow *int `json:"daysAbandonedWorkflow,omitempty"`
	// Categories limits the audit report to the specified categories.
	Categories []AuditCategory `json:"categories,omitempty"`
}

// AuditRequest holds parameters for [AuditService.Generate].
type AuditRequest struct {
	// AdditionalOptions configures audit parameters.
	AdditionalOptions *AuditAdditionalOptions `json:"additionalOptions,omitempty"`
}

// AuditReport is the security audit report returned by [AuditService.Generate].
type AuditReport struct {
	// CredentialsRiskReport holds findings for the credentials category.
	CredentialsRiskReport *AuditRiskReport `json:"Credentials Risk Report,omitempty"`
	// DatabaseRiskReport holds findings for the database category.
	DatabaseRiskReport *AuditRiskReport `json:"Database Risk Report,omitempty"`
	// FilesystemRiskReport holds findings for the filesystem category.
	FilesystemRiskReport *AuditRiskReport `json:"Filesystem Risk Report,omitempty"`
	// InstanceRiskReport holds findings for the instance category.
	InstanceRiskReport *AuditRiskReport `json:"Instance Risk Report,omitempty"`
	// NodesRiskReport holds findings for the nodes category.
	NodesRiskReport *AuditRiskReport `json:"Nodes Risk Report,omitempty"`
}

// UnmarshalJSON decodes an audit report object, an empty JSON array (returned
// when no risks are found), or JSON null.
func (r *AuditReport) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || trimmed[0] == '[' {
		*r = AuditReport{}
		return nil
	}
	type alias AuditReport
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*r = AuditReport(a)
	return nil
}

// AuditRiskReport groups audit sections for a single risk category.
type AuditRiskReport struct {
	// Risk is the category identifier ("credentials", "database", "nodes", "filesystem", "instance").
	Risk AuditCategory `json:"risk"`
	// Sections lists individual audit findings in this category.
	Sections []AuditSection `json:"sections"`
}

// AuditSection describes one finding within an [AuditRiskReport].
type AuditSection struct {
	// Title is the short heading of the finding.
	Title string `json:"title"`
	// Description explains the finding.
	Description string `json:"description"`
	// Recommendation provides remediation guidance.
	Recommendation string `json:"recommendation,omitempty"`
	// Location holds the affected nodes, credentials, community nodes, or custom nodes.
	Location []AuditRiskLocation `json:"location,omitempty"`
	// NextVersions lists newer n8n versions containing fixes when relevant.
	NextVersions []AuditVersion `json:"nextVersions,omitempty"`
	// Settings holds relevant instance settings when reported by the audit.
	Settings json.RawMessage `json:"settings,omitempty"`
}

// AuditRiskLocation describes a specific resource flagged by a security audit.
// The Kind field distinguishes between "node", "credential", "community", and
// "custom" locations.
type AuditRiskLocation struct {
	// Kind is the location type ("node", "credential", "community", or "custom").
	Kind string `json:"kind"`
	// ID is the credential identifier when Kind is "credential".
	ID string `json:"id,omitempty"`
	// Name is the credential name when Kind is "credential".
	Name string `json:"name,omitempty"`
	// WorkflowID is the workflow identifier when Kind is "node".
	WorkflowID string `json:"workflowId,omitempty"`
	// WorkflowName is the workflow name when Kind is "node".
	WorkflowName string `json:"workflowName,omitempty"`
	// NodeID is the node identifier when Kind is "node".
	NodeID string `json:"nodeId,omitempty"`
	// NodeName is the node display name when Kind is "node".
	NodeName string `json:"nodeName,omitempty"`
	// NodeType is the node type when Kind is "node", "community", or "custom".
	NodeType string `json:"nodeType,omitempty"`
	// PackageURL is the package URL when Kind is "community".
	PackageURL string `json:"packageUrl,omitempty"`
	// FilePath is the file path when Kind is "custom".
	FilePath string `json:"filePath,omitempty"`
}

// AuditVersion describes an upcoming n8n version listed in an audit finding.
type AuditVersion struct {
	// Name is the version tag or string.
	Name string `json:"name"`
	// Description summarizes the release.
	Description string `json:"description,omitempty"`
	// DocumentationURL links to the release notes.
	DocumentationURL string `json:"documentationUrl,omitempty"`
	// HasBreakingChange reports whether the version introduces breaking changes.
	HasBreakingChange bool `json:"hasBreakingChange,omitempty"`
	// HasSecurityFix reports whether the version includes a security fix.
	HasSecurityFix *bool `json:"hasSecurityFix,omitempty"`
	// HasSecurityIssue reports whether the version has a known security issue.
	HasSecurityIssue *bool `json:"hasSecurityIssue,omitempty"`
	// SecurityIssueFixVersion names the version that fixes a known security issue.
	SecurityIssueFixVersion string `json:"securityIssueFixVersion,omitempty"`
	// Nodes holds node-specific release details, if any.
	Nodes []json.RawMessage `json:"nodes,omitempty"`
	// CreatedAt is the release creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
}

// Generate runs a security audit on the n8n instance and returns the risk
// report.
func (s *AuditService) Generate(ctx context.Context, in *AuditRequest, opts ...CallOption) (*AuditReport, *Response, error) {
	var body any
	if in != nil {
		body = *in
	}
	var out AuditReport
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"audit"}, nil, body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
