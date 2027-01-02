package csv

import (
	"context"
	stdcsv "encoding/csv"
	"errors"
	"io"
)

// WriteOptions configura o comportamento da exportação de CSV.
type WriteOptions struct {
	// Delimiter define o separador de colunas. Padrão: ','.
	Delimiter rune
	// IncludeBOM grava o marcador BOM UTF-8 (\xef\xbb\xbf) no início do arquivo
	// para garantir acentuação correta ao abrir no Excel.
	IncludeBOM bool
	// SanitizeFormulas aplica SanitizeCell em todas as células exportadas
	// para prevenir ataques de CSV Formula Injection.
	SanitizeFormulas bool
	// UseCRLF utiliza \r\n como quebra de linha.
	UseCRLF bool
}

// SanitizeCell protege uma célula contra CSV Formula Injection prefixando com apóstrofo (')
// valores iniciados por '=', '+', '-', '@', '\t' ou '\r'.
func SanitizeCell(v string) string {
	if v == "" {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	default:
		return v
	}
}

// Export grava os itens em formato CSV no writer informado, respeitando cancelamento
// de contexto, delimitador configurado, BOM UTF-8 opcional e sanitização de fórmulas.
func Export[T any](
	ctx context.Context,
	w io.Writer,
	headers []string,
	items []T,
	rowFn func(T) []string,
	opts WriteOptions,
) error {
	if w == nil {
		return errors.New("csv: writer não pode ser nil")
	}
	if rowFn == nil {
		return errors.New("csv: rowFn não pode ser nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	if opts.IncludeBOM {
		if _, err := w.Write(utf8BOM); err != nil {
			return err
		}
	}

	delim := opts.Delimiter
	if delim == 0 {
		delim = ','
	}

	cw := stdcsv.NewWriter(w)
	cw.Comma = delim
	cw.UseCRLF = opts.UseCRLF

	if len(headers) > 0 {
		if err := cw.Write(prepareRow(headers, opts.SanitizeFormulas)); err != nil {
			return err
		}
	}

	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		cols := rowFn(item)
		if err := cw.Write(prepareRow(cols, opts.SanitizeFormulas)); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

func prepareRow(cols []string, sanitize bool) []string {
	if !sanitize {
		return cols
	}
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = SanitizeCell(c)
	}
	return out
}
