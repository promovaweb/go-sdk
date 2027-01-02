package openapi

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
)

// DefaultVersion é a versão padrão da especificação OpenAPI usada por NewDocument.
const DefaultVersion = "3.1.0"

// ErrNilReader indica que um io.Reader nulo foi passado para ParseJSON.
var ErrNilReader = errors.New("openapi: reader não pode ser nulo")

// Document representa a raiz de um documento OpenAPI 3.1.
type Document struct {
	OpenAPI    string               `json:"openapi"`
	Info       Info                 `json:"info"`
	Servers    []Server             `json:"servers,omitempty"`
	Paths      map[string]*PathItem `json:"paths,omitempty"`
	Components *Components          `json:"components,omitempty"`
	Tags       []Tag                `json:"tags,omitempty"`
}

// Info descreve metadados da API.
type Info struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
}

// Server descreve um servidor onde a API está disponível.
type Server struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

// Tag agrupa operações por categoria.
type Tag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// PathItem agrupa as operações HTTP disponíveis em um caminho.
type PathItem struct {
	Summary     string      `json:"summary,omitempty"`
	Description string      `json:"description,omitempty"`
	Get         *Operation  `json:"get,omitempty"`
	Put         *Operation  `json:"put,omitempty"`
	Post        *Operation  `json:"post,omitempty"`
	Delete      *Operation  `json:"delete,omitempty"`
	Options     *Operation  `json:"options,omitempty"`
	Head        *Operation  `json:"head,omitempty"`
	Patch       *Operation  `json:"patch,omitempty"`
	Trace       *Operation  `json:"trace,omitempty"`
	Parameters  []Parameter `json:"parameters,omitempty"`
}

// Operation descreve uma operação HTTP em um caminho.
type Operation struct {
	OperationID string               `json:"operationId,omitempty"`
	Summary     string               `json:"summary,omitempty"`
	Description string               `json:"description,omitempty"`
	Tags        []string             `json:"tags,omitempty"`
	Parameters  []Parameter          `json:"parameters,omitempty"`
	RequestBody *RequestBody         `json:"requestBody,omitempty"`
	Responses   map[string]*Response `json:"responses,omitempty"`
	Deprecated  bool                 `json:"deprecated,omitempty"`
}

// Parameter descreve um parâmetro de entrada de uma operação.
type Parameter struct {
	Name        string  `json:"name"`
	In          string  `json:"in"`
	Description string  `json:"description,omitempty"`
	Required    bool    `json:"required,omitempty"`
	Schema      *Schema `json:"schema,omitempty"`
}

// RequestBody descreve o corpo de uma requisição HTTP.
type RequestBody struct {
	Description string                `json:"description,omitempty"`
	Required    bool                  `json:"required,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

// Response descreve uma resposta HTTP de uma operação.
type Response struct {
	Description string                `json:"description"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

// MediaType descreve o schema de um tipo de mídia (ex.: application/json).
type MediaType struct {
	Schema *Schema `json:"schema,omitempty"`
}

// Schema representa um JSON Schema compatível com OpenAPI 3.1.
type Schema struct {
	Ref                  string             `json:"$ref,omitempty"`
	Type                 string             `json:"type,omitempty"`
	Format               string             `json:"format,omitempty"`
	Title                string             `json:"title,omitempty"`
	Description          string             `json:"description,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	Required             []string           `json:"required,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	Enum                 []any              `json:"enum,omitempty"`
	Nullable             bool               `json:"nullable,omitempty"`
	AdditionalProperties *Schema            `json:"additionalProperties,omitempty"`
}

// Components agrupa objetos reutilizáveis do documento.
type Components struct {
	Schemas map[string]*Schema `json:"schemas,omitempty"`
}

// OperationSummary resume uma operação registrada no documento.
type OperationSummary struct {
	Method      string
	Path        string
	OperationID string
	Summary     string
	Tags        []string
}

// ValidationError representa uma inconsistência encontrada por Validate.
type ValidationError struct {
	Path    string
	Message string
}

// Error implementa a interface error.
func (e ValidationError) Error() string {
	if e.Path == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Path, e.Message)
}

// NewDocument cria um documento OpenAPI 3.1 com título e versão informados.
func NewDocument(title, version string) *Document {
	return &Document{
		OpenAPI: DefaultVersion,
		Info: Info{
			Title:   title,
			Version: version,
		},
		Paths: make(map[string]*PathItem),
		Components: &Components{
			Schemas: make(map[string]*Schema),
		},
	}
}

