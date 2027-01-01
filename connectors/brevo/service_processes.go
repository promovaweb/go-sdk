package brevo

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ProcessesService provides operations for Brevo asynchronous background processes.
type ProcessesService struct {
	// client is the parent Brevo API client.
	client *Client
}

// ProcessesListOptions holds optional query parameters for [ProcessesService.List].
type ProcessesListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *ProcessesListOptions) toQuery() url.Values {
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

// List executes GET /processes: Get background processes.
func (s *ProcessesService) List(ctx context.Context, opts *ProcessesListOptions) (ProcessList, *Response, error) {
	var zero ProcessList
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"processes"},
		query:        q,
	}
	var out ProcessList
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /processes/{processId}: Get process details.
func (s *ProcessesService) Get(ctx context.Context, processID int64) (Process, *Response, error) {
	var zero Process
	if processID <= 0 {
		return zero, nil, errors.New("brevo: processId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"processes", strconv.FormatInt(processID, 10)},
	}
	var out Process
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// defaultProcessPollInterval is the default polling interval used by
// [ProcessesService.Wait].
const defaultProcessPollInterval = 2 * time.Second

// waitConfig holds polling options for [ProcessesService.Wait].
type waitConfig struct {
	// interval is the delay between status polls.
	interval time.Duration
}

// WaitOption configures [ProcessesService.Wait].
type WaitOption func(*waitConfig)

// WithPollInterval sets the polling interval between process status checks.
// Non-positive values keep the default interval.
func WithPollInterval(d time.Duration) WaitOption {
	return func(c *waitConfig) {
		if d > 0 {
			c.interval = d
		}
	}
}

// Wait polls GET /processes/{processId} until the process reaches a terminal
// state ("completed", "failed", or "cancelled") or ctx is canceled. When the
// process ends in "failed" or "cancelled", Wait returns the last process
// snapshot and an error wrapping [ErrProcessFailed].
func (s *ProcessesService) Wait(ctx context.Context, processID int64, opts ...WaitOption) (Process, error) {
	cfg := waitConfig{interval: defaultProcessPollInterval}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	for {
		proc, _, err := s.Get(ctx, processID)
		if err != nil {
			return proc, err
		}
		switch proc.Status {
		case "completed":
			return proc, nil
		case "failed", "cancelled":
			return proc, fmt.Errorf("%w: process %d ended with status %q", ErrProcessFailed, processID, proc.Status)
		}
		if err := waitRetry(ctx, cfg.interval); err != nil {
			return proc, err
		}
	}
}

// All returns an [iter.Seq2] iterator over all background processes using
// offset pagination.
func (s *ProcessesService) All(ctx context.Context, limit int64) iter.Seq2[Process, error] {
	if limit <= 0 {
		limit = 50
	}
	return paginateOffset(ctx, limit, 0, func(ctx context.Context, lim, off int64) ([]Process, int64, error) {
		page, _, err := s.List(ctx, &ProcessesListOptions{Limit: &lim, Offset: &off})
		if err != nil {
			return nil, 0, err
		}
		return page.Processes, page.Count, nil
	})
}
