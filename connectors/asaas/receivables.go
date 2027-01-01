package asaas

import (
	"context"
	"net/http"
)

// ContractualEffectRestriction represents a receivable registration lock
// blocking payment anticipation
// (GET /v3/payments/{id}/contractualEffectRestrictions).
type ContractualEffectRestriction struct {
	// ExternalIdentifier is the registry external identifier.
	ExternalIdentifier string `json:"externalIdentifier"`
	// BeneficiaryCPFCNPJ is the beneficiary CPF or CNPJ holding the lien.
	BeneficiaryCPFCNPJ string `json:"beneficiaryCpfCnpj"`
}

// ListContractualEffectRestrictions lists receivable registration restrictions
// blocking anticipation of payment id
// (GET /v3/payments/{id}/contractualEffectRestrictions).
func (s *PaymentsService) ListContractualEffectRestrictions(ctx context.Context, id string, opts ListOptions) (Page[ContractualEffectRestriction], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[ContractualEffectRestriction]{}, nil, err
	}
	var out Page[ContractualEffectRestriction]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", id, "contractualEffectRestrictions"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[ContractualEffectRestriction]{}, resp, err
	}
	return out, resp, nil
}
