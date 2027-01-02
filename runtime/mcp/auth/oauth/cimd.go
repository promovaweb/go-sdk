package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

const (
	// CIMDMaxBytes is the maximum accepted size of a client metadata document (5 KiB).
	CIMDMaxBytes = 5 * 1024
	// CIMDJWKSMaxBytes is the maximum accepted size of a client JWKS document (64 KiB).
	CIMDJWKSMaxBytes = 64 * 1024
	// CIMDTimeout is the maximum time allowed to fetch a client metadata document.
	CIMDTimeout = 5 * time.Second
	// defaultCIMDMaxConcurrent caps concurrent outbound CIMD/JWKS fetches.
	defaultCIMDMaxConcurrent = 8
	// defaultCIMDMaxPerMinute caps outbound CIMD/JWKS fetches per minute.
	defaultCIMDMaxPerMinute = 60
	// cimdDefaultTTL is the cache TTL when Cache-Control omits max-age.
	cimdDefaultTTL = time.Hour
	// cimdMinTTL is the shortest positive cache TTL for a metadata document.
	cimdMinTTL = time.Minute
	// cimdMaxTTL is the longest cache TTL honored from Cache-Control.
	cimdMaxTTL = 24 * time.Hour
	// cimdNegativeTTL is the cache duration for failed metadata document fetches.
	cimdNegativeTTL = time.Minute
	// cimdMaxEntries caps the number of cached metadata documents in memory.
	cimdMaxEntries = 500
	// cimdMaxRedirects caps the number of redirect_uris allowed in a metadata document.
	cimdMaxRedirects = 10
)

// cimdNoCachePattern detects no-store or no-cache directives in Cache-Control.
var cimdNoCachePattern = regexp.MustCompile(`(?i)no-store|no-cache`)

// cimdMaxAgePattern extracts max-age seconds from Cache-Control.
var cimdMaxAgePattern = regexp.MustCompile(`(?i)max-age=(\d+)`)

// internalPrefixes enumerates IPv4 and IPv6 ranges that must never be reached by CIMD fetches.
var internalPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("::ffff:0:0/96"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("ff00::/8"),
}

// CIMDClient represents an OAuth client resolved from a Client ID Metadata Document.
type CIMDClient struct {
	// ClientID is the canonical HTTPS URL of the metadata document.
	ClientID string
	// Name is the display label formatted as "Client Name (host)".
	Name string
	// RedirectURIs lists the validated redirect URIs declared by the document.
	RedirectURIs []string
	// TokenEndpointAuthMethod records the declared authentication method ("none" or "private_key_jwt").
	TokenEndpointAuthMethod string
	// JWKSURI is the optional HTTPS JWKS URL declared for private_key_jwt authentication.
	JWKSURI string
	// JWKS is the optional inline JWK Set JSON declared for private_key_jwt authentication.
	JWKS []byte
}

// CIMDError describes why a metadata document was refused with a safe public message.
type CIMDError struct {
	// Message is safe to return to the caller.
	Message string
}

// Error implements the error interface.
func (e *CIMDError) Error() string {
	return e.Message
}

// isInternalAddr reports whether addr points inside a private, loopback,
// link-local, multicast, or reserved network range.
func isInternalAddr(addr netip.Addr) bool {
	if addr.Is4In6() {
		addr = addr.Unmap()
	}
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, prefix := range internalPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// isNonCanonicalIPv4 detects alternative IPv4 forms (decimal integer, octal, hex)
// that OS resolvers may accept as loopback or private addresses.
func isNonCanonicalIPv4(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		if _, err := strconv.ParseUint(p, 0, 32); err != nil {
			return false
		}
	}
	return true
}

// IsInternalHost reports whether hostname or IP literal points inside the local
// or private network, including IPv6, IPv4-mapped IPv6, and non-canonical IPv4 forms.
func IsInternalHost(hostname string) bool {
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(hostname)), ".")
	if host == "" || host == "localhost" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".lan") ||
		strings.HasSuffix(host, ".home.arpa") {
		return true
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if idx := strings.IndexByte(host, '%'); idx >= 0 {
		host = host[:idx]
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Is4In6() || isInternalAddr(addr)
	}
	return isNonCanonicalIPv4(host)
}

