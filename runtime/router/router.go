package router

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
)

var (
	// ErrRouteNotFound indica que nenhuma rota foi registrada com o nome informado.
	ErrRouteNotFound = errors.New("router: route not found")
	// ErrInvalidParams indica que os parâmetros de URL não foram passados em pares chave/valor.
	ErrInvalidParams = errors.New("router: params must be key-value pairs")
	// ErrMissingParam indica que um parâmetro obrigatório do padrão da rota não foi fornecido.
	ErrMissingParam = errors.New("router: missing route parameter")
)

// Middleware envolve um http.Handler adicionando comportamento antes ou depois da execução.
type Middleware func(http.Handler) http.Handler

// Option configura uma instância de Router criada com New.
type Option func(*Router)

// WithMux define um http.ServeMux customizado como roteador subjacente.
func WithMux(mux *http.ServeMux) Option {
	return func(r *Router) {
		if mux != nil {
			r.mux = mux
		}
	}
}

// RouteInfo descreve uma rota registrada para inspeção e diagnóstico.
type RouteInfo struct {
	Method  string `json:"method"`
	Pattern string `json:"pattern"`
	Name    string `json:"name,omitempty"`
}

// Route representa uma rota recém-registrada e permite encadear metadados como Name.
type Route struct {
	root  *Router
	index int
}

// Name associa um nome único à rota para geração reversa de URLs via Router.URL.
func (rt *Route) Name(name string) *Route {
	if rt == nil || rt.root == nil || name == "" {
		return rt
	}
	rt.root.mu.Lock()
	defer rt.root.mu.Unlock()

	if rt.index >= 0 && rt.index < len(rt.root.routes) {
		rt.root.routes[rt.index].Name = name
		rt.root.named[name] = rt.root.routes[rt.index].Pattern
	}
	return rt
}

// ResourceController agrupa handlers RESTful opcionais para Router.Resource.
// Campos nil são ignorados durante o registro automático.
type ResourceController struct {
	Index  http.HandlerFunc
	Create http.HandlerFunc
	Show   http.HandlerFunc
	Update http.HandlerFunc
	Patch  http.HandlerFunc
	Delete http.HandlerFunc
}

// Router oferece ergonomia de rotas, grupos, middlewares e rotas nomeadas sobre http.ServeMux.
type Router struct {
	root      *Router
	mux       *http.ServeMux
	prefix    string
	groupMws  []Middleware
	mu        sync.RWMutex
	globalMws []Middleware
	routes    []RouteInfo
	named     map[string]string
}

// New cria um novo Router apoiado pelo http.ServeMux da biblioteca padrão.
func New(opts ...Option) *Router {
	r := &Router{
		mux:   http.NewServeMux(),
		named: make(map[string]string),
	}
	r.root = r
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// ServeHTTP implementa http.Handler, aplicando os middlewares globais em ordem de registro.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	root := r.root
	root.mu.RLock()
	mws := slices.Clone(root.globalMws)
	root.mu.RUnlock()

	var h http.Handler = root.mux
	for i := len(mws) - 1; i >= 0; i-- {
		if mws[i] != nil {
			h = mws[i](h)
		}
	}
	h.ServeHTTP(w, req)
}

// Use registra middlewares globais (no router raiz) ou middlewares do grupo atual.
func (r *Router) Use(mws ...Middleware) {
	if r == r.root {
		r.mu.Lock()
		r.globalMws = append(r.globalMws, mws...)
		r.mu.Unlock()
		return
	}
	r.groupMws = append(r.groupMws, mws...)
}

// Group cria um subgrupo de rotas com prefixo e middlewares herdados do router atual.
func (r *Router) Group(prefix string, fn func(r *Router), mws ...Middleware) {
	if fn == nil {
		return
	}
	sub := &Router{
		root:     r.root,
		prefix:   joinPath(r.prefix, prefix),
		groupMws: append(slices.Clone(r.groupMws), mws...),
	}
	fn(sub)
}

