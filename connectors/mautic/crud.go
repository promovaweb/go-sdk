package mautic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// entityCRUD implements the 10 standard Mautic REST API v1 entity routes
// (List, Get, Create, BatchCreate, Replace/PUT, Update/PATCH, BatchReplace/PUT,
// BatchUpdate/PATCH, Delete, BatchDelete) plus the All iterator for any
// strongly typed service.
type entityCRUD[T, In any] struct {
	// client is the owning HTTP client.
	client *Client
	// basePath is the path prefix for this entity (e.g. ["api", "contacts"]).
	basePath []string
	// singularKey is the JSON envelope key for single-entity responses.
	singularKey string
	// pluralKey is the JSON envelope key for list and batch responses.
	pluralKey string
	// codec decodes the typed single, page, and batch envelopes for T.
	codec envelopeCodec[T]
}

// formatEntityID validates a positive integer entity ID and formats it as a
// path segment.
func formatEntityID(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("mautic: id must be positive, got %d", id)
	}
	return strconv.Itoa(id), nil
}

// joinPath appends extra segments to a copy of base.
func joinPath(base []string, extra ...string) []string {
	out := make([]string, 0, len(base)+len(extra))
	out = append(out, base...)
	out = append(out, extra...)
	return out
}

// list fetches a single offset-paginated page from GET /{basePath}.
func (e entityCRUD[T, In]) list(ctx context.Context, opts ListOptions) (Page[T], *Response, error) {
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: e.basePath,
		query:        opts.toQuery(),
	}, &raw)
	if err != nil {
		return Page[T]{}, resp, err
	}
	page, err := e.codec.page(raw)
	if err != nil {
		return Page[T]{}, resp, fmt.Errorf("mautic: decode %s list: %w", e.pluralKey, err)
	}
	return page, resp, nil
}

// all returns an iterator over all pages from GET /{basePath}.
func (e entityCRUD[T, In]) all(ctx context.Context, opts ListOptions) iter.Seq2[T, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[T], error) {
		page, _, err := e.list(ctx, lo)
		return page, err
	})
}

// get fetches a single entity from GET /{basePath}/{id}.
func (e entityCRUD[T, In]) get(ctx context.Context, id int, query url.Values) (T, *Response, error) {
	var zero T
	idStr, err := formatEntityID(id)
	if err != nil {
		return zero, nil, err
	}
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: joinPath(e.basePath, idStr),
		query:        query,
	}, &raw)
	if err != nil {
		return zero, resp, err
	}
	return decodeSingleWithCodec(raw, e.singularKey, e.codec.single, resp, false)
}

// create sends POST /{basePath}/new.
func (e entityCRUD[T, In]) create(ctx context.Context, in In) (T, *Response, error) {
	var zero T
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: joinPath(e.basePath, "new"),
		body:         in,
	}, &raw)
	if err != nil {
		return zero, resp, err
	}
	return decodeSingleWithCodec(raw, e.singularKey, e.codec.single, resp, true)
}

// batchCreate sends POST /{basePath}/batch/new.
func (e entityCRUD[T, In]) batchCreate(ctx context.Context, items []In) (BatchResult[T], *Response, error) {
	if len(items) == 0 {
		return BatchResult[T]{}, nil, errors.New("mautic: batch items must not be empty")
	}
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: joinPath(e.basePath, "batch", "new"),
		body:         items,
	}, &raw)
	if err != nil {
		return BatchResult[T]{}, resp, err
	}
	return decodeBatchWithCodec(raw, e.pluralKey, e.codec.batch, resp)
}

// replace sends PUT /{basePath}/{id}/edit.
func (e entityCRUD[T, In]) replace(ctx context.Context, id int, in In) (T, *Response, error) {
	var zero T
	idStr, err := formatEntityID(id)
	if err != nil {
		return zero, nil, err
	}
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: joinPath(e.basePath, idStr, "edit"),
		body:         in,
	}, &raw)
	if err != nil {
		return zero, resp, err
	}
	return decodeSingleWithCodec(raw, e.singularKey, e.codec.single, resp, true)
}

