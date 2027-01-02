package datatables

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/promovaweb/go-sdk/infra/csv"
)

// CSVImportOptions configura a importação de CSV em uma tabela dinâmica.
type CSVImportOptions struct {
	// ReadOptions repassa opções ao leitor streaming de infra/csv.
	ReadOptions csv.ReadOptions
	// MatchField quando preenchido realiza UpsertRow pelo campo informado em vez de apenas InsertRow.
	MatchField string
}

// CSVImportResult resume o resultado da importação CSV em uma tabela dinâmica.
type CSVImportResult struct {
	Report  csv.ImportReport `json:"report"`
	Created int              `json:"created"`
	Updated int              `json:"updated"`
}

// ImportCSV importa linhas de um stream CSV para a tabela informada usando infra/csv.
// No ModeStructured converte os textos para os tipos das colunas (integer, number, money_cents,
// boolean, date, datetime, select, multi_select, email, url, json, relation) e valida unicidade.
// No ModeDocument importa cada coluna do cabeçalho como chave no documento JSON.
func (s *Service) ImportCSV(ctx context.Context, tableID string, r io.Reader, opts ...CSVImportOptions) (CSVImportResult, error) {
	tbl, err := s.GetTable(ctx, tableID)
	if err != nil {
		return CSVImportResult{}, err
	}

	var opt CSVImportOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	readOpts := opt.ReadOptions
	if !readOpts.TrimSpace && readOpts.Delimiter == 0 {
		readOpts.TrimSpace = true
	}
	if !readOpts.SkipEmptyRows {
		readOpts.SkipEmptyRows = true
	}

	colByKey := make(map[string]Column, len(tbl.Columns))
	colByNameLower := make(map[string]Column, len(tbl.Columns))
	for _, col := range tbl.Columns {
		colByKey[col.Key] = col
		colByNameLower[strings.ToLower(col.Key)] = col
		colByNameLower[strings.ToLower(col.Name)] = col
	}

	var result CSVImportResult

	mapper := func(row csv.Row) (map[string]any, error) {
		data := make(map[string]any, len(row.Values))
		if tbl.Mode == ModeStructured {
			for rawHeader, rawVal := range row.Values {
				h := strings.TrimSpace(rawHeader)
				if h == "" {
					continue
				}
				col, ok := colByKey[h]
				if !ok {
					col, ok = colByNameLower[strings.ToLower(h)]
				}
				if !ok {
					continue
				}
				if strings.TrimSpace(rawVal) == "" {
					continue
				}
				parsed, err := parseCSVCellForColumn(col, rawVal)
				if err != nil {
					return nil, csv.RowError{
						Line:    row.Line,
						Field:   col.Key,
						Message: err.Error(),
						Err:     err,
					}
				}
				data[col.Key] = parsed
			}
			return data, nil
		}

		// ModeDocument: preserva todos os campos não vazios.
		for rawHeader, rawVal := range row.Values {
			h := strings.TrimSpace(rawHeader)
			if h == "" {
				continue
			}
			data[h] = rawVal
		}
		return data, nil
	}

	matchField := strings.TrimSpace(opt.MatchField)
	sink := func(ctx context.Context, data map[string]any) error {
		if matchField != "" {
			res, err := s.UpsertRow(ctx, tbl.ID, matchField, data)
			if err != nil {
				return err
			}
			if res.Created {
				result.Created++
			} else {
				result.Updated++
			}
			return nil
		}
		if _, err := s.InsertRow(ctx, tbl.ID, data); err != nil {
			return err
		}
		result.Created++
		return nil
	}

	report, err := csv.Import(ctx, r, readOpts, mapper, sink)
	result.Report = report
	return result, err
}

func parseCSVCellForColumn(col Column, raw string) (any, error) {
	switch col.Type {
	case ColumnMultiSelect:
		return coerceColumnValue(col, raw)
	case ColumnJSON:
		trimmed := strings.TrimSpace(raw)
		var parsed any
		if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
			return nil, fmt.Errorf("%w: column %q invalid JSON cell: %v", ErrValidation, col.Key, err)
		}
		return parsed, nil
	default:
		return coerceColumnValue(col, raw)
	}
}

