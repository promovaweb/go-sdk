package mcptest

import (
	"context"
	"maps"
	"sort"
	"strings"
	"sync"
	"testing"
)

// CatalogEntry describes one SDK operation and either the MCP group and tool
// exposing it or the reason it is intentionally excluded.
type CatalogEntry struct {
	// Operation is the unique SDK operation identifier (for example, "Payments.Create").
	Operation string
	// Group is the MCP tool group exposing this operation (must be empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (must be empty when excluded).
	Tool string
	// ExcludedReason explains why this operation is intentionally excluded (must be empty when exposed).
	ExcludedReason string
}

// RouteProbe defines how AssertCatalogContract calls an exposed MCP tool and
// which HTTP method and path substring it expects on the fake upstream server.
type RouteProbe struct {
	// Arguments are passed to Harness.CallTool.
	Arguments map[string]any
	// Method is the expected HTTP method (for example, "GET", "POST", "DELETE").
	Method string
	// PathContains is a substring expected in the recorded HTTP request path.
	PathContains string
	// Confirmed indicates the tool uses the two-step preview + confirm_token flow.
	Confirmed bool
}

// RecordedRequest captures one HTTP method and path seen by a fake upstream server.
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the HTTP request URL path.
	Path string
}

// RequestRecorder is a concurrency-safe recorder of HTTP requests for catalog
// route contract tests.
type RequestRecorder struct {
	// mu guards requests.
	mu sync.Mutex
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
}

// Record appends one HTTP request to the recorder.
func (r *RequestRecorder) Record(method, path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, RecordedRequest{Method: method, Path: path})
}

// Reset clears all recorded requests.
func (r *RequestRecorder) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = nil
}

// Requests returns a copy of the recorded requests.
func (r *RequestRecorder) Requests() []RecordedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]RecordedRequest, len(r.requests))
	copy(out, r.requests)
	return out
}

// CatalogConfig configures AssertCatalogContract.
type CatalogConfig struct {
	// Discovered lists all SDK operation identifiers discovered via reflection or OpenAPI.
	Discovered []string
	// Catalog lists all declared CatalogEntry mappings.
	Catalog []CatalogEntry
	// Probes maps each exposed Operation to its RouteProbe.
	Probes map[string]RouteProbe
	// ExemptOperations maps exposed operations intentionally exempt from live route probing to a non-empty reason.
	ExemptOperations map[string]string
	// ResetRequests clears recorded upstream requests before each probe.
	ResetRequests func()
	// RecordedRequests returns upstream requests recorded during the last probe.
	RecordedRequests func() []RecordedRequest
}

// previewTokenResponse decodes the confirm_token returned by a fallback preview step.
type previewTokenResponse struct {
	// ConfirmToken is the single-use confirmation token to replay.
	ConfirmToken string `json:"confirm_token"`
}

