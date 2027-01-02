package contacts

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/csv"
)

// DeduplicateStrategy define como a importação CSV deduplica contatos no mesmo tenant.
type DeduplicateStrategy string

const (
	// DeduplicateEmailOrPhone tenta deduplicar por e-mail primeiro e, na ausência, por telefone.
	DeduplicateEmailOrPhone DeduplicateStrategy = "email_or_phone"
	// DeduplicateEmail deduplica exclusivamente por e-mail.
	DeduplicateEmail DeduplicateStrategy = "email"
	// DeduplicatePhone deduplica exclusivamente por telefone.
	DeduplicatePhone DeduplicateStrategy = "phone"
	// DeduplicateNone desativa upsert automático e cria novos contatos diretamente.
	DeduplicateNone DeduplicateStrategy = "none"
)

// ImportOptions configura a importação de contatos via CSV.
type ImportOptions struct {
	// ReadOptions repassa opções de leitura ao leitor streaming de infra/csv.
	ReadOptions csv.ReadOptions
	// Deduplicate define a estratégia de deduplicação (padrão: DeduplicateEmailOrPhone).
	Deduplicate DeduplicateStrategy
	// DefaultTags são adicionadas a todos os contatos importados.
	DefaultTags []string
	// DefaultOwnerID é aplicado quando a linha CSV não especifica owner_id.
	DefaultOwnerID string
}

// ImportResult resume o resultado da importação CSV de contatos.
type ImportResult struct {
	Report  csv.ImportReport
	Created int
	Updated int
}

var knownCSVColumns = map[string]struct{}{
	"id": {}, "name": {}, "nome": {}, "email": {}, "e-mail": {},
	"phone": {}, "telefone": {}, "celular": {}, "whatsapp": {},
	"handle": {}, "arroba": {}, "usuario": {}, "username": {},
	"company": {}, "empresa": {}, "role": {}, "cargo": {},
	"owner_id": {}, "owner": {}, "responsavel": {},
	"tags": {}, "etiquetas": {}, "notes": {}, "notas": {}, "observacoes": {},
}

// ImportCSV importa contatos a partir de um stream CSV usando infra/csv.
// Suporta detecção automática de delimitador (',' ou ';') e BOM UTF-8.
func (s *Service) ImportCSV(ctx context.Context, r io.Reader, opts ImportOptions) (ImportResult, error) {
	if _, err := requireTenant(ctx); err != nil {
		return ImportResult{}, err
	}

	readOpts := opts.ReadOptions
	if !readOpts.TrimSpace {
		readOpts.TrimSpace = true
	}
	if !readOpts.SkipEmptyRows {
		readOpts.SkipEmptyRows = true
	}

	strategy := opts.Deduplicate
	if strategy == "" {
		strategy = DeduplicateEmailOrPhone
	}

	var result ImportResult

	mapper := func(row csv.Row) (Contact, error) {
		c := Contact{
			Name:    row.GetAny("name", "nome"),
			Email:   row.GetAny("email", "e-mail"),
			Phone:   row.GetAny("phone", "telefone", "celular", "whatsapp"),
			Handle:  row.GetAny("handle", "arroba", "usuario", "username"),
			Company: row.GetAny("company", "empresa"),
			Role:    row.GetAny("role", "cargo"),
			OwnerID: row.GetAny("owner_id", "owner", "responsavel"),
			Notes:   row.GetAny("notes", "notas", "observacoes"),
		}
		if c.OwnerID == "" {
			c.OwnerID = opts.DefaultOwnerID
		}

		rawTags := row.GetAny("tags", "etiquetas")
		var tags []string
		if rawTags != "" {
			tags = append(tags, splitTags(rawTags)...)
		}
		if len(opts.DefaultTags) > 0 {
			tags = append(tags, opts.DefaultTags...)
		}
		c.Tags = NormalizeTags(tags)

		for k, v := range row.Values {
			key := strings.TrimSpace(k)
			if key == "" || strings.TrimSpace(v) == "" {
				continue
			}
			if _, known := knownCSVColumns[strings.ToLower(key)]; known {
				continue
			}
			if c.CustomFields == nil {
				c.CustomFields = make(map[string]string)
			}
			c.CustomFields[key] = strings.TrimSpace(v)
		}

		return c, nil
	}

	sink := func(ctx context.Context, c Contact) error {
		switch strategy {
		case DeduplicateEmail:
			if NormalizeEmail(c.Email) != "" {
				_, created, err := s.UpsertByEmail(ctx, c)
				if err != nil {
					return err
				}
				if created {
					result.Created++
				} else {
					result.Updated++
				}
				return nil
			}
		case DeduplicatePhone:
			if NormalizePhone(c.Phone) != "" {
				_, created, err := s.UpsertByPhone(ctx, c)
				if err != nil {
					return err
				}
				if created {
					result.Created++
				} else {
					result.Updated++
				}
				return nil
			}
		case DeduplicateEmailOrPhone:
			if NormalizeEmail(c.Email) != "" {
				_, created, err := s.UpsertByEmail(ctx, c)
				if err != nil {
					return err
				}
				if created {
					result.Created++
				} else {
					result.Updated++
				}
				return nil
			}
			if NormalizePhone(c.Phone) != "" {
				_, created, err := s.UpsertByPhone(ctx, c)
				if err != nil {
					return err
				}
				if created {
					result.Created++
				} else {
					result.Updated++
				}
				return nil
			}
		}

		if _, err := s.Create(ctx, c); err != nil {
			return err
		}
		result.Created++
		return nil
	}

	report, err := csv.Import(ctx, r, readOpts, mapper, sink)
	result.Report = report
	return result, err
}

// ExportCSV exporta os contatos filtrados do tenant para um stream CSV usando infra/csv.
// Por padrão, ativa proteção contra CSV Formula Injection (SanitizeFormulas: true).
func (s *Service) ExportCSV(ctx context.Context, w io.Writer, filter Filter, opts ...csv.WriteOptions) error {
	items, err := s.List(ctx, filter)
	if err != nil {
		return err
	}

	writeOpts := csv.WriteOptions{
		SanitizeFormulas: true,
	}
	if len(opts) > 0 {
		writeOpts = opts[0]
	}

	headers := []string{
		"id",
		"name",
		"email",
		"phone",
		"handle",
		"company",
		"role",
		"owner_id",
		"tags",
		"notes",
		"created_at",
		"updated_at",
	}

	rowFn := func(c Contact) []string {
		return []string{
			c.ID,
			c.Name,
			c.Email,
			c.Phone,
			c.Handle,
			c.Company,
			c.Role,
			c.OwnerID,
			strings.Join(c.Tags, "|"),
			c.Notes,
			formatTime(c.CreatedAt),
			formatTime(c.UpdatedAt),
		}
	}

	return csv.Export(ctx, w, headers, items, rowFn, writeOpts)
}

func splitTags(raw string) []string {
	sep := ","
	if strings.Contains(raw, "|") {
		sep = "|"
	}
	parts := strings.Split(raw, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