// AddServer adiciona um servidor ao documento e retorna o próprio documento.
func (d *Document) AddServer(url, description string) *Document {
	if d == nil {
		return nil
	}
	d.Servers = append(d.Servers, Server{
		URL:         url,
		Description: description,
	})
	return d
}

// AddOperation registra uma operação para o método HTTP e caminho informados.
func (d *Document) AddOperation(method, path string, op *Operation) *Document {
	if d == nil || op == nil {
		return d
	}
	if d.Paths == nil {
		d.Paths = make(map[string]*PathItem)
	}
	item := d.Paths[path]
	if item == nil {
		item = &PathItem{}
		d.Paths[path] = item
	}

	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet:
		item.Get = op
	case http.MethodPost:
		item.Post = op
	case http.MethodPut:
		item.Put = op
	case http.MethodPatch:
		item.Patch = op
	case http.MethodDelete:
		item.Delete = op
	case http.MethodOptions:
		item.Options = op
	case http.MethodHead:
		item.Head = op
	case http.MethodTrace:
		item.Trace = op
	}
	return d
}

// AddSchema registra um schema reutilizável em components.schemas.
func (d *Document) AddSchema(name string, schema *Schema) *Document {
	if d == nil || name == "" || schema == nil {
		return d
	}
	if d.Components == nil {
		d.Components = &Components{}
	}
	if d.Components.Schemas == nil {
		d.Components.Schemas = make(map[string]*Schema)
	}
	d.Components.Schemas[name] = schema
	return d
}

// ParseJSON lê e decodifica um documento OpenAPI 3.1 a partir de JSON.
func ParseJSON(r io.Reader) (*Document, error) {
	if r == nil {
		return nil, ErrNilReader
	}
	var doc Document
	dec := json.NewDecoder(r)
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("openapi: falha ao decodificar JSON: %w", err)
	}
	return &doc, nil
}

// Validate verifica a conformidade estrutural básica de um documento OpenAPI 3.1.
func Validate(doc *Document) []ValidationError {
	if doc == nil {
		return []ValidationError{{Path: "document", Message: "documento não pode ser nulo"}}
	}

	var errs []ValidationError

	if strings.TrimSpace(doc.OpenAPI) == "" {
		errs = append(errs, ValidationError{Path: "openapi", Message: "versão openapi é obrigatória"})
	} else if !strings.HasPrefix(doc.OpenAPI, "3.1.") {
		errs = append(errs, ValidationError{
			Path:    "openapi",
			Message: fmt.Sprintf("versão %q não suportada; esperado prefixo 3.1.", doc.OpenAPI),
		})
	}

	if strings.TrimSpace(doc.Info.Title) == "" {
		errs = append(errs, ValidationError{Path: "info.title", Message: "título da API é obrigatório"})
	}
	if strings.TrimSpace(doc.Info.Version) == "" {
		errs = append(errs, ValidationError{Path: "info.version", Message: "versão da API é obrigatória"})
	}

	for i, srv := range doc.Servers {
		if strings.TrimSpace(srv.URL) == "" {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("servers[%d].url", i),
				Message: "URL do servidor é obrigatória",
			})
		}
	}

	seenOpIDs := make(map[string]string)
	paths := make([]string, 0, len(doc.Paths))
	for p := range doc.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, p := range paths {
		if !strings.HasPrefix(p, "/") {
			errs = append(errs, ValidationError{
				Path:    fmt.Sprintf("paths.%s", p),
				Message: "caminho deve começar com '/'",
			})
		}
		item := doc.Paths[p]
		if item == nil {
			continue
		}
		for _, entry := range item.operations() {
			opPath := fmt.Sprintf("paths.%s.%s", p, strings.ToLower(entry.method))
			op := entry.op

			if op.OperationID != "" {
				if prev, dup := seenOpIDs[op.OperationID]; dup {
					errs = append(errs, ValidationError{
						Path:    opPath + ".operationId",
						Message: fmt.Sprintf("operationId %q duplicado (já definido em %s)", op.OperationID, prev),
					})
				} else {
					seenOpIDs[op.OperationID] = opPath
				}
			}

			if len(op.Responses) == 0 {
				errs = append(errs, ValidationError{
					Path:    opPath + ".responses",
					Message: "operação deve declarar ao menos uma resposta",
				})
			}

			for idx, param := range op.Parameters {
				paramPath := fmt.Sprintf("%s.parameters[%d]", opPath, idx)
				if strings.TrimSpace(param.Name) == "" {
					errs = append(errs, ValidationError{
						Path:    paramPath + ".name",
						Message: "nome do parâmetro é obrigatório",
					})
				}
				switch param.In {
				case "query", "header", "path", "cookie":
					if param.In == "path" && !param.Required {
						errs = append(errs, ValidationError{
							Path:    paramPath + ".required",
							Message: "parâmetro de caminho (in=path) deve ser obrigatório",
						})
					}
				default:
					errs = append(errs, ValidationError{
						Path:    paramPath + ".in",
						Message: fmt.Sprintf("localização %q inválida (use query, header, path ou cookie)", param.In),
					})
				}
			}
		}
	}

	sort.Slice(errs, func(i, j int) bool {
		if errs[i].Path != errs[j].Path {
			return errs[i].Path < errs[j].Path
		}
		return errs[i].Message < errs[j].Message
	})

	return errs
}