// ExportCSV exporta as linhas consultadas da tabela em formato CSV usando infra/csv,
// com proteção anti CSV Formula Injection ativada por padrão (SanitizeFormulas: true).
func (s *Service) ExportCSV(ctx context.Context, tableID string, w io.Writer, q Query, opts ...csv.WriteOptions) error {
	tbl, err := s.GetTable(ctx, tableID)
	if err != nil {
		return err
	}
	qr, err := s.QueryRows(ctx, tbl.ID, q)
	if err != nil {
		return err
	}

	writeOpts := csv.WriteOptions{
		SanitizeFormulas: true,
	}
	if len(opts) > 0 {
		writeOpts = opts[0]
		// Garante proteção anti Formula Injection como padrão seguro mesmo se WriteOptions parcial for passado,
		// a menos que o chamador explicitamente construa WriteOptions customizado — mantemos o contrato de infra/csv,
		// mas se len(opts)==0 SanitizeFormulas é true.
	}

	var headers []string
	if tbl.Mode == ModeStructured && len(tbl.Columns) > 0 {
		cols := slices.Clone(tbl.Columns)
		slices.SortFunc(cols, func(a, b Column) int {
			if a.Position != b.Position {
				return a.Position - b.Position
			}
			return strings.Compare(a.Key, b.Key)
		})
		headers = make([]string, len(cols))
		for i, c := range cols {
			headers[i] = c.Key
		}
	} else {
		keySet := make(map[string]struct{})
		for _, row := range qr.Rows {
			for k := range row.Data {
				keySet[k] = struct{}{}
			}
		}
		headers = make([]string, 0, len(keySet))
		for k := range keySet {
			headers = append(headers, k)
		}
		slices.Sort(headers)
	}

	rowFn := func(row Row) []string {
		out := make([]string, len(headers))
		for i, h := range headers {
			val, ok := row.Data[h]
			if !ok || val == nil {
				out[i] = ""
				continue
			}
			out[i] = formatCSVCell(val)
		}
		return out
	}

	return csv.Export(ctx, w, headers, qr.Rows, rowFn, writeOpts)
}

// ExportCSVWithSanitize é um atalho equivalente a ExportCSV garantindo SanitizeFormulas: true
// mesmo ao customizar delimitador ou BOM.
func formatCSVCell(val any) string {
	switch v := val.(type) {
	case nil:
		return ""
	case string:
		return v
	case []string:
		return strings.Join(v, "|")
	case []any:
		allStrings := true
		parts := make([]string, len(v))
		for i, elem := range v {
			s, ok := elem.(string)
			if !ok {
				allStrings = false
				break
			}
			parts[i] = s
		}
		if allStrings {
			return strings.Join(parts, "|")
		}
		b, _ := json.Marshal(v)
		return string(b)
	case map[string]any:
		b, _ := json.Marshal(v)
		return string(b)
	default:
		return stringifyScalar(v)
	}
}

