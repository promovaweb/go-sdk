package asaas

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestAPIErrorFormattingAndSentinels proves that APIError.Error includes status,
// code, message, and request ID without raw body, strips Set-Cookie from Header,
// caps Body at 64 KiB, and matches sentinel errors via errors.Is.
func TestAPIErrorFormattingAndSentinels(t *testing.T) {
	t.Parallel()

	sentinels := []struct {
		// status is the HTTP status code.
		status int
		// target is the expected sentinel error.
		target error
	}{
		{http.StatusBadRequest, ErrBadRequest},
		{http.StatusUnauthorized, ErrUnauthorized},
		{http.StatusForbidden, ErrForbidden},
		{http.StatusNotFound, ErrNotFound},
		{http.StatusConflict, ErrConflict},
		{http.StatusTooManyRequests, ErrRateLimited},
		{http.StatusInternalServerError, ErrServer},
		{http.StatusServiceUnavailable, ErrServer},
	}

	for _, tc := range sentinels {
		apiErr := &APIError{
			StatusCode: tc.status,
			Code:       "test_code",
			Message:    "test message",
			RequestID:  "req_1",
			Body:       []byte("secret_raw_body_should_not_appear"),
		}
		if !errors.Is(apiErr, tc.target) {
			t.Fatalf("status %d did not match sentinel %v", tc.status, tc.target)
		}
		msg := apiErr.Error()
		if !strings.Contains(msg, "test_code") || !strings.Contains(msg, "test message") || !strings.Contains(msg, "req_1") {
			t.Fatalf("APIError.Error() = %q missing fields", msg)
		}
		if strings.Contains(msg, "secret_raw_body_should_not_appear") {
			t.Fatalf("APIError.Error() leaked raw body: %q", msg)
		}
	}

	if errors.Is(&APIError{StatusCode: http.StatusTeapot}, ErrNotFound) {
		t.Fatal("418 unexpectedly matched ErrNotFound")
	}

	hdr := http.Header{
		"Set-Cookie": []string{"session=supersecret"},
		"X-Custom":   []string{"ok"},
	}
	bigBody := make([]byte, maxErrorBodyBytes+1024)
	for i := range bigBody {
		bigBody[i] = 'a'
	}
	parsed := parseAPIError(http.StatusInternalServerError, hdr, bigBody, "req_big", time.Now())
	if parsed.Header.Get("Set-Cookie") != "" {
		t.Fatalf("APIError.Header retained Set-Cookie: %v", parsed.Header)
	}
	if parsed.Header.Get("X-Custom") != "ok" {
		t.Fatalf("APIError.Header missing X-Custom: %v", parsed.Header)
	}
	if len(parsed.Body) != maxErrorBodyBytes {
		t.Fatalf("len(APIError.Body) = %d, want %d", len(parsed.Body), maxErrorBodyBytes)
	}
}

// TestSanitizeURLErrorPreservesChain proves that sanitizeURLError removes query
// strings and userinfo from *url.Error while preserving errors.Is and errors.As
// for context.DeadlineExceeded and net.Error.
func TestSanitizeURLErrorPreservesChain(t *testing.T) {
	t.Parallel()

	orig := &url.Error{
		Op:  "Get",
		URL: "https://user:pass@api.asaas.example/v1/customers?api_key=sk_secret_123#frag",
		Err: context.DeadlineExceeded,
	}
	err := sanitizeURLError(orig)
	if strings.Contains(err.Error(), "sk_secret_123") || strings.Contains(err.Error(), "pass") {
		t.Fatalf("sanitizeURLError leaked sensitive URL part: %q", err.Error())
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("sanitizeURLError broke errors.Is(context.DeadlineExceeded): %v", err)
	}
	var netErr net.Error
	if !errors.As(err, &netErr) {
		t.Fatalf("sanitizeURLError broke errors.As(net.Error): %v", err)
	}
}

