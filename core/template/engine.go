package tmpl

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"reflect"
	"strings"
	"sync"
)

const (
	// DefaultMaxDepth is the default maximum partial nesting depth.
	DefaultMaxDepth = 16
	// DefaultMaxOutputBytes is the default maximum rendered output size (1 MiB).
	DefaultMaxOutputBytes = 1 << 20
)

// Sentinel errors returned by Engine operations.
var (
	ErrSyntax            = errors.New("tmpl: syntax error")
	ErrMissingVariable   = errors.New("tmpl: missing variable")
	ErrMaxDepthExceeded  = errors.New("tmpl: max depth exceeded")
	ErrMaxOutputExceeded = errors.New("tmpl: max output size exceeded")
	ErrPartialNotFound   = errors.New("tmpl: partial not found")
	ErrUnknownFilter     = errors.New("tmpl: unknown filter")
)

// PartialLoader resolves a partial template source by name.
type PartialLoader func(name string) (string, error)

// Option configures an Engine.
type Option func(*Engine)

// WithStrictMissing enables failing with ErrMissingVariable when a referenced
// variable does not exist in the rendering context.
func WithStrictMissing(strict bool) Option {
	return func(e *Engine) {
		e.strictMissing = strict
	}
}

// WithMaxDepth sets the maximum allowed nesting depth for partials.
func WithMaxDepth(depth int) Option {
	return func(e *Engine) {
		if depth > 0 {
			e.maxDepth = depth
		}
	}
}

// WithMaxOutputBytes sets the maximum allowed rendered output size in bytes.
func WithMaxOutputBytes(limit int) Option {
	return func(e *Engine) {
		if limit > 0 {
			e.maxOutputBytes = limit
		}
	}
}

// WithPartials configures a custom PartialLoader.
func WithPartials(loader PartialLoader) Option {
	return func(e *Engine) {
		e.partialLoader = loader
	}
}

// WithPartialsFS configures partial loading from an fs.FS.
// It tries the exact name first, then name+".mustache", then name+".html",
// then name+".txt".
func WithPartialsFS(fsys fs.FS) Option {
	return func(e *Engine) {
		if fsys == nil {
			e.partialLoader = nil
			return
		}
		e.partialLoader = func(name string) (string, error) {
			candidates := []string{name, name + ".mustache", name + ".html", name + ".txt"}
			for _, c := range candidates {
				data, err := fs.ReadFile(fsys, c)
				if err == nil {
					return string(data), nil
				}
			}
			return "", fmt.Errorf("%w: %s", ErrPartialNotFound, name)
		}
	}
}

// Engine renders Mustache-style templates safely with optional HTML escaping,
// filters, partials, depth limits, and output size limits.
// It is safe for concurrent use by multiple goroutines.
type Engine struct {
	mu             sync.RWMutex
	filters        map[string]FilterFunc
	strictMissing  bool
	maxDepth       int
	maxOutputBytes int
	partialLoader  PartialLoader
}

// New creates a new Engine with the provided options and built-in filters.
func New(opts ...Option) *Engine {
	e := &Engine{
		filters:        defaultFilters(),
		maxDepth:       DefaultMaxDepth,
		maxOutputBytes: DefaultMaxOutputBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(e)
		}
	}
	return e
}

// RegisterFilter registers or overrides a named filter on the Engine.
func (e *Engine) RegisterFilter(name string, fn FilterFunc) {
	if name == "" || fn == nil {
		return
	}
	e.mu.Lock()
	e.filters[name] = fn
	e.mu.Unlock()
}

// RenderHTML renders src with data, automatically HTML-escaping `{{var}}`.
// Raw output is emitted only for `{{{var}}}` and `{{&var}}`.
func (e *Engine) RenderHTML(src string, data any) (string, error) {
	return e.render(src, data, true)
}

// RenderText renders src with data in plain text mode (no HTML escaping).
func (e *Engine) RenderText(src string, data any) (string, error) {
	return e.render(src, data, false)
}

