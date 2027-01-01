package hubspot

import (
	"fmt"
	"strings"
)

// APIVersions configures the API version token placed in request paths for each
// HubSpot domain. Empty fields use the stable defaults chosen for v0.1.0
// (v3 for CRM objects, pipelines, owners, properties, files, and webhooks;
// v4 for CRM associations; v1 for OAuth).
//
// HubSpot is migrating numeric versions ("v3", "v4") to date-based versions
// such as "2026-03", where the version segment moves after the resource name
// (for example, "/crm/v3/objects/contacts" vs "/crm/objects/2026-03/contacts").
// Path assembly is centralized so callers can opt into a date-based version via
// [WithAPIVersions] without changing any Go method signature.
type APIVersions struct {
	// Objects selects the version for CRM Objects endpoints (default "v3").
	Objects string
	// Associations selects the version for CRM Associations endpoints (default "v4").
	Associations string
	// Pipelines selects the version for CRM Pipelines endpoints (default "v3").
	Pipelines string
	// Owners selects the version for CRM Owners endpoints (default "v3").
	Owners string
	// Properties selects the version for CRM Properties endpoints (default "v3").
	Properties string
	// Files selects the version for Files endpoints (default "v3").
	Files string
	// OAuth selects the version for OAuth endpoints (default "v1").
	OAuth string
	// Webhooks selects the version for Webhooks endpoints (default "v3").
	Webhooks string
}

// DefaultAPIVersions returns the stable HubSpot API versions used by default.
func DefaultAPIVersions() APIVersions {
	return APIVersions{
		Objects:      "v3",
		Associations: "v4",
		Pipelines:    "v3",
		Owners:       "v3",
		Properties:   "v3",
		Files:        "v3",
		OAuth:        "v1",
		Webhooks:     "v3",
	}
}

// withDefaults returns a copy of v with any empty field populated from
// [DefaultAPIVersions] and validates every version token as a safe path
// segment.
func (v APIVersions) withDefaults() (APIVersions, error) {
	def := DefaultAPIVersions()
	if v.Objects == "" {
		v.Objects = def.Objects
	}
	if v.Associations == "" {
		v.Associations = def.Associations
	}
	if v.Pipelines == "" {
		v.Pipelines = def.Pipelines
	}
	if v.Owners == "" {
		v.Owners = def.Owners
	}
	if v.Properties == "" {
		v.Properties = def.Properties
	}
	if v.Files == "" {
		v.Files = def.Files
	}
	if v.OAuth == "" {
		v.OAuth = def.OAuth
	}
	if v.Webhooks == "" {
		v.Webhooks = def.Webhooks
	}
	for _, pair := range []struct {
		// name identifies the APIVersions field in error messages.
		name string
		// val is the configured version token.
		val string
	}{
		{"Objects", v.Objects},
		{"Associations", v.Associations},
		{"Pipelines", v.Pipelines},
		{"Owners", v.Owners},
		{"Properties", v.Properties},
		{"Files", v.Files},
		{"OAuth", v.OAuth},
		{"Webhooks", v.Webhooks},
	} {
		if err := validateVersionToken(pair.val); err != nil {
			return APIVersions{}, fmt.Errorf("hubspot: invalid %s API version: %w", pair.name, err)
		}
	}
	return v, nil
}

// validateVersionToken verifies that tok is a valid numeric (vN) or date-based
// (YYYY-MM or YYYY-MM-suffix) version segment without path traversal.
func validateVersionToken(tok string) error {
	if err := validatePathSegment(tok); err != nil {
		return err
	}
	if strings.ContainsAny(tok, "/\\?# ") {
		return fmt.Errorf("unsupported characters in %q", tok)
	}
	return nil
}

// isDateVersion reports whether ver uses HubSpot's YYYY-MM date-based
// versioning scheme (for example, "2026-03" or "2026-09").
func isDateVersion(ver string) bool {
	if len(ver) < 7 || ver[4] != '-' {
		return false
	}
	for _, idx := range []int{0, 1, 2, 3, 5, 6} {
		if ver[idx] < '0' || ver[idx] > '9' {
			return false
		}
	}
	return true
}

// crmPath builds a versioned path under /crm for resource using ver and
// optional trailing segments. Numeric versions yield /crm/<ver>/<resource>/...;
// date-based versions yield /crm/<resource>/<ver>/....
func crmPath(ver, resource string, rest ...string) []string {
	out := make([]string, 0, 3+len(rest))
	out = append(out, "crm")
	if isDateVersion(ver) {
		out = append(out, resource, ver)
	} else {
		out = append(out, ver, resource)
	}
	return append(out, rest...)
}

// associationSchemaPath builds the path for CRM association schema/label
// endpoints. Numeric v4 uses /crm/associations/v4/...; date-based versions use
// /crm/associations/<ver>/....
func associationSchemaPath(ver string, rest ...string) []string {
	out := make([]string, 0, 3+len(rest))
	out = append(out, "crm", "associations", ver)
	return append(out, rest...)
}

// filesPath builds a versioned path under /files using ver and trailing
// segments. Numeric versions yield /files/<ver>/files/...; date-based versions
// yield /files/files/<ver>/....
func filesPath(ver string, rest ...string) []string {
	out := make([]string, 0, 3+len(rest))
	out = append(out, "files")
	if isDateVersion(ver) {
		out = append(out, "files", ver)
	} else {
		out = append(out, ver, "files")
	}
	return append(out, rest...)
}

// oauthPath builds a versioned path under /oauth using ver and trailing
// segments.
func oauthPath(ver string, rest ...string) []string {
	out := make([]string, 0, 2+len(rest))
	out = append(out, "oauth", ver)
	return append(out, rest...)
}

// webhooksPath builds a versioned path under /webhooks using ver and trailing
// segments.
func webhooksPath(ver string, rest ...string) []string {
	out := make([]string, 0, 2+len(rest))
	out = append(out, "webhooks", ver)
	return append(out, rest...)
}

// WithAPIVersions overrides the API version tokens used when assembling
// request paths. Empty fields retain the defaults from [DefaultAPIVersions].
func WithAPIVersions(versions APIVersions) Option {
	return func(c *config) error {
		v, err := versions.withDefaults()
		if err != nil {
			return err
		}
		c.versions = v
		return nil
	}
}
