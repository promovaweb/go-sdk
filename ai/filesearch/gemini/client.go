package gemini

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// Config define a configuração do cliente Gemini File Search.
type Config struct {
	// APIKey é a chave da Gemini API (obrigatória; redigida automaticamente em erros).
	APIKey string
	// BaseURL é a URL base da API (padrão https://generativelanguage.googleapis.com).
	BaseURL string
	// DefaultModel é o modelo padrão usado em Query (padrão gemini-2.5-flash).
	DefaultModel string
}

// Option configura dependências opcionais do Client.
type Option func(*Client)

// WithHTTPClient injeta um *http.Client customizado.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithClock injeta uma função de relógio para timestamps determinísticos em testes.
func WithClock(clock func() time.Time) Option {
	return func(c *Client) {
		if clock != nil {
			c.clock = clock
		}
	}
}

// Client encapsula chamadas HTTP à Gemini File Search API e a persistência local
// de metadados por tenant.
type Client struct {
	apiKey       string
	baseURL      string
	defaultModel string
	store        MetadataStore
	httpClient   *http.Client
	clock        func() time.Time
}

// New cria um novo Client pronto para uso concorrente.
func New(cfg Config, store MetadataStore, opts ...Option) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, ErrEmptyAPIKey
	}
	if store == nil {
		return nil, ErrNilStore
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	defaultModel := strings.TrimSpace(cfg.DefaultModel)
	if defaultModel == "" {
		defaultModel = DefaultModel
	}

	c := &Client{
		apiKey:       cfg.APIKey,
		baseURL:      baseURL,
		defaultModel: defaultModel,
		store:        store,
		httpClient:   &http.Client{Timeout: 60 * time.Second},
		clock:        func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c, nil
}

// CreateStore cria um novo File Search Store na Gemini API (fail-closed via tenant.Require).
func (c *Client) CreateStore(ctx context.Context, displayName string) (Store, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return Store{}, err
	}
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return Store{}, fmt.Errorf("%w: displayName is required", ErrInvalidRequest)
	}

	payload := map[string]string{"displayName": displayName}
	var out Store
	endpoint := c.baseURL + "/v1beta/fileSearchStores"
	if err := c.doJSON(ctx, http.MethodPost, endpoint, payload, &out); err != nil {
		return Store{}, err
	}
	return out, nil
}

// DeleteStore remove um File Search Store na Gemini API (fail-closed via tenant.Require).
func (c *Client) DeleteStore(ctx context.Context, storeName string, force bool) error {
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}
	norm := normalizeStoreName(storeName)
	if norm == "" {
		return fmt.Errorf("%w: storeName is required", ErrInvalidRequest)
	}

	endpoint := c.baseURL + "/v1beta/" + norm
	if force {
		endpoint += "?force=true"
	}
	return c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil)
}

// UploadDocument calcula o SHA-256 para deduplicação por tenant+store, envia o arquivo
// via multipart para a Gemini File Search API e persiste os metadados no MetadataStore.
func (c *Client) UploadDocument(ctx context.Context, req UploadRequest) (UploadResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return UploadResult{}, err
	}

	storeName := normalizeStoreName(req.StoreName)
	if storeName == "" {
		return UploadResult{}, fmt.Errorf("%w: storeName is required", ErrInvalidRequest)
	}

	var data []byte
	if req.Content != nil {
		data, err = io.ReadAll(req.Content)
		if err != nil {
			return UploadResult{}, fmt.Errorf("gemini filesearch: read content: %w", err)
		}
	} else {
		data = req.Data
	}
	if len(data) == 0 {
		return UploadResult{}, fmt.Errorf("%w: document content is empty", ErrInvalidRequest)
	}

	sum := sha256.Sum256(data)
	shaHex := hex.EncodeToString(sum[:])

	// Deduplicação por tenant + store + sha256 antes de chamar a API remota.
	if existing, found, err := c.store.FindBySHA256(ctx, storeName, shaHex); err != nil {
		return UploadResult{}, err
	} else if found {
		return UploadResult{
			Document:     existing,
			Deduplicated: true,
		}, nil
	}

	mimeType := strings.TrimSpace(req.MIMEType)
	if mimeType == "" {
		mimeType = DefaultMIMEType
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = "document-" + shaHex[:12]
	}

	remoteName, err := c.uploadMultipart(ctx, storeName, displayName, mimeType, data, req.Metadata)
	if err != nil {
		return UploadResult{}, err
	}

	docID := strings.TrimSpace(req.ID)
	if docID == "" {
		docID = generateID()
	}
	now := c.clock().UTC()
	var metaCopy map[string]string
	if req.Metadata != nil {
		metaCopy = maps.Clone(req.Metadata)
	}

	doc := Document{
		ID:             docID,
		TenantID:       tenantID,
		StoreName:      storeName,
		RemoteFileName: remoteName,
		DisplayName:    displayName,
		MIMEType:       mimeType,
		SizeBytes:      int64(len(data)),
		SHA256:         shaHex,
		Status:         StatusActive,
		Metadata:       metaCopy,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := c.store.SaveDocument(ctx, doc); err != nil {
		return UploadResult{}, err
	}

	return UploadResult{
		Document:     doc,
		Deduplicated: false,
	}, nil
}