// update sends PATCH /{basePath}/{id}/edit.
func (e entityCRUD[T, In]) update(ctx context.Context, id int, in In) (T, *Response, error) {
	var zero T
	idStr, err := formatEntityID(id)
	if err != nil {
		return zero, nil, err
	}
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: joinPath(e.basePath, idStr, "edit"),
		body:         in,
	}, &raw)
	if err != nil {
		return zero, resp, err
	}
	return decodeSingleWithCodec(raw, e.singularKey, e.codec.single, resp, true)
}

// batchReplace sends PUT /{basePath}/batch/edit.
func (e entityCRUD[T, In]) batchReplace(ctx context.Context, items []In) (BatchResult[T], *Response, error) {
	if len(items) == 0 {
		return BatchResult[T]{}, nil, errors.New("mautic: batch items must not be empty")
	}
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: joinPath(e.basePath, "batch", "edit"),
		body:         items,
	}, &raw)
	if err != nil {
		return BatchResult[T]{}, resp, err
	}
	return decodeBatchWithCodec(raw, e.pluralKey, e.codec.batch, resp)
}

// batchUpdate sends PATCH /{basePath}/batch/edit.
func (e entityCRUD[T, In]) batchUpdate(ctx context.Context, items []In) (BatchResult[T], *Response, error) {
	if len(items) == 0 {
		return BatchResult[T]{}, nil, errors.New("mautic: batch items must not be empty")
	}
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: joinPath(e.basePath, "batch", "edit"),
		body:         items,
	}, &raw)
	if err != nil {
		return BatchResult[T]{}, resp, err
	}
	return decodeBatchWithCodec(raw, e.pluralKey, e.codec.batch, resp)
}

// delete sends DELETE /{basePath}/{id}/delete.
func (e entityCRUD[T, In]) delete(ctx context.Context, id int) (T, *Response, error) {
	var zero T
	idStr, err := formatEntityID(id)
	if err != nil {
		return zero, nil, err
	}
	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: joinPath(e.basePath, idStr, "delete"),
	}, &raw)
	if err != nil {
		return zero, resp, err
	}
	return decodeSingleWithCodec(raw, e.singularKey, e.codec.single, resp, true)
}

// batchDelete sends DELETE /{basePath}/batch/delete?ids=1,2,3.
func (e entityCRUD[T, In]) batchDelete(ctx context.Context, ids []int) (BatchResult[T], *Response, error) {
	if len(ids) == 0 {
		return BatchResult[T]{}, nil, errors.New("mautic: batch ids must not be empty")
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		s, err := formatEntityID(id)
		if err != nil {
			return BatchResult[T]{}, nil, err
		}
		parts[i] = s
	}
	q := url.Values{}
	q.Set("ids", strings.Join(parts, ","))

	var raw json.RawMessage
	resp, err := e.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: joinPath(e.basePath, "batch", "delete"),
		query:        q,
	}, &raw)
	if err != nil {
		return BatchResult[T]{}, resp, err
	}
	return decodeBatchWithCodec(raw, e.pluralKey, e.codec.batch, resp)
}

// decodeSingleWithCodec decodes a typed single-entity envelope using parseFn.
// Missing keys or JSON decode failures on writes wrap the error in
// [*AcceptedWriteError].
func decodeSingleWithCodec[T any](
	raw json.RawMessage,
	singularKey string,
	parseFn func([]byte) (*T, error),
	resp *Response,
	writeLike bool,
) (T, *Response, error) {
	var zero T
	item, err := parseFn(raw)
	if err != nil {
		decErr := fmt.Errorf("mautic: decode %s: %w", singularKey, err)
		if writeLike {
			return zero, resp, &AcceptedWriteError{StatusCode: resp.StatusCode, RequestID: resp.RequestID, Err: decErr}
		}
		return zero, resp, decErr
	}
	if item == nil {
		missErr := fmt.Errorf("mautic: response missing %q envelope key", singularKey)
		if writeLike {
			return zero, resp, &AcceptedWriteError{StatusCode: resp.StatusCode, RequestID: resp.RequestID, Err: missErr}
		}
		return zero, resp, missErr
	}
	return *item, resp, nil
}

