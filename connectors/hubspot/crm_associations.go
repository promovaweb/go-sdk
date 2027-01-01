package hubspot

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
)

// AssociationType describes a single association label/type returned by the
// CRM Associations v4 API.
type AssociationType struct {
	// Category is the association category ("HUBSPOT_DEFINED", "USER_DEFINED",
	// or "INTEGRATOR_DEFINED").
	Category string `json:"category"`
	// TypeID is the numeric association type identifier.
	TypeID int64 `json:"typeId"`
	// Label is the optional human-readable label (empty for unlabeled defaults).
	Label *string `json:"label,omitzero"`
	// FromObjectTypeID is the optional source object type ID returned by some
	// schema endpoints.
	FromObjectTypeID string `json:"fromObjectTypeId,omitzero"`
	// ToObjectTypeID is the optional target object type ID returned by some
	// schema endpoints.
	ToObjectTypeID string `json:"toObjectTypeId,omitzero"`
}

// AssociationTarget represents an associated target object and its association
// types returned when listing associations.
type AssociationTarget struct {
	// ToObjectID is the numeric string ID of the associated target object.
	ToObjectID string `json:"toObjectId"`
	// AssociationTypes lists all association types linking the two records.
	AssociationTypes []AssociationType `json:"associationTypes"`
}

// AssociationRecord represents a created association pair with its applied
// labels.
type AssociationRecord struct {
	// FromObjectTypeID is the source object type ID.
	FromObjectTypeID string `json:"fromObjectTypeId"`
	// FromObjectID is the source object ID.
	FromObjectID string `json:"fromObjectId"`
	// ToObjectTypeID is the target object type ID.
	ToObjectTypeID string `json:"toObjectTypeId"`
	// ToObjectID is the target object ID.
	ToObjectID string `json:"toObjectId"`
	// Labels lists the association labels applied between the records.
	Labels []string `json:"labels"`
}

// DefaultAssociationItem represents one association created by the default
// association endpoint.
type DefaultAssociationItem struct {
	// From identifies the source object.
	From ObjectIDRef `json:"from"`
	// To identifies the target object.
	To ObjectIDRef `json:"to"`
	// AssociationSpec identifies the default association category and type ID.
	AssociationSpec AssociationSpec `json:"associationSpec"`
}

// BatchReadAssociationInput specifies one source object (and optional cursor)
// for a batch association read call.
type BatchReadAssociationInput struct {
	// ID is the source CRM object ID.
	ID string `json:"id"`
	// After is an optional pagination cursor for objects with many associations.
	After string `json:"after,omitzero"`
}

// BatchReadAssociationsParams carries the inputs for reading associations for
// multiple source objects in one batch call.
type BatchReadAssociationsParams struct {
	// Inputs lists the source objects to query.
	Inputs []BatchReadAssociationInput `json:"inputs"`
}

// MarshalJSON encodes [BatchReadAssociationsParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p BatchReadAssociationsParams) MarshalJSON() ([]byte, error) {
	type alias BatchReadAssociationsParams
	p.Inputs = nonNilSlice(p.Inputs)
	return json.Marshal(alias(p))
}

// BatchReadAssociationResult holds the associations returned for one source
// object inside a batch read response.
type BatchReadAssociationResult struct {
	// From identifies the source CRM object.
	From ObjectIDRef `json:"from"`
	// To lists the associated target objects and their types.
	To []AssociationTarget `json:"to"`
	// Paging holds cursor links when the source object has additional
	// associations beyond one page.
	Paging *Paging `json:"paging,omitzero"`
}

// BatchCreateAssociationInput specifies one labeled association to create in a
// batch call.
type BatchCreateAssociationInput struct {
	// From identifies the source object.
	From ObjectIDRef `json:"from"`
	// To identifies the target object.
	To ObjectIDRef `json:"to"`
	// Types lists the association types to apply.
	Types []AssociationSpec `json:"types"`
}