// IsCIMDClientID reports whether value is a canonical HTTPS URL with a non-root
// path suitable as a Client ID Metadata Document identifier.
func IsCIMDClientID(value string) bool {
	if !strings.HasPrefix(value, "https://") || len(value) > 2048 || strings.Contains(value, "#") {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || strings.ToLower(u.Scheme) != "https" || u.User != nil || u.Fragment != "" {
		return false
	}
	if u.Path == "" || u.Path == "/" || strings.Contains(u.Path, "..") {
		return false
	}
	return u.String() == value
}

// cimdTTL parses Cache-Control into a bounded cache lifetime.
func cimdTTL(cacheControl string) time.Duration {
	if cimdNoCachePattern.MatchString(cacheControl) {
		return cimdMinTTL
	}
	m := cimdMaxAgePattern.FindStringSubmatch(cacheControl)
	if m == nil {
		return cimdDefaultTTL
	}
	secs, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return cimdDefaultTTL
	}
	ttl := time.Duration(secs) * time.Second
	if ttl < cimdMinTTL {
		return cimdMinTTL
	}
	if ttl > cimdMaxTTL {
		return cimdMaxTTL
	}
	return ttl
}

// ParseCIMDDocument validates a decoded JSON metadata document against rawURL.
func ParseCIMDDocument(rawURL string, value any) (CIMDClient, error) {
	doc, ok := value.(map[string]any)
	if !ok {
		return CIMDClient{}, &CIMDError{Message: "The client metadata document is not a JSON object."}
	}
	if doc["client_id"] != rawURL {
		return CIMDClient{}, &CIMDError{Message: "The client_id of the metadata document does not match its URL."}
	}
	rawName, _ := doc["client_name"].(string)
	rawName = strings.TrimSpace(rawName)
	if rawName == "" {
		return CIMDClient{}, &CIMDError{Message: "The client metadata document has no client_name."}
	}
	urisRaw, ok := doc["redirect_uris"].([]any)
	if !ok || len(urisRaw) == 0 || len(urisRaw) > cimdMaxRedirects {
		return CIMDClient{}, &CIMDError{Message: "The client metadata document needs 1 to 10 valid redirect_uris."}
	}
	uris := make([]string, 0, len(urisRaw))
	for _, v := range urisRaw {
		s, ok := v.(string)
		if !ok || !ValidRedirectURI(s) {
			return CIMDClient{}, &CIMDError{Message: "The client metadata document needs 1 to 10 valid redirect_uris."}
		}
		if !slices.Contains(uris, s) {
			uris = append(uris, s)
		}
	}
	method := "none"
	if mv, present := doc["token_endpoint_auth_method"]; present {
		s, _ := mv.(string)
		method = s
	}
	if method != "none" && method != "private_key_jwt" {
		return CIMDClient{}, &CIMDError{Message: "A client metadata document must use token_endpoint_auth_method none or private_key_jwt."}
	}
	if _, present := doc["client_secret"]; present {
		return CIMDClient{}, &CIMDError{Message: "A client metadata document must not carry a client secret."}
	}
	var jwksURI string
	if rawJWKSURI, present := doc["jwks_uri"]; present {
		s, ok := rawJWKSURI.(string)
		if !ok || !IsCIMDClientID(s) {
			return CIMDClient{}, &CIMDError{Message: "The client metadata document jwks_uri must be a valid HTTPS URL."}
		}
		jwksURI = s
	}
	var jwksRaw []byte
	if rawJWKS, present := doc["jwks"]; present {
		obj, ok := rawJWKS.(map[string]any)
		if !ok {
			return CIMDClient{}, &CIMDError{Message: "The client metadata document jwks must be a JSON object."}
		}
		jwksRaw, _ = json.Marshal(obj)
	}
	if method == "private_key_jwt" && jwksURI == "" && len(jwksRaw) == 0 {
		return CIMDClient{}, &CIMDError{Message: "A private_key_jwt client metadata document must declare jwks_uri or jwks."}
	}
	u, _ := url.Parse(rawURL)
	host := ""
	if u != nil {
		host = u.Host
	}
	return CIMDClient{
		ClientID:                rawURL,
		Name:                    fmt.Sprintf("%s (%s)", sanitizeClientName(rawName), host),
		RedirectURIs:            uris,
		TokenEndpointAuthMethod: method,
		JWKSURI:                 jwksURI,
		JWKS:                    jwksRaw,
	}, nil
}

