package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// CommunityPackagesService provides operations for listing, installing,
// updating, and uninstalling n8n community node packages.
type CommunityPackagesService struct {
	// client is the owning SDK client.
	client *Client
}

// CommunityPackageNode describes a node provided by an installed
// [CommunityPackage].
type CommunityPackageNode struct {
	// Name is the node display name.
	Name string `json:"name"`
	// Type is the node type identifier.
	Type string `json:"type"`
	// LatestVersion is the latest version number of the node.
	LatestVersion float64 `json:"latestVersion"`
}

// CommunityPackageNodeRestriction describes a policy restriction affecting a
// node type in a newly installed community package.
type CommunityPackageNodeRestriction struct {
	// Type is the restricted node type identifier.
	Type string `json:"type"`
	// BlockedOn indicates where the node is blocked ("instance" or "projects").
	BlockedOn string `json:"blockedOn"`
	// OptInAvailable reports whether an opt-in override is available.
	OptInAvailable bool `json:"optInAvailable"`
}

// CommunityPackagePolicyRestrictions holds policy restrictions reported when
// installing a community package.
type CommunityPackagePolicyRestrictions struct {
	// NodeTypes lists restricted node types in the package.
	NodeTypes []CommunityPackageNodeRestriction `json:"nodeTypes,omitempty"`
}

// CommunityPackage represents an installed n8n community node package.
type CommunityPackage struct {
	// PackageName is the npm package name.
	PackageName string `json:"packageName"`
	// InstalledVersion is the currently installed semver version.
	InstalledVersion string `json:"installedVersion"`
	// AuthorName is the package author's name.
	AuthorName string `json:"authorName,omitempty"`
	// AuthorEmail is the package author's email address.
	AuthorEmail string `json:"authorEmail,omitempty"`
	// FailedLoading reports whether the package failed to load.
	FailedLoading bool `json:"failedLoading,omitempty"`
	// InstalledNodes lists the nodes provided by the package.
	InstalledNodes []CommunityPackageNode `json:"installedNodes,omitempty"`
	// UpdateAvailable holds the newer version string when an update exists.
	UpdateAvailable string `json:"updateAvailable,omitempty"`
	// PolicyRestrictions holds any governance policy restrictions on install.
	PolicyRestrictions *CommunityPackagePolicyRestrictions `json:"policyRestrictions,omitempty"`
	// CreatedAt is the installation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [CommunityPackage] and preserves unknown fields in Extra.
func (p *CommunityPackage) UnmarshalJSON(data []byte) error {
	type alias CommunityPackage
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [CommunityPackage] including any unknown fields preserved in Extra.
func (p CommunityPackage) MarshalJSON() ([]byte, error) {
	type alias CommunityPackage
	return marshalWithExtra(alias(p), p.Extra)
}

// CommunityPackageInstallRequest holds parameters for
// [CommunityPackagesService.Install].
type CommunityPackageInstallRequest struct {
	// Name is the npm package name to install.
	Name string `json:"name"`
	// Version is the optional semver version to install.
	Version string `json:"version,omitempty"`
}

// CommunityPackageUpdateRequest holds parameters for
// [CommunityPackagesService.Update].
type CommunityPackageUpdateRequest struct {
	// Version is the target semver version to update to.
	Version string `json:"version,omitempty"`
}

// List returns all installed community packages.
func (s *CommunityPackagesService) List(ctx context.Context) ([]CommunityPackage, *Response, error) {
	var out []CommunityPackage
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"community-packages"}, nil, nil, &out)
	return out, resp, err
}

// Install installs a community node package on the n8n instance.
func (s *CommunityPackagesService) Install(ctx context.Context, in CommunityPackageInstallRequest, opts ...CallOption) (*CommunityPackage, *Response, error) {
	var out CommunityPackage
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"community-packages"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update updates an installed community node package by name.
func (s *CommunityPackagesService) Update(ctx context.Context, name string, in *CommunityPackageUpdateRequest, opts ...CallOption) (*CommunityPackage, *Response, error) {
	var body any
	if in != nil {
		body = *in
	}
	var out CommunityPackage
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"community-packages", name}, nil, body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Uninstall removes an installed community node package by name. This operation
// deletes installed code and is never retried automatically unless
// [WithIdempotencyKey] is supplied.
func (s *CommunityPackagesService) Uninstall(ctx context.Context, name string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"community-packages", name}, nil, nil, nil, opts...)
}
