package docker

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SwarmInfo inspects the Docker Swarm cluster state via GET /swarm.
func (c *Client) SwarmInfo(ctx context.Context) (SwarmInfo, error) {
	var info SwarmInfo
	if err := c.doJSON(ctx, http.MethodGet, "/swarm", nil, nil, &info); err != nil {
		return SwarmInfo{}, err
	}
	return info, nil
}

// ListNodes lists all nodes in the Docker Swarm cluster via GET /nodes.
func (c *Client) ListNodes(ctx context.Context, opts ListNodesOptions) ([]SwarmNode, error) {
	q := url.Values{}
	if encoded, err := encodeFilters(opts.Filters); err != nil {
		return nil, err
	} else if encoded != "" {
		q.Set("filters", encoded)
	}

	var nodes []SwarmNode
	if err := c.doJSON(ctx, http.MethodGet, "/nodes", q, nil, &nodes); err != nil {
		return nil, err
	}
	return nodes, nil
}

// ListServices lists Swarm services in the cluster via GET /services.
func (c *Client) ListServices(ctx context.Context, opts ListServicesOptions) ([]SwarmService, error) {
	q := url.Values{}
	if opts.Status {
		q.Set("status", "true")
	}
	if encoded, err := encodeFilters(opts.Filters); err != nil {
		return nil, err
	} else if encoded != "" {
		q.Set("filters", encoded)
	}

	var services []SwarmService
	if err := c.doJSON(ctx, http.MethodGet, "/services", q, nil, &services); err != nil {
		return nil, err
	}
	return services, nil
}

// InspectService inspects a single Swarm service via GET /services/{id}.
func (c *Client) InspectService(ctx context.Context, serviceID string) (SwarmService, error) {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return SwarmService{}, ErrEmptyID
	}

	var svc SwarmService
	path := "/services/" + url.PathEscape(serviceID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &svc); err != nil {
		return SwarmService{}, err
	}
	return svc, nil
}

// ScaleService updates the desired replica count of a replicated Swarm service.
// It inspects the current service to capture Version.Index and the full Spec,
// rejects Global mode services with [ErrGlobalService], mutates
// Spec.Mode.Replicated.Replicas, and submits POST /services/{id}/update?version={index}.
func (c *Client) ScaleService(ctx context.Context, serviceID string, replicas uint64) (ServiceUpdateResponse, error) {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return ServiceUpdateResponse{}, ErrEmptyID
	}

	// Read the raw service JSON as a generic map as well so every nested field
	// inside Spec (Placement, Resources, Secrets, Configs, etc.) is preserved lossless.
	path := "/services/" + url.PathEscape(serviceID)
	var rawSvc struct {
		ID      string         `json:"ID"`
		Version ObjectVersion  `json:"Version"`
		Spec    map[string]any `json:"Spec"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &rawSvc); err != nil {
		return ServiceUpdateResponse{}, err
	}

	if rawSvc.Spec == nil {
		rawSvc.Spec = make(map[string]any)
	}

	modeMap, _ := rawSvc.Spec["Mode"].(map[string]any)
	if modeMap == nil {
		modeMap = make(map[string]any)
	}
	if _, isGlobal := modeMap["Global"]; isGlobal {
		return ServiceUpdateResponse{}, ErrGlobalService
	}

	repMap, _ := modeMap["Replicated"].(map[string]any)
	if repMap == nil {
		repMap = make(map[string]any)
	}
	repMap["Replicas"] = replicas
	modeMap["Replicated"] = repMap
	rawSvc.Spec["Mode"] = modeMap

	q := url.Values{}
	q.Set("version", strconv.FormatUint(rawSvc.Version.Index, 10))

	updatePath := "/services/" + url.PathEscape(serviceID) + "/update"
	var out ServiceUpdateResponse
	if err := c.doJSON(ctx, http.MethodPost, updatePath, q, rawSvc.Spec, &out); err != nil {
		return ServiceUpdateResponse{}, err
	}
	return out, nil
}

// ServiceLogs fetches multiplexed logs from all tasks of a Swarm service
// via GET /services/{id}/logs and demultiplexes the 8-byte stream frames.
func (c *Client) ServiceLogs(ctx context.Context, serviceID string, opts LogOptions) ([]LogEntry, error) {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return nil, ErrEmptyID
	}
	path := "/services/" + url.PathEscape(serviceID) + "/logs"
	return c.fetchLogs(ctx, path, opts)
}

// ListTasks lists Swarm tasks filtered by stack, service, node, desired state,
// or custom labels via GET /tasks.
func (c *Client) ListTasks(ctx context.Context, filter TaskFilter) ([]SwarmTask, error) {
	filters := make(map[string][]string)

	if id := strings.TrimSpace(filter.ID); id != "" {
		filters["id"] = []string{id}
	}
	if name := strings.TrimSpace(filter.Name); name != "" {
		filters["name"] = []string{name}
	}
	if svc := strings.TrimSpace(filter.Service); svc != "" {
		filters["service"] = []string{svc}
	}
	if node := strings.TrimSpace(filter.Node); node != "" {
		filters["node"] = []string{node}
	}
	if state := strings.TrimSpace(filter.DesiredState); state != "" {
		filters["desired-state"] = []string{state}
	}

	var labelFilters []string
	if stack := strings.TrimSpace(filter.Stack); stack != "" {
		labelFilters = append(labelFilters, "com.docker.stack.namespace="+stack)
	}
	for k, v := range filter.Labels {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		if v == "" {
			labelFilters = append(labelFilters, key)
		} else {
			labelFilters = append(labelFilters, key+"="+v)
		}
	}
	if len(labelFilters) > 0 {
		filters["label"] = labelFilters
	}

	q := url.Values{}
	if encoded, err := encodeFilters(filters); err != nil {
		return nil, err
	} else if encoded != "" {
		q.Set("filters", encoded)
	}

	var tasks []SwarmTask
	if err := c.doJSON(ctx, http.MethodGet, "/tasks", q, nil, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}
