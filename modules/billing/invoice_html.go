package billing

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

type invoiceTemplateData struct {
	IssuerName string
	Invoice    Invoice
	Profile    *BillingProfile
	Subtotal   string
	Discount   string
	Tax        string
	Total      string
	Paid       string
	Refunded   string
	DueDate    string
	IssuedDate string
	PaidDate   string
	Lines      []invoiceTemplateLine
}

type invoiceTemplateLine struct {
	Description string
	Kind        string
	Quantity    int64
	UnitPrice   string
	Total       string
}

var invoiceHTMLTmpl = template.Must(template.New("invoice").Parse(`<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Fatura {{.Invoice.Number}}</title>
<style>
  @page { size: A4; margin: 18mm; }
  * { box-sizing: border-box; }
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; color: #111827; margin: 0; padding: 24px; background: #ffffff; font-size: 14px; line-height: 1.5; }
  .sheet { max-width: 800px; margin: 0 auto; }
  .header { display: flex; justify-content: space-between; align-items: flex-start; border-bottom: 2px solid #e5e7eb; padding-bottom: 16px; margin-bottom: 24px; }
  .issuer { font-size: 20px; font-weight: 700; color: #111827; }
  .meta { text-align: right; }
  .meta .number { font-size: 18px; font-weight: 700; }
  .badge { display: inline-block; padding: 2px 10px; border-radius: 999px; font-size: 12px; font-weight: 600; text-transform: uppercase; background: #f3f4f6; color: #374151; margin-top: 4px; }
  .grid { display: flex; justify-content: space-between; gap: 24px; margin-bottom: 24px; }
  .box { flex: 1; }
  .box h3 { margin: 0 0 6px; font-size: 12px; text-transform: uppercase; letter-spacing: 0.05em; color: #6b7280; }
  table { width: 100%; border-collapse: collapse; margin-bottom: 24px; }
  th { text-align: left; font-size: 12px; text-transform: uppercase; color: #6b7280; border-bottom: 1px solid #d1d5db; padding: 8px 6px; }
  td { border-bottom: 1px solid #f3f4f6; padding: 10px 6px; }
  th.num, td.num { text-align: right; white-space: nowrap; }
  .totals { width: 280px; margin-left: auto; }
  .totals tr td { border: none; padding: 4px 6px; }
  .totals tr.grand td { font-weight: 700; font-size: 16px; border-top: 2px solid #111827; padding-top: 8px; }
  .payment { background: #f9fafb; border: 1px solid #e5e7eb; border-radius: 6px; padding: 12px 16px; margin-top: 16px; word-break: break-all; }
  .footer { margin-top: 32px; font-size: 12px; color: #6b7280; text-align: center; border-top: 1px solid #e5e7eb; padding-top: 12px; }
  @media print { body { padding: 0; } }
</style>
</head>
<body>
<div class="sheet">
  <div class="header">
    <div>
      <div class="issuer">{{.IssuerName}}</div>
      <div>Fatura de Cobrança</div>
    </div>
    <div class="meta">
      <div class="number">{{.Invoice.Number}}</div>
      <div class="badge">{{.Invoice.Status}}</div>
    </div>
  </div>

  <div class="grid">
    <div class="box">
      <h3>Cobrado de</h3>
      {{if .Profile}}
        <div><strong>{{.Profile.Name}}</strong></div>
        {{if .Profile.LegalName}}<div>{{.Profile.LegalName}}</div>{{end}}
        {{if .Profile.TaxID}}<div>Doc: {{.Profile.TaxID}}</div>{{end}}
        {{if .Profile.Email}}<div>{{.Profile.Email}}</div>{{end}}
        {{if .Profile.Address}}<div>{{.Profile.Address}}</div>{{end}}
      {{else}}
        <div>{{.Invoice.Subject.Key}}</div>
      {{end}}
    </div>
    <div class="box" style="text-align:right;">
      <h3>Datas</h3>
      <div>Emissão: {{.IssuedDate}}</div>
      <div>Vencimento: {{.DueDate}}</div>
      {{if .PaidDate}}<div>Pago em: {{.PaidDate}}</div>{{end}}
    </div>
  </div>

  <table>
    <thead>
      <tr>
        <th>Descrição</th>
        <th>Tipo</th>
        <th class="num">Qtd</th>
        <th class="num">Unitário</th>
        <th class="num">Total</th>
      </tr>
    </thead>
    <tbody>
      {{range .Lines}}
      <tr>
        <td>{{.Description}}</td>
        <td>{{.Kind}}</td>
        <td class="num">{{.Quantity}}</td>
        <td class="num">{{.UnitPrice}}</td>
        <td class="num">{{.Total}}</td>
      </tr>
      {{end}}
    </tbody>
  </table>

  <table class="totals">
    <tr><td>Subtotal</td><td class="num">{{.Subtotal}}</td></tr>
    {{if gt .Invoice.DiscountCents 0}}<tr><td>Desconto</td><td class="num">-{{.Discount}}</td></tr>{{end}}
    {{if gt .Invoice.TaxCents 0}}<tr><td>Impostos</td><td class="num">{{.Tax}}</td></tr>{{end}}
    <tr class="grand"><td>Total</td><td class="num">{{.Total}}</td></tr>
    {{if gt .Invoice.PaidCents 0}}<tr><td>Pago</td><td class="num">{{.Paid}}</td></tr>{{end}}
    {{if gt .Invoice.RefundedCents 0}}<tr><td>Reembolsado</td><td class="num">{{.Refunded}}</td></tr>{{end}}
  </table>

  {{if or .Invoice.PaymentURL .Invoice.PixPayload .Invoice.BoletoLine}}
  <div class="payment">
    <strong>Instruções de Pagamento</strong>
    {{if .Invoice.PaymentURL}}<div>Link: {{.Invoice.PaymentURL}}</div>{{end}}
    {{if .Invoice.PixPayload}}<div>PIX Copia e Cola: {{.Invoice.PixPayload}}</div>{{end}}
    {{if .Invoice.BoletoLine}}<div>Linha Digitável: {{.Invoice.BoletoLine}}</div>{{end}}
  </div>
  {{end}}

  <div class="footer">Documento gerado eletronicamente por {{.IssuerName}}.</div>
</div>
</body>
</html>
`))

