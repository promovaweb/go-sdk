package mautic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// minRedactedPersonalDataLen is the minimum length (in bytes) of a personal
// data field value (such as name, email, phone, or document number) redacted
// from tracking errors in raw, URL-escaped, and Base64 forms.
const minRedactedPersonalDataLen = 3

// ErrTrackingRedirectBlocked is returned by [Tracker] methods when the Mautic
// server responds with an unexpected HTTP 3xx redirect. Automatic redirect
// following is always disabled on [Tracker]; use [Tracker.ResolveRedirect] for
// Mautic's /r/{redirectId} endpoint where a 302 response is part of the
// contract.
var ErrTrackingRedirectBlocked = errors.New("mautic: tracking redirect blocked")

// trackerConfig holds mutable configuration assembled by [TrackerOption]
// functions before constructing a [Tracker]. It intentionally has no auth
// field so API credentials can never be attached to a [Tracker].
type trackerConfig struct {
	// rawBaseURL stores the raw base URL passed via WithTrackerBaseURL.
	rawBaseURL string
	// hasBaseURL reports whether WithTrackerBaseURL was called.
	hasBaseURL bool
	// allowInsecureHTTP permits http:// URLs on non-loopback hosts.
	allowInsecureHTTP bool
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// timeout is the per-request timeout applied via context.
	timeout time.Duration
	// userAgent is the default User-Agent header when VisitorContext.UserAgent is empty.
	userAgent string
	// origin is the optional default Origin header sent on tracking requests.
	origin string
	// headers holds extra default headers (excluding Authorization and Cookie).
	headers http.Header
	// maxResponseBytes caps the number of bytes read from any tracking response body.
	maxResponseBytes int64
	// logger is the optional structured logger for privacy-safe debug summaries.
	logger *slog.Logger
	// now supplies the current time for cookie expiration checks.
	now func() time.Time
}

// TrackerOption configures a [Tracker] created by [NewTracker].
type TrackerOption func(*trackerConfig) error

// WithTrackerBaseURL sets the Mautic instance base URL for [Tracker] (for
// example, "https://mautic.example.com" or "https://example.com/mautic").
// Trailing slashes and a trailing "/api" segment are normalized automatically.
// Only HTTPS URLs are accepted unless the host is loopback or
// [WithTrackerAllowInsecureHTTP] is set.
func WithTrackerBaseURL(rawURL string) TrackerOption {
	return func(c *trackerConfig) error {
		c.rawBaseURL = rawURL
		c.hasBaseURL = true
		return nil
	}
}

// WithTrackerAllowInsecureHTTP allows plain HTTP base URLs on non-loopback
// hosts for [Tracker].
func WithTrackerAllowInsecureHTTP() TrackerOption {
	return func(c *trackerConfig) error {
		c.allowInsecureHTTP = true
		return nil
	}
}

