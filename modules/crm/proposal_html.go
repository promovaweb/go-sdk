package crm

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

// FormatCents formats an int64 cent value into a human-readable currency string
// without using floating-point arithmetic.
func FormatCents(cents int64, currency string) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	major := cents / 100
	minor := cents % 100

	prefix := strings.ToUpper(strings.TrimSpace(currency))
	switch prefix {
	case "", "BRL":
		prefix = "R$"
	case "USD":
		prefix = "US$"
	case "EUR":
		prefix = "€"
	}

	sign := ""
	if neg {
		sign = "-"
	}
	if prefix == "R$" || prefix == "€" {
		return fmt.Sprintf("%s%s %d,%02d", sign, prefix, major, minor)
	}
	return fmt.Sprintf("%s%s %d.%02d", sign, prefix, major, minor)
}

type proposalTemplateData struct {
	IssuerName string
	Proposal   Proposal
	Company    *Company
	IssuedDate string
	ValidUntil string
	Subtotal   string
	Discount   string
	Total      string
	Items      []proposalTemplateItem
}

type proposalTemplateItem struct {
	Description string
	Quantity    int64
	UnitPrice   string
	Discount    string
	Total       string
}

var proposalHTMLTemplate = template.Must(template.New("proposal").Parse(`<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<title>Proposta {{.Proposal.Number}}</title>
<style>
  @page {
    size: A4;
    margin: 20mm 16mm;
  }
  body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    color: #111827;
    font-size: 13px;
    line-height: 1.5;
    margin: 0;
  }
  .header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    border-bottom: 2px solid #111827;
    padding-bottom: 14px;
    margin-bottom: 20px;
  }
  .issuer {
    font-size: 20px;
    font-weight: 700;
  }
  .meta {
    text-align: right;
    font-size: 12px;
    color: #374151;
  }
  .badge {
    display: inline-block;
    padding: 2px 8px;
    border-radius: 4px;
    background: #f3f4f6;
    font-weight: 600;
    text-transform: uppercase;
    font-size: 11px;
  }
  .section {
    margin-bottom: 20px;
  }
  .section-title {
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    color: #6b7280;
    margin-bottom: 6px;
  }
  table {
    width: 100%;
    border-collapse: collapse;
    margin-top: 8px;
  }
  th, td {
    border-bottom: 1px solid #e5e7eb;
    padding: 8px 6px;
    text-align: left;
  }
  th {
    background: #f9fafb;
    font-size: 12px;
    text-transform: uppercase;
    color: #4b5563;
  }
  .num {
    text-align: right;
    white-space: nowrap;
  }
  .totals {
    margin-left: auto;
    width: 280px;
    margin-top: 16px;
  }
  .totals td {
    border: none;
    padding: 4px 6px;
  }
  .totals .grand td {
    border-top: 2px solid #111827;
    font-weight: 700;
    font-size: 15px;
    padding-top: 8px;
  }
  .notes {
    background: #f9fafb;
    border: 1px solid #e5e7eb;
    border-radius: 6px;
    padding: 12px;
    white-space: pre-wrap;
  }
</style>
</head>
<body>
  <div class="header">
    <div>
      <div class="issuer">{{.IssuerName}}</div>
      <div>Proposta Comercial</div>
    </div>
    <div class="meta">
      <div><strong>{{.Proposal.Number}}</strong> (v{{.Proposal.Version}})</div>
      <div>Status: <span class="badge">{{.Proposal.Status}}</span></div>
      <div>Emissão: {{.IssuedDate}}</div>
      {{if .ValidUntil}}<div>Validade: {{.ValidUntil}}</div>{{end}}
    </div>
  </div>

  {{if .Company}}
  <div class="section">
    <div class="section-title">Cliente</div>
    <div><strong>{{.Company.Name}}</strong>{{if .Company.LegalName}} ({{.Company.LegalName}}){{end}}</div>
    {{if .Company.TaxID}}<div>Documento: {{.Company.TaxID}}</div>{{end}}
    {{if .Company.Domain}}<div>Domínio: {{.Company.Domain}}</div>{{end}}
  </div>
  {{end}}

  <div class="section">
    <div class="section-title">Itens da Proposta</div>
    <table>
      <thead>
        <tr>
          <th>Descrição</th>
          <th class="num">Qtd</th>
          <th class="num">Unitário</th>
          <th class="num">Desconto</th>
          <th class="num">Total</th>
        </tr>
      </thead>
      <tbody>
        {{range .Items}}
        <tr>
          <td>{{.Description}}</td>
          <td class="num">{{.Quantity}}</td>
          <td class="num">{{.UnitPrice}}</td>
          <td class="num">{{.Discount}}</td>
          <td class="num">{{.Total}}</td>
        </tr>
        {{end}}
      </tbody>
    </table>

    <table class="totals">
      <tr>
        <td>Subtotal</td>
        <td class="num">{{.Subtotal}}</td>
      </tr>
      {{if gt .Proposal.DiscountCents 0}}
      <tr>
        <td>Desconto</td>
        <td class="num">-{{.Discount}}</td>
      </tr>
      {{end}}
      <tr class="grand">
        <td>Total</td>
        <td class="num">{{.Total}}</td>
      </tr>
    </table>
  </div>

  {{if .Proposal.Notes}}
  <div class="section">
    <div class="section-title">Observações e Condições</div>
    <div class="notes">{{.Proposal.Notes}}</div>
  </div>
  {{end}}
</body>
</html>
`))

// RenderProposalHTML renders a commercial proposal into standalone HTML with
// CSS @page print rules ready to be converted to PDF via infra/pdf.
func RenderProposalHTML(p Proposal, company *Company, issuerName string) (string, error) {
	if strings.TrimSpace(p.Number) == "" {
		return "", fmt.Errorf("%w: proposal number is required", ErrInvalidInput)
	}
	if strings.TrimSpace(issuerName) == "" {
		issuerName = "Proposta Comercial"
	}

	items := make([]proposalTemplateItem, 0, len(p.Items))
	for _, it := range p.Items {
		items = append(items, proposalTemplateItem{
			Description: it.Description,
			Quantity:    it.Quantity,
			UnitPrice:   FormatCents(it.UnitPriceCents, p.Currency),
			Discount:    FormatCents(it.DiscountCents, p.Currency),
			Total:       FormatCents(it.TotalCents, p.Currency),
		})
	}

	validUntil := ""
	if p.ValidUntil != nil {
		validUntil = p.ValidUntil.UTC().Format("02/01/2006")
	}

	data := proposalTemplateData{
		IssuerName: issuerName,
		Proposal:   p,
		Company:    company,
		IssuedDate: p.CreatedAt.UTC().Format("02/01/2006"),
		ValidUntil: validUntil,
		Subtotal:   FormatCents(p.SubtotalCents, p.Currency),
		Discount:   FormatCents(p.DiscountCents, p.Currency),
		Total:      FormatCents(p.TotalCents, p.Currency),
		Items:      items,
	}

	var buf bytes.Buffer
	if err := proposalHTMLTemplate.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
