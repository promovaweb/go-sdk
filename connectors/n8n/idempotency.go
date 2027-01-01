package n8n

import (
	"errors"
	"net/http"
	"strings"
)

// maxIdempotencyKeyLen is the maximum length accepted by the n8n Public API
// for the Idempotency-Key header.
const maxIdempotencyKeyLen = 128

// ErrIdempotencyKeyUnsupported is returned before sending an HTTP request when
// [WithIdempotencyKey] is passed to an operation that does not declare
// Idempotency-Key support in the n8n OpenAPI contract (only the 51 declared
// POST operations support it).
var ErrIdempotencyKeyUnsupported = errors.New("n8n: idempotency key is not supported by this operation")

// idempotentPostPaths lists the exact OpenAPI path templates that declare
// Idempotency-Key support in the n8n@3.7.9 Public API contract. All 51 are
// POST operations.
var idempotentPostPaths = []string{
	"/agents",
	"/agents/{agentId}/executions/{executionId}/stop",
	"/agents/{agentId}/run",
	"/ai-preferences",
	"/audit",
	"/community-packages",
	"/credential-type-policies/policies",
	"/credentials",
	"/data-tables",
	"/data-tables/{dataTableId}/columns",
	"/data-tables/{dataTableId}/rows",
	"/data-tables/{dataTableId}/rows/upsert",
	"/execution-limits/policies",
	"/execution-limits/policies/{policyId}/duplicate",
	"/execution-limits/policies/{policyId}/projects",
	"/executions/stop",
	"/executions/{executionId}/retry",
	"/executions/{executionId}/stop",
	"/n8n-packages/export",
	"/n8n-packages/import",
	"/n8n-packages/import-selection",
	"/node-type-policies/policies",
	"/projects",
	"/projects/{projectId}/folders",
	"/projects/{projectId}/users",
	"/promotions/environments",
	"/promotions/environments/{promotionEnvironmentId}/apply",
	"/promotions/environments/{promotionEnvironmentId}/apply/continue",
	"/promotions/environments/{promotionEnvironmentId}/changes/details",
	"/promotions/environments/{promotionEnvironmentId}/connect",
	"/promotions/environments/{promotionEnvironmentId}/projects/{projectId}",
	"/promotions/environments/{promotionEnvironmentId}/promote",
	"/promotions/projects/{projectId}/apply",
	"/promotions/projects/{projectId}/apply/continue",
	"/promotions/projects/{projectId}/changes/{direction}/details",
	"/promotions/projects/{projectId}/promote",
	"/promotions/providers",
	"/role-mapping-rules",
	"/role-mapping-rules/{roleMappingRuleId}/move",
	"/roles",
	"/settings/ldap/sync",
	"/settings/log-streaming/destinations",
	"/skills",
	"/source-control/pull",
	"/source-control/push",
	"/tags",
	"/users",
	"/variables",
	"/workflows",
	"/workflows/{workflowId}/test-runs",
	"/workflows/{workflowId}/test-runs/{runId}/cancel",
}

// supportsIdempotencyKey reports whether method and pathSegments match one of
// the 51 POST operations that declare Idempotency-Key in the n8n OpenAPI
// contract.
func supportsIdempotencyKey(method string, pathSegments []string) bool {
	if method != http.MethodPost {
		return false
	}
	for _, tmpl := range idempotentPostPaths {
		if matchOpenAPIPath(tmpl, pathSegments) {
			return true
		}
	}
	return false
}

// matchOpenAPIPath reports whether pathSegments match an OpenAPI path template
// whose parameter segments are enclosed in braces (for example, "{workflowId}").
func matchOpenAPIPath(tmpl string, segments []string) bool {
	parts := strings.Split(strings.TrimPrefix(tmpl, "/"), "/")
	if len(parts) != len(segments) {
		return false
	}
	for i, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			if segments[i] == "" {
				return false
			}
			continue
		}
		if part != segments[i] {
			return false
		}
	}
	return true
}

// CallOption configures a single API call.
type CallOption func(*callConfig) error

// callConfig holds per-call options applied to a single Public API request.
type callConfig struct {
	// idempotencyKey, when non-empty, is sent in the Idempotency-Key header and
	// allows safe retries of write operations with the same key.
	idempotencyKey string
	// publishIfActive sets the publishIfActive query parameter on workflow
	// updates when non-nil.
	publishIfActive *bool
}

// WithPublishIfActive sets the publishIfActive query parameter on
// [WorkflowsService.Update]. Pass false to save a draft without republishing
// an active workflow.
func WithPublishIfActive(publish bool) CallOption {
	return func(cfg *callConfig) error {
		cfg.publishIfActive = &publish
		return nil
	}
}

// WithIdempotencyKey attaches an Idempotency-Key header to a Public API POST
// call that declares Idempotency-Key support in the n8n OpenAPI contract. The
// key must be 1 to 128 visible ASCII characters (bytes 0x21 through 0x7E),
// matching the n8n server validation rule. Passing WithIdempotencyKey to an
// operation that does not support it returns [ErrIdempotencyKeyUnsupported]
// before any HTTP request is sent.
func WithIdempotencyKey(key string) CallOption {
	return func(cfg *callConfig) error {
		if err := validateIdempotencyKey(key); err != nil {
			return err
		}
		cfg.idempotencyKey = key
		return nil
	}
}

// validateIdempotencyKey checks that key is 1..128 visible ASCII bytes
// (0x21..0x7E), matching n8n's ^[\x21-\x7E]+$ rule.
func validateIdempotencyKey(key string) error {
	if key == "" {
		return errors.New("n8n: idempotency key must not be empty")
	}
	if len(key) > maxIdempotencyKeyLen {
		return errors.New("n8n: idempotency key must be at most 128 characters")
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7E {
			return errors.New("n8n: idempotency key must contain only visible ASCII characters")
		}
	}
	return nil
}

// applyCallOptions evaluates opts and returns any per-call HTTP headers and
// extra query parameters.
func applyCallOptions(opts []CallOption) (http.Header, map[string]string, error) {
	if len(opts) == 0 {
		return nil, nil, nil
	}
	var cfg callConfig
	for _, opt := range opts {
		if opt == nil {
			return nil, nil, errors.New("n8n: call option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, nil, err
		}
	}
	var h http.Header
	if cfg.idempotencyKey != "" {
		h = make(http.Header, 1)
		h.Set("Idempotency-Key", cfg.idempotencyKey)
	}
	var q map[string]string
	if v, ok := formatQueryBool(cfg.publishIfActive); ok {
		q = map[string]string{"publishIfActive": v}
	}
	return h, q, nil
}
