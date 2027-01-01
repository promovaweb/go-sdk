package brevo

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ContactsService provides operations for Brevo contacts, lists, folders, segments, and contact attributes.
type ContactsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// ContactsListOptions holds optional query parameters for [ContactsService.List].
type ContactsListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// ModifiedSince sets the "modifiedSince" query parameter.
	ModifiedSince string
	// CreatedSince sets the "createdSince" query parameter.
	CreatedSince string
	// Sort sets the "sort" query parameter.
	Sort string
	// IDs sets the "ids" query parameter.
	IDs []string
	// SegmentID sets the "segmentId" query parameter.
	SegmentID *int64
	// ListIDs sets the "listIds" query parameter.
	ListIDs []string
	// Filter sets the "filter" query parameter.
	Filter string
}

// toQuery encodes o into URL query values.
func (o *ContactsListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.ModifiedSince) != "" {
		q.Set("modifiedSince", o.ModifiedSince)
	}
	if strings.TrimSpace(o.CreatedSince) != "" {
		q.Set("createdSince", o.CreatedSince)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	for _, v := range o.IDs {
		q.Add("ids", v)
	}
	if o.SegmentID != nil {
		q.Set("segmentId", strconv.FormatInt(*o.SegmentID, 10))
	}
	for _, v := range o.ListIDs {
		q.Add("listIds", v)
	}
	if strings.TrimSpace(o.Filter) != "" {
		q.Set("filter", o.Filter)
	}
	return q
}

// ContactsListFoldersOptions holds optional query parameters for [ContactsService.ListFolders].
type ContactsListFoldersOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *ContactsListFoldersOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ContactsListFolderListsOptions holds optional query parameters for [ContactsService.ListFolderLists].
type ContactsListFolderListsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *ContactsListFolderListsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ContactsListListsOptions holds optional query parameters for [ContactsService.ListLists].
type ContactsListListsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *ContactsListListsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ContactsGetListOptions holds optional query parameters for [ContactsService.GetList].
type ContactsGetListOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
}

// toQuery encodes o into URL query values.
func (o *ContactsGetListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	return q
}

// ContactsListContactsInListOptions holds optional query parameters for [ContactsService.ListContactsInList].
type ContactsListContactsInListOptions struct {
	// ModifiedSince sets the "modifiedSince" query parameter.
	ModifiedSince string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *ContactsListContactsInListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.ModifiedSince) != "" {
		q.Set("modifiedSince", o.ModifiedSince)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ContactsListSegmentsOptions holds optional query parameters for [ContactsService.ListSegments].
type ContactsListSegmentsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *ContactsListSegmentsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ContactsGetOptions holds optional query parameters for [ContactsService.Get].
type ContactsGetOptions struct {
	// IdentifierType sets the "identifierType" query parameter.
	IdentifierType string
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
}

// toQuery encodes o into URL query values.
func (o *ContactsGetOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.IdentifierType) != "" {
		q.Set("identifierType", o.IdentifierType)
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	return q
}

// ContactsUpdateOptions holds optional query parameters for [ContactsService.Update].
type ContactsUpdateOptions struct {
	// IdentifierType sets the "identifierType" query parameter.
	IdentifierType string
}

// toQuery encodes o into URL query values.
func (o *ContactsUpdateOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.IdentifierType) != "" {
		q.Set("identifierType", o.IdentifierType)
	}
	return q
}

// ContactsDeleteOptions holds optional query parameters for [ContactsService.Delete].
type ContactsDeleteOptions struct {
	// IdentifierType sets the "identifierType" query parameter.
	IdentifierType string
}

// toQuery encodes o into URL query values.
func (o *ContactsDeleteOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.IdentifierType) != "" {
		q.Set("identifierType", o.IdentifierType)
	}
	return q
}

// ContactsGetCampaignStatsOptions holds optional query parameters for [ContactsService.GetCampaignStats].
type ContactsGetCampaignStatsOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
}

// toQuery encodes o into URL query values.
func (o *ContactsGetCampaignStatsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	return q
}

