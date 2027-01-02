package docker

import (
	"context"
	"net/http"
	"net/url"
)

// ListImages lists container images stored on the Docker host via GET /images/json.
func (c *Client) ListImages(ctx context.Context, opts ListImagesOptions) ([]ImageSummary, error) {
	q := url.Values{}
	if opts.All {
		q.Set("all", "true")
	}
	if opts.Digests {
		q.Set("digests", "true")
	}
	if encoded, err := encodeFilters(opts.Filters); err != nil {
		return nil, err
	} else if encoded != "" {
		q.Set("filters", encoded)
	}

	var images []ImageSummary
	if err := c.doJSON(ctx, http.MethodGet, "/images/json", q, nil, &images); err != nil {
		return nil, err
	}
	return images, nil
}

// ListNetworks lists Docker networks on the host or Swarm cluster via GET /networks.
func (c *Client) ListNetworks(ctx context.Context, opts ListNetworksOptions) ([]NetworkSummary, error) {
	q := url.Values{}
	if encoded, err := encodeFilters(opts.Filters); err != nil {
		return nil, err
	} else if encoded != "" {
		q.Set("filters", encoded)
	}

	var networks []NetworkSummary
	if err := c.doJSON(ctx, http.MethodGet, "/networks", q, nil, &networks); err != nil {
		return nil, err
	}
	return networks, nil
}

// ListVolumes lists Docker volumes on the host via GET /volumes.
func (c *Client) ListVolumes(ctx context.Context, opts ListVolumesOptions) (VolumeListResponse, error) {
	q := url.Values{}
	if encoded, err := encodeFilters(opts.Filters); err != nil {
		return VolumeListResponse{}, err
	} else if encoded != "" {
		q.Set("filters", encoded)
	}

	var out VolumeListResponse
	if err := c.doJSON(ctx, http.MethodGet, "/volumes", q, nil, &out); err != nil {
		return VolumeListResponse{}, err
	}
	return out, nil
}
