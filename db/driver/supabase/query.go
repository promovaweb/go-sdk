package supabase

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type queryFilter struct {
	col string
	op  string
	val string
}

type queryOrder struct {
	col  string
	desc bool
}

// QueryBuilder constrói consultas SELECT contra a Supabase Data API (PostgREST).
type QueryBuilder struct {
	client    *Client
	table     string
	selectCol string
	filters   []queryFilter
	orders    []queryOrder
	limit     *int
	offset    *int
}

// Select define as colunas retornadas (ex.: "*", "id,name,email").
func (q *QueryBuilder) Select(cols string) *QueryBuilder {
	q.selectCol = strings.TrimSpace(cols)
	return q
}

// Eq adiciona o filtro col=eq.<val>.
func (q *QueryBuilder) Eq(col, val string) *QueryBuilder {
	return q.addFilter(col, "eq", val)
}

// Neq adiciona o filtro col=neq.<val>.
func (q *QueryBuilder) Neq(col, val string) *QueryBuilder {
	return q.addFilter(col, "neq", val)
}

// Gt adiciona o filtro col=gt.<val>.
func (q *QueryBuilder) Gt(col, val string) *QueryBuilder {
	return q.addFilter(col, "gt", val)
}

// Gte adiciona o filtro col=gte.<val>.
func (q *QueryBuilder) Gte(col, val string) *QueryBuilder {
	return q.addFilter(col, "gte", val)
}

// Lt adiciona o filtro col=lt.<val>.
func (q *QueryBuilder) Lt(col, val string) *QueryBuilder {
	return q.addFilter(col, "lt", val)
}

// Lte adiciona o filtro col=lte.<val>.
func (q *QueryBuilder) Lte(col, val string) *QueryBuilder {
	return q.addFilter(col, "lte", val)
}

func (q *QueryBuilder) addFilter(col, op, val string) *QueryBuilder {
	c := strings.TrimSpace(col)
	if c != "" {
		q.filters = append(q.filters, queryFilter{col: c, op: op, val: val})
	}
	return q
}

// Order adiciona ordenação por coluna (ascendente quando desc=false, descendente quando desc=true).
func (q *QueryBuilder) Order(col string, desc bool) *QueryBuilder {
	c := strings.TrimSpace(col)
	if c != "" {
		q.orders = append(q.orders, queryOrder{col: c, desc: desc})
	}
	return q
}

// Limit define o limite máximo de linhas retornadas.
func (q *QueryBuilder) Limit(n int) *QueryBuilder {
	if n >= 0 {
		v := n
		q.limit = &v
	}
	return q
}

// Offset define o deslocamento inicial para paginação.
func (q *QueryBuilder) Offset(n int) *QueryBuilder {
	if n >= 0 {
		v := n
		q.offset = &v
	}
	return q
}

// Execute envia a consulta GET /rest/v1/<table> e decodifica o JSON resultante em out.
func (q *QueryBuilder) Execute(ctx context.Context, out any) error {
	if q.table == "" {
		return ErrMissingTable
	}

	params := url.Values{}
	if q.selectCol != "" {
		params.Set("select", q.selectCol)
	}
	for _, f := range q.filters {
		params.Add(f.col, f.op+"."+f.val)
	}
	if len(q.orders) > 0 {
		orderParts := make([]string, 0, len(q.orders))
		for _, o := range q.orders {
			dir := "asc"
			if o.desc {
				dir = "desc"
			}
			orderParts = append(orderParts, o.col+"."+dir)
		}
		params.Set("order", strings.Join(orderParts, ","))
	}
	if q.limit != nil {
		params.Set("limit", strconv.Itoa(*q.limit))
	}
	if q.offset != nil {
		params.Set("offset", strconv.Itoa(*q.offset))
	}

	endpoint := fmt.Sprintf("%s/rest/v1/%s", q.client.baseURL, url.PathEscape(q.table))
	if encoded := params.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	return q.client.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, out)
}
