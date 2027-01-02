package sdkmcp

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// ResourceHandler reads an MCP resource or resource template instance.
// The context passed to the handler carries auth.Identity, identity.Actor, and
// any validated tenant ID resolved for the request.
type ResourceHandler func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error)

// PromptHandler renders an MCP prompt by name and arguments.
// The context passed to the handler carries auth.Identity, identity.Actor, and
// any validated tenant ID resolved for the request.
type PromptHandler func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error)

// CompletionHandler handles MCP completion/complete requests for prompt
// arguments and resource template URI variables.
type CompletionHandler func(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error)

// Resource declares a static MCP resource exposed by the server.
type Resource struct {
	// URI is the unique resource URI (required).
	URI string
	// Name is the programmatic resource name (required).
	Name string
	// Title is an optional human-readable display title.
	Title string
	// Description explains what this resource contains.
	Description string
	// MIMEType is the optional MIME type of the resource content.
	MIMEType string
	// Size is the optional raw size in bytes of the resource content.
	Size int64
	// Handler reads the resource content (required).
	Handler ResourceHandler
}

// ResourceTemplate declares an RFC 6570 URI template for dynamic MCP resources.
type ResourceTemplate struct {
	// URITemplate is the RFC 6570 URI template (required).
	URITemplate string
	// Name is the programmatic template name (required).
	Name string
	// Title is an optional human-readable display title.
	Title string
	// Description explains what resources match this template.
	Description string
	// MIMEType is the optional shared MIME type for matching resources.
	MIMEType string
	// Handler reads a resource matching this template (required).
	Handler ResourceHandler
}

// PromptArgument describes one template argument accepted by an MCP prompt.
type PromptArgument struct {
	// Name is the argument identifier (required).
	Name string `json:"name"`
	// Title is an optional human-readable display title.
	Title string `json:"title,omitempty"`
	// Description explains what the argument controls.
	Description string `json:"description,omitempty"`
	// Required reports whether callers must provide this argument.
	Required bool `json:"required,omitempty"`
}

// Prompt declares an MCP prompt or prompt template exposed by the server.
type Prompt struct {
	// Name is the unique prompt identifier (required).
	Name string
	// Title is an optional human-readable display title.
	Title string
	// Description explains what this prompt produces.
	Description string
	// Arguments lists the prompt's template arguments.
	Arguments []PromptArgument
	// Handler renders the prompt messages (required).
	Handler PromptHandler
}

// AddResource validates and registers a static MCP resource on the server.
func (s *Server) AddResource(r Resource) error {
	if strings.TrimSpace(r.URI) == "" {
		return errors.New("sdkmcp: resource URI must not be empty")
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("sdkmcp: resource %q must declare Name", r.URI)
	}
	if r.Handler == nil {
		return fmt.Errorf("sdkmcp: resource %q must declare Handler", r.URI)
	}

	s.capMu.Lock()
	defer s.capMu.Unlock()
	if _, exists := s.resources[r.URI]; exists {
		return fmt.Errorf("sdkmcp: duplicate resource URI %q", r.URI)
	}
	s.resources[r.URI] = r
	s.resourceOrder = append(s.resourceOrder, r.URI)

	mcpRes := &mcp.Resource{
		URI:         r.URI,
		Name:        r.Name,
		Title:       r.Title,
		Description: r.Description,
		MIMEType:    r.MIMEType,
		Size:        r.Size,
	}
	handler := r.Handler
	s.mcpServer.AddResource(mcpRes, func(ctx context.Context, req *mcp.ReadResourceRequest) (res *mcp.ReadResourceResult, err error) {
		return s.invokeResourceHandler(ctx, req, handler)
	})
	return nil
}