// ListDocuments consulta o MetadataStore aplicando filtros no namespace do tenant atual.
func (c *Client) ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return nil, err
	}
	return c.store.ListDocuments(ctx, filter)
}

// DeleteDocument remove o documento remotamente na Gemini API e localmente no MetadataStore.
func (c *Client) DeleteDocument(ctx context.Context, id string) error {
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: document id is required", ErrInvalidRequest)
	}

	doc, err := c.store.GetDocument(ctx, id)
	if err != nil {
		return err
	}

	if strings.TrimSpace(doc.RemoteFileName) != "" {
		remotePath := strings.TrimPrefix(strings.TrimSpace(doc.RemoteFileName), "/")
		endpoint := c.baseURL + "/v1beta/" + remotePath
		if err := c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil); err != nil {
			var apiErr *APIError
			// Se o arquivo já não existir remotamente (404), prossegue com a remoção local.
			if !asAPIError(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
				return err
			}
		}
	}

	return c.store.DeleteDocument(ctx, id)
}

// Query executa generateContent com a tool file_search apontando para os stores do tenant
// e extrai o texto de resposta, citações de grounding e contabilidade de uso.
func (c *Client) Query(ctx context.Context, req QueryRequest) (QueryResponse, error) {
	if _, err := tenant.Require(ctx); err != nil {
		return QueryResponse{}, err
	}
	if strings.TrimSpace(req.Prompt) == "" {
		return QueryResponse{}, fmt.Errorf("%w: prompt is required", ErrInvalidRequest)
	}

	storeNames := make([]string, 0, len(req.StoreNames))
	seen := make(map[string]struct{})
	for _, s := range req.StoreNames {
		norm := normalizeStoreName(s)
		if norm == "" {
			continue
		}
		if _, ok := seen[norm]; !ok {
			seen[norm] = struct{}{}
			storeNames = append(storeNames, norm)
		}
	}

	if len(storeNames) == 0 {
		docs, err := c.store.ListDocuments(ctx, ListFilter{Status: StatusActive})
		if err != nil {
			return QueryResponse{}, err
		}
		for _, doc := range docs {
			norm := normalizeStoreName(doc.StoreName)
			if norm == "" {
				continue
			}
			if _, ok := seen[norm]; !ok {
				seen[norm] = struct{}{}
				storeNames = append(storeNames, norm)
			}
		}
		sort.Strings(storeNames)
	}

	if len(storeNames) == 0 {
		return QueryResponse{}, ErrNoStores
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = c.defaultModel
	}

	fileSearchTool := map[string]any{
		"file_search_store_names": storeNames,
	}
	if strings.TrimSpace(req.MetadataFilter) != "" {
		fileSearchTool["metadata_filter"] = req.MetadataFilter
	}

	body := map[string]any{
		"contents": []map[string]any{
			{
				"role": "user",
				"parts": []map[string]string{
					{"text": req.Prompt},
				},
			},
		},
		"tools": []map[string]any{
			{
				"file_search": fileSearchTool,
			},
		},
	}

	if strings.TrimSpace(req.SystemInstruction) != "" {
		body["systemInstruction"] = map[string]any{
			"parts": []map[string]string{
				{"text": req.SystemInstruction},
			},
		}
	}

	genCfg := make(map[string]any)
	if req.Temperature != nil {
		genCfg["temperature"] = *req.Temperature
	}
	if req.MaxOutputTokens > 0 {
		genCfg["maxOutputTokens"] = req.MaxOutputTokens
	}
	if len(genCfg) > 0 {
		body["generationConfig"] = genCfg
	}

	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", c.baseURL, url.PathEscape(model))
	var raw generateContentResponse
	if err := c.doJSON(ctx, http.MethodPost, endpoint, body, &raw); err != nil {
		return QueryResponse{}, err
	}

	resp := QueryResponse{
		Model: model,
		Usage: Usage{
			PromptTokens:     raw.UsageMetadata.PromptTokenCount,
			CandidatesTokens: raw.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      raw.UsageMetadata.TotalTokenCount,
		},
	}

	if len(raw.Candidates) > 0 {
		cand := raw.Candidates[0]
		var textParts []string
		for _, p := range cand.Content.Parts {
			if p.Text != "" {
				textParts = append(textParts, p.Text)
			}
		}
		resp.Text = strings.Join(textParts, "")

		if cand.GroundingMetadata != nil {
			confidenceByChunk := make(map[int]float64)
			for _, sup := range cand.GroundingMetadata.GroundingSupports {
				for idx, chunkIdx := range sup.GroundingChunkIndices {
					if idx < len(sup.ConfidenceScores) {
						if prev, ok := confidenceByChunk[chunkIdx]; !ok || sup.ConfidenceScores[idx] > prev {
							confidenceByChunk[chunkIdx] = sup.ConfidenceScores[idx]
						}
					}
				}
			}

			for i, chunk := range cand.GroundingMetadata.GroundingChunks {
				if chunk.RetrievedContext == nil {
					continue
				}
				rc := chunk.RetrievedContext
				resp.Citations = append(resp.Citations, Citation{
					Title:        rc.Title,
					URI:          rc.URI,
					Text:         rc.Text,
					StoreName:    rc.FileSearchStore,
					DocumentName: rc.DocumentName,
					Confidence:   confidenceByChunk[i],
				})
			}
		}
	}

	return resp, nil
}