// AssertCatalogContract verifies that an SDK MCP module's operation catalog is
// complete and truthful:
//  1. Every discovered SDK operation appears in Catalog with no duplicates or unknown entries.
//  2. Every excluded entry has a non-empty ExcludedReason and empty Group and Tool.
//  3. Every exposed entry has non-empty Group and Tool, and Tool is registered in h.ListTools.
//  4. Unless listed in ExemptOperations with a non-empty reason, calling Tool
//     (automatically replaying confirm_token when Confirmed is true) hits the
//     expected HTTP method and path on the fake upstream server.
func AssertCatalogContract(ctx context.Context, t testing.TB, h *Harness, cfg CatalogConfig) {
	t.Helper()

	discovered := make(map[string]struct{}, len(cfg.Discovered))
	for _, op := range cfg.Discovered {
		discovered[op] = struct{}{}
	}

	seen := make(map[string]CatalogEntry, len(cfg.Catalog))
	for _, entry := range cfg.Catalog {
		if strings.TrimSpace(entry.Operation) == "" {
			t.Errorf("mcptest: catalog entry has empty Operation")
			continue
		}
		if _, dup := seen[entry.Operation]; dup {
			t.Errorf("mcptest: duplicate catalog entry %q", entry.Operation)
			continue
		}
		seen[entry.Operation] = entry

		if strings.TrimSpace(entry.ExcludedReason) != "" {
			if entry.Group != "" || entry.Tool != "" {
				t.Errorf("mcptest: excluded operation %q must not set Group or Tool", entry.Operation)
			}
			continue
		}
		if strings.TrimSpace(entry.Group) == "" || strings.TrimSpace(entry.Tool) == "" {
			t.Errorf("mcptest: exposed operation %q must set both Group and Tool (or ExcludedReason)", entry.Operation)
		}
	}

	discSorted := make([]string, 0, len(discovered))
	for op := range discovered {
		discSorted = append(discSorted, op)
	}
	sort.Strings(discSorted)
	for _, op := range discSorted {
		if _, ok := seen[op]; !ok {
			t.Errorf("mcptest: discovered SDK operation missing from Catalog: %q", op)
		}
	}

	seenSorted := make([]string, 0, len(seen))
	for op := range seen {
		seenSorted = append(seenSorted, op)
	}
	sort.Strings(seenSorted)
	for _, op := range seenSorted {
		if _, ok := discovered[op]; !ok {
			t.Errorf("mcptest: Catalog contains unknown SDK operation: %q", op)
		}
	}

	listed, err := h.ListTools(ctx)
	if err != nil {
		t.Errorf("mcptest: ListTools failed: %v", err)
		return
	}
	toolExists := make(map[string]bool, len(listed))
	for _, tl := range listed {
		toolExists[tl.Name] = true
	}

	for _, op := range seenSorted {
		entry := seen[op]
		if strings.TrimSpace(entry.ExcludedReason) != "" {
			continue
		}
		if !toolExists[entry.Tool] {
			t.Errorf("mcptest: catalog tool %q for %q is not registered on server", entry.Tool, op)
			continue
		}
		if reason, exempt := cfg.ExemptOperations[op]; exempt {
			if strings.TrimSpace(reason) == "" {
				t.Errorf("mcptest: exempt operation %q must declare a non-empty reason", op)
			}
			continue
		}
		probe, ok := cfg.Probes[op]
		if !ok {
			t.Errorf("mcptest: missing RouteProbe for exposed operation %q (tool %q)", op, entry.Tool)
			continue
		}

		if cfg.ResetRequests != nil {
			cfg.ResetRequests()
		}
		args := make(map[string]any, len(probe.Arguments)+1)
		maps.Copy(args, probe.Arguments)

		res, callErr := h.CallTool(ctx, entry.Tool, args)
		if callErr != nil {
			t.Errorf("mcptest: %s (%s): CallTool failed: %v", op, entry.Tool, callErr)
			continue
		}
		if probe.Confirmed {
			var tok previewTokenResponse
			if decErr := DecodeJSONResult(res, &tok); decErr != nil || tok.ConfirmToken == "" {
				t.Errorf("mcptest: %s (%s): expected confirm_token from preview step", op, entry.Tool)
				continue
			}
			if cfg.ResetRequests != nil {
				cfg.ResetRequests()
			}
			args["confirm_token"] = tok.ConfirmToken
			res, callErr = h.CallTool(ctx, entry.Tool, args)
			if callErr != nil {
				t.Errorf("mcptest: %s (%s): confirmed CallTool failed: %v", op, entry.Tool, callErr)
				continue
			}
		}
		if res.IsError {
			t.Errorf("mcptest: %s (%s): tool returned error result", op, entry.Tool)
			continue
		}
		if cfg.RecordedRequests != nil {
			recorded := cfg.RecordedRequests()
			matched := false
			for _, req := range recorded {
				if req.Method == probe.Method && strings.Contains(req.Path, probe.PathContains) {
					matched = true
					break
				}
			}
			if !matched {
				t.Errorf("mcptest: %s (%s): expected HTTP %s containing %q, recorded %v", op, entry.Tool, probe.Method, probe.PathContains, recorded)
			}
		}
	}
}