// AddResourceTemplate validates and registers an RFC 6570 MCP resource template on the server.
func (s *Server) AddResourceTemplate(t ResourceTemplate) error {
	if strings.TrimSpace(t.URITemplate) == "" {
		return errors.New("sdkmcp: resource template URITemplate must not be empty")
	}
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("sdkmcp: resource template %q must declare Name", t.URITemplate)
	}
	if t.Handler == nil {
		return fmt.Errorf("sdkmcp: resource template %q must declare Handler", t.URITemplate)
	}

	s.capMu.Lock()
	defer s.capMu.Unlock()
	if _, exists := s.resourceTemplates[t.URITemplate]; exists {
		return fmt.Errorf("sdkmcp: duplicate resource template %q", t.URITemplate)
	}
	s.resourceTemplates[t.URITemplate] = t
	s.resourceTemplateOrder = append(s.resourceTemplateOrder, t.URITemplate)

	mcpTpl := &mcp.ResourceTemplate{
		URITemplate: t.URITemplate,
		Name:        t.Name,
		Title:       t.Title,
		Description: t.Description,
		MIMEType:    t.MIMEType,
	}
	handler := t.Handler
	s.mcpServer.AddResourceTemplate(mcpTpl, func(ctx context.Context, req *mcp.ReadResourceRequest) (res *mcp.ReadResourceResult, err error) {
		return s.invokeResourceHandler(ctx, req, handler)
	})
	return nil
}

// AddPrompt validates and registers an MCP prompt on the server.
func (s *Server) AddPrompt(p Prompt) error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("sdkmcp: prompt Name must not be empty")
	}
	if p.Handler == nil {
		return fmt.Errorf("sdkmcp: prompt %q must declare Handler", p.Name)
	}
	for _, arg := range p.Arguments {
		if strings.TrimSpace(arg.Name) == "" {
			return fmt.Errorf("sdkmcp: prompt %q contains an argument with empty Name", p.Name)
		}
	}

	s.capMu.Lock()
	defer s.capMu.Unlock()
	if _, exists := s.prompts[p.Name]; exists {
		return fmt.Errorf("sdkmcp: duplicate prompt name %q", p.Name)
	}
	cloned := p
	cloned.Arguments = slices.Clone(p.Arguments)
	s.prompts[p.Name] = cloned
	s.promptOrder = append(s.promptOrder, p.Name)

	mcpArgs := make([]*mcp.PromptArgument, 0, len(cloned.Arguments))
	for _, arg := range cloned.Arguments {
		mcpArgs = append(mcpArgs, &mcp.PromptArgument{
			Name:        arg.Name,
			Title:       arg.Title,
			Description: arg.Description,
			Required:    arg.Required,
		})
	}
	mcpPrompt := &mcp.Prompt{
		Name:        cloned.Name,
		Title:       cloned.Title,
		Description: cloned.Description,
		Arguments:   mcpArgs,
	}
	handler := cloned.Handler
	s.mcpServer.AddPrompt(mcpPrompt, func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		return s.invokePromptHandler(ctx, req, handler)
	})
	return nil
}

// invokeResourceHandler runs handler with caller identity/tenant context enrichment and panic recovery.
func (s *Server) invokeResourceHandler(ctx context.Context, req *mcp.ReadResourceRequest, handler ResourceHandler) (res *mcp.ReadResourceResult, err error) {
	if id, authErr := s.resolveCaller(ctx, req); authErr == nil {
		ctx = auth.EnrichContext(ctx, id)
	}
	defer func() {
		if recover() != nil {
			corrID := newCorrelationID()
			res = nil
			err = internalToolError(corrID)
		}
	}()
	return handler(ctx, req)
}

// invokePromptHandler runs handler with caller identity/tenant context enrichment and panic recovery.
func (s *Server) invokePromptHandler(ctx context.Context, req *mcp.GetPromptRequest, handler PromptHandler) (res *mcp.GetPromptResult, err error) {
	if id, authErr := s.resolveCaller(ctx, req); authErr == nil {
		ctx = auth.EnrichContext(ctx, id)
	}
	defer func() {
		if recover() != nil {
			corrID := newCorrelationID()
			res = nil
			err = internalToolError(corrID)
		}
	}()
	return handler(ctx, req)
}

// wrapCompletionHandler wraps fn with caller authentication, identity/tenant
// context enrichment, and panic recovery.
func (s *Server) wrapCompletionHandler(fn CompletionHandler) func(context.Context, *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
	return func(ctx context.Context, req *mcp.CompleteRequest) (res *mcp.CompleteResult, err error) {
		id, authErr := s.resolveCaller(ctx, req)
		if authErr != nil {
			return nil, authErr
		}
		ctx = auth.EnrichContext(ctx, id)
		defer func() {
			if recover() != nil {
				corrID := newCorrelationID()
				res = nil
				err = internalToolError(corrID)
			}
		}()
		return fn(ctx, req)
	}
}