// MarshalJSON encodes [BatchCreateAssociationInput] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (in BatchCreateAssociationInput) MarshalJSON() ([]byte, error) {
	type alias BatchCreateAssociationInput
	in.Types = nonNilSlice(in.Types)
	return json.Marshal(alias(in))
}

// BatchCreateAssociationsParams carries the inputs for creating multiple
// associations in one batch call.
type BatchCreateAssociationsParams struct {
	// Inputs is the list of associations to create.
	Inputs []BatchCreateAssociationInput `json:"inputs"`
}

// MarshalJSON encodes [BatchCreateAssociationsParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p BatchCreateAssociationsParams) MarshalJSON() ([]byte, error) {
	type alias BatchCreateAssociationsParams
	p.Inputs = nonNilSlice(p.Inputs)
	return json.Marshal(alias(p))
}

// BatchArchiveAssociationInput specifies a source object and the target object
// IDs whose associations should be archived.
type BatchArchiveAssociationInput struct {
	// From identifies the source object.
	From ObjectIDRef `json:"from"`
	// To lists the target objects to disassociate from From.
	To []ObjectIDRef `json:"to"`
}

// MarshalJSON encodes [BatchArchiveAssociationInput] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (in BatchArchiveAssociationInput) MarshalJSON() ([]byte, error) {
	type alias BatchArchiveAssociationInput
	in.To = nonNilSlice(in.To)
	return json.Marshal(alias(in))
}

// BatchArchiveAssociationsParams carries the inputs for archiving associations
// in bulk.
type BatchArchiveAssociationsParams struct {
	// Inputs is the list of source-to-targets pairs to archive.
	Inputs []BatchArchiveAssociationInput `json:"inputs"`
}

// MarshalJSON encodes [BatchArchiveAssociationsParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p BatchArchiveAssociationsParams) MarshalJSON() ([]byte, error) {
	type alias BatchArchiveAssociationsParams
	p.Inputs = nonNilSlice(p.Inputs)
	return json.Marshal(alias(p))
}

// AssociationLabelsResult holds the list of association label definitions
// between two CRM object types.
type AssociationLabelsResult struct {
	// Results contains the defined association labels.
	Results []AssociationType `json:"results"`
}

// AssociationsService provides CRM Associations v4 operations.
type AssociationsService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// List returns a single cursor-paginated page of associations from
// (objectType, id) to toObjectType.
func (s *AssociationsService) List(ctx context.Context, objectType, id, toObjectType string, opts ListOptions) (Page[AssociationTarget], *Response, error) {
	var out Page[AssociationTarget]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Associations, "objects", objectType, id, "associations", toObjectType),
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[AssociationTarget]{}, resp, err
	}
	return out, resp, nil
}

// All returns an [iter.Seq2] iterator over all associations from
// (objectType, id) to toObjectType.
func (s *AssociationsService) All(ctx context.Context, objectType, id, toObjectType string, opts ListOptions) iter.Seq2[AssociationTarget, error] {
	return paginate(ctx, opts, func(ctx context.Context, o ListOptions) (Page[AssociationTarget], error) {
		page, _, err := s.List(ctx, objectType, id, toObjectType, o)
		return page, err
	})
}

// CreateDefault creates the default unlabeled association between two CRM
// objects. CreateDefault never retries automatically.
func (s *AssociationsService) CreateDefault(ctx context.Context, fromType, fromID, toType, toID string) (BatchResult[DefaultAssociationItem], *Response, error) {
	return doBatch[DefaultAssociationItem](s.client, ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: crmPath(s.client.versions.Associations, "objects", fromType, fromID, "associations", "default", toType, toID),
	})
}

// Create creates one or more typed/labeled associations between two CRM
// objects. Create never retries automatically.
func (s *AssociationsService) Create(ctx context.Context, fromType, fromID, toType, toID string, types []AssociationSpec) (AssociationRecord, *Response, error) {
	var out AssociationRecord
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: crmPath(s.client.versions.Associations, "objects", fromType, fromID, "associations", toType, toID),
		body:         nonNilSlice(types),
	}, &out)
	if err != nil {
		return AssociationRecord{}, resp, err
	}
	return out, resp, nil
}