// CIMDResponse holds the HTTP response of one metadata document fetch.
type CIMDResponse struct {
	// Status is the HTTP status code returned by the remote server.
	Status int
	// Header holds the HTTP response headers (used for Cache-Control).
	Header http.Header
	// Body holds the raw response body bytes (at most CIMDMaxBytes).
	Body []byte
}

// CIMDFetch fetches a client metadata document from rawURL; overridable in tests.
type CIMDFetch func(ctx context.Context, rawURL string) (CIMDResponse, error)

// CIMDLookup resolves hostname to IP addresses; overridable in tests.
type CIMDLookup func(ctx context.Context, hostname string) ([]string, error)

// cimdCacheEntry caches a resolved client or negative error result.
type cimdCacheEntry struct {
	// client is non-nil for positive cache entries.
	client *CIMDClient
	// errMsg stores the public failure message for negative cache entries.
	errMsg string
	// freshUntil is the expiration instant of the cached entry.
	freshUntil time.Time
}

// cimdJWKSEntry caches fetched client JWKS bytes.
type cimdJWKSEntry struct {
	// raw holds the validated JWKS JSON bytes.
	raw []byte
	// freshUntil is the expiration instant of the cached JWKS.
	freshUntil time.Time
}

// CIMDResolver fetches, validates, and caches Client ID Metadata Documents and
// client JWKS documents with multi-layer anti-SSRF protection (hostname, DNS
// lookup, and connection dial) plus concurrency and per-minute fetch limits.
type CIMDResolver struct {
	// Fetch retrieves the metadata or JWKS document; defaults to an SSRF-hardened HTTP client.
	Fetch CIMDFetch
	// Lookup resolves hostnames before dialing; defaults to net.DefaultResolver.LookupHost.
	Lookup CIMDLookup
	// AllowInternal disables internal-network blocking (only for local httptest simulations).
	AllowInternal bool
	// FetchLimiter caps total outbound CIMD/JWKS fetches per minute (default 60/min).
	FetchLimiter *auth.RateLimiter
	// Now returns the current UTC time; overridable in tests.
	Now func() time.Time
	// fetchSem bounds concurrent outbound fetches.
	fetchSem chan struct{}
	// mu guards cache, order, and jwksCache.
	mu sync.Mutex
	// cache maps client ID URLs to cached results.
	cache map[string]cimdCacheEntry
	// order tracks insertion order for bounded eviction.
	order []string
	// jwksCache maps jwks_uri URLs to cached JWKS bytes.
	jwksCache map[string]cimdJWKSEntry
}

// NewCIMDResolver creates a CIMDResolver with SSRF-hardened defaults, bounded
// concurrency, and per-minute fetch rate limiting.
func NewCIMDResolver() *CIMDResolver {
	r := &CIMDResolver{
		FetchLimiter: auth.NewRateLimiter(defaultCIMDMaxPerMinute, time.Minute),
		fetchSem:     make(chan struct{}, defaultCIMDMaxConcurrent),
		cache:        make(map[string]cimdCacheEntry),
		jwksCache:    make(map[string]cimdJWKSEntry),
		Now:          func() time.Time { return time.Now().UTC() },
	}
	r.Fetch = r.defaultFetch
	r.Lookup = func(ctx context.Context, hostname string) ([]string, error) {
		return net.DefaultResolver.LookupHost(ctx, hostname)
	}
	return r
}

// acquireFetchBudget enforces per-minute and concurrency limits for outbound
// CIMD/JWKS fetches.
func (r *CIMDResolver) acquireFetchBudget(now time.Time) (func(), error) {
	if r.FetchLimiter != nil {
		if wait := r.FetchLimiter.Hit("cimd:global", now); wait > 0 {
			return nil, &CIMDError{Message: "Too many client metadata fetches; try again later."}
		}
	}
	if r.fetchSem == nil {
		return func() {}, nil
	}
	select {
	case r.fetchSem <- struct{}{}:
		return func() { <-r.fetchSem }, nil
	default:
		return nil, &CIMDError{Message: "Too many concurrent client metadata fetches; try again later."}
	}
}