// List executes GET /contacts: Get all the contacts.
func (s *ContactsService) List(ctx context.Context, opts *ContactsListOptions) (ContactList, *Response, error) {
	var zero ContactList
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts"},
		query:        q,
	}
	var out ContactList
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /contacts: Create a contact.
func (s *ContactsService) Create(ctx context.Context, req CreateContactParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListAttributes executes GET /contacts/attributes: List all attributes.
func (s *ContactsService) ListAttributes(ctx context.Context) (ContactsListAttributesResult, *Response, error) {
	var zero ContactsListAttributesResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "attributes"},
	}
	var out ContactsListAttributesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateAttribute executes POST /contacts/attributes/{attributeCategory}/{attributeName}: Create contact attribute.
func (s *ContactsService) CreateAttribute(ctx context.Context, attributeCategory string, attributeName string, req ContactsCreateAttributeParams) (*Response, error) {
	if attributeCategory == "" {
		return nil, errors.New("brevo: attributeCategory must not be empty")
	}
	if attributeName == "" {
		return nil, errors.New("brevo: attributeName must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "attributes", attributeCategory, attributeName},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// UpdateAttribute executes PUT /contacts/attributes/{attributeCategory}/{attributeName}: Update contact attribute.
func (s *ContactsService) UpdateAttribute(ctx context.Context, attributeCategory string, attributeName string, req ContactsUpdateAttributeParams) (*Response, error) {
	if attributeCategory == "" {
		return nil, errors.New("brevo: attributeCategory must not be empty")
	}
	if attributeName == "" {
		return nil, errors.New("brevo: attributeName must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"contacts", "attributes", attributeCategory, attributeName},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteAttribute executes DELETE /contacts/attributes/{attributeCategory}/{attributeName}: Delete an attribute.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ContactsService) DeleteAttribute(ctx context.Context, attributeCategory string, attributeName string) (*Response, error) {
	if attributeCategory == "" {
		return nil, errors.New("brevo: attributeCategory must not be empty")
	}
	if attributeName == "" {
		return nil, errors.New("brevo: attributeName must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"contacts", "attributes", attributeCategory, attributeName},
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteMultiAttributeOption executes DELETE /contacts/attributes/{attributeType}/{multipleChoiceAttribute}/{multipleChoiceAttributeOption}: Delete a multiple-choice attribute option.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ContactsService) DeleteMultiAttributeOption(ctx context.Context, attributeType string, multipleChoiceAttribute string, multipleChoiceAttributeOption string) (*Response, error) {
	if attributeType == "" {
		return nil, errors.New("brevo: attributeType must not be empty")
	}
	if multipleChoiceAttribute == "" {
		return nil, errors.New("brevo: multipleChoiceAttribute must not be empty")
	}
	if multipleChoiceAttributeOption == "" {
		return nil, errors.New("brevo: multipleChoiceAttributeOption must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"contacts", "attributes", attributeType, multipleChoiceAttribute, multipleChoiceAttributeOption},
	}
	return s.client.do(ctx, ro, nil)
}

// UpdateBatch executes POST /contacts/batch: Update multiple contacts.
func (s *ContactsService) UpdateBatch(ctx context.Context, req BatchUpdateContactsParams) (*Response, error) {
	if len(req.Contacts) == 0 {
		return nil, errors.New("brevo: batch contacts must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "batch"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// CreateDOI executes POST /contacts/doubleOptinConfirmation: Create Contact via DOI (Double-Opt-In) Flow.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ContactsService) CreateDOI(ctx context.Context, req CreateDOIContactParams) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "doubleOptinConfirmation"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Export executes POST /contacts/export: Export contacts.
func (s *ContactsService) Export(ctx context.Context, req ExportContactsParams) (ProcessIDResult, *Response, error) {
	var zero ProcessIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "export"},
		body:         req,
	}
	var out ProcessIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListFolders executes GET /contacts/folders: Get all folders.
func (s *ContactsService) ListFolders(ctx context.Context, opts *ContactsListFoldersOptions) (ContactsListFoldersResult, *Response, error) {
	var zero ContactsListFoldersResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "folders"},
		query:        q,
	}
	var out ContactsListFoldersResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateFolder executes POST /contacts/folders: Create a folder.
func (s *ContactsService) CreateFolder(ctx context.Context, req CreateUpdateFolderParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "folders"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetFolder executes GET /contacts/folders/{folderId}: Returns a folder's details.
func (s *ContactsService) GetFolder(ctx context.Context, folderID int64) (Folder, *Response, error) {
	var zero Folder
	if folderID <= 0 {
		return zero, nil, errors.New("brevo: folderId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "folders", strconv.FormatInt(folderID, 10)},
	}
	var out Folder
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateFolder executes PUT /contacts/folders/{folderId}: Update a folder.
func (s *ContactsService) UpdateFolder(ctx context.Context, folderID int64, req CreateUpdateFolderParams) (*Response, error) {
	if folderID <= 0 {
		return nil, errors.New("brevo: folderId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"contacts", "folders", strconv.FormatInt(folderID, 10)},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteFolder executes DELETE /contacts/folders/{folderId}: Delete a folder (and all its lists)
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ContactsService) DeleteFolder(ctx context.Context, folderID int64) (*Response, error) {
	if folderID <= 0 {
		return nil, errors.New("brevo: folderId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"contacts", "folders", strconv.FormatInt(folderID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// ListFolderLists executes GET /contacts/folders/{folderId}/lists: Get lists in a folder.
func (s *ContactsService) ListFolderLists(ctx context.Context, folderID int64, opts *ContactsListFolderListsOptions) (ContactsListFolderListsResult, *Response, error) {
	var zero ContactsListFolderListsResult
	if folderID <= 0 {
		return zero, nil, errors.New("brevo: folderId must be positive")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "folders", strconv.FormatInt(folderID, 10), "lists"},
		query:        q,
	}
	var out ContactsListFolderListsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Import executes POST /contacts/import: Import contacts.
func (s *ContactsService) Import(ctx context.Context, req ImportContactsParams) (ProcessIDResult, *Response, error) {
	var zero ProcessIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "import"},
		body:         req,
	}
	var out ProcessIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListLists executes GET /contacts/lists: Get all the lists.
func (s *ContactsService) ListLists(ctx context.Context, opts *ContactsListListsOptions) (ContactsListListsResult, *Response, error) {
	var zero ContactsListListsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "lists"},
		query:        q,
	}
	var out ContactsListListsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateList executes POST /contacts/lists: Create a list.
func (s *ContactsService) CreateList(ctx context.Context, req ContactsCreateListParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "lists"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetList executes GET /contacts/lists/{listId}: Get a list's details.
func (s *ContactsService) GetList(ctx context.Context, listID int64, opts *ContactsGetListOptions) (ContactsGetListResult, *Response, error) {
	var zero ContactsGetListResult
	if listID <= 0 {
		return zero, nil, errors.New("brevo: listId must be positive")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "lists", strconv.FormatInt(listID, 10)},
		query:        q,
	}
	var out ContactsGetListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateList executes PUT /contacts/lists/{listId}: Update a list.
func (s *ContactsService) UpdateList(ctx context.Context, listID int64, req ContactsUpdateListParams) (*Response, error) {
	if listID <= 0 {
		return nil, errors.New("brevo: listId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"contacts", "lists", strconv.FormatInt(listID, 10)},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteList executes DELETE /contacts/lists/{listId}: Delete a list.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ContactsService) DeleteList(ctx context.Context, listID int64) (*Response, error) {
	if listID <= 0 {
		return nil, errors.New("brevo: listId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"contacts", "lists", strconv.FormatInt(listID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// ListContactsInList executes GET /contacts/lists/{listId}/contacts: Get contacts in a list.
func (s *ContactsService) ListContactsInList(ctx context.Context, listID int64, opts *ContactsListContactsInListOptions) (ContactList, *Response, error) {
	var zero ContactList
	if listID <= 0 {
		return zero, nil, errors.New("brevo: listId must be positive")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "lists", strconv.FormatInt(listID, 10), "contacts"},
		query:        q,
	}
	var out ContactList
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// AddContactsToList executes POST /contacts/lists/{listId}/contacts/add: Add existing contacts to a list.
func (s *ContactsService) AddContactsToList(ctx context.Context, listID int64, req ContactsAddContactsToListParams) (ContactListChangeResult, *Response, error) {
	var zero ContactListChangeResult
	if listID <= 0 {
		return zero, nil, errors.New("brevo: listId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "lists", strconv.FormatInt(listID, 10), "contacts", "add"},
		body:         req,
	}
	var out ContactListChangeResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// RemoveContactsFromList executes POST /contacts/lists/{listId}/contacts/remove: Delete a contact from a list.
func (s *ContactsService) RemoveContactsFromList(ctx context.Context, listID int64, req ContactsRemoveContactsFromListParams) (ContactListChangeResult, *Response, error) {
	var zero ContactListChangeResult
	if listID <= 0 {
		return zero, nil, errors.New("brevo: listId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"contacts", "lists", strconv.FormatInt(listID, 10), "contacts", "remove"},
		body:         req,
	}
	var out ContactListChangeResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListSegments executes GET /contacts/segments: Get all the segments.
func (s *ContactsService) ListSegments(ctx context.Context, opts *ContactsListSegmentsOptions) (ContactsListSegmentsResult, *Response, error) {
	var zero ContactsListSegmentsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "segments"},
		query:        q,
	}
	var out ContactsListSegmentsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /contacts/{identifier}: Get a contact's details.
func (s *ContactsService) Get(ctx context.Context, id ContactIdentifier, opts *ContactsGetOptions) (Contact, *Response, error) {
	var zero Contact
	if err := id.validate(); err != nil {
		return zero, nil, err
	}
	q := opts.toQuery()
	if id.Type != "" && q.Get("identifierType") == "" {
		q.Set("identifierType", string(id.Type))
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", id.Value},
		query:        q,
	}
	var out Contact
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /contacts/{identifier}: Update a contact.
func (s *ContactsService) Update(ctx context.Context, id ContactIdentifier, req UpdateContactParams, opts *ContactsUpdateOptions) (*Response, error) {
	if err := id.validate(); err != nil {
		return nil, err
	}
	q := opts.toQuery()
	if id.Type != "" && q.Get("identifierType") == "" {
		q.Set("identifierType", string(id.Type))
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"contacts", id.Value},
		query:        q,
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /contacts/{identifier}: Delete a contact.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ContactsService) Delete(ctx context.Context, id ContactIdentifier, opts *ContactsDeleteOptions) (*Response, error) {
	if err := id.validate(); err != nil {
		return nil, err
	}
	q := opts.toQuery()
	if id.Type != "" && q.Get("identifierType") == "" {
		q.Set("identifierType", string(id.Type))
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"contacts", id.Value},
		query:        q,
	}
	return s.client.do(ctx, ro, nil)
}

// GetCampaignStats executes GET /contacts/{identifier}/campaignStats: Get email campaigns' statistics for a contact.
func (s *ContactsService) GetCampaignStats(ctx context.Context, id ContactIdentifier, opts *ContactsGetCampaignStatsOptions) (ContactsGetCampaignStatsResult, *Response, error) {
	var zero ContactsGetCampaignStatsResult
	if err := id.validate(); err != nil {
		return zero, nil, err
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", id.Value, "campaignStats"},
		query:        q,
	}
	var out ContactsGetCampaignStatsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// All returns an [iter.Seq2] iterator over all contacts matching opts using
// offset pagination.
func (s *ContactsService) All(ctx context.Context, opts *ContactsListOptions) iter.Seq2[ContactListContactItem, error] {
	var base ContactsListOptions
	if opts != nil {
		base = *opts
	}
	limit := int64(50)
	if base.Limit != nil && *base.Limit > 0 {
		limit = *base.Limit
	}
	startOffset := int64(0)
	if base.Offset != nil && *base.Offset > 0 {
		startOffset = *base.Offset
	}
	return paginateOffset(ctx, limit, startOffset, func(ctx context.Context, lim, off int64) ([]ContactListContactItem, int64, error) {
		cur := base
		cur.Limit = &lim
		cur.Offset = &off
		page, _, err := s.List(ctx, &cur)
		if err != nil {
			return nil, 0, err
		}
		return page.Contacts, page.Count, nil
	})
}
