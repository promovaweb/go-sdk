package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// ProxyService provides inbox proxy configuration and public proxy region
// listing operations.
type ProxyService struct {
	// client is the parent HTTP client.
	client *Client
}

// ProxyFallbackState describes an active proxy fallback state on [ProxyConfig].
type ProxyFallbackState struct {
	// Active reports whether the inbox is currently operating in fallback mode.
	Active bool `json:"active,omitempty"`
	// Reason describes why fallback was activated.
	Reason string `json:"reason,omitempty"`
	// ActiveSince is the UTC timestamp when fallback became active.
	ActiveSince string `json:"active_since,omitempty"`
}

// ProxyRegionParams selects a residential proxy region when creating or
// connecting an inbox.
type ProxyRegionParams struct {
	// Country is the lowercase ISO alpha-2 country code.
	Country string `json:"country"`
	// State is the optional state code within Country.
	State string `json:"state,omitempty"`
	// City is the city identifier returned by [ProxyService.ListCities].
	City string `json:"city"`
}

// ProxyConfig represents the inbox proxy configuration (GET/PATCH /inbox/proxy).
type ProxyConfig struct {
	// Mode is the configured proxy mode.
	Mode string `json:"mode,omitempty"`
	// EffectiveMode is the currently active proxy mode.
	EffectiveMode string `json:"effective_mode,omitempty"`
	// EffectiveDetail describes the active proxy route ("managed_pool", "internal_route", or "relay").
	EffectiveDetail string `json:"effective_detail,omitempty"`
	// URL is the custom proxy URL (may contain credentials), when configured.
	URL Secret `json:"url,omitzero"`
	// Fallback specifies what happens if a custom proxy fails ("internal", "never", or a fallback proxy URL).
	Fallback Secret `json:"fallback,omitzero"`
	// LastTestAt is the timestamp of the last proxy connectivity test.
	LastTestAt string `json:"last_test_at,omitempty"`
	// LastTestError holds the error from the last proxy test, if any.
	LastTestError string `json:"last_test_error,omitempty"`
	// Country is the configured residential proxy country code.
	Country string `json:"country,omitempty"`
	// State is the configured residential proxy state code.
	State string `json:"state,omitempty"`
	// City is the configured residential proxy city name.
	City string `json:"city,omitempty"`
	// Reconnecting reports whether the inbox is reconnecting after a proxy update.
	Reconnecting bool `json:"reconnecting,omitempty"`
	// FallbackState holds the runtime fallback state object.
	FallbackState *ProxyFallbackState `json:"fallback_state,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ProxyConfig] fields and preserves unknown JSON keys in Extra.
func (p *ProxyConfig) UnmarshalJSON(data []byte) error {
	type alias ProxyConfig
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [ProxyConfig] fields merged with unknown fields preserved in Extra.
func (p ProxyConfig) MarshalJSON() ([]byte, error) {
	type alias ProxyConfig
	return marshalWithExtra(alias(p), p.Extra)
}

// ProxyUpdateParams configures [ProxyService.Update].
type ProxyUpdateParams struct {
	// Mode selects the proxy mode when non-nil.
	Mode *string `json:"mode,omitempty"`
	// URL sets a custom proxy URL (may contain credentials) when non-nil.
	URL *Secret `json:"url,omitzero"`
	// Fallback configures fallback behavior when non-nil.
	Fallback *bool `json:"fallback,omitempty"`
	// ConfirmNoProxy confirms disabling proxy protection when non-nil.
	ConfirmNoProxy *bool `json:"confirm_no_proxy,omitempty"`
	// RotateNow forces an immediate IP rotation when non-nil.
	RotateNow *bool `json:"rotate_now,omitempty"`
	// Country selects the residential proxy country code when non-nil.
	Country *string `json:"country,omitempty"`
	// State selects the residential proxy state code when non-nil.
	State *string `json:"state,omitempty"`
	// City selects the residential proxy city name when non-nil.
	City *string `json:"city,omitempty"`
}

// ProxyRegionCitiesParams configures [ProxyService.ListCities].
type ProxyRegionCitiesParams struct {
	// Country filters cities by country code.
	Country string
	// State filters cities by state code.
	State string
	// Search filters cities by search term.
	Search string
}

// ProxyRegionCountry represents one available residential proxy country.
type ProxyRegionCountry struct {
	// Value is the lowercase ISO alpha-2 country code sent in proxy.country.
	Value string `json:"value,omitempty"`
	// Label is the display name of the country.
	Label string `json:"label,omitempty"`
}

// ProxyRegionCity represents one available residential proxy city.
type ProxyRegionCity struct {
	// Value is the city code sent in proxy.city.
	Value string `json:"value,omitempty"`
	// Label is the display name of the city.
	Label string `json:"label,omitempty"`
	// State is the optional state code sent in proxy.state.
	State string `json:"state,omitempty"`
	// StateLabel is the display name of the state, when available.
	StateLabel string `json:"state_label,omitempty"`
	// RawCity is the diagnostic raw city identifier (do not send; use Value).
	RawCity string `json:"raw_city,omitempty"`
}

// ProxyRegionCities represents the response of GET /proxy-regions/cities.
type ProxyRegionCities struct {
	// Country is the queried country code.
	Country string `json:"country,omitempty"`
	// State is the queried state code.
	State string `json:"state,omitempty"`
	// Cities holds the list of available cities.
	Cities []ProxyRegionCity `json:"cities,omitempty"`
}

// proxyCountriesResponse models the wire response of GET /proxy-regions/countries.
type proxyCountriesResponse struct {
	// Countries holds the list of available countries.
	Countries []ProxyRegionCountry `json:"countries"`
}

// Get returns the current proxy configuration for the inbox (GET /inbox/proxy).
func (s *ProxyService) Get(ctx context.Context) (ProxyConfig, *Response, error) {
	var out ProxyConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbox", "proxy"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// proxyUpdatePayload is the wire JSON body for PATCH /inbox/proxy, revealing
// [ProxyUpdateParams.URL] only when sending the HTTP request.
type proxyUpdatePayload struct {
	// Mode selects the proxy mode when non-nil.
	Mode *string `json:"mode,omitempty"`
	// URL sets a custom proxy URL when non-nil.
	URL *string `json:"url,omitempty"`
	// Fallback configures fallback behavior when non-nil.
	Fallback *bool `json:"fallback,omitempty"`
	// ConfirmNoProxy confirms disabling proxy protection when non-nil.
	ConfirmNoProxy *bool `json:"confirm_no_proxy,omitempty"`
	// RotateNow forces an immediate IP rotation when non-nil.
	RotateNow *bool `json:"rotate_now,omitempty"`
	// Country selects the residential proxy country code when non-nil.
	Country *string `json:"country,omitempty"`
	// State selects the residential proxy state code when non-nil.
	State *string `json:"state,omitempty"`
	// City selects the residential proxy city name when non-nil.
	City *string `json:"city,omitempty"`
}

// Update updates the inbox proxy configuration (PATCH /inbox/proxy).
// This operation is never retried automatically.
func (s *ProxyService) Update(ctx context.Context, params ProxyUpdateParams) (ProxyConfig, *Response, error) {
	payload := proxyUpdatePayload{
		Mode:           params.Mode,
		Fallback:       params.Fallback,
		ConfirmNoProxy: params.ConfirmNoProxy,
		RotateNow:      params.RotateNow,
		Country:        params.Country,
		State:          params.State,
		City:           params.City,
	}
	var secrets []string
	if params.URL != nil {
		rawURL := params.URL.Reveal()
		payload.URL = &rawURL
		if rawURL != "" {
			secrets = []string{rawURL}
		}
	}
	var out ProxyConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"inbox", "proxy"},
		body:         payload,
		auth:         authInbox,
		secrets:      secrets,
	}, &out)
	return out, resp, err
}

// ListCountries lists available residential proxy countries
// (GET /proxy-regions/countries). Public endpoint: no authentication headers
// are sent. Rate limited to 120 requests/minute per IP.
func (s *ProxyService) ListCountries(ctx context.Context) ([]ProxyRegionCountry, *Response, error) {
	var out proxyCountriesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"proxy-regions", "countries"},
		auth:         authNone,
	}, &out)
	return out.Countries, resp, err
}

// ListCities lists available residential proxy cities
// (GET /proxy-regions/cities). Public endpoint: no authentication headers are
// sent. Rate limited to 120 requests/minute per IP.
func (s *ProxyService) ListCities(ctx context.Context, params ProxyRegionCitiesParams) (ProxyRegionCities, *Response, error) {
	q := url.Values{}
	if params.Country != "" {
		q.Set("country", params.Country)
	}
	if params.State != "" {
		q.Set("state", params.State)
	}
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	var out ProxyRegionCities
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"proxy-regions", "cities"},
		query:        q,
		auth:         authNone,
	}, &out)
	return out, resp, err
}
