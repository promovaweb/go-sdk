package router

import (
	"encoding/json"
	"errors"
	"net/http"
)

// ErrEmptyBody indica que a requisição não possui corpo para decodificação JSON.
var ErrEmptyBody = errors.New("router: empty request body")

// ErrorBody descreve o payload de erro padronizado em respostas JSON.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorResponse encapsula um ErrorBody sob a chave "error".
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type decodeConfig struct {
	disallowUnknownFields bool
}

// DecodeOption configura o comportamento de DecodeJSON.
type DecodeOption func(*decodeConfig)

// DisallowUnknownFields rejeita campos JSON desconhecidos que não existem no tipo destino.
func DisallowUnknownFields() DecodeOption {
	return func(c *decodeConfig) {
		c.disallowUnknownFields = true
	}
}

// Param retorna o valor de um parâmetro de caminho (r.PathValue(name)).
func Param(r *http.Request, name string) string {
	if r == nil {
		return ""
	}
	return r.PathValue(name)
}

// DecodeJSON lê e decodifica o corpo JSON da requisição para o tipo T.
// Quando maxBytes > 0, aplica http.MaxBytesReader para limitar o tamanho lido.
func DecodeJSON[T any](r *http.Request, maxBytes int64, opts ...DecodeOption) (T, error) {
	var zero T
	if r == nil || r.Body == nil {
		return zero, ErrEmptyBody
	}

	var cfg decodeConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	body := r.Body
	if maxBytes > 0 {
		body = http.MaxBytesReader(nil, r.Body, maxBytes)
	}

	dec := json.NewDecoder(body)
	if cfg.disallowUnknownFields {
		dec.DisallowUnknownFields()
	}

	var out T
	if err := dec.Decode(&out); err != nil {
		return zero, err
	}
	return out, nil
}

// JSON serializa data como JSON e escreve a resposta com o status HTTP informado.
func JSON(w http.ResponseWriter, status int, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, err = w.Write(payload)
	return err
}

// Error escreve uma resposta de erro JSON estruturada no formato {"error":{"code":...,"message":...}}.
func Error(w http.ResponseWriter, status int, code, message string) error {
	return JSON(w, status, ErrorResponse{
		Error: ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

// NoContent escreve o status HTTP 204 No Content sem corpo.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}
