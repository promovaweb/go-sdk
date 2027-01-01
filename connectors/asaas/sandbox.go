package asaas

import (
	"context"
	"net/http"
)

// SandboxUpdateAccountOpeningPermissionRequest updates the BC Protege+ status
// in sandbox (POST /v3/sandbox/myAccount/accountOpeningPermission/updateStatus).
type SandboxUpdateAccountOpeningPermissionRequest struct {
	// Status is the simulated BC Protege+ status (required).
	Status string `json:"status"`
}

// SandboxService provides sandbox-only simulation actions (/v3/sandbox/...).
// Every method returns [ErrSandboxOnly] locally without making an HTTP request
// when the [Client] is configured for [Production]. It is safe for concurrent
// use.
type SandboxService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// requireSandbox fails locally when the client environment is Production.
func (s *SandboxService) requireSandbox() error {
	if s.client.env == Production {
		return ErrSandboxOnly
	}
	return nil
}

// ApproveAccount approves the sandbox account
// (POST /v3/sandbox/myAccount/approve).
func (s *SandboxService) ApproveAccount(ctx context.Context) (MyAccountStatus, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return MyAccountStatus{}, nil, err
	}
	var out MyAccountStatus
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "myAccount", "approve"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return MyAccountStatus{}, resp, err
	}
	return out, resp, nil
}

// UpdateAccountOpeningPermissionStatus simulates a BC Protege+ status change
// (POST /v3/sandbox/myAccount/accountOpeningPermission/updateStatus).
func (s *SandboxService) UpdateAccountOpeningPermissionStatus(ctx context.Context, in SandboxUpdateAccountOpeningPermissionRequest) (AccountOpeningPermission, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return AccountOpeningPermission{}, nil, err
	}
	var out AccountOpeningPermission
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "myAccount", "accountOpeningPermission", "updateStatus"},
		body:         in,
	}, &out)
	if err != nil {
		return AccountOpeningPermission{}, resp, err
	}
	return out, resp, nil
}

// ConfirmPayment simulates payment confirmation in sandbox
// (POST /v3/sandbox/payment/{id}/confirm).
func (s *SandboxService) ConfirmPayment(ctx context.Context, paymentID string) (Payment, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return Payment{}, nil, err
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "confirm"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// ForceOverdue forces a payment into overdue status in sandbox
// (POST /v3/sandbox/payment/{id}/overdue).
func (s *SandboxService) ForceOverdue(ctx context.Context, paymentID string) (Payment, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return Payment{}, nil, err
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "overdue"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// SimulateChargeback starts a simulated chargeback in sandbox
// (POST /v3/sandbox/payment/{id}/chargeback).
func (s *SandboxService) SimulateChargeback(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return PaymentChargeback{}, nil, err
	}
	var out PaymentChargeback
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "chargeback"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentChargeback{}, resp, err
	}
	return out, resp, nil
}

// SimulateChargebackDispute moves a simulated chargeback to dispute in sandbox
// (POST /v3/sandbox/payment/{id}/chargeback/dispute).
func (s *SandboxService) SimulateChargebackDispute(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return PaymentChargeback{}, nil, err
	}
	var out PaymentChargeback
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "chargeback", "dispute"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentChargeback{}, resp, err
	}
	return out, resp, nil
}

// SimulateChargebackDisputeWin marks a simulated chargeback dispute as won in
// sandbox (POST /v3/sandbox/payment/{id}/chargeback/dispute/win).
func (s *SandboxService) SimulateChargebackDisputeWin(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return PaymentChargeback{}, nil, err
	}
	var out PaymentChargeback
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "chargeback", "dispute", "win"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentChargeback{}, resp, err
	}
	return out, resp, nil
}

// SimulateChargebackDisputeLose marks a simulated chargeback dispute as lost
// in sandbox (POST /v3/sandbox/payment/{id}/chargeback/dispute/lose).
func (s *SandboxService) SimulateChargebackDisputeLose(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return PaymentChargeback{}, nil, err
	}
	var out PaymentChargeback
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "chargeback", "dispute", "lose"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return PaymentChargeback{}, resp, err
	}
	return out, resp, nil
}

// ConfirmRefund confirms a pending refund in sandbox
// (POST /v3/sandbox/payment/{id}/refund/confirm).
func (s *SandboxService) ConfirmRefund(ctx context.Context, paymentID string) (Payment, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return Payment{}, nil, err
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "refund", "confirm"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}

// FailRefund fails a pending refund in sandbox
// (POST /v3/sandbox/payment/{id}/refund/fail).
func (s *SandboxService) FailRefund(ctx context.Context, paymentID string) (Payment, *Response, error) {
	if err := s.requireSandbox(); err != nil {
		return Payment{}, nil, err
	}
	var out Payment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"sandbox", "payment", paymentID, "refund", "fail"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return Payment{}, resp, err
	}
	return out, resp, nil
}
