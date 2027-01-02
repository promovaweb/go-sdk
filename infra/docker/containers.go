package docker

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const maxSingleLogFrameSize = 64 * 1024 * 1024 // 64 MiB defensive frame cap

// ListContainers lists containers on the Docker host via GET /containers/json.
func (c *Client) ListContainers(ctx context.Context, opts ListContainersOptions) ([]ContainerSummary, error) {
	q := url.Values{}
	if opts.All {
		q.Set("all", "true")
	}
	if opts.Limit > 0 {
		q.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Size {
		q.Set("size", "true")
	}
	if encoded, err := encodeFilters(opts.Filters); err != nil {
		return nil, err
	} else if encoded != "" {
		q.Set("filters", encoded)
	}

	var list []ContainerSummary
	if err := c.doJSON(ctx, http.MethodGet, "/containers/json", q, nil, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// InspectContainer retrieves detailed configuration and state for a container
// via GET /containers/{id}/json.
func (c *Client) InspectContainer(ctx context.Context, id string) (ContainerDetail, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return ContainerDetail{}, ErrEmptyID
	}

	var detail ContainerDetail
	path := "/containers/" + url.PathEscape(id) + "/json"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &detail); err != nil {
		return ContainerDetail{}, err
	}
	return detail, nil
}

type createContainerPayload struct {
	ContainerConfig
	HostConfig       *HostConfig       `json:"HostConfig,omitempty"`
	NetworkingConfig *NetworkingConfig `json:"NetworkingConfig,omitempty"`
}

// CreateContainer creates a new container via POST /containers/create.
func (c *Client) CreateContainer(ctx context.Context, req CreateContainerRequest) (CreateContainerResponse, error) {
	q := url.Values{}
	if name := strings.TrimSpace(req.Name); name != "" {
		q.Set("name", name)
	}
	if platform := strings.TrimSpace(req.Platform); platform != "" {
		q.Set("platform", platform)
	}

	payload := createContainerPayload{
		ContainerConfig:  req.Config,
		HostConfig:       req.HostConfig,
		NetworkingConfig: req.NetworkingConfig,
	}

	var out CreateContainerResponse
	if err := c.doJSON(ctx, http.MethodPost, "/containers/create", q, payload, &out); err != nil {
		return CreateContainerResponse{}, err
	}
	return out, nil
}

// StartContainer starts a created or stopped container via POST /containers/{id}/start.
func (c *Client) StartContainer(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrEmptyID
	}
	path := "/containers/" + url.PathEscape(id) + "/start"
	return c.doJSON(ctx, http.MethodPost, path, nil, nil, nil)
}

// StopContainer stops a running container via POST /containers/{id}/stop.
func (c *Client) StopContainer(ctx context.Context, id string, opts StopContainerOptions) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrEmptyID
	}
	q := url.Values{}
	if opts.TimeoutSeconds != nil {
		q.Set("t", strconv.Itoa(*opts.TimeoutSeconds))
	}
	if sig := strings.TrimSpace(opts.Signal); sig != "" {
		q.Set("signal", sig)
	}
	path := "/containers/" + url.PathEscape(id) + "/stop"
	return c.doJSON(ctx, http.MethodPost, path, q, nil, nil)
}

// RestartContainer restarts a container via POST /containers/{id}/restart.
func (c *Client) RestartContainer(ctx context.Context, id string, opts StopContainerOptions) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrEmptyID
	}
	q := url.Values{}
	if opts.TimeoutSeconds != nil {
		q.Set("t", strconv.Itoa(*opts.TimeoutSeconds))
	}
	if sig := strings.TrimSpace(opts.Signal); sig != "" {
		q.Set("signal", sig)
	}
	path := "/containers/" + url.PathEscape(id) + "/restart"
	return c.doJSON(ctx, http.MethodPost, path, q, nil, nil)
}