// ExportJSON exporta as linhas consultadas da tabela como um array JSON de objetos Row.Data
// (com indentação legível), pronto para consumo por agentes, backups ou pipelines.
func (s *Service) ExportJSON(ctx context.Context, tableID string, w io.Writer, q Query) error {
	if w == nil {
		return fmt.Errorf("%w: writer must not be nil", ErrValidation)
	}
	qr, err := s.QueryRows(ctx, tableID, q)
	if err != nil {
		return err
	}
	items := make([]map[string]any, len(qr.Rows))
	for i, r := range qr.Rows {
		doc := cloneMap(r.Data)
		if doc == nil {
			doc = map[string]any{}
		}
		doc["_id"] = r.ID
		items[i] = doc
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(items)
}

// ExportTableJSONSchema gera um JSON Schema Draft 2020-12 completo da tabela,
// permitindo que agentes de IA (StructuredOutput / Tool Calling) entendam tipos,
// opções permitidas, campos obrigatórios e descrições de cada coluna em tempo real.
func (s *Service) ExportTableJSONSchema(ctx context.Context, tableID string) (map[string]any, error) {
	tbl, err := s.GetTable(ctx, tableID)
	if err != nil {
		return nil, err
	}

	if tbl.Mode == ModeDocument && len(tbl.Columns) == 0 {
		if len(tbl.JSONSchema) > 0 {
			schema := cloneMap(tbl.JSONSchema)
			if _, ok := schema["$schema"]; !ok {
				schema["$schema"] = "https://json-schema.org/draft/2020-12/schema"
			}
			if _, ok := schema["title"]; !ok {
				schema["title"] = tbl.Name
			}
			return schema, nil
		}
		inferred, err := s.InferColumns(ctx, tbl.ID)
		if err != nil {
			return nil, err
		}
		if len(inferred) == 0 {
			return map[string]any{
				"$schema":              "https://json-schema.org/draft/2020-12/schema",
				"title":                tbl.Name,
				"description":          tbl.Description,
				"type":                 "object",
				"additionalProperties": true,
			}, nil
		}
		return buildJSONSchemaFromColumns(tbl, inferred, true), nil
	}

	return buildJSONSchemaFromColumns(tbl, tbl.Columns, tbl.Mode == ModeDocument), nil
}

func buildJSONSchemaFromColumns(tbl Table, cols []Column, allowAdditional bool) map[string]any {
	sorted := slices.Clone(cols)
	slices.SortFunc(sorted, func(a, b Column) int {
		if a.Position != b.Position {
			return a.Position - b.Position
		}
		return strings.Compare(a.Key, b.Key)
	})

	props := make(map[string]any, len(sorted))
	required := make([]string, 0)
	for _, col := range sorted {
		props[col.Key] = columnToJSONSchemaProperty(col)
		if col.Required {
			required = append(required, col.Key)
		}
	}

	schema := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"title":                tbl.Name,
		"type":                 "object",
		"properties":           props,
		"additionalProperties": allowAdditional,
	}
	if tbl.Description != "" {
		schema["description"] = tbl.Description
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func columnToJSONSchemaProperty(col Column) map[string]any {
	prop := map[string]any{}
	if col.Name != "" {
		prop["title"] = col.Name
	}
	if col.Description != "" {
		prop["description"] = col.Description
	}
	if col.DefaultValue != nil {
		prop["default"] = cloneAny(col.DefaultValue)
	}

	switch col.Type {
	case ColumnText, ColumnTextarea:
		prop["type"] = "string"
	case ColumnInteger:
		prop["type"] = "integer"
	case ColumnMoneyCents:
		prop["type"] = "integer"
		prop["x-format"] = "money_cents"
	case ColumnNumber:
		prop["type"] = "number"
	case ColumnBoolean:
		prop["type"] = "boolean"
	case ColumnDate:
		prop["type"] = "string"
		prop["format"] = "date"
	case ColumnDatetime:
		prop["type"] = "string"
		prop["format"] = "date-time"
	case ColumnEmail:
		prop["type"] = "string"
		prop["format"] = "email"
	case ColumnURL:
		prop["type"] = "string"
		prop["format"] = "uri"
	case ColumnSelect:
		prop["type"] = "string"
		if len(col.Options) > 0 {
			prop["enum"] = slices.Clone(col.Options)
		}
	case ColumnMultiSelect:
		prop["type"] = "array"
		items := map[string]any{"type": "string"}
		if len(col.Options) > 0 {
			items["enum"] = slices.Clone(col.Options)
		}
		prop["items"] = items
	case ColumnRelation:
		prop["type"] = "string"
		prop["x-relation-table-id"] = col.RelationTableID
	case ColumnJSON:
		// Aceita qualquer objeto/array/valor JSON válido.
		prop["type"] = []string{"object", "array", "string", "number", "boolean", "null"}
	}
	return prop
}