// RenderInvoiceHTML renders a clean, responsive HTML document with @page CSS
// ready to be converted to PDF by a browser rendering engine.
func RenderInvoiceHTML(inv Invoice, profile *BillingProfile, issuerName string) (string, error) {
	if strings.TrimSpace(inv.Number) == "" {
		return "", fmt.Errorf("%w: invoice number is required", ErrInvalidInput)
	}
	if strings.TrimSpace(issuerName) == "" {
		issuerName = "Billing"
	}
	cur := inv.Currency
	if cur == "" {
		cur = "BRL"
	}

	lines := make([]invoiceTemplateLine, len(inv.Lines))
	for i, l := range inv.Lines {
		lines[i] = invoiceTemplateLine{
			Description: l.Description,
			Kind:        string(l.Kind),
			Quantity:    l.Quantity,
			UnitPrice:   FormatCents(l.UnitPriceCents, cur),
			Total:       FormatCents(l.TotalCents, cur),
		}
	}

	paidDate := ""
	if inv.PaidAt != nil {
		paidDate = inv.PaidAt.UTC().Format("02/01/2006")
	}

	data := invoiceTemplateData{
		IssuerName: issuerName,
		Invoice:    inv,
		Profile:    profile,
		Subtotal:   FormatCents(inv.SubtotalCents, cur),
		Discount:   FormatCents(inv.DiscountCents, cur),
		Tax:        FormatCents(inv.TaxCents, cur),
		Total:      FormatCents(inv.TotalCents, cur),
		Paid:       FormatCents(inv.PaidCents, cur),
		Refunded:   FormatCents(inv.RefundedCents, cur),
		DueDate:    inv.DueAt.UTC().Format("02/01/2006"),
		IssuedDate: inv.CreatedAt.UTC().Format("02/01/2006"),
		PaidDate:   paidDate,
		Lines:      lines,
	}

	var buf bytes.Buffer
	if err := invoiceHTMLTmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
