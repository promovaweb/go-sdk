package n8n

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// FlexID is a resource identifier that unmarshals from either a JSON string or
// a JSON number (such as n8n execution IDs, which arrive as strings on GET and
// as numbers on DELETE) as well as JSON null.
type FlexID string

// UnmarshalJSON decodes a JSON string, number, or null into id.
func (id *FlexID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*id = ""
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*id = FlexID(s)
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if err := dec.Decode(&num); err != nil {
		return errors.New("n8n: id must be a JSON string, number, or null")
	}
	*id = FlexID(num.String())
	return nil
}

// BoolOrDefault represents an n8n workflow setting that accepts either a
// boolean value or the string "DEFAULT" (or JSON null).
type BoolOrDefault struct {
	// Bool holds the boolean value when IsDefault is false and Set is true.
	Bool bool
	// Default holds the raw string value (such as "DEFAULT") when IsDefault is true.
	Default string
	// IsDefault reports whether the value is a string rather than a boolean.
	IsDefault bool
	// Set reports whether a non-null value was provided.
	Set bool
}

// BoolValue returns a [BoolOrDefault] holding a concrete boolean.
func BoolValue(v bool) BoolOrDefault {
	return BoolOrDefault{Bool: v, Set: true}
}

// DefaultSettingValue returns a [BoolOrDefault] holding a string sentinel such
// as "DEFAULT".
func DefaultSettingValue(v string) BoolOrDefault {
	return BoolOrDefault{Default: v, IsDefault: true, Set: true}
}

// IsZero reports whether b is unset, allowing omitzero to omit it from JSON.
func (b BoolOrDefault) IsZero() bool {
	return !b.Set
}

// MarshalJSON encodes b as a JSON string when IsDefault is true, a JSON
// boolean when Set is true, or JSON null when unset.
func (b BoolOrDefault) MarshalJSON() ([]byte, error) {
	if !b.Set {
		return []byte("null"), nil
	}
	if b.IsDefault {
		return json.Marshal(b.Default)
	}
	return json.Marshal(b.Bool)
}

// UnmarshalJSON decodes a JSON boolean, string, or null into b.
func (b *BoolOrDefault) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*b = BoolOrDefault{}
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*b = DefaultSettingValue(s)
		return nil
	}
	var v bool
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return errors.New("n8n: setting must be a JSON boolean, string, or null")
	}
	*b = BoolValue(v)
	return nil
}

// TelemetryTag represents a key-value custom telemetry tag attached to a
// workflow or project.
type TelemetryTag struct {
	// Key is the telemetry tag key.
	Key string `json:"key"`
	// Value is the telemetry tag value.
	Value string `json:"value"`
}

// NodeCustomTelemetryTags represents custom telemetry tags attached to a
// workflow node.
type NodeCustomTelemetryTags struct {
	// Tag holds the list of tag values for the node.
	Tag []string `json:"tag,omitempty"`
}