// Delete removes all associations between two CRM objects. Destructive
// operation: Delete never retries automatically.
func (s *AssociationsService) Delete(ctx context.Context, fromType, fromID, toType, toID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: crmPath(s.client.versions.Associations, "objects", fromType, fromID, "associations", toType, toID),
	}, nil)
}

// BatchRead reads associations for multiple source objects in one batch call.
// Although HubSpot uses HTTP POST, BatchRead is read-only and eligible for
// automatic retries on transient failures while forbidding redirects.
func (s *AssociationsService) BatchRead(ctx context.Context, fromType, toType string, params BatchReadAssociationsParams) (BatchResult[BatchReadAssociationResult], *Response, error) {
	if len(params.Inputs) == 0 {
		return BatchResult[BatchReadAssociationResult]{}, nil, errors.New("hubspot: batch inputs must not be empty")
	}
	return doBatch[BatchReadAssociationResult](s.client, ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Associations, "associations", fromType, toType, "batch", "read"),
		body:         params,
		readOnlyPost: true,
	})
}

// BatchCreate creates associations in bulk. On HTTP 207 Multi-Status, it
// returns the decoded [BatchResult] alongside [*PartialBatchError].
// BatchCreate never retries automatically.
func (s *AssociationsService) BatchCreate(ctx context.Context, fromType, toType string, params BatchCreateAssociationsParams) (BatchResult[AssociationRecord], *Response, error) {
	if len(params.Inputs) == 0 {
		return BatchResult[AssociationRecord]{}, nil, errors.New("hubspot: batch inputs must not be empty")
	}
	return doBatch[AssociationRecord](s.client, ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Associations, "associations", fromType, toType, "batch", "create"),
		body:         params,
	})
}

// BatchArchive removes associations in bulk. Destructive operation:
// BatchArchive never retries automatically. On HTTP 204 No Content it returns
// an empty [BatchResult] with nil error; on HTTP 207 Multi-Status it returns
// the partial batch errors alongside [*PartialBatchError].
func (s *AssociationsService) BatchArchive(ctx context.Context, fromType, toType string, params BatchArchiveAssociationsParams) (BatchResult[json.RawMessage], *Response, error) {
	if len(params.Inputs) == 0 {
		return BatchResult[json.RawMessage]{}, nil, errors.New("hubspot: batch inputs must not be empty")
	}
	// HubSpot returns 204 No Content on full success and 207 Multi-Status with a
	// JSON body on partial failure.
	var out BatchResult[json.RawMessage]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Associations, "associations", fromType, toType, "batch", "archive"),
		body:         params,
	}, &out)
	if err != nil {
		// HTTP 204 has no body, which is normal for BatchArchive.
		if resp != nil && resp.StatusCode == http.StatusNoContent {
			return BatchResult[json.RawMessage]{}, resp, nil
		}
		return BatchResult[json.RawMessage]{}, resp, err
	}
	if resp.StatusCode == http.StatusMultiStatus || len(out.Errors) > 0 {
		bodySecrets, bodyCustomer := extractBodyRedactionValues(params)
		redactBatchErrors(out.Errors, bodySecrets, bodyCustomer)
		return out, resp, &PartialBatchError{
			StatusCode: resp.StatusCode,
			Status:     out.Status,
			NumErrors:  out.NumErrors,
			Errors:     out.Errors,
			RequestID:  resp.RequestID,
		}
	}
	return out, resp, nil
}

// ListLabels returns all association label definitions between fromType and
// toType.
func (s *AssociationsService) ListLabels(ctx context.Context, fromType, toType string) ([]AssociationType, *Response, error) {
	var out AssociationLabelsResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: associationSchemaPath(s.client.versions.Associations, fromType, toType, "labels"),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Results, resp, nil
}