// dialControl validates the resolved IP address right before opening the TCP socket,
// defeating DNS rebinding attacks where DNS changes between Lookup and Connect.
func (r *CIMDResolver) dialControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	if !r.AllowInternal && IsInternalHost(host) {
		return &CIMDError{Message: "The client metadata document host is not reachable from this server."}
	}
	return nil
}

// defaultFetch performs a single non-redirecting HTTPS GET with explicit dial
// control, no proxy, 5s timeout, and 5 KiB body cap.
func (r *CIMDResolver) defaultFetch(ctx context.Context, rawURL string) (CIMDResponse, error) {
	dialer := &net.Dialer{
		Timeout: CIMDTimeout,
		Control: r.dialControl,
	}
	client := &http.Client{
		Timeout: CIMDTimeout,
		Transport: &http.Transport{
			Proxy:             nil,
			DialContext:       dialer.DialContext,
			DisableKeepAlives: true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil) //nolint:gosec // rawURL is validated by IsCIMDClientID, Lookup, and dialControl anti-SSRF
	if err != nil {
		return CIMDResponse{}, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req) //nolint:gosec // protected by dialControl anti-SSRF, Proxy: nil, and disabled redirects
	if err != nil {
		return CIMDResponse{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.ContentLength > CIMDJWKSMaxBytes {
		return CIMDResponse{}, &CIMDError{Message: "The remote document exceeds the maximum allowed size."}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, CIMDJWKSMaxBytes+1))
	if err != nil {
		return CIMDResponse{}, err
	}
	if len(body) > CIMDJWKSMaxBytes {
		return CIMDResponse{}, &CIMDError{Message: "The remote document exceeds the maximum allowed size."}
	}
	return CIMDResponse{Status: resp.StatusCode, Header: resp.Header, Body: body}, nil
}

// FetchJWKS retrieves and caches a client's jwks_uri document using the same
// 3-layer anti-SSRF protection, concurrency cap, and per-minute fetch budget.
func (r *CIMDResolver) FetchJWKS(ctx context.Context, jwksURI string) ([]byte, error) {
	if !IsCIMDClientID(jwksURI) {
		return nil, &CIMDError{Message: "jwks_uri is not a valid HTTPS URL."}
	}
	u, _ := url.Parse(jwksURI)
	if !r.AllowInternal && IsInternalHost(u.Hostname()) {
		return nil, &CIMDError{Message: "The client JWKS host is not reachable from this server."}
	}
	now := r.Now()
	r.mu.Lock()
	if cached, ok := r.jwksCache[jwksURI]; ok && cached.freshUntil.After(now) {
		r.mu.Unlock()
		return cached.raw, nil
	}
	r.mu.Unlock()

	release, err := r.acquireFetchBudget(now)
	if err != nil {
		return nil, err
	}
	defer release()

	if !r.AllowInternal && r.Lookup != nil {
		addrs, lErr := r.Lookup(ctx, u.Hostname())
		if lErr != nil || len(addrs) == 0 {
			return nil, &CIMDError{Message: "The client JWKS host could not be resolved."}
		}
		for _, a := range addrs {
			if IsInternalHost(a) {
				return nil, &CIMDError{Message: "The client JWKS host is not reachable from this server."}
			}
		}
	}
	fetchCtx, cancel := context.WithTimeout(ctx, CIMDTimeout)
	defer cancel()
	resp, err := r.Fetch(fetchCtx, jwksURI)
	if err != nil {
		return nil, err
	}
	if resp.Status != http.StatusOK || len(resp.Body) > CIMDJWKSMaxBytes {
		return nil, &CIMDError{Message: "The client JWKS document could not be fetched."}
	}
	ttl := cimdTTL(resp.Header.Get("Cache-Control"))
	r.mu.Lock()
	if len(r.jwksCache) >= cimdMaxEntries {
		clear(r.jwksCache)
	}
	r.jwksCache[jwksURI] = cimdJWKSEntry{raw: resp.Body, freshUntil: now.Add(ttl)}
	r.mu.Unlock()
	return resp.Body, nil
}

// Resolve validates, fetches, parses, and caches the CIMD document at clientID.
func (r *CIMDResolver) Resolve(ctx context.Context, clientID string) (CIMDClient, error) {
	if !IsCIMDClientID(clientID) {
		return CIMDClient{}, &CIMDError{Message: "client_id is not a valid client metadata document URL."}
	}
	u, _ := url.Parse(clientID)
	if !r.AllowInternal && IsInternalHost(u.Hostname()) {
		return CIMDClient{}, &CIMDError{Message: "The client metadata document host is not reachable from this server."}
	}
	now := r.Now()
	r.mu.Lock()
	cached, ok := r.cache[clientID]
	r.mu.Unlock()
	if ok && cached.freshUntil.After(now) {
		if cached.client != nil {
			return *cached.client, nil
		}
		return CIMDClient{}, &CIMDError{Message: cached.errMsg}
	}

	entry := r.load(ctx, clientID, u.Hostname())
	r.mu.Lock()
	r.storeLocked(clientID, entry)
	r.mu.Unlock()
	if entry.client != nil {
		return *entry.client, nil
	}
	return CIMDClient{}, &CIMDError{Message: entry.errMsg}
}

// load performs DNS validation and fetches/parses the metadata document.
func (r *CIMDResolver) load(ctx context.Context, clientID, hostname string) cimdCacheEntry {
	now := r.Now()
	fail := func(msg string) cimdCacheEntry {
		return cimdCacheEntry{errMsg: msg, freshUntil: now.Add(cimdNegativeTTL)}
	}
	release, bErr := r.acquireFetchBudget(now)
	if bErr != nil {
		return fail(bErr.Error())
	}
	defer release()
	if !r.AllowInternal && r.Lookup != nil {
		addrs, err := r.Lookup(ctx, hostname)
		if err != nil || len(addrs) == 0 {
			return fail("The client metadata document host could not be resolved.")
		}
		for _, a := range addrs {
			if IsInternalHost(a) {
				return fail("The client metadata document host is not reachable from this server.")
			}
		}
	}
	fetchCtx, cancel := context.WithTimeout(ctx, CIMDTimeout)
	defer cancel()
	resp, err := r.Fetch(fetchCtx, clientID)
	if err != nil {
		var ce *CIMDError
		if errors.As(err, &ce) {
			return fail(ce.Message)
		}
		return fail("The client metadata document could not be fetched.")
	}
	if resp.Status >= 300 && resp.Status < 400 {
		return fail("The client metadata document must not redirect.")
	}
	if resp.Status != http.StatusOK {
		return fail(fmt.Sprintf("The client metadata document answered HTTP %d.", resp.Status))
	}
	if len(resp.Body) > CIMDMaxBytes {
		return fail("The client metadata document is larger than 5 KiB.")
	}
	var value any
	if unmarshalErr := json.Unmarshal(resp.Body, &value); unmarshalErr != nil {
		return fail("The client metadata document is not valid JSON.")
	}
	client, err := ParseCIMDDocument(clientID, value)
	if err != nil {
		return fail(err.Error())
	}
	ttl := cimdTTL(resp.Header.Get("Cache-Control"))
	cp := client
	return cimdCacheEntry{client: &cp, freshUntil: now.Add(ttl)}
}

// storeLocked inserts entry into the bounded cache while r.mu is held.
func (r *CIMDResolver) storeLocked(id string, entry cimdCacheEntry) {
	if _, exists := r.cache[id]; exists {
		for i, k := range r.order {
			if k == id {
				r.order = append(r.order[:i], r.order[i+1:]...)
				break
			}
		}
	}
	r.cache[id] = entry
	r.order = append(r.order, id)
	for len(r.cache) > cimdMaxEntries && len(r.order) > 0 {
		delete(r.cache, r.order[0])
		r.order = r.order[1:]
	}
}