// decodeBatchWithCodec decodes a typed batch envelope using parseFn,
// preserving partial success and per-item errors.
func decodeBatchWithCodec[T any](
	raw json.RawMessage,
	pluralKey string,
	parseFn func([]byte) (ListMap[T], batchMeta, error),
	resp *Response,
) (BatchResult[T], *Response, error) {
	var res BatchResult[T]
	items, meta, err := parseFn(raw)
	if err != nil {
		return res, resp, &AcceptedWriteError{
			StatusCode: resp.StatusCode,
			RequestID:  resp.RequestID,
			Err:        fmt.Errorf("mautic: decode batch %s: %w", pluralKey, err),
		}
	}
	res.Items = []T(items)
	if len(meta.StatusCodes) > 0 {
		res.StatusCodes = make([]int, len(meta.StatusCodes))
		for i, c := range meta.StatusCodes {
			res.StatusCodes[i] = int(c)
		}
	}
	if len(meta.Errors) > 0 {
		res.Errors = parseBatchErrors(meta.Errors, res.StatusCodes, resp)
	}
	return res, resp, nil
}

// decodeEntityPage decodes a Mautic list envelope {"total": ..., "<pluralKey>": ...}
// for custom relation endpoints.
func decodeEntityPage[T any](raw map[string]json.RawMessage, pluralKey string, resp *Response) (Page[T], *Response, error) {
	var total FlexInt
	if tRaw, ok := raw["total"]; ok {
		if err := json.Unmarshal(tRaw, &total); err != nil {
			return Page[T]{}, resp, fmt.Errorf("mautic: decode list total: %w", err)
		}
	}
	var items ListMap[T]
	if iRaw, ok := raw[pluralKey]; ok {
		if err := json.Unmarshal(iRaw, &items); err != nil {
			return Page[T]{}, resp, fmt.Errorf("mautic: decode %s list: %w", pluralKey, err)
		}
	}
	return Page[T]{
		Total: int(total),
		Items: []T(items),
	}, resp, nil
}

// decodeSingleEntity extracts and decodes the entity under singularKey from a
// Mautic envelope for custom endpoints.
func decodeSingleEntity[T any](raw map[string]json.RawMessage, singularKey string, resp *Response, writeLike bool) (T, *Response, error) {
	var item T
	eRaw, ok := raw[singularKey]
	if !ok {
		err := fmt.Errorf("mautic: response missing %q envelope key", singularKey)
		if writeLike {
			return item, resp, &AcceptedWriteError{StatusCode: resp.StatusCode, RequestID: resp.RequestID, Err: err}
		}
		return item, resp, err
	}
	if err := json.Unmarshal(eRaw, &item); err != nil {
		decErr := fmt.Errorf("mautic: decode %s: %w", singularKey, err)
		if writeLike {
			return item, resp, &AcceptedWriteError{StatusCode: resp.StatusCode, RequestID: resp.RequestID, Err: decErr}
		}
		return item, resp, decErr
	}
	return item, resp, nil
}

// parseBatchErrors decodes Mautic batch per-item errors from either a JSON
// array (indexed by position) or a JSON object keyed by numeric item index.
func parseBatchErrors(raw json.RawMessage, statusCodes []int, resp *Response) []BatchItemError {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var out []BatchItemError
	switch trimmed[0] {
	case '[':
		var elems []json.RawMessage
		if json.Unmarshal(trimmed, &elems) != nil {
			return nil
		}
		for idx, elem := range elems {
			if itemErr := decodeBatchItemError(idx, elem, statusCodes, resp); itemErr != nil {
				out = append(out, *itemErr)
			}
		}
	case '{':
		var obj map[string]json.RawMessage
		if json.Unmarshal(trimmed, &obj) != nil {
			return nil
		}
		keys := sortObjectKeys(obj)
		for _, k := range keys {
			idx, err := strconv.Atoi(k)
			if err != nil {
				continue
			}
			if itemErr := decodeBatchItemError(idx, obj[k], statusCodes, resp); itemErr != nil {
				out = append(out, *itemErr)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	return out
}

// decodeBatchItemError parses a single batch error entry at index idx.
func decodeBatchItemError(idx int, elem json.RawMessage, statusCodes []int, resp *Response) *BatchItemError {
	trimmed := bytes.TrimSpace(elem)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("[]")) || bytes.Equal(trimmed, []byte("{}")) {
		return nil
	}
	status := 0
	if idx >= 0 && idx < len(statusCodes) {
		status = statusCodes[idx]
	}
	apiErr := parseAPIError(status, resp.Header, trimmed, resp.RequestID, respTimeZero)
	return &BatchItemError{
		Index:      idx,
		StatusCode: status,
		Error:      apiErr,
	}
}