func (e *Engine) render(src string, data any, escapeHTML bool) (string, error) {
	nodes, err := parse(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	ctx := &renderState{
		engine:     e,
		buf:        &buf,
		escapeHTML: escapeHTML,
		stack:      []any{data},
		depth:      0,
	}
	if err := ctx.evalNodes(nodes); err != nil {
		return "", err
	}
	return buf.String(), nil
}

type renderState struct {
	engine     *Engine
	buf        *bytes.Buffer
	escapeHTML bool
	stack      []any
	depth      int
}

func (rs *renderState) writeString(s string) error {
	if rs.buf.Len()+len(s) > rs.engine.maxOutputBytes {
		return fmt.Errorf("%w: limit %d bytes", ErrMaxOutputExceeded, rs.engine.maxOutputBytes)
	}
	rs.buf.WriteString(s)
	return nil
}

func (rs *renderState) evalNodes(nodes []node) error {
	for _, n := range nodes {
		switch n.kind {
		case nodeText:
			if err := rs.writeString(n.val); err != nil {
				return err
			}
		case nodeVar, nodeRaw:
			varPath, filters, err := parseExpr(n.val)
			if err != nil {
				return err
			}
			val, found := rs.resolve(varPath)
			if !found && rs.engine.strictMissing && !hasDefaultFilter(filters) {
				return fmt.Errorf("%w: %s", ErrMissingVariable, varPath)
			}
			val, err = rs.applyFilters(val, filters)
			if err != nil {
				return err
			}
			out := toString(val)
			if rs.escapeHTML && n.kind == nodeVar {
				out = html.EscapeString(out)
			}
			if err := rs.writeString(out); err != nil {
				return err
			}
		case nodeSection:
			val, found := rs.resolve(n.val)
			if !found || !isTruthy(val) {
				continue
			}
			if list, ok := asSlice(val); ok {
				for _, item := range list {
					rs.stack = append(rs.stack, item)
					if err := rs.evalNodes(n.children); err != nil {
						rs.stack = rs.stack[:len(rs.stack)-1]
						return err
					}
					rs.stack = rs.stack[:len(rs.stack)-1]
				}
				continue
			}
			rs.stack = append(rs.stack, val)
			if err := rs.evalNodes(n.children); err != nil {
				rs.stack = rs.stack[:len(rs.stack)-1]
				return err
			}
			rs.stack = rs.stack[:len(rs.stack)-1]
		case nodeInverted:
			val, found := rs.resolve(n.val)
			if found && isTruthy(val) {
				continue
			}
			if err := rs.evalNodes(n.children); err != nil {
				return err
			}
		case nodePartial:
			if rs.depth >= rs.engine.maxDepth {
				return fmt.Errorf("%w: partial %q (max %d)", ErrMaxDepthExceeded, n.val, rs.engine.maxDepth)
			}
			if rs.engine.partialLoader == nil {
				return fmt.Errorf("%w: %s (no partial loader configured)", ErrPartialNotFound, n.val)
			}
			pSrc, err := rs.engine.partialLoader(n.val)
			if err != nil {
				if errors.Is(err, ErrPartialNotFound) {
					return err
				}
				return fmt.Errorf("%w: %s: %v", ErrPartialNotFound, n.val, err)
			}
			pNodes, err := parse(pSrc)
			if err != nil {
				return err
			}
			rs.depth++
			if err := rs.evalNodes(pNodes); err != nil {
				rs.depth--
				return err
			}
			rs.depth--
		}
	}
	return nil
}

func hasDefaultFilter(filters []filterCall) bool {
	for _, f := range filters {
		if f.name == "default" {
			return true
		}
	}
	return false
}

func (rs *renderState) applyFilters(val any, filters []filterCall) (any, error) {
	cur := val
	for _, f := range filters {
		rs.engine.mu.RLock()
		fn, ok := rs.engine.filters[f.name]
		rs.engine.mu.RUnlock()
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrUnknownFilter, f.name)
		}
		var err error
		cur, err = fn(cur, f.arg)
		if err != nil {
			return nil, err
		}
	}
	return cur, nil
}

func (rs *renderState) resolve(path string) (any, bool) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, false
	}
	if path == "." {
		if len(rs.stack) == 0 {
			return nil, false
		}
		return rs.stack[len(rs.stack)-1], true
	}
	parts := strings.Split(path, ".")
	for i := len(rs.stack) - 1; i >= 0; i-- {
		if val, ok := lookupPath(rs.stack[i], parts); ok {
			return val, true
		}
	}
	return nil, false
}

func lookupPath(root any, parts []string) (any, bool) {
	cur := root
	for _, part := range parts {
		if cur == nil {
			return nil, false
		}
		next, ok := lookupKey(cur, part)
		if !ok {
			return nil, false
		}
		cur = next
	}
	return cur, true
}

func lookupKey(obj any, key string) (any, bool) {
	if obj == nil {
		return nil, false
	}
	if m, ok := obj.(map[string]any); ok {
		v, exists := m[key]
		return v, exists
	}
	if m, ok := obj.(map[string]string); ok {
		v, exists := m[key]
		return v, exists
	}
	rv := reflect.ValueOf(obj)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil, false
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Map:
		if rv.Type().Key().Kind() == reflect.String {
			mv := rv.MapIndex(reflect.ValueOf(key))
			if mv.IsValid() {
				return mv.Interface(), true
			}
		}
	case reflect.Struct:
		rt := rv.Type()
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			if f.Name == key {
				return rv.Field(i).Interface(), true
			}
			if tag := f.Tag.Get("json"); tag != "" {
				tagName, _, _ := strings.Cut(tag, ",")
				if tagName == key {
					return rv.Field(i).Interface(), true
				}
			}
		}
	}
	return nil, false
}

