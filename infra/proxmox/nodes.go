package proxmox

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ClusterStatus queries cluster membership and quorum status via GET /cluster/status.
func (c *Client) ClusterStatus(ctx context.Context) ([]ClusterStatusEntry, error) {
	var entries []ClusterStatusEntry
	if err := c.doJSON(ctx, http.MethodGet, "/cluster/status", nil, nil, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// ListNodes returns all nodes in the Proxmox cluster via GET /nodes.
func (c *Client) ListNodes(ctx context.Context) ([]NodeSummary, error) {
	var nodes []NodeSummary
	if err := c.doJSON(ctx, http.MethodGet, "/nodes", nil, nil, &nodes); err != nil {
		return nil, err
	}
	return nodes, nil
}

// NodeStatus inspects detailed CPU, memory, rootfs, and kernel metrics for node via GET /nodes/{node}/status.
func (c *Client) NodeStatus(ctx context.Context, node string) (*NodeStatus, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	var st NodeStatus
	path := "/nodes/" + url.PathEscape(node) + "/status"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// ListTasks lists recent or active background tasks on node via GET /nodes/{node}/tasks.
func (c *Client) ListTasks(ctx context.Context, node string, opts *TaskListOptions) ([]TaskSummary, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	var query url.Values
	if opts != nil {
		query = make(url.Values)
		if opts.Start > 0 {
			query.Set("start", strconv.Itoa(opts.Start))
		}
		if opts.Limit > 0 {
			query.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.VMID > 0 {
			query.Set("vmid", strconv.Itoa(opts.VMID))
		}
		if opts.ErrorsOnly {
			query.Set("errors", "1")
		}
		if opts.Source != "" {
			query.Set("source", opts.Source)
		}
		if opts.TypeFilter != "" {
			query.Set("typefilter", opts.TypeFilter)
		}
		if opts.Status != "" {
			query.Set("statusfilter", opts.Status)
		}
	}

	var tasks []TaskSummary
	path := "/nodes/" + url.PathEscape(node) + "/tasks"
	if err := c.doJSON(ctx, http.MethodGet, path, query, nil, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// GetTaskStatus retrieves the current state of a UPID background task via GET /nodes/{node}/tasks/{upid}/status.
func (c *Client) GetTaskStatus(ctx context.Context, node, upid string) (*TaskStatus, error) {
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	if err := validateUPID(upid); err != nil {
		return nil, err
	}
	var st TaskStatus
	path := "/nodes/" + url.PathEscape(node) + "/tasks/" + url.PathEscape(upid) + "/status"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// WaitTask polls [Client.GetTaskStatus] until the Proxmox task reaches `status == "stopped"`
// or ctx is cancelled. If the task stops with `exitstatus == "OK"`, the final [*TaskStatus]
// is returned with a nil error; otherwise a [*TaskError] wrapping [ErrTaskFailed] is returned.
func (c *Client) WaitTask(ctx context.Context, node, upid string) (*TaskStatus, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := validateSegment("node", node); err != nil {
		return nil, err
	}
	if err := validateUPID(upid); err != nil {
		return nil, err
	}

	ticker := time.NewTicker(c.pollInterval)
	defer ticker.Stop()

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		st, err := c.GetTaskStatus(ctx, node, upid)
		if err != nil {
			return nil, err
		}
		if st.Status == "stopped" {
			if st.ExitStatus == "OK" {
				return st, nil
			}
			return st, &TaskError{
				Node:       node,
				UPID:       upid,
				ExitStatus: st.ExitStatus,
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}