// RemoveContainer deletes a container via DELETE /containers/{id}.
func (c *Client) RemoveContainer(ctx context.Context, id string, opts RemoveContainerOptions) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrEmptyID
	}
	q := url.Values{}
	if opts.Force {
		q.Set("force", "true")
	}
	if opts.RemoveVolumes {
		q.Set("v", "true")
	}
	if opts.RemoveLinks {
		q.Set("link", "true")
	}
	path := "/containers/" + url.PathEscape(id) + "/remove"
	// Standard Docker Engine endpoint is DELETE /containers/{id}
	path = "/containers/" + url.PathEscape(id)
	return c.doJSON(ctx, http.MethodDelete, path, q, nil, nil)
}

// ContainerLogs fetches container stdout/stderr logs via GET /containers/{id}/logs
// and demultiplexes Docker's 8-byte stream frames (unless opts.TTY is true).
func (c *Client) ContainerLogs(ctx context.Context, id string, opts LogOptions) ([]LogEntry, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrEmptyID
	}
	path := "/containers/" + url.PathEscape(id) + "/logs"
	return c.fetchLogs(ctx, path, opts)
}

func (c *Client) fetchLogs(ctx context.Context, path string, opts LogOptions) ([]LogEntry, error) {
	q := buildLogQuery(opts)
	resp, err := c.doRaw(ctx, http.MethodGet, path, q, nil, true)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if opts.TTY || strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "raw-stream") {
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("docker: read raw tty logs: %w", err)
		}
		if len(raw) == 0 {
			return nil, nil
		}
		return []LogEntry{{Stream: StreamStdout, Payload: raw}}, nil
	}

	return DemuxLogs(resp.Body)
}

func buildLogQuery(opts LogOptions) url.Values {
	q := url.Values{}
	showOut := opts.ShowStdout
	showErr := opts.ShowStderr
	if !showOut && !showErr {
		showOut = true
		showErr = true
	}
	if showOut {
		q.Set("stdout", "true")
	}
	if showErr {
		q.Set("stderr", "true")
	}
	if s := strings.TrimSpace(opts.Since); s != "" {
		q.Set("since", s)
	}
	if u := strings.TrimSpace(opts.Until); u != "" {
		q.Set("until", u)
	}
	if opts.Timestamps {
		q.Set("timestamps", "true")
	}
	if tail := strings.TrimSpace(opts.Tail); tail != "" {
		q.Set("tail", tail)
	} else {
		q.Set("tail", "all")
	}
	if opts.Details {
		q.Set("details", "true")
	}
	q.Set("follow", "false")
	return q
}

// DemuxLogs parses Docker Engine's 8-byte multiplexed log stream format:
//
//	header := [8]byte{streamType, 0, 0, 0, size1, size2, size3, size4}
//
// where streamType is 0 (stdin), 1 (stdout), 2 (stderr), or 3 (systemerr),
// bytes 1..3 are zero padding, and bytes 4..7 hold the big-endian uint32
// payload length in bytes.
func DemuxLogs(r io.Reader) ([]LogEntry, error) {
	if r == nil {
		return nil, nil
	}

	var entries []LogEntry
	var header [8]byte

	for {
		_, err := io.ReadFull(r, header[:])
		if errors.Is(err, io.EOF) {
			return entries, nil
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, fmt.Errorf("docker: truncated 8-byte log frame header: %w", err)
		}
		if err != nil {
			return nil, fmt.Errorf("docker: read log frame header: %w", err)
		}

		streamType := StreamType(header[0])
		if header[1] != 0 || header[2] != 0 || header[3] != 0 || streamType > StreamSystemErr {
			return nil, fmt.Errorf(
				"docker: invalid multiplexed log frame header [%d %d %d %d]",
				header[0], header[1], header[2], header[3],
			)
		}

		frameSize := binary.BigEndian.Uint32(header[4:8])
		if frameSize > maxSingleLogFrameSize {
			return nil, fmt.Errorf("docker: log frame size %d exceeds limit %d", frameSize, maxSingleLogFrameSize)
		}

		payload := make([]byte, frameSize)
		if frameSize > 0 {
			if _, err := io.ReadFull(r, payload); err != nil {
				return nil, fmt.Errorf("docker: truncated log frame payload (expected %d bytes): %w", frameSize, err)
			}
		}

		entries = append(entries, LogEntry{
			Stream:  streamType,
			Payload: payload,
		})
	}
}
