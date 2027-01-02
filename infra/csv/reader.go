package csv

import (
	"bufio"
	"bytes"
	"context"
	stdcsv "encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// ReadOptions configura o comportamento da leitura e importação de CSV em streaming.
type ReadOptions struct {
	// Delimiter define o separador de colunas (ex: ',' ou ';').
	// Quando zero, o delimitador é detectado automaticamente via DetectDelimiter.
	Delimiter rune
	// NoHeader indica que a primeira linha já contém dados e não cabeçalhos.
	NoHeader bool
	// TrimSpace remove espaços em branco nas extremidades dos cabeçalhos e valores.
	TrimSpace bool
	// SkipEmptyRows ignora linhas onde todas as colunas estão vazias.
	SkipEmptyRows bool
	// StopOnError interrompe a importação imediatamente ao primeiro erro de linha.
	StopOnError bool
	// MaxRows limita a quantidade máxima de linhas de dados processadas (0 = ilimitado).
	MaxRows int
	// LazyQuotes repassa a configuração LazyQuotes para encoding/csv.Reader.
	LazyQuotes bool
	// FieldsPerRecord repassa FieldsPerRecord para encoding/csv.Reader.
	FieldsPerRecord int
}

// Row representa uma linha lida do arquivo CSV.
type Row struct {
	Line   int
	Values map[string]string
	Raw    []string
}

// Get retorna o valor da coluna informada.
// Faz busca exata primeiro e, se não encontrar, tenta correspondência case-insensitive.
func (r Row) Get(col string) string {
	if len(r.Values) == 0 {
		return ""
	}
	if v, ok := r.Values[col]; ok {
		return v
	}
	target := strings.TrimSpace(col)
	for k, v := range r.Values {
		if strings.EqualFold(strings.TrimSpace(k), target) {
			return v
		}
	}
	return ""
}

// GetAny retorna o primeiro valor não vazio entre os nomes de coluna (aliases) informados.
func (r Row) GetAny(cols ...string) string {
	for _, col := range cols {
		if v := r.Get(col); v != "" {
			return v
		}
	}
	return ""
}

// RowError descreve um erro ocorrido ao processar uma linha específica do CSV.
type RowError struct {
	Line    int
	Field   string
	Message string
	Err     error
}

// Error implementa a interface error.
func (e RowError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("linha %d (campo %s): %s", e.Line, e.Field, e.Message)
	}
	return fmt.Sprintf("linha %d: %s", e.Line, e.Message)
}

// Unwrap retorna o erro subjacente para compatibilidade com errors.Is e errors.As.
func (e RowError) Unwrap() error {
	return e.Err
}

// ImportReport resume o resultado de uma operação de importação em streaming.
type ImportReport struct {
	TotalRows int
	Imported  int
	Skipped   int
	Errors    []RowError
}

// DetectDelimiter detecta automaticamente se o CSV usa vírgula (',') ou ponto e vírgula (';')
// analisando a primeira linha não vazia da amostra, com suporte a BOM UTF-8 e campos entre aspas.
func DetectDelimiter(sample []byte) rune {
	data := bytes.TrimPrefix(sample, utf8BOM)

	var commas, semicolons int
	inQuotes := false
	seenContent := false

	for i := 0; i < len(data); i++ {
		b := data[i]
		if b == '"' {
			inQuotes = !inQuotes
			seenContent = true
			continue
		}
		if !inQuotes && (b == '\n' || b == '\r') {
			if seenContent {
				break
			}
			continue
		}
		if b != ' ' && b != '\t' {
			seenContent = true
		}
		if !inQuotes {
			switch b {
			case ',':
				commas++
			case ';':
				semicolons++
			}
		}
	}

	if semicolons > commas {
		return ';'
	}
	return ','
}

// Import processa um stream CSV linha a linha, convertendo cada Row via mapper e entregando
// o resultado ao sink. Erros individuais são registrados em ImportReport sem abortar o lote,
// exceto quando opts.StopOnError é true ou o contexto é cancelado.
func Import[T any](
	ctx context.Context,
	r io.Reader,
	opts ReadOptions,
	mapper func(Row) (T, error),
	sink func(context.Context, T) error,
) (ImportReport, error) {
	var report ImportReport

	if r == nil {
		return report, errors.New("csv: reader não pode ser nil")
	}
	if mapper == nil {
		return report, errors.New("csv: mapper não pode ser nil")
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}

	br := bufio.NewReader(r)

	// Inspeciona o início do stream para remover BOM UTF-8 e detectar delimitador.
	sample, err := br.Peek(4096)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		return report, err
	}

	if bytes.HasPrefix(sample, utf8BOM) {
		if _, err := br.Discard(len(utf8BOM)); err != nil {
			return report, err
		}
		sample = sample[len(utf8BOM):]
	}

	delim := opts.Delimiter
	if delim == 0 {
		delim = DetectDelimiter(sample)
	}

	cr := stdcsv.NewReader(br)
	cr.Comma = delim
	cr.LazyQuotes = opts.LazyQuotes
	cr.FieldsPerRecord = opts.FieldsPerRecord

	line := 0
	var headers []string

	if !opts.NoHeader {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return report, nil
		}
		if err != nil {
			return report, fmt.Errorf("csv: erro ao ler cabeçalho: %w", err)
		}
		line = 1
		headers = make([]string, len(rec))
		for i, h := range rec {
			if opts.TrimSpace {
				h = strings.TrimSpace(h)
			}
			headers[i] = h
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if opts.MaxRows > 0 && report.TotalRows >= opts.MaxRows {
			break
		}

		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++

		if err != nil {
			report.TotalRows++
			report.Skipped++
			re := RowError{
				Line:    line,
				Message: err.Error(),
				Err:     err,
			}
			report.Errors = append(report.Errors, re)
			if opts.StopOnError {
				return report, re
			}
			continue
		}

		if opts.TrimSpace {
			for i := range rec {
				rec[i] = strings.TrimSpace(rec[i])
			}
		}

		if opts.SkipEmptyRows && isEmptyRecord(rec) {
			report.Skipped++
			continue
		}

		report.TotalRows++

		values := make(map[string]string, len(headers))
		for i, h := range headers {
			if i < len(rec) {
				values[h] = rec[i]
			} else {
				values[h] = ""
			}
		}

		row := Row{
			Line:   line,
			Values: values,
			Raw:    rec,
		}

		item, err := mapper(row)
		if err != nil {
			report.Skipped++
			re := toRowError(line, err)
			report.Errors = append(report.Errors, re)
			if opts.StopOnError {
				return report, re
			}
			continue
		}

		if sink != nil {
			if err := sink(ctx, item); err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return report, ctxErr
				}
				report.Skipped++
				re := toRowError(line, err)
				report.Errors = append(report.Errors, re)
				if opts.StopOnError {
					return report, re
				}
				continue
			}
		}

		report.Imported++
	}

	return report, nil
}

func isEmptyRecord(rec []string) bool {
	for _, v := range rec {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func toRowError(line int, err error) RowError {
	var re RowError
	if errors.As(err, &re) {
		if re.Line == 0 {
			re.Line = line
		}
		if re.Message == "" && re.Err != nil {
			re.Message = re.Err.Error()
		}
		return re
	}
	return RowError{
		Line:    line,
		Message: err.Error(),
		Err:     err,
	}
}