// WithTrackerHTTPClient sets the [*http.Client] cloned by [NewTracker]. The
// clone keeps Transport, clears Jar (so visitor sessions never mix), disables
// automatic redirects, and applies timeouts per request via context.
func WithTrackerHTTPClient(hc *http.Client) TrackerOption {
	return func(c *trackerConfig) error {
		if hc == nil {
			return errors.New("mautic: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithTrackerTimeout sets the per-request timeout for [Tracker] calls.
func WithTrackerTimeout(d time.Duration) TrackerOption {
	return func(c *trackerConfig) error {
		if d <= 0 {
			return errors.New("mautic: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithTrackerUserAgent sets the default User-Agent header used when
// [VisitorContext.UserAgent] is not provided.
func WithTrackerUserAgent(ua string) TrackerOption {
	return func(c *trackerConfig) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("mautic: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}
}

// WithTrackerOrigin sets the default Origin header sent on tracking requests
// when [VisitorContext.Origin] is empty.
func WithTrackerOrigin(origin string) TrackerOption {
	return func(c *trackerConfig) error {
		if err := validateOrigin(origin); err != nil {
			return err
		}
		c.origin = origin
		return nil
	}
}

// WithTrackerHeader adds a default header sent on every [Tracker] request. It
// rejects invalid header names or values and forbids Authorization,
// Proxy-Authorization, Cookie, Host, and Content-Length.
func WithTrackerHeader(name, value string) TrackerOption {
	return func(c *trackerConfig) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("mautic: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("mautic: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "proxy-authorization", "cookie", "host", "content-length":
			return fmt.Errorf("mautic: header %q cannot be set with WithTrackerHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithTrackerMaxResponseBytes sets the maximum number of bytes read from any
// [Tracker] response body before returning [ErrResponseTooLarge].
func WithTrackerMaxResponseBytes(n int64) TrackerOption {
	return func(c *trackerConfig) error {
		if n <= 0 {
			return errors.New("mautic: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// WithTrackerLogger configures an [*slog.Logger] that receives Debug-level
// summaries containing only HTTP method, route path (without query string),
// status code, and duration. Visitor IP, email, cookies, and form values are
// never logged.
func WithTrackerLogger(logger *slog.Logger) TrackerOption {
	return func(c *trackerConfig) error {
		if logger == nil {
			return errors.New("mautic: logger must not be nil")
		}
		c.logger = logger
		return nil
	}
}

// Tracker sends server-side public tracking requests to a Mautic instance
// (Mautic 5, 6, and 7) without any REST API credentials. A single [Tracker] is
// safe for concurrent use by multiple goroutines; per-visitor cookies live in
// caller-managed [*TrackingSession] values.
//
// Because every tracking call can record a page hit or contact event on Mautic,
// [Tracker] never retries automatically (not even on GET) and never follows
// HTTP redirects automatically.
type Tracker struct {
	// baseURL is the validated, normalized Mautic instance root URL.
	baseURL *url.URL
	// httpClient is the cloned HTTP client with Jar=nil and CheckRedirect blocked.
	httpClient *http.Client
	// timeout is the per-request timeout applied via context.
	timeout time.Duration
	// userAgent is the fallback User-Agent header.
	userAgent string
	// origin is the optional default Origin header.
	origin string
	// headers holds extra safe default headers.
	headers http.Header
	// maxResponseBytes caps response body reads.
	maxResponseBytes int64
	// logger is the optional privacy-safe debug logger.
	logger *slog.Logger
	// now returns the current time for cookie expiration checks.
	now func() time.Time
	// newRequest constructs HTTP requests (overridable in unit tests).
	newRequest func(ctx context.Context, method, url string, body io.Reader) (*http.Request, error)
}

// NewTracker constructs a new credential-free [Tracker] for Mautic's public
// tracking endpoints. [WithTrackerBaseURL] is required.
func NewTracker(opts ...TrackerOption) (*Tracker, error) {
	cfg := &trackerConfig{
		timeout:          defaultTimeout,
		userAgent:        defaultUserAgentPrefix + Version,
		maxResponseBytes: defaultMaxResponseBytes,
		now:              time.Now,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(cfg); err != nil {
			return nil, err
		}
	}
	if !cfg.hasBaseURL {
		return nil, ErrMissingBaseURL
	}
	baseURL, err := parseAndValidateBaseURL(cfg.rawBaseURL, cfg.allowInsecureHTTP)
	if err != nil {
		return nil, err
	}

	var hc http.Client
	if cfg.httpClient != nil {
		hc.Transport = cfg.httpClient.Transport
	} else {
		hc.Transport = defaultTransport()
	}
	hc.Jar = nil
	hc.Timeout = 0
	hc.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &Tracker{
		baseURL:          baseURL,
		httpClient:       &hc,
		timeout:          cfg.timeout,
		userAgent:        cfg.userAgent,
		origin:           cfg.origin,
		headers:          cfg.headers.Clone(),
		maxResponseBytes: cfg.maxResponseBytes,
		logger:           cfg.logger,
		now:              cfg.now,
		newRequest:       http.NewRequestWithContext,
	}, nil
}

// VisitorContext carries optional per-visitor HTTP metadata forwarded to Mautic
// only when explicitly provided by the caller.
type VisitorContext struct {
	// IP is the visitor's IPv4 or IPv6 address, validated with netip.ParseAddr
	// and forwarded via X-Forwarded-For only when non-empty.
	IP string
	// UserAgent is the visitor's User-Agent string, forwarded only when non-empty.
	UserAgent string
	// Origin overrides the tracker's default Origin header when non-empty.
	Origin string
	// Referer is an optional HTTP Referer header (validated HTTP/HTTPS URL).
	Referer string
	// RespectDoNotTrack sends DNT: 1 when true (honored by Mautic 7+).
	RespectDoNotTrack bool
	// GlobalPrivacyControl sends Sec-GPC: 1 when true (honored by Mautic 7+).
	GlobalPrivacyControl bool
}

// PageViewEvent describes a typed page view or event sent to POST /mtc/event
// or GET /mtracking.gif.
type PageViewEvent struct {
	// PageURL is the full HTTP/HTTPS URL of the visited page (required).
	PageURL string
	// PageTitle is the page title (page_title).
	PageTitle string
	// PageLanguage is the visitor's BCP 47 language tag (page_language, e.g. "pt-BR").
	PageLanguage string
	// PreferredLocale is the Mautic locale (preferred_locale, e.g. "pt_BR").
	PreferredLocale string
	// PageReferrer is the referring host or URL (page_referrer).
	PageReferrer string
	// Counter is the sequential page view counter (counter).
	Counter *int
	// TimezoneOffset is the UTC offset in minutes (timezone_offset).
	TimezoneOffset *int
	// Timezone is the IANA timezone name (timezone, e.g. "America/Sao_Paulo").
	Timezone string
	// Resolution is the screen resolution (resolution, e.g. "1920x1080").
	Resolution string
	// Platform is the operating system name (platform, e.g. "Linux").
	Platform string
	// DoNotTrack is the explicit do_not_track boolean parameter.
	DoNotTrack *bool
	// Tags is a list of Mautic contact tags to add or remove (prefix "-" removes).
	Tags []string
	// Clickthrough is the Mautic clickthrough token (ct), if present.
	Clickthrough string
	// Fields holds flat key/value pairs for Mautic contact fields marked as
	// "publicly updatable" (for example, "email", "firstname", "lastname").
	Fields map[string]string
	// UseEncodedData encodes the payload in Mautic's legacy "d" parameter format
	// (PHP serialize + base64) when calling [Tracker.TrackPixel].
	UseEncodedData bool
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}

// IdentifyRequest identifies or updates a tracked visitor using Mautic fields
// configured as "publicly updatable" via POST /mtc/event.
type IdentifyRequest struct {
	// PageURL is the HTTP/HTTPS page URL associated with the identification (required).
	PageURL string
	// PageTitle is an optional page title.
	PageTitle string
	// Email is a convenience shortcut for the "email" publicly updatable field.
	Email string
	// FirstName is a convenience shortcut for the "firstname" publicly updatable field.
	FirstName string
	// LastName is a convenience shortcut for the "lastname" publicly updatable field.
	LastName string
	// Tags is a list of tags to add or remove (prefix "-" removes).
	Tags []string
	// Fields holds additional flat publicly updatable contact fields.
	Fields map[string]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}

// TrackEventResult is the typed JSON response returned by POST /mtc/event.
type TrackEventResult struct {
	// Success reports whether Mautic returned success=1.
	Success bool
	// Tracked reports whether Mautic returned an active contact or device ID.
	Tracked bool
	// ContactID is the numeric Mautic contact ID, or 0 when untracked.
	ContactID int
	// SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
	SessionID Secret
	// DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].
	DeviceID Secret
	// Events holds the raw "events" JSON payload (object or empty array in PHP).
	Events json.RawMessage
}

// TrackedContact is the typed JSON response returned by GET /mtc.
type TrackedContact struct {
	// ContactID is the numeric Mautic contact ID, or 0 when untracked.
	ContactID int
	// SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
	SessionID Secret
	// DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].
	DeviceID Secret
}

// RedirectRequest configures optional query parameters and visitor metadata
// for [Tracker.ResolveRedirect] (GET /r/{redirectId}).
type RedirectRequest struct {
	// Clickthrough is the optional Mautic clickthrough token (ct).
	Clickthrough string
	// Query holds optional flat query parameters forwarded to the redirect URL.
	Query map[string]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}

// RedirectResult describes the HTTP 3xx redirect returned by GET /r/{redirectId}
// without automatically following the target URL.
type RedirectResult struct {
	// StatusCode is the HTTP 3xx status code returned by Mautic (typically 302).
	StatusCode int
	// Location is the sanitized target URL from the Location response header.
	Location string
	// TrackingBlocked reports whether Mautic set the Blocked-Tracking cookie.
	TrackingBlocked bool
}

// PublicFormSubmission describes a public form submission sent to
// POST /form/submit?ajax=1.
type PublicFormSubmission struct {
	// FormID is the numeric Mautic form ID (required, must be > 0).
	FormID int
	// FormName is the optional form alias (mauticform[formName]).
	FormName string
	// ReturnURL is an optional validated HTTP/HTTPS return URL (mauticform[return]).
	ReturnURL string
	// Fields holds flat scalar form field values sent as mauticform[<alias>].
	Fields map[string]string
	// MultiFields holds multi-value form fields (checkboxes/multi-select) sent as
	// mauticform[<alias>][].
	MultiFields map[string][]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}

// PublicFormResult is the typed JSON response returned by POST /form/submit?ajax=1.
type PublicFormResult struct {
	// Success reports whether Mautic accepted the form submission (success=1).
	Success bool
	// FormName is the form alias echoed by Mautic, if present.
	FormName string
	// Redirect is the post-submit redirect URL configured on the form, if any.
	Redirect string
	// HideForm reports whether Mautic instructed the caller to hide the form.
	HideForm bool
	// SuccessMessage is the rendered post-submit message, if any.
	SuccessMessage string
	// ErrorMessage is the general submission error message, if any.
	ErrorMessage string
	// ValidationErrors maps field aliases to validation error messages.
	ValidationErrors map[string]string
	// Results holds the echoed submission values returned by Mautic.
	Results map[string]FlexValue
}

// DynamicContentRequest configures parameters for [Tracker.DynamicContent]
// (GET /dwc/{objectAlias}).
type DynamicContentRequest struct {
	// PageURL is an optional HTTP/HTTPS page URL forwarded as page_url.
	PageURL string
	// Fields holds optional flat publicly updatable contact fields.
	Fields map[string]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}

// DynamicContentResult is the typed response returned by GET /dwc/{objectAlias}.
type DynamicContentResult struct {
	// Found is true on HTTP 200 and false on HTTP 204 No Content.
	Found bool
	// Content is the HTML/text dynamic content returned for the slot.
	Content string
	// ContactID is the numeric Mautic contact ID, or 0 when untracked.
	ContactID int
	// SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
	SessionID Secret
	// DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].
	DeviceID Secret
}

// EncodeTrackingData encodes flat string key/value pairs in Mautic's legacy "d"
// parameter format verified in ClickthroughHelper::encodeArrayForUrl()
// (PHP serialize() followed by standard Base64). Keys are sorted so output is
// deterministic. When placing the result in a URL query string, standard query
// escaping (such as url.Values.Encode) applies the outer URL encoding.
func EncodeTrackingData(fields map[string]string) (string, error) {
	for k, v := range fields {
		if err := validateFieldAlias(k); err != nil {
			return "", err
		}
		if err := validateFlatValue(v); err != nil {
			return "", err
		}
	}
	return encodePHPSerializedBase64(fields), nil
}

// encodePHPSerializedBase64 serializes pre-validated flat key/value pairs in
// Mautic's PHP serialize() + Base64 format with sorted keys.
func encodePHPSerializedBase64(fields map[string]string) string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var b strings.Builder
	fmt.Fprintf(&b, "a:%d:{", len(keys))
	for _, k := range keys {
		v := fields[k]
		fmt.Fprintf(&b, "s:%d:\"%s\";s:%d:\"%s\";", len(k), k, len(v), v)
	}
	b.WriteByte('}')
	return base64.StdEncoding.EncodeToString([]byte(b.String()))
}

// TrackPageView records a page view or event via POST /mtc/event, updating
// session (when non-nil) from both Set-Cookie headers and the JSON identity
// payload. It never retries automatically and never follows redirects.
func (t *Tracker) TrackPageView(ctx context.Context, session *TrackingSession, event PageViewEvent) (*TrackEventResult, *Response, error) {
	form, sensitive, err := buildPageViewValues(event, session)
	if err != nil {
		return nil, nil, err
	}

	headers := http.Header{
		"Content-Type":     []string{"application/x-www-form-urlencoded"},
		"X-Requested-With": []string{"XMLHttpRequest"},
	}
	body, resp, err := t.doRequest(ctx, http.MethodPost, "/mtc/event", nil, strings.NewReader(form.Encode()), headers, session, event.Visitor, sensitive, false)
	if err != nil {
		return nil, resp, err
	}

	var wire struct {
		Success  FlexInt         `json:"success"`
		ID       FlexInt         `json:"id"`
		SID      Secret          `json:"sid"`
		DeviceID Secret          `json:"device_id"`
		Events   json.RawMessage `json:"events"`
	}
	if decErr := json.Unmarshal(body, &wire); decErr != nil {
		return nil, resp, &AcceptedWriteError{
			StatusCode: resp.StatusCode,
			RequestID:  resp.RequestID,
			Err:        decErr,
		}
	}

	res := &TrackEventResult{
		Success:   int(wire.Success) == 1,
		ContactID: int(wire.ID),
		SessionID: wire.SID,
		DeviceID:  wire.DeviceID,
		Events:    wire.Events,
	}
	res.Tracked = res.Success && (res.ContactID > 0 || !res.DeviceID.IsZero())
	session.updateFromIdentity(res.ContactID, res.DeviceID)
	return res, resp, nil
}

// Identify identifies or updates a tracked visitor through POST /mtc/event
// using Mautic contact fields marked as "publicly updatable".
func (t *Tracker) Identify(ctx context.Context, session *TrackingSession, req IdentifyRequest) (*TrackEventResult, *Response, error) {
	fields := make(map[string]string, len(req.Fields)+3)
	for k, v := range req.Fields {
		fields[k] = v
	}
	if req.Email != "" {
		fields["email"] = req.Email
	}
	if req.FirstName != "" {
		fields["firstname"] = req.FirstName
	}
	if req.LastName != "" {
		fields["lastname"] = req.LastName
	}
	if len(fields) == 0 && len(req.Tags) == 0 {
		return nil, nil, errors.New("mautic: identify requires at least one publicly updatable field or tag")
	}
	return t.TrackPageView(ctx, session, PageViewEvent{
		PageURL:   req.PageURL,
		PageTitle: req.PageTitle,
		Tags:      req.Tags,
		Fields:    fields,
		Visitor:   req.Visitor,
	})
}

// TrackPixel records a page hit via GET /mtracking.gif, returning the response
// metadata and updating session cookies. When event.UseEncodedData is true, the
// fields are sent encoded in the legacy "d" query parameter. It never retries
// automatically.
func (t *Tracker) TrackPixel(ctx context.Context, session *TrackingSession, event PageViewEvent) (*Response, error) {
	values, sensitive, err := buildPageViewValues(event, session)
	if err != nil {
		return nil, err
	}

	query := values
	if event.UseEncodedData {
		flat := make(map[string]string, len(values))
		for k, vs := range values {
			if len(vs) > 0 {
				flat[k] = vs[0]
			}
		}
		query = url.Values{"d": []string{encodePHPSerializedBase64(flat)}}
	}

	_, resp, err := t.doRequest(ctx, http.MethodGet, "/mtracking.gif", query, nil, nil, session, event.Visitor, sensitive, false)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// GetContact queries GET /mtc to retrieve the tracked contact and device IDs
// for session. It never retries automatically because Mautic can create an
// anonymous contact when no session cookie is present.
func (t *Tracker) GetContact(ctx context.Context, session *TrackingSession, visitor VisitorContext) (*TrackedContact, *Response, error) {
	var query url.Values
	if session != nil && !session.DeviceID.IsZero() {
		query = url.Values{CookieDeviceID: []string{session.DeviceID.Reveal()}}
	}
	headers := http.Header{
		"X-Requested-With": []string{"XMLHttpRequest"},
	}
	body, resp, err := t.doRequest(ctx, http.MethodGet, "/mtc", query, nil, headers, session, visitor, nil, false)
	if err != nil {
		return nil, resp, err
	}

	// Mautic returns PHP's empty array "[]" when the request is not anonymous.
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "[]" {
		return &TrackedContact{}, resp, nil
	}

	var wire struct {
		ID       FlexInt `json:"id"`
		SID      Secret  `json:"sid"`
		DeviceID Secret  `json:"device_id"`
	}
	if decErr := json.Unmarshal(body, &wire); decErr != nil {
		return nil, resp, &AcceptedWriteError{
			StatusCode: resp.StatusCode,
			RequestID:  resp.RequestID,
			Err:        decErr,
		}
	}

	out := &TrackedContact{
		ContactID: int(wire.ID),
		SessionID: wire.SID,
		DeviceID:  wire.DeviceID,
	}
	session.updateFromIdentity(out.ContactID, out.DeviceID)
	return out, resp, nil
}

// TrackEmailOpen triggers Mautic's email open tracking pixel at
// GET /email/{idHash}.gif. It never retries automatically.
func (t *Tracker) TrackEmailOpen(ctx context.Context, idHash string, visitor VisitorContext) (*Response, error) {
	if err := validatePathSegment(idHash); err != nil {
		return nil, err
	}
	path := "/email/" + url.PathEscape(idHash) + ".gif"
	_, resp, err := t.doRequest(ctx, http.MethodGet, path, nil, nil, nil, nil, visitor, nil, false)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// ResolveRedirect calls Mautic's tracked link endpoint at GET /r/{redirectId}
// without following the HTTP 3xx redirect, returning the destination Location
// and updating session cookies (including Blocked-Tracking when set).
func (t *Tracker) ResolveRedirect(ctx context.Context, session *TrackingSession, redirectID string, req RedirectRequest) (*RedirectResult, *Response, error) {
	if err := validatePathSegment(redirectID); err != nil {
		return nil, nil, err
	}
	query := make(url.Values)
	var sensitive []string
	if req.Clickthrough != "" {
		if err := validateFlatValue(req.Clickthrough); err != nil {
			return nil, nil, err
		}
		query.Set("ct", req.Clickthrough)
	}
	for k, v := range req.Query {
		if err := validateFieldAlias(k); err != nil {
			return nil, nil, err
		}
		if err := validateFlatValue(v); err != nil {
			return nil, nil, err
		}
		query.Set(k, v)
		if len(v) >= minRedactedPersonalDataLen {
			sensitive = append(sensitive, v)
		}
	}

	path := "/r/" + url.PathEscape(redirectID)
	_, resp, err := t.doRequest(ctx, http.MethodGet, path, query, nil, nil, session, req.Visitor, sensitive, true)
	if err != nil {
		return nil, resp, err
	}
	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return nil, resp, fmt.Errorf("mautic: expected redirect status for /r/{redirectId}, got http %d", resp.StatusCode)
	}

	blocked := session != nil && session.Blocked
	return &RedirectResult{
		StatusCode:      resp.StatusCode,
		Location:        resp.Header.Get("Location"),
		TrackingBlocked: blocked,
	}, resp, nil
}

// SubmitForm submits a public Mautic form to POST /form/submit?ajax=1 using
// Mautic's mauticform[...] form encoding and returns the parsed JSON result.
// It never retries automatically and never follows redirects.
func (t *Tracker) SubmitForm(ctx context.Context, session *TrackingSession, req PublicFormSubmission) (*PublicFormResult, *Response, error) {
	if req.FormID <= 0 {
		return nil, nil, errors.New("mautic: form id must be positive")
	}
	form := make(url.Values)
	form.Set("mauticform[formId]", strconv.Itoa(req.FormID))
	form.Set("mauticform[messenger]", "1")

	if req.FormName != "" {
		if err := validateFieldAlias(req.FormName); err != nil {
			return nil, nil, err
		}
		form.Set("mauticform[formName]", req.FormName)
	}
	if req.ReturnURL != "" {
		if err := validateTrackingURL(req.ReturnURL); err != nil {
			return nil, nil, err
		}
		form.Set("mauticform[return]", req.ReturnURL)
	}

	var sensitive []string
	for k, v := range req.Fields {
		if err := validateFieldAlias(k); err != nil {
			return nil, nil, err
		}
		if err := validateFlatValue(v); err != nil {
			return nil, nil, err
		}
		form.Set("mauticform["+k+"]", v)
		if len(v) >= minRedactedPersonalDataLen {
			sensitive = append(sensitive, v)
		}
	}
	for k, vals := range req.MultiFields {
		if err := validateFieldAlias(k); err != nil {
			return nil, nil, err
		}
		for _, v := range vals {
			if err := validateFlatValue(v); err != nil {
				return nil, nil, err
			}
			form.Add("mauticform["+k+"][]", v)
			if len(v) >= minRedactedPersonalDataLen {
				sensitive = append(sensitive, v)
			}
		}
	}

	query := url.Values{"ajax": []string{"1"}}
	headers := http.Header{
		"Content-Type":     []string{"application/x-www-form-urlencoded"},
		"X-Requested-With": []string{"XMLHttpRequest"},
	}
	body, resp, err := t.doRequest(ctx, http.MethodPost, "/form/submit", query, strings.NewReader(form.Encode()), headers, session, req.Visitor, sensitive, false)
	if err != nil {
		return nil, resp, err
	}

	var wire struct {
		Success          FlexInt              `json:"success"`
		FormName         string               `json:"formName"`
		Redirect         string               `json:"redirect"`
		HideForm         bool                 `json:"hideform"`
		SuccessMessage   string               `json:"successMessage"`
		ErrorMessage     string               `json:"errorMessage"`
		ValidationErrors map[string]string    `json:"validationErrors"`
		Results          map[string]FlexValue `json:"results"`
	}
	if decErr := json.Unmarshal(body, &wire); decErr != nil {
		return nil, resp, &AcceptedWriteError{
			StatusCode: resp.StatusCode,
			RequestID:  resp.RequestID,
			Err:        decErr,
		}
	}

	return &PublicFormResult{
		Success:          int(wire.Success) == 1,
		FormName:         wire.FormName,
		Redirect:         wire.Redirect,
		HideForm:         wire.HideForm,
		SuccessMessage:   wire.SuccessMessage,
		ErrorMessage:     wire.ErrorMessage,
		ValidationErrors: wire.ValidationErrors,
		Results:          wire.Results,
	}, resp, nil
}

// DynamicContent fetches a public Dynamic Web Content (DWC) slot from
// GET /dwc/{objectAlias}. HTTP 204 No Content returns Found=false without error.
func (t *Tracker) DynamicContent(ctx context.Context, session *TrackingSession, slotAlias string, req DynamicContentRequest) (*DynamicContentResult, *Response, error) {
	if err := validatePathSegment(slotAlias); err != nil {
		return nil, nil, err
	}
	query := make(url.Values)
	var sensitive []string
	if req.PageURL != "" {
		if err := validateTrackingURL(req.PageURL); err != nil {
			return nil, nil, err
		}
		query.Set("page_url", req.PageURL)
	}
	if session != nil && !session.DeviceID.IsZero() {
		query.Set(CookieDeviceID, session.DeviceID.Reveal())
	}
	for k, v := range req.Fields {
		if err := validateFieldAlias(k); err != nil {
			return nil, nil, err
		}
		if err := validateFlatValue(v); err != nil {
			return nil, nil, err
		}
		query.Set(k, v)
		if len(v) >= minRedactedPersonalDataLen {
			sensitive = append(sensitive, v)
		}
	}

	headers := http.Header{
		"X-Requested-With": []string{"XMLHttpRequest"},
	}
	path := "/dwc/" + url.PathEscape(slotAlias)
	body, resp, err := t.doRequest(ctx, http.MethodGet, path, query, nil, headers, session, req.Visitor, sensitive, false)
	if err != nil {
		return nil, resp, err
	}
	if resp.StatusCode == http.StatusNoContent {
		return &DynamicContentResult{Found: false}, resp, nil
	}

	var wire struct {
		Content  string  `json:"content"`
		ID       FlexInt `json:"id"`
		SID      Secret  `json:"sid"`
		DeviceID Secret  `json:"device_id"`
	}
	if decErr := json.Unmarshal(body, &wire); decErr != nil {
		return nil, resp, &AcceptedWriteError{
			StatusCode: resp.StatusCode,
			RequestID:  resp.RequestID,
			Err:        decErr,
		}
	}

	out := &DynamicContentResult{
		Found:     true,
		Content:   wire.Content,
		ContactID: int(wire.ID),
		SessionID: wire.SID,
		DeviceID:  wire.DeviceID,
	}
	session.updateFromIdentity(out.ContactID, out.DeviceID)
	return out, resp, nil
}

// doRequest executes a single, non-retried HTTP tracking request without any
// API credentials. It updates session from Set-Cookie headers, blocks
// unexpected 3xx redirects, and redacts sensitive visitor values from errors.
func (t *Tracker) doRequest(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body io.Reader,
	extraHeaders http.Header,
	session *TrackingSession,
	visitor VisitorContext,
	sensitive []string,
	allowRedirect bool,
) ([]byte, *Response, error) {
	if err := validateVisitorContext(visitor); err != nil {
		return nil, nil, err
	}

	allSensitive := make([]string, 0, len(sensitive)+8)
	allSensitive = append(allSensitive, sensitive...)
	if len(visitor.IP) >= minRedactedPersonalDataLen {
		allSensitive = append(allSensitive, visitor.IP)
	}
	allSensitive = append(allSensitive, session.secretsForRedaction()...)

	reqCtx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()

	fullURL := t.buildURL(path, query)
	req, err := t.newRequest(reqCtx, method, fullURL, body)
	if err != nil {
		return nil, nil, errors.New("mautic: failed to build tracking request")
	}

	for k, vals := range t.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	for k, vals := range extraHeaders {
		req.Header[k] = append([]string(nil), vals...)
	}

	if visitor.UserAgent != "" {
		req.Header.Set("User-Agent", visitor.UserAgent)
	} else {
		req.Header.Set("User-Agent", t.userAgent)
	}
	if visitor.IP != "" {
		req.Header.Set("X-Forwarded-For", visitor.IP)
	}
	origin := visitor.Origin
	if origin == "" {
		origin = t.origin
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if visitor.Referer != "" {
		req.Header.Set("Referer", visitor.Referer)
	}
	if visitor.RespectDoNotTrack {
		req.Header.Set("DNT", "1")
	}
	if visitor.GlobalPrivacyControl {
		req.Header.Set("Sec-GPC", "1")
	}
	if cookieHdr := session.cookieHeader(); cookieHdr != "" {
		req.Header.Set("Cookie", cookieHdr)
	}

	// Defense in depth: never send Authorization headers on public tracking.
	req.Header.Del("Authorization")
	req.Header.Del("Proxy-Authorization")

	start := t.now()
	httpResp, err := t.httpClient.Do(req)
	if err != nil {
		return nil, nil, sanitizeTrackingTransportError(err, allSensitive)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(httpResp.Body, maxDrainBytes))
		_ = httpResp.Body.Close()
	}()

	session.applyResponseCookies(httpResp.Cookies(), t.now())
	resp := buildTrackingResponse(httpResp)

	if t.logger != nil {
		t.logger.DebugContext(ctx, "mautic tracking request",
			slog.String("method", method),
			slog.String("path", path),
			slog.Int("status", httpResp.StatusCode),
			slog.Duration("duration", t.now().Sub(start)),
		)
	}

	if httpResp.StatusCode >= 300 && httpResp.StatusCode < 400 {
		if allowRedirect {
			return nil, resp, nil
		}
		return nil, resp, fmt.Errorf("%w: http %d", ErrTrackingRedirectBlocked, httpResp.StatusCode)
	}

	if httpResp.StatusCode >= 400 {
		errBody, _ := readLimitedBody(httpResp.Body, maxErrorBodyBytes)
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, errBody, resp.RequestID, t.now())
		redactAPIErrorWithMinLen(apiErr, minRedactedPersonalDataLen, allSensitive...)
		return nil, resp, apiErr
	}

	respBytes, readErr := readLimitedBody(httpResp.Body, t.maxResponseBytes)
	if readErr != nil {
		return nil, resp, &AcceptedWriteError{
			StatusCode: resp.StatusCode,
			RequestID:  resp.RequestID,
			Err:        readErr,
		}
	}
	return respBytes, resp, nil
}

// buildURL joins path onto t.baseURL and attaches query if non-empty.
func (t *Tracker) buildURL(path string, query url.Values) string {
	u := *t.baseURL
	u.Path = t.baseURL.Path + path
	u.RawPath = ""
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}
	return u.String()
}

// buildPageViewValues validates event and builds flat form/query parameters
// matching Mautic's mtc.js PageBundle\EventListener\BuildJsSubscriber.
func buildPageViewValues(event PageViewEvent, session *TrackingSession) (url.Values, []string, error) {
	if err := validateTrackingURL(event.PageURL); err != nil {
		return nil, nil, err
	}
	values := make(url.Values)
	values.Set("page_url", event.PageURL)

	var sensitive []string
	setOptional := func(key, val string) error {
		if val == "" {
			return nil
		}
		if err := validateFlatValue(val); err != nil {
			return err
		}
		values.Set(key, val)
		return nil
	}

	optionalPairs := [][2]string{
		{"page_title", event.PageTitle},
		{"page_language", event.PageLanguage},
		{"preferred_locale", event.PreferredLocale},
		{"page_referrer", event.PageReferrer},
		{"timezone", event.Timezone},
		{"resolution", event.Resolution},
		{"platform", event.Platform},
		{"ct", event.Clickthrough},
	}
	for _, pair := range optionalPairs {
		if err := setOptional(pair[0], pair[1]); err != nil {
			return nil, nil, err
		}
	}

	if event.Counter != nil {
		values.Set("counter", strconv.Itoa(*event.Counter))
	}
	if event.TimezoneOffset != nil {
		values.Set("timezone_offset", strconv.Itoa(*event.TimezoneOffset))
	}
	if event.DoNotTrack != nil {
		values.Set("do_not_track", strconv.FormatBool(*event.DoNotTrack))
	}
	if len(event.Tags) > 0 {
		cleanTags := make([]string, 0, len(event.Tags))
		for _, tag := range event.Tags {
			if err := validateFlatValue(tag); err != nil {
				return nil, nil, err
			}
			if trimmed := strings.TrimSpace(tag); trimmed != "" {
				cleanTags = append(cleanTags, trimmed)
			}
		}
		if len(cleanTags) > 0 {
			values.Set("tags", strings.Join(cleanTags, ","))
		}
	}
	if session != nil && !session.DeviceID.IsZero() {
		values.Set(CookieDeviceID, session.DeviceID.Reveal())
	}
	for k, v := range event.Fields {
		if err := validateFieldAlias(k); err != nil {
			return nil, nil, err
		}
		if err := validateFlatValue(v); err != nil {
			return nil, nil, err
		}
		values.Set(k, v)
		if len(v) >= minRedactedPersonalDataLen {
			sensitive = append(sensitive, v)
		}
	}
	return values, sensitive, nil
}

// validateTrackingURL ensures rawURL is a valid HTTP/HTTPS URL with a host and
// without userinfo or ASCII control characters. Error messages never echo the
// URL so sensitive query values (such as emails) cannot leak into logs.
func validateTrackingURL(rawURL string) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return errors.New("mautic: page url is required")
	}
	if !isValidHeaderValue(trimmed) {
		return errors.New("mautic: page url contains invalid characters")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return errors.New("mautic: page url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Hostname() == "" {
		return errors.New("mautic: page url must be an absolute http or https url with a host")
	}
	if u.User != nil {
		return errors.New("mautic: page url must not contain userinfo")
	}
	return nil
}

// validateOrigin ensures origin is a valid scheme://host[:port] Origin header.
func validateOrigin(origin string) error {
	if strings.TrimSpace(origin) == "" || !isValidHeaderValue(origin) {
		return errors.New("mautic: invalid origin")
	}
	u, err := url.Parse(origin)
	if err != nil {
		return errors.New("mautic: invalid origin")
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("mautic: origin must be scheme://host[:port]")
	}
	return nil
}

// validateVisitorContext validates optional IP, User-Agent, Origin, and Referer
// fields without echoing sensitive values in error messages.
func validateVisitorContext(v VisitorContext) error {
	if v.IP != "" {
		if _, err := netip.ParseAddr(v.IP); err != nil {
			return errors.New("mautic: visitor IP must be a valid IPv4 or IPv6 address")
		}
	}
	if v.UserAgent != "" && !isValidHeaderValue(v.UserAgent) {
		return errors.New("mautic: visitor user agent contains invalid characters")
	}
	if v.Origin != "" {
		if err := validateOrigin(v.Origin); err != nil {
			return err
		}
	}
	if v.Referer != "" {
		if err := validateTrackingURL(v.Referer); err != nil {
			return errors.New("mautic: visitor referer must be a valid http or https url")
		}
	}
	return nil
}

// validateFieldAlias ensures a flat tracking or form field name uses only
// safe ASCII identifier characters ([a-zA-Z0-9_-]).
func validateFieldAlias(name string) error {
	if name == "" || len(name) > 128 {
		return errors.New("mautic: field alias must be between 1 and 128 characters")
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return errors.New("mautic: field alias contains invalid characters")
	}
	return nil
}

// validateFlatValue rejects NUL, CR, and LF control bytes in flat tracking values.
func validateFlatValue(v string) error {
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c == 0 || c == '\r' || c == '\n' {
			return errors.New("mautic: tracking field value contains invalid control characters")
		}
	}
	return nil
}

// buildTrackingResponse constructs a [*Response] from an HTTP tracking
// response with Set-Cookie headers removed so raw session cookies are not
// copied onto metadata headers.
func buildTrackingResponse(httpResp *http.Response) *Response {
	hdr := httpResp.Header.Clone()
	hdr.Del("Set-Cookie")
	return &Response{
		StatusCode:    httpResp.StatusCode,
		Header:        hdr,
		RequestID:     httpResp.Header.Get("X-Request-Id"),
		ServerVersion: httpResp.Header.Get("Mautic-Version"),
		RateLimit:     parseRateLimit(httpResp.Header),
	}
}

// sanitizeTrackingTransportError scrubs sensitive values (such as visitor email
// or device cookies in GET query strings) from url.Error returned by http.Client.
func sanitizeTrackingTransportError(err error, sensitive []string) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		clean := *ue
		if parsed, parseErr := url.Parse(clean.URL); parseErr == nil {
			parsed.RawQuery = ""
			clean.URL = parsed.String()
		}
		if len(sensitive) > 0 && clean.Err != nil {
			msg := clean.Err.Error()
			scrubbed := scrubSensitiveString(msg, sensitive)
			if scrubbed != msg {
				clean.Err = errors.New(scrubbed)
			}
		}
		return &clean
	}
	return err
}

// scrubSensitiveString replaces any sensitive string (raw, URL-escaped, or
// Base64-encoded) of at least minRedactedPersonalDataLen bytes with
// redactedValue.
func scrubSensitiveString(s string, sensitive []string) string {
	for _, val := range sensitive {
		if len(val) < minRedactedPersonalDataLen {
			continue
		}
		s = strings.ReplaceAll(s, val, redactedValue)
		s = strings.ReplaceAll(s, url.QueryEscape(val), redactedValue)
		s = strings.ReplaceAll(s, url.PathEscape(val), redactedValue)
		s = strings.ReplaceAll(s, base64.StdEncoding.EncodeToString([]byte(val)), redactedValue)
	}
	return s
}
