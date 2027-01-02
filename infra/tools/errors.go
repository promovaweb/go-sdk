package tools

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	// ErrBinaryNotFound indica que o binario externo nao foi encontrado no PATH.
	ErrBinaryNotFound = errors.New("tools: binary not found")

	// ErrToolNotRegistered indica que a ferramenta solicitada nao esta registrada no Registry.
	ErrToolNotRegistered = errors.New("tools: tool not registered")

	// ErrTimeout indica que a execucao excedeu o tempo limite total configurado.
	ErrTimeout = errors.New("tools: execution timeout")

	// ErrIdleTimeout indica que o processo ficou sem emitir saida acima do limite de inatividade.
	ErrIdleTimeout = errors.New("tools: idle timeout")

	// ErrOutputLimitExceeded indica que a saida do processo excedeu MaxOutputBytes.
	ErrOutputLimitExceeded = errors.New("tools: output limit exceeded")

	// ErrInvalidInput indica que os parametros fornecidos para execucao sao invalidos.
	ErrInvalidInput = errors.New("tools: invalid input")
)

// BinaryNotFoundError detalha um binario ausente junto com dicas de instalacao.
type BinaryNotFoundError struct {
	Tool         string
	Binary       string
	InstallHints map[string]string
}

// Error formata a mensagem incluindo o nome do binario e comandos de instalacao.
func (e *BinaryNotFoundError) Error() string {
	var b strings.Builder
	b.WriteString(ErrBinaryNotFound.Error())
	if e.Binary != "" {
		fmt.Fprintf(&b, ": %s", e.Binary)
	}
	if len(e.InstallHints) > 0 {
		keys := make([]string, 0, len(e.InstallHints))
		for k := range e.InstallHints {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s: %s", k, e.InstallHints[k]))
		}
		fmt.Fprintf(&b, " (install: %s)", strings.Join(parts, "; "))
	}
	return b.String()
}

// Unwrap permite usar errors.Is(err, ErrBinaryNotFound).
func (e *BinaryNotFoundError) Unwrap() error {
	return ErrBinaryNotFound
}