func isTruthy(val any) bool {
	if val == nil {
		return false
	}
	switch v := val.(type) {
	case bool:
		return v
	case string:
		return v != ""
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	}
	rv := reflect.ValueOf(val)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return false
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map, reflect.String:
		return rv.Len() > 0
	case reflect.Bool:
		return rv.Bool()
	default:
		return !rv.IsZero()
	}
}

func asSlice(val any) ([]any, bool) {
	if val == nil {
		return nil, false
	}
	rv := reflect.ValueOf(val)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil, false
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}
	out := make([]any, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}

func toString(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

type nodeKind uint8

const (
	nodeText nodeKind = iota
	nodeVar
	nodeRaw
	nodeSection
	nodeInverted
	nodePartial
)

type node struct {
	kind     nodeKind
	val      string
	children []node
}

func parse(src string) ([]node, error) {
	var root []node
	type frame struct {
		name  string
		kind  nodeKind
		nodes []node
	}
	var stack []frame
	appendNode := func(n node) {
		if len(stack) == 0 {
			root = append(root, n)
			return
		}
		stack[len(stack)-1].nodes = append(stack[len(stack)-1].nodes, n)
	}

	pos := 0
	for pos < len(src) {
		openIdx := strings.Index(src[pos:], "{{")
		if openIdx < 0 {
			appendNode(node{kind: nodeText, val: src[pos:]})
			break
		}
		if openIdx > 0 {
			appendNode(node{kind: nodeText, val: src[pos : pos+openIdx]})
		}
		start := pos + openIdx

		// Triple mustache {{{raw}}}
		if strings.HasPrefix(src[start:], "{{{") {
			closeIdx := strings.Index(src[start+3:], "}}}")
			if closeIdx < 0 {
				return nil, fmt.Errorf("%w: unclosed triple mustache at byte %d", ErrSyntax, start)
			}
			inner := strings.TrimSpace(src[start+3 : start+3+closeIdx])
			appendNode(node{kind: nodeRaw, val: inner})
			pos = start + 3 + closeIdx + 3
			continue
		}

		closeIdx := strings.Index(src[start+2:], "}}")
		if closeIdx < 0 {
			return nil, fmt.Errorf("%w: unclosed tag at byte %d", ErrSyntax, start)
		}
		inner := strings.TrimSpace(src[start+2 : start+2+closeIdx])
		pos = start + 2 + closeIdx + 2
		if inner == "" {
			return nil, fmt.Errorf("%w: empty tag at byte %d", ErrSyntax, start)
		}

		switch inner[0] {
		case '!':
			// Comment: ignore.
			continue
		case '&':
			appendNode(node{kind: nodeRaw, val: strings.TrimSpace(inner[1:])})
		case '>':
			name := strings.TrimSpace(inner[1:])
			if name == "" {
				return nil, fmt.Errorf("%w: empty partial name at byte %d", ErrSyntax, start)
			}
			appendNode(node{kind: nodePartial, val: name})
		case '#':
			name := strings.TrimSpace(inner[1:])
			if name == "" {
				return nil, fmt.Errorf("%w: empty section name at byte %d", ErrSyntax, start)
			}
			stack = append(stack, frame{name: name, kind: nodeSection})
		case '^':
			name := strings.TrimSpace(inner[1:])
			if name == "" {
				return nil, fmt.Errorf("%w: empty inverted section name at byte %d", ErrSyntax, start)
			}
			stack = append(stack, frame{name: name, kind: nodeInverted})
		case '/':
			name := strings.TrimSpace(inner[1:])
			if len(stack) == 0 {
				return nil, fmt.Errorf("%w: unexpected closing tag {{/%s}}", ErrSyntax, name)
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if top.name != name {
				return nil, fmt.Errorf("%w: mismatched closing tag {{/%s}}, expected {{/%s}}", ErrSyntax, name, top.name)
			}
			appendNode(node{kind: top.kind, val: top.name, children: top.nodes})
		default:
			appendNode(node{kind: nodeVar, val: inner})
		}
	}

	if len(stack) > 0 {
		top := stack[len(stack)-1]
		return nil, fmt.Errorf("%w: unclosed section {{%s}}", ErrSyntax, top.name)
	}
	return root, nil
}