// TestAPIErrorMultiItemAndHasCode proves parsing of multi-error JSON arrays,
// backward compatibility with single/nested error payloads, and HasCode lookup.
func TestAPIErrorMultiItemAndHasCode(t *testing.T) {
	t.Parallel()

	t.Run("multi_error_array", func(t *testing.T) {
		t.Parallel()
		body := []byte(`{"errors":[{"code":"invalid_email","description":"email is invalid","field":"email"},{"code":"missing_name","message":"name is required","field":"name"}]}`)
		apiErr := parseAPIError(http.StatusBadRequest, http.Header{}, body, "req_multi", time.Now())

		if len(apiErr.Errors) != 2 {
			t.Fatalf("len(Errors) = %d, want 2", len(apiErr.Errors))
		}
		if apiErr.Errors[0] != (ErrorItem{Code: "invalid_email", Description: "email is invalid", Field: "email"}) {
			t.Fatalf("Errors[0] = %+v", apiErr.Errors[0])
		}
		if apiErr.Errors[1] != (ErrorItem{Code: "missing_name", Description: "name is required", Field: "name"}) {
			t.Fatalf("Errors[1] = %+v", apiErr.Errors[1])
		}
		if apiErr.Code != "invalid_email" || apiErr.Message != "email is invalid" {
			t.Fatalf("top-level fallback Code=%q Message=%q", apiErr.Code, apiErr.Message)
		}
		if !apiErr.HasCode("invalid_email") || !apiErr.HasCode("missing_name") {
			t.Fatal("HasCode did not find codes present in Errors")
		}
		if apiErr.HasCode("other_code") || apiErr.HasCode("") {
			t.Fatal("HasCode matched absent or empty code")
		}
		var nilErr *APIError
		if nilErr.HasCode("invalid_email") {
			t.Fatal("nil APIError.HasCode returned true")
		}
		msg := apiErr.Error()
		if !strings.Contains(msg, "invalid_email") || !strings.Contains(msg, "missing_name") || !strings.Contains(msg, "req_multi") {
			t.Fatalf("Error() = %q missing expected summary", msg)
		}
	})

	t.Run("single_and_nested_formats_preserved", func(t *testing.T) {
		t.Parallel()
		simple := parseAPIError(http.StatusNotFound, http.Header{}, []byte(`{"code":"not_found","message":"missing"}`), "req_s", time.Now())
		if !simple.HasCode("not_found") || len(simple.Errors) != 0 {
			t.Fatalf("simple = %+v", simple)
		}
		nested := parseAPIError(http.StatusForbidden, http.Header{}, []byte(`{"error":{"code":"forbidden_scope","message":"no access"}}`), "req_n", time.Now())
		if !nested.HasCode("forbidden_scope") || nested.Message != "no access" {
			t.Fatalf("nested = %+v", nested)
		}
		numericTop := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"code":4001,"message":"bad input"}`), "req_num", time.Now())
		if numericTop.Code != "4001" || numericTop.Message != "bad input" || !numericTop.HasCode("4001") {
			t.Fatalf("numericTop = %+v", numericTop)
		}
		stringErr := parseAPIError(http.StatusUnauthorized, http.Header{}, []byte(`{"error":"invalid_token"}`), "req_str", time.Now())
		if stringErr.Code != "invalid_token" || !stringErr.HasCode("invalid_token") {
			t.Fatalf("stringErr = %+v", stringErr)
		}
	})

	t.Run("tolerant_errors_shapes_never_drop_code_or_message", func(t *testing.T) {
		t.Parallel()

		// Field-keyed map (Laravel style) keeps Message and sorts fields deterministically.
		fieldMap := parseAPIError(
			http.StatusUnprocessableEntity,
			http.Header{},
			[]byte(`{"message":"Dados inválidos","errors":{"name":"O nome é obrigatório","email":["O email é obrigatório","Formato inválido"]}}`),
			"req_map",
			time.Now(),
		)
		if fieldMap.Message != "Dados inválidos" {
			t.Fatalf("fieldMap.Message = %q, want %q", fieldMap.Message, "Dados inválidos")
		}
		if len(fieldMap.Errors) != 3 {
			t.Fatalf("len(fieldMap.Errors) = %d, want 3: %+v", len(fieldMap.Errors), fieldMap.Errors)
		}
		wantMap := []ErrorItem{
			{Field: "email", Description: "O email é obrigatório"},
			{Field: "email", Description: "Formato inválido"},
			{Field: "name", Description: "O nome é obrigatório"},
		}
		for i, want := range wantMap {
			if fieldMap.Errors[i] != want {
				t.Fatalf("fieldMap.Errors[%d] = %+v, want %+v", i, fieldMap.Errors[i], want)
			}
		}

		// Plain string array preserves top-level Code and Message.
		strList := parseAPIError(
			http.StatusBadRequest,
			http.Header{},
			[]byte(`{"code":"x","message":"m","errors":["texto simples"]}`),
			"req_list",
			time.Now(),
		)
		if strList.Code != "x" || strList.Message != "m" {
			t.Fatalf("strList Code=%q Message=%q, want x/m", strList.Code, strList.Message)
		}
		if len(strList.Errors) != 1 || strList.Errors[0] != (ErrorItem{Description: "texto simples"}) {
			t.Fatalf("strList.Errors = %+v", strList.Errors)
		}

		// Numeric item code is converted to string without breaking top-level fields.
		numItem := parseAPIError(
			http.StatusBadRequest,
			http.Header{},
			[]byte(`{"code":"x","message":"m","errors":[{"code":12,"description":"d"}]}`),
			"req_num_item",
			time.Now(),
		)
		if numItem.Code != "x" || numItem.Message != "m" || !numItem.HasCode("12") {
			t.Fatalf("numItem = %+v", numItem)
		}
		if len(numItem.Errors) != 1 || numItem.Errors[0] != (ErrorItem{Code: "12", Description: "d"}) {
			t.Fatalf("numItem.Errors = %+v", numItem.Errors)
		}

		// Unexpected field type inside one item is ignored only on that field; sibling items survive.
		badField := parseAPIError(
			http.StatusBadRequest,
			http.Header{},
			[]byte(`{"errors":[{"code":"a","description":"d","field":["f"]},{"code":"b","description":"e"}]}`),
			"req_bad_field",
			time.Now(),
		)
		if badField.Code != "a" || badField.Message != "d" {
			t.Fatalf("badField Code=%q Message=%q, want a/d", badField.Code, badField.Message)
		}
		if len(badField.Errors) != 2 ||
			badField.Errors[0] != (ErrorItem{Code: "a", Description: "d"}) ||
			badField.Errors[1] != (ErrorItem{Code: "b", Description: "e"}) {
			t.Fatalf("badField.Errors = %+v", badField.Errors)
		}
	})
}

// TestAPIErrorMessageBoundedAndSafe proves Error() length capping, control
// character sanitization, absence of raw body secrets, and resilience to empty,
// invalid, or oversized payloads.
func TestAPIErrorMessageBoundedAndSafe(t *testing.T) {
	t.Parallel()

	t.Run("oversized_message_and_many_items_bounded", func(t *testing.T) {
		t.Parallel()
		items := make([]ErrorItem, 10)
		for i := range items {
			items[i] = ErrorItem{
				Code:        "invalid_field",
				Field:       "field_name",
				Description: strings.Repeat("verylongdescription", 20) + "\r\nsecret_line",
			}
		}
		apiErr := &APIError{
			StatusCode: http.StatusUnprocessableEntity,
			Errors:     items,
			RequestID:  "req_bounded_123",
			Body:       []byte("sk_secret_body_token"),
		}
		msg := apiErr.Error()
		if len(msg) > maxErrorStringBytes {
			t.Fatalf("len(Error()) = %d, want <= %d", len(msg), maxErrorStringBytes)
		}
		if strings.ContainsAny(msg, "\r\n") {
			t.Fatalf("Error() contains control newline: %q", msg)
		}
		if strings.Contains(msg, "sk_secret_body_token") {
			t.Fatalf("Error() leaked raw body: %q", msg)
		}
		if !strings.Contains(msg, "req_bounded_123") {
			t.Fatalf("Error() dropped request_id: %q", msg)
		}
	})

	t.Run("empty_invalid_and_huge_bodies_never_break", func(t *testing.T) {
		t.Parallel()
		huge := []byte(`{"errors":[` + strings.Repeat(`{"code":"e","description":"d"},`, 5000) + `{"code":"last","description":"end"}]}`)
		for _, body := range [][]byte{nil, {}, []byte("not json at all"), []byte(`{"errors":"wrong_type"}`), huge} {
			apiErr := parseAPIError(http.StatusBadRequest, http.Header{}, body, "req_x", time.Now())
			if apiErr.StatusCode != http.StatusBadRequest {
				t.Fatalf("StatusCode = %d, want 400", apiErr.StatusCode)
			}
			if len(apiErr.Errors) > maxErrorItems {
				t.Fatalf("len(Errors) = %d, want <= %d", len(apiErr.Errors), maxErrorItems)
			}
			if len(apiErr.Error()) > maxErrorStringBytes {
				t.Fatalf("len(Error()) = %d, want <= %d", len(apiErr.Error()), maxErrorStringBytes)
			}
		}
	})
}

// FuzzParseAPIError proves that arbitrary error response bodies never panic
// and always yield a bounded Error() string.
func FuzzParseAPIError(f *testing.F) {
	f.Add([]byte(`{"code":"bad_request","message":"oops"}`))
	f.Add([]byte(`{"errors":[{"code":"c1","description":"d1","field":"f1"}]}`))
	f.Add([]byte(`{"message":"Dados inválidos","errors":{"email":["O email é obrigatório"]}}`))
	f.Add([]byte(`{"code":"x","message":"m","errors":["texto simples"]}`))
	f.Add([]byte(`{"code":"x","message":"m","errors":[{"code":12,"description":"d"}]}`))
	f.Add([]byte(`{"errors":[{"code":"a","description":"d","field":["f"]},{"code":"b","description":"e"}]}`))
	f.Add([]byte(`{"error":"invalid_token"}`))
	f.Add([]byte(`{"code":4001,"message":"numeric code"}`))
	f.Add([]byte(`{invalid`))
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, body []byte) {
		apiErr := parseAPIError(http.StatusBadRequest, http.Header{}, body, "req_fuzz", time.Now())
		msg := apiErr.Error()
		if len(msg) > maxErrorStringBytes {
			t.Fatalf("len(Error()) = %d > %d", len(msg), maxErrorStringBytes)
		}
		if strings.ContainsAny(msg, "\r\n") {
			t.Fatalf("Error() contained CR/LF: %q", msg)
		}
	})
}

// TestErrorMasksAPIKeysAndAdjacentPANs verifies that APIError.Error() masks
// legacy and environment-prefixed $aact_ keys (case-insensitively, including
// Base64 =, +, /) as well as Luhn PANs adjacent to years, expiry dates, CVVs,
// or inside long contiguous digit sequences while keeping normal orders/dates.
func TestErrorMasksAPIKeysAndAdjacentPANs(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		message  string
		leaks    []string
		preserve []string
	}{
		{
			name:    "env prefixed keys and hyphen/space PANs",
			message: "key $aact_prod_000MzkwODA2MWY2OGM3MWRl== and $aact_hmlg_sandbox_xyz card 4111-1111-1111-1111 or 4111 1111 1111 1111",
			leaks:   []string{"$aact_prod_", "$aact_hmlg_", "4111-1111", "4111 1111", "1111-1111", "1111 1111"},
		},
		{
			name:    "legacy base64 key with = + / and uppercase prefix",
			message: "legacy $aact_YTU5YTE0M2M2N2I4MTliNzk0YTI5+abc/def== and $AACT_PROD_UPPER+1/2=",
			leaks:   []string{"$aact_", "$AACT_", "YTU5YTE0", "+abc/def==", "UPPER+1/2="},
		},
		{
			name:     "PAN preceded by year",
			message:  "em 2026 4111 1111 1111 1111 recusado",
			leaks:    []string{"4111 1111", "1111 1111"},
			preserve: []string{"em 2026", "recusado"},
		},
		{
			name:     "PAN followed by expiry date",
			message:  "4111-1111-1111-1111 12/2030",
			leaks:    []string{"4111-1111", "1111-1111"},
			preserve: []string{"12/2030"},
		},
		{
			name:     "PAN followed by CVV",
			message:  "4111 1111 1111 1111 123",
			leaks:    []string{"4111 1111", "1111 1111"},
			preserve: []string{"123"},
		},
		{
			name:    "PAN embedded in contiguous digits > 19",
			message: "ref 00004111111111111111999 failed",
			leaks:   []string{"4111111111111111"},
		},
		{
			name:     "order number and ISO date stay intact",
			message:  "pedido 1234567 de 2026-12-31",
			preserve: []string{"pedido 1234567 de 2026-12-31"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			apiErr := &APIError{
				StatusCode: http.StatusBadRequest,
				Message:    tc.message,
			}
			got := apiErr.Error()
			for _, leaked := range tc.leaks {
				if strings.Contains(got, leaked) {
					t.Errorf("APIError.Error() leaked %q: %s", leaked, got)
				}
			}
			for _, want := range tc.preserve {
				if !strings.Contains(got, want) {
					t.Errorf("APIError.Error() did not preserve %q: %s", want, got)
				}
			}
		})
	}
}