// Tag represents an n8n tag used to organize workflows and executions.
type Tag struct {
	// ID is the unique tag identifier.
	ID string `json:"id,omitempty"`
	// Name is the tag display name.
	Name string `json:"name"`
	// CreatedAt is the timestamp when the tag was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the tag was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Tag] and preserves unknown fields in Extra.
func (t *Tag) UnmarshalJSON(data []byte) error {
	type alias Tag
	return unmarshalWithExtra(data, (*alias)(t), &t.Extra)
}

// MarshalJSON encodes a [Tag] including any unknown fields preserved in Extra.
func (t Tag) MarshalJSON() ([]byte, error) {
	type alias Tag
	return marshalWithExtra(alias(t), t.Extra)
}

// TagRef references an existing tag by ID when updating workflow or execution
// tags.
type TagRef struct {
	// ID is the unique tag identifier.
	ID string `json:"id"`
}

// DependencyType identifies the resource type of a dependency entry.
type DependencyType string

// Documented dependency types returned by dependency endpoints.
const (
	DependencyTypeAgent               DependencyType = "agent"
	DependencyTypeCredential          DependencyType = "credential"
	DependencyTypeDataTable           DependencyType = "dataTable"
	DependencyTypeErrorWorkflow       DependencyType = "errorWorkflow"
	DependencyTypeErrorWorkflowParent DependencyType = "errorWorkflowParent"
	DependencyTypeParentWorkflow      DependencyType = "parentWorkflow"
	DependencyTypeSubWorkflow         DependencyType = "subWorkflow"
)

// Dependency describes a resource that depends on or is depended upon by a
// workflow, credential, or data table.
type Dependency struct {
	// ID is the dependent resource identifier.
	ID string `json:"id"`
	// Name is the dependent resource name.
	Name string `json:"name"`
	// ProjectID is the identifier of the project owning the resource.
	ProjectID string `json:"projectId"`
	// Type is the dependency resource kind.
	Type DependencyType `json:"type"`
}

// DependencyList is the paginated response returned by dependency endpoints.
type DependencyList struct {
	// Data holds the accessible dependency entries for this page.
	Data []Dependency `json:"data"`
	// InaccessibleCount is the count of dependencies the caller cannot access.
	InaccessibleCount int `json:"inaccessibleCount"`
	// NextCursor is the opaque pagination cursor for the next page, if any.
	NextCursor string `json:"nextCursor,omitempty"`
}

// TransferRequest specifies the destination project for transferring a
// workflow or credential (Enterprise).
type TransferRequest struct {
	// DestinationProjectID is the target project identifier.
	DestinationProjectID string `json:"destinationProjectId"`
}

// ProjectIcon represents the icon or emoji configured for an n8n project.
type ProjectIcon struct {
	// Type is the icon kind (for example, "emoji" or "icon").
	Type string `json:"type,omitempty"`
	// Value is the emoji character or icon name.
	Value string `json:"value,omitempty"`
}

// ProjectSummary holds project metadata embedded in workflow and credential
// sharing records.
type ProjectSummary struct {
	// ID is the unique project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type"`
	// Description is the optional project description.
	Description string `json:"description,omitempty"`
	// CreatorID is the identifier of the user who created the project.
	CreatorID string `json:"creatorId,omitempty"`
	// Icon is the optional project icon.
	Icon *ProjectIcon `json:"icon,omitempty"`
	// CustomTelemetryTags holds custom telemetry tags attached to the project.
	CustomTelemetryTags json.RawMessage `json:"customTelemetryTags,omitempty"`
	// CreatedAt is the timestamp when the project was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the project was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// SharedWorkflow describes a workflow sharing binding with a project.
type SharedWorkflow struct {
	// Role is the sharing role granted to the project.
	Role string `json:"role"`
	// WorkflowID is the shared workflow identifier.
	WorkflowID string `json:"workflowId"`
	// ProjectID is the project identifier.
	ProjectID string `json:"projectId"`
	// Project holds embedded project metadata when returned by the server.
	Project *ProjectSummary `json:"project,omitempty"`
	// CreatedAt is the timestamp when the sharing record was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the sharing record was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// SharedCredential describes a credential sharing binding with a project.
type SharedCredential struct {
	// Role is the sharing role granted to the project.
	Role string `json:"role,omitempty"`
	// CredentialsID is the shared credential identifier.
	CredentialsID string `json:"credentialsId,omitempty"`
	// ProjectID is the project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// Project holds embedded project metadata when returned by the server.
	Project *ProjectSummary `json:"project,omitempty"`
	// CreatedAt is the timestamp when the sharing record was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the sharing record was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// formatQueryBool formats a boolean pointer as "true" or "false" when non-nil.
func formatQueryBool(b *bool) (string, bool) {
	if b == nil {
		return "", false
	}
	return strconv.FormatBool(*b), true
}