func (c *Client) uploadMultipart(ctx context.Context, storeName, displayName, mimeType string, data []byte, metadata map[string]string) (string, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	metaPayload := map[string]any{
		"displayName": displayName,
	}
	if len(metadata) > 0 {
		keys := make([]string, 0, len(metadata))
		for k := range metadata {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		custom := make([]map[string]string, 0, len(keys))
		for _, k := range keys {
			custom = append(custom, map[string]string{
				"key":         k,
				"stringValue": metadata[k],
			})
		}
		metaPayload["customMetadata"] = custom
	}

	metaBytes, err := json.Marshal(metaPayload)
	if err != nil {
		return "", fmt.Errorf("gemini filesearch: marshal upload metadata: %w", err)
	}

	metaHeader := make(textproto.MIMEHeader)
	metaHeader.Set("Content-Type", "application/json; charset=UTF-8")
	metaPart, err := mw.CreatePart(metaHeader)
	if err != nil {
		return "", fmt.Errorf("gemini filesearch: create metadata part: %w", err)
	}
	if _, err := metaPart.Write(metaBytes); err != nil {
		return "", fmt.Errorf("gemini filesearch: write metadata part: %w", err)
	}

	fileHeader := make(textproto.MIMEHeader)
	fileHeader.Set("Content-Type", mimeType)
	filePart, err := mw.CreatePart(fileHeader)
	if err != nil {
		return "", fmt.Errorf("gemini filesearch: create file part: %w", err)
	}
	if _, err := filePart.Write(data); err != nil {
		return "", fmt.Errorf("gemini filesearch: write file part: %w", err)
	}

	if err := mw.Close(); err != nil {
		return "", fmt.Errorf("gemini filesearch: close multipart writer: %w", err)
	}

	endpoint := fmt.Sprintf("%s/upload/v1beta/%s:uploadToFileSearchStore?uploadType=multipart", c.baseURL, storeName)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if err != nil {
		return "", newAPIError(0, "request_build", err.Error(), c.apiKey, err)
	}
	httpReq.Header.Set("x-goog-api-key", c.apiKey)
	httpReq.Header.Set("X-Goog-Upload-Protocol", "multipart")
	httpReq.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", newAPIError(0, "transport", err.Error(), c.apiKey, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", newAPIError(resp.StatusCode, "read_body", err.Error(), c.apiKey, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", c.parseAPIError(resp.StatusCode, respBytes)
	}

	var uploadResp struct {
		Name     string `json:"name"`
		Document *struct {
			Name string `json:"name"`
		} `json:"document"`
		Response *struct {
			DocumentName string `json:"documentName"`
			Name         string `json:"name"`
		} `json:"response"`
	}
	if len(bytes.TrimSpace(respBytes)) > 0 {
		if err := json.Unmarshal(respBytes, &uploadResp); err != nil {
			return "", newAPIError(resp.StatusCode, "decode_response", err.Error(), c.apiKey, err)
		}
	}

	switch {
	case uploadResp.Document != nil && uploadResp.Document.Name != "":
		return uploadResp.Document.Name, nil
	case uploadResp.Response != nil && uploadResp.Response.DocumentName != "":
		return uploadResp.Response.DocumentName, nil
	case uploadResp.Response != nil && uploadResp.Response.Name != "":
		return uploadResp.Response.Name, nil
	case uploadResp.Name != "":
		return uploadResp.Name, nil
	default:
		return "", nil
	}
}

func (c *Client) doJSON(ctx context.Context, method, endpoint string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("gemini filesearch: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return newAPIError(0, "request_build", err.Error(), c.apiKey, err)
	}
	req.Header.Set("x-goog-api-key", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return newAPIError(0, "transport", err.Error(), c.apiKey, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return newAPIError(resp.StatusCode, "read_body", err.Error(), c.apiKey, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.parseAPIError(resp.StatusCode, respBytes)
	}

	if out != nil && len(bytes.TrimSpace(respBytes)) > 0 {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return newAPIError(resp.StatusCode, "decode_response", err.Error(), c.apiKey, err)
		}
	}
	return nil
}

func (c *Client) parseAPIError(statusCode int, body []byte) *APIError {
	var env struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Status  string `json:"status"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err == nil && (env.Error.Message != "" || env.Error.Status != "") {
		return newAPIError(statusCode, env.Error.Status, env.Error.Message, c.apiKey, nil)
	}
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = http.StatusText(statusCode)
	}
	return newAPIError(statusCode, "", msg, c.apiKey, nil)
}

func generateID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("doc-%d", time.Now().UnixNano())
	}
	return "doc-" + hex.EncodeToString(b[:])
}

func asAPIError(err error, target **APIError) bool {
	if err == nil {
		return false
	}
	if ae, ok := err.(*APIError); ok {
		*target = ae
		return true
	}
	return false
}

type generateContentResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		GroundingMetadata *struct {
			GroundingChunks []struct {
				RetrievedContext *struct {
					URI             string `json:"uri"`
					Title           string `json:"title"`
					Text            string `json:"text"`
					FileSearchStore string `json:"fileSearchStore"`
					DocumentName    string `json:"documentName"`
				} `json:"retrievedContext"`
			} `json:"groundingChunks"`
			GroundingSupports []struct {
				GroundingChunkIndices []int     `json:"groundingChunkIndices"`
				ConfidenceScores      []float64 `json:"confidenceScores"`
			} `json:"groundingSupports"`
		} `json:"groundingMetadata"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int64 `json:"promptTokenCount"`
		CandidatesTokenCount int64 `json:"candidatesTokenCount"`
		TotalTokenCount      int64 `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}
