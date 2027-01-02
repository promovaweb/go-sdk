package sdkmcp

import (
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// Permission classifies the minimum capability required to list and execute a tool.
type Permission string

const (
	// PermissionRead allows read-only queries with no side effects.
	PermissionRead Permission = "read"
	// PermissionWrite allows non-destructive mutations.
	PermissionWrite Permission = "write"
	// PermissionDelete allows destructive mutations or deletions.
	PermissionDelete Permission = "delete"
)

// Permissions controls which classes of tools a server or module may expose
// and execute.
type Permissions struct {
	// Read enables read-only tools.
	Read bool
	// Write enables non-destructive write tools.
	Write bool
	// BulkWrite enables high-impact bulk write tools (such as campaigns or broadcasts).
	// Bulk write tools remain disabled by default even when Write is true.
	BulkWrite bool
	// Delete enables destructive delete tools.
	Delete bool
	// BulkDestructive enables bulk or high-impact irreversible destructive tools.
	// Bulk destructive tools remain disabled by default even when Delete is true.
	BulkDestructive bool
}

// DefaultPermissions returns the safe default permission set: read-only,
// with write, delete, and bulk destructive operations disabled.
func DefaultPermissions() Permissions {
	return Permissions{Read: true}
}

// Allows reports whether p permits executing a tool with the given permission
// and bulk destructive flag.
func (p Permissions) Allows(perm Permission, bulkDestructive bool) bool {
	if bulkDestructive && !p.BulkDestructive {
		return false
	}
	switch perm {
	case PermissionRead:
		return p.Read
	case PermissionWrite:
		return p.Write
	case PermissionDelete:
		return p.Delete
	default:
		return false
	}
}

// AllowsTool reports whether p permits executing tool, including BulkWrite and
// BulkDestructive gates.
func (p Permissions) AllowsTool(tool Tool) bool {
	if tool.BulkWrite && !p.BulkWrite {
		return false
	}
	return p.Allows(tool.Permission, tool.BulkDestructive)
}

// Intersect returns the most restrictive combination of p and other.
func (p Permissions) Intersect(other Permissions) Permissions {
	return Permissions{
		Read:            p.Read && other.Read,
		Write:           p.Write && other.Write,
		BulkWrite:       p.BulkWrite && other.BulkWrite,
		Delete:          p.Delete && other.Delete,
		BulkDestructive: p.BulkDestructive && other.BulkDestructive,
	}
}

// permissionsFromIdentity translates an authenticated identity's scopes into
// a Permissions ceiling.
func permissionsFromIdentity(id auth.Identity) Permissions {
	return Permissions{
		Read:            id.HasScope(auth.ScopeRead),
		Write:           id.HasScope(auth.ScopeWrite),
		BulkWrite:       id.HasScope(auth.ScopeBulkWrite),
		Delete:          id.HasScope(auth.ScopeDelete),
		BulkDestructive: id.HasScope(auth.ScopeBulkDelete),
	}
}

// BoolPtr returns a pointer to v for populating optional MCP annotation fields.
func BoolPtr(v bool) *bool {
	return &v
}

// ReadOnlyAnnotations builds valid MCP ToolAnnotations for a read-only tool
// that queries an external API.
func ReadOnlyAnnotations(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    true,
		DestructiveHint: BoolPtr(false),
		IdempotentHint:  true,
		OpenWorldHint:   BoolPtr(true),
	}
}

// WriteAnnotations builds valid MCP ToolAnnotations for a non-destructive
// write tool that modifies state in an external API.
func WriteAnnotations(title string, idempotent bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		DestructiveHint: BoolPtr(false),
		IdempotentHint:  idempotent,
		OpenWorldHint:   BoolPtr(true),
	}
}

// DestructiveAnnotations builds valid MCP ToolAnnotations for a destructive
// tool that removes or irreversibly alters data in an external API.
func DestructiveAnnotations(title string, idempotent bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		DestructiveHint: BoolPtr(true),
		IdempotentHint:  idempotent,
		OpenWorldHint:   BoolPtr(true),
	}
}

// validateToolAnnotations enforces that every registered tool declares complete
// MCP ToolAnnotations consistent with its Permission and BulkDestructive flags.
func validateToolAnnotations(tool Tool) error {
	if tool.Annotations == nil {
		return fmt.Errorf("sdkmcp: tool %q must declare Annotations", tool.Name)
	}
	if tool.Annotations.Title == "" {
		return fmt.Errorf("sdkmcp: tool %q must declare Annotations.Title", tool.Name)
	}
	if tool.Annotations.DestructiveHint == nil {
		return fmt.Errorf("sdkmcp: tool %q must declare Annotations.DestructiveHint", tool.Name)
	}
	if tool.Annotations.OpenWorldHint == nil {
		return fmt.Errorf("sdkmcp: tool %q must declare Annotations.OpenWorldHint", tool.Name)
	}
	destructive := *tool.Annotations.DestructiveHint
	if tool.BulkDestructive && tool.Permission != PermissionDelete {
		return fmt.Errorf("sdkmcp: bulk destructive tool %q must use PermissionDelete", tool.Name)
	}
	if tool.BulkWrite && tool.Permission != PermissionWrite {
		return fmt.Errorf("sdkmcp: bulk write tool %q must use PermissionWrite", tool.Name)
	}
	switch tool.Permission {
	case PermissionRead:
		if !tool.Annotations.ReadOnlyHint || destructive {
			return fmt.Errorf("sdkmcp: read tool %q must set ReadOnlyHint=true and DestructiveHint=false", tool.Name)
		}
	case PermissionWrite:
		if tool.Annotations.ReadOnlyHint || destructive {
			return fmt.Errorf("sdkmcp: write tool %q must set ReadOnlyHint=false and DestructiveHint=false", tool.Name)
		}
	case PermissionDelete:
		if tool.Annotations.ReadOnlyHint || !destructive {
			return fmt.Errorf("sdkmcp: delete tool %q must set ReadOnlyHint=false and DestructiveHint=true", tool.Name)
		}
	default:
		return fmt.Errorf("sdkmcp: tool %q has invalid permission %q", tool.Name, tool.Permission)
	}
	return nil
}
