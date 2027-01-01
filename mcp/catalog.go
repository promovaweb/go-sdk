package sdkmcp

import (
	"encoding/json"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolDescriptor describes one registered MCP tool in a Server Catalog.
type ToolDescriptor struct {
	// Name is the exposed MCP wire tool name.
	Name string `json:"name"`
	// LocalName is the tool name declared within its owning module.
	LocalName string `json:"local_name"`
	// Module is the owning module name.
	Module string `json:"module"`
	// Group is the optional feature group name.
	Group string `json:"group,omitempty"`
	// Title is the human-readable title from ToolAnnotations, if set.
	Title string `json:"title,omitempty"`
	// Description explains what the tool does.
	Description string `json:"description"`
	// Default reports whether the tool belongs to the default lean profile.
	Default bool `json:"default,omitempty"`
	// Permission is the required permission class.
	Permission Permission `json:"permission"`
	// BulkWrite reports whether the tool performs a bulk write action.
	BulkWrite bool `json:"bulk_write,omitempty"`
	// BulkDestructive reports whether the tool performs a bulk destructive action.
	BulkDestructive bool `json:"bulk_destructive,omitempty"`
	// RequiresConfirmation reports whether executing the tool always requires human confirmation.
	RequiresConfirmation bool `json:"requires_confirmation,omitempty"`
	// InputSchema is the effective JSON Schema object accepted by the tool.
	InputSchema json.RawMessage `json:"input_schema"`
	// OutputSchema is the optional JSON Schema object describing the tool output.
	OutputSchema json.RawMessage `json:"output_schema,omitempty"`
	// Annotations holds the MCP ToolAnnotations declared for the tool.
	Annotations *mcp.ToolAnnotations `json:"annotations,omitempty"`
}

// ResourceDescriptor describes one registered static MCP resource in a Server Catalog.
type ResourceDescriptor struct {
	// URI is the unique resource URI.
	URI string `json:"uri"`
	// Name is the programmatic resource name.
	Name string `json:"name"`
	// Title is the optional display title.
	Title string `json:"title,omitempty"`
	// Description explains what the resource contains.
	Description string `json:"description,omitempty"`
	// MIMEType is the optional MIME type.
	MIMEType string `json:"mime_type,omitempty"`
	// Size is the optional raw content size in bytes.
	Size int64 `json:"size,omitempty"`
}

// ResourceTemplateDescriptor describes one registered MCP resource template in a Server Catalog.
type ResourceTemplateDescriptor struct {
	// URITemplate is the RFC 6570 URI template.
	URITemplate string `json:"uri_template"`
	// Name is the programmatic template name.
	Name string `json:"name"`
	// Title is the optional display title.
	Title string `json:"title,omitempty"`
	// Description explains what resources match this template.
	Description string `json:"description,omitempty"`
	// MIMEType is the optional shared MIME type.
	MIMEType string `json:"mime_type,omitempty"`
}

// PromptDescriptor describes one registered MCP prompt in a Server Catalog.
type PromptDescriptor struct {
	// Name is the unique prompt identifier.
	Name string `json:"name"`
	// Title is the optional display title.
	Title string `json:"title,omitempty"`
	// Description explains what this prompt produces.
	Description string `json:"description,omitempty"`
	// Arguments lists the prompt's template arguments.
	Arguments []PromptArgument `json:"arguments,omitempty"`
}

// Catalog describes all active tools, resources, resource templates, and
// prompts registered on a Server in deterministic registration order.
type Catalog struct {
	// Server holds the server's Branding metadata.
	Server Branding `json:"server"`
	// Tools lists all active registered tools.
	Tools []ToolDescriptor `json:"tools"`
	// Resources lists all registered static resources.
	Resources []ResourceDescriptor `json:"resources"`
	// ResourceTemplates lists all registered resource templates.
	ResourceTemplates []ResourceTemplateDescriptor `json:"resource_templates"`
	// Prompts lists all registered prompts.
	Prompts []PromptDescriptor `json:"prompts"`
	// HasCompletion reports whether a completion/complete handler is registered.
	HasCompletion bool `json:"has_completion"`
}

// Catalog returns a structured, defensively copied snapshot of all registered
// tools, resources, resource templates, and prompts in deterministic order.
// It is designed for HTTP discovery endpoints (/api/v1), OpenAPI generation,
// and TUI inspection.
func (s *Server) Catalog() Catalog {
	tools := make([]ToolDescriptor, 0, len(s.toolOrder))
	for _, name := range s.toolOrder {
		reg := s.tools[name]
		inSchema := reg.tool.InputSchema
		if len(inSchema) == 0 {
			inSchema = defaultInputSchema
		}
		if reg.tool.mayRequireConfirmation() {
			inSchema = injectConfirmTokenSchema(inSchema)
		}
		var annCopy *mcp.ToolAnnotations
		if reg.tool.Annotations != nil {
			cp := *reg.tool.Annotations
			annCopy = &cp
		}
		var title string
		if reg.tool.Annotations != nil {
			title = reg.tool.Annotations.Title
		}
		tools = append(tools, ToolDescriptor{
			Name:                 reg.fullName,
			LocalName:            reg.tool.Name,
			Module:               reg.moduleName,
			Group:                reg.tool.Group,
			Title:                title,
			Description:          reg.tool.Description,
			Default:              reg.tool.Default,
			Permission:           reg.tool.Permission,
			BulkWrite:            reg.tool.BulkWrite,
			BulkDestructive:      reg.tool.BulkDestructive,
			RequiresConfirmation: reg.tool.requiresConfirmation(),
			InputSchema:          slices.Clone(inSchema),
			OutputSchema:         slices.Clone(reg.tool.OutputSchema),
			Annotations:          annCopy,
		})
	}

	s.capMu.RLock()
	defer s.capMu.RUnlock()

	resources := make([]ResourceDescriptor, 0, len(s.resourceOrder))
	for _, uri := range s.resourceOrder {
		r := s.resources[uri]
		resources = append(resources, ResourceDescriptor{
			URI:         r.URI,
			Name:        r.Name,
			Title:       r.Title,
			Description: r.Description,
			MIMEType:    r.MIMEType,
			Size:        r.Size,
		})
	}

	templates := make([]ResourceTemplateDescriptor, 0, len(s.resourceTemplateOrder))
	for _, uriTpl := range s.resourceTemplateOrder {
		t := s.resourceTemplates[uriTpl]
		templates = append(templates, ResourceTemplateDescriptor{
			URITemplate: t.URITemplate,
			Name:        t.Name,
			Title:       t.Title,
			Description: t.Description,
			MIMEType:    t.MIMEType,
		})
	}

	prompts := make([]PromptDescriptor, 0, len(s.promptOrder))
	for _, name := range s.promptOrder {
		p := s.prompts[name]
		prompts = append(prompts, PromptDescriptor{
			Name:        p.Name,
			Title:       p.Title,
			Description: p.Description,
			Arguments:   slices.Clone(p.Arguments),
		})
	}

	return Catalog{
		Server:            s.branding,
		Tools:             tools,
		Resources:         resources,
		ResourceTemplates: templates,
		Prompts:           prompts,
		HasCompletion:     s.hasCompletion,
	}
}