// Operations retorna todas as operações do documento ordenadas por Path e Method.
func (d *Document) Operations() []OperationSummary {
	if d == nil || len(d.Paths) == 0 {
		return nil
	}

	paths := make([]string, 0, len(d.Paths))
	for p := range d.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var result []OperationSummary
	for _, p := range paths {
		item := d.Paths[p]
		if item == nil {
			continue
		}
		for _, entry := range item.operations() {
			result = append(result, OperationSummary{
				Method:      entry.method,
				Path:        p,
				OperationID: entry.op.OperationID,
				Summary:     entry.op.Summary,
				Tags:        slices.Clone(entry.op.Tags),
			})
		}
	}

	return result
}

// FindOperation localiza uma operação pelo seu operationId.
func (d *Document) FindOperation(operationID string) (OperationSummary, *Operation, bool) {
	if d == nil || operationID == "" || len(d.Paths) == 0 {
		return OperationSummary{}, nil, false
	}

	paths := make([]string, 0, len(d.Paths))
	for p := range d.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, p := range paths {
		item := d.Paths[p]
		if item == nil {
			continue
		}
		for _, entry := range item.operations() {
			if entry.op.OperationID == operationID {
				summary := OperationSummary{
					Method:      entry.method,
					Path:        p,
					OperationID: entry.op.OperationID,
					Summary:     entry.op.Summary,
					Tags:        slices.Clone(entry.op.Tags),
				}
				return summary, entry.op, true
			}
		}
	}

	return OperationSummary{}, nil, false
}

// Handler retorna um http.Handler imutável que serve o documento OpenAPI em JSON
// com Content-Type application/json e suporte a ETag / If-None-Match (304).
func Handler(doc *Document) http.Handler {
	if doc == nil {
		doc = &Document{}
	}
	payload, err := json.Marshal(doc)
	if err != nil {
		payload = []byte("{}")
	}
	sum := sha256.Sum256(payload)
	etag := fmt.Sprintf(`"%x"`, sum)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("ETag", etag)

		if matchETag(r.Header.Get("If-None-Match"), etag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}

		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(payload)
	})
}

type methodOperation struct {
	method string
	op     *Operation
}

// operations retorna as operações não nulas do PathItem ordenadas alfabeticamente pelo método.
func (p *PathItem) operations() []methodOperation {
	candidates := []methodOperation{
		{http.MethodDelete, p.Delete},
		{http.MethodGet, p.Get},
		{http.MethodHead, p.Head},
		{http.MethodOptions, p.Options},
		{http.MethodPatch, p.Patch},
		{http.MethodPost, p.Post},
		{http.MethodPut, p.Put},
		{http.MethodTrace, p.Trace},
	}

	out := make([]methodOperation, 0, len(candidates))
	for _, c := range candidates {
		if c.op != nil {
			out = append(out, c)
		}
	}
	return out
}

func matchETag(header, etag string) bool {
	if strings.TrimSpace(header) == "" {
		return false
	}
	for part := range strings.SplitSeq(header, ",") {
		candidate := strings.TrimSpace(part)
		if candidate == "*" || candidate == etag || strings.TrimPrefix(candidate, "W/") == etag {
			return true
		}
	}
	return false
}