// Handle registra um http.Handler para o método e padrão informados.
func (r *Router) Handle(method, pattern string, h http.Handler, mws ...Middleware) *Route {
	fullPattern := joinPath(r.prefix, pattern)
	muxPattern := fullPattern
	if method != "" {
		muxPattern = strings.ToUpper(method) + " " + fullPattern
	}

	chain := make([]Middleware, 0, len(r.groupMws)+len(mws))
	chain = append(chain, r.groupMws...)
	chain = append(chain, mws...)

	wrapped := h
	for i := len(chain) - 1; i >= 0; i-- {
		if chain[i] != nil {
			wrapped = chain[i](wrapped)
		}
	}

	root := r.root
	root.mu.Lock()
	root.mux.Handle(muxPattern, wrapped)
	idx := len(root.routes)
	root.routes = append(root.routes, RouteInfo{
		Method:  strings.ToUpper(method),
		Pattern: fullPattern,
	})
	root.mu.Unlock()

	return &Route{root: root, index: idx}
}

// Get registra uma rota HTTP GET.
func (r *Router) Get(pattern string, h http.HandlerFunc, mws ...Middleware) *Route {
	return r.Handle(http.MethodGet, pattern, h, mws...)
}

// Post registra uma rota HTTP POST.
func (r *Router) Post(pattern string, h http.HandlerFunc, mws ...Middleware) *Route {
	return r.Handle(http.MethodPost, pattern, h, mws...)
}

// Put registra uma rota HTTP PUT.
func (r *Router) Put(pattern string, h http.HandlerFunc, mws ...Middleware) *Route {
	return r.Handle(http.MethodPut, pattern, h, mws...)
}

// Patch registra uma rota HTTP PATCH.
func (r *Router) Patch(pattern string, h http.HandlerFunc, mws ...Middleware) *Route {
	return r.Handle(http.MethodPatch, pattern, h, mws...)
}

// Delete registra uma rota HTTP DELETE.
func (r *Router) Delete(pattern string, h http.HandlerFunc, mws ...Middleware) *Route {
	return r.Handle(http.MethodDelete, pattern, h, mws...)
}

// Resource registra automaticamente rotas RESTful para os métodos não-nil de ctrl.
func (r *Router) Resource(prefix string, ctrl ResourceController, mws ...Middleware) {
	r.Group(prefix, func(g *Router) {
		if ctrl.Index != nil {
			g.Get("/", ctrl.Index)
		}
		if ctrl.Create != nil {
			g.Post("/", ctrl.Create)
		}
		if ctrl.Show != nil {
			g.Get("/{id}", ctrl.Show)
		}
		if ctrl.Update != nil {
			g.Put("/{id}", ctrl.Update)
		}
		if ctrl.Patch != nil {
			g.Patch("/{id}", ctrl.Patch)
		}
		if ctrl.Delete != nil {
			g.Delete("/{id}", ctrl.Delete)
		}
	}, mws...)
}

// URL gera o caminho de uma rota nomeada substituindo parâmetros {nome} com url.PathEscape.
func (r *Router) URL(name string, params ...string) (string, error) {
	if len(params)%2 != 0 {
		return "", ErrInvalidParams
	}

	root := r.root
	root.mu.RLock()
	pattern, ok := root.named[name]
	root.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrRouteNotFound, name)
	}

	values := make(map[string]string, len(params)/2)
	for i := 0; i < len(params); i += 2 {
		values[params[i]] = params[i+1]
	}

	var b strings.Builder
	b.Grow(len(pattern))
	for i := 0; i < len(pattern); {
		if pattern[i] != '{' {
			b.WriteByte(pattern[i])
			i++
			continue
		}
		end := strings.IndexByte(pattern[i:], '}')
		if end == -1 {
			b.WriteString(pattern[i:])
			break
		}
		token := pattern[i+1 : i+end]
		i += end + 1

		if token == "$" {
			continue
		}
		key := strings.TrimSuffix(token, "...")
		val, exists := values[key]
		if !exists {
			return "", fmt.Errorf("%w: %s", ErrMissingParam, key)
		}
		b.WriteString(url.PathEscape(val))
	}

	return b.String(), nil
}

// Routes retorna uma cópia defensiva de todas as rotas registradas no router.
func (r *Router) Routes() []RouteInfo {
	root := r.root
	root.mu.RLock()
	defer root.mu.RUnlock()
	return slices.Clone(root.routes)
}

func joinPath(prefix, pattern string) string {
	p := strings.TrimRight(prefix, "/")
	s := strings.TrimLeft(pattern, "/")

	switch {
	case p == "" && s == "":
		return "/"
	case p == "":
		return "/" + s
	case s == "":
		if !strings.HasPrefix(p, "/") {
			return "/" + p
		}
		return p
	default:
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		return p + "/" + s
	}
}
