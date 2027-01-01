package mautic

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Known Mautic tracking cookie names verified against Mautic 5.2.12, 6.0.10,
// and 7.3.0 (DeviceTrackingService, ContactTrackingService, PageModel, and
// PageBundle\Controller\PublicController).
const (
	// CookieDeviceID is the primary 23-character Mautic device tracking cookie.
	CookieDeviceID = "mautic_device_id"
	// CookieContactID is the numeric Mautic contact ID cookie.
	CookieContactID = "mtc_id"
	// CookieRefererID stores the last recorded page hit ID for sequential hits.
	CookieRefererID = "mautic_referer_id"
	// CookieLegacySessionID is the legacy session cookie read by Mautic when
	// migrating visitors to mautic_device_id.
	CookieLegacySessionID = "mautic_session_id"
	// CookieBlockedTracking is a short-lived cookie set by Mautic redirects when
	// tracking is blocked for the visitor.
	CookieBlockedTracking = "Blocked-Tracking"
)

// TrackingCookie represents a single Mautic tracking cookie persisted by the
// caller outside the SDK. Value is wrapped in [Secret] so cookie identifiers
// are never printed in logs, errors, or JSON output.
type TrackingCookie struct {
	// Name is the HTTP cookie name (for example, "mautic_device_id").
	Name string
	// Value is the opaque cookie value protected by [Secret].
	Value Secret
}

// TrackingSession holds the per-visitor Mautic tracking state (contact ID,
// device ID, referer hit ID, and any additional tracking cookies returned by
// Mautic). Because [Tracker] is stateless and safe for concurrent use across
// visitors, callers persist and restore one [TrackingSession] per visitor using
// [TrackingSession.ExportCookies] and [ImportTrackingSession] (or the HTTP
// cookie helpers [TrackingSession.ExportHTTPCookies] and
// [ImportTrackingSessionFromHTTP]).
type TrackingSession struct {
	// ContactID is the numeric Mautic contact identifier (from mtc_id or JSON).
	ContactID int
	// DeviceID is the Mautic device tracking identifier (mautic_device_id),
	// wrapped in [Secret] to avoid leaking visitor identifiers in logs.
	DeviceID Secret
	// RefererID is the last recorded page hit identifier (mautic_referer_id),
	// wrapped in [Secret].
	RefererID Secret
	// Blocked reports whether Mautic signaled Blocked-Tracking for this visitor.
	Blocked bool
	// ExtraCookies holds any additional Mautic cookies (for example,
	// mautic_session_id) with values wrapped in [Secret].
	ExtraCookies []TrackingCookie
}

// NewTrackingSession returns an empty [TrackingSession] for a new visitor.
func NewTrackingSession() *TrackingSession {
	return &TrackingSession{}
}

// ImportTrackingSession restores a [TrackingSession] from previously exported
// [TrackingCookie] entries. Cookies with empty names or values are ignored.
func ImportTrackingSession(cookies []TrackingCookie) *TrackingSession {
	s := &TrackingSession{}
	for _, c := range cookies {
		name := strings.TrimSpace(c.Name)
		val := c.Value.Reveal()
		if name == "" || val == "" || !isValidCookieName(name) || !isValidHeaderValue(val) {
			continue
		}
		s.setCookieValue(name, val)
	}
	return s
}

// ImportTrackingSessionFromHTTP builds a [TrackingSession] from incoming HTTP
// request cookies (for example, r.Cookies()), importing only recognized Mautic
// tracking cookies (mautic_device_id, mtc_id, mautic_referer_id,
// mautic_session_id, and Blocked-Tracking) so unrelated application session or
// authentication cookies are never forwarded to Mautic.
func ImportTrackingSessionFromHTTP(cookies []*http.Cookie) *TrackingSession {
	s := &TrackingSession{}
	for _, c := range cookies {
		if c == nil || !isKnownMauticCookie(c.Name) || c.Value == "" || !isValidHeaderValue(c.Value) {
			continue
		}
		s.setCookieValue(c.Name, c.Value)
	}
	return s
}

// ExportCookies returns a deterministic, sorted snapshot of all tracking
// cookies currently held in s, with every value wrapped in [Secret].
func (s *TrackingSession) ExportCookies() []TrackingCookie {
	if s == nil {
		return nil
	}
	byName := make(map[string]Secret, 4+len(s.ExtraCookies))
	for _, c := range s.ExtraCookies {
		if c.Name != "" && !c.Value.IsZero() {
			byName[c.Name] = c.Value
		}
	}
	if !s.DeviceID.IsZero() {
		byName[CookieDeviceID] = s.DeviceID
	}
	if s.ContactID > 0 {
		byName[CookieContactID] = NewSecret(strconv.Itoa(s.ContactID))
	}
	if !s.RefererID.IsZero() {
		byName[CookieRefererID] = s.RefererID
	}
	if s.Blocked {
		byName[CookieBlockedTracking] = NewSecret("1")
	}

	names := make([]string, 0, len(byName))
	for k := range byName {
		names = append(names, k)
	}
	slices.Sort(names)

	out := make([]TrackingCookie, 0, len(names))
	for _, name := range names {
		out = append(out, TrackingCookie{Name: name, Value: byName[name]})
	}
	return out
}

// ExportHTTPCookies returns [http.Cookie] values suitable for writing back to a
// visitor's browser response. Cookies default to Secure=true, HttpOnly=true,
// and SameSite=Lax; callers may adjust attributes before calling
// http.SetCookie if cross-site delivery is required.
func (s *TrackingSession) ExportHTTPCookies() []*http.Cookie {
	exported := s.ExportCookies()
	if len(exported) == 0 {
		return nil
	}
	out := make([]*http.Cookie, 0, len(exported))
	for _, c := range exported {
		hc := &http.Cookie{
			Name:     c.Name,
			Value:    c.Value.Reveal(),
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		}
		switch c.Name {
		case CookieDeviceID:
			hc.MaxAge = 31536000
		case CookieBlockedTracking:
			hc.MaxAge = 15
		}
		out = append(out, hc)
	}
	return out
}

// Clone returns a deep copy of s. If s is nil, Clone returns nil.
func (s *TrackingSession) Clone() *TrackingSession {
	if s == nil {
		return nil
	}
	cp := *s
	if len(s.ExtraCookies) > 0 {
		cp.ExtraCookies = make([]TrackingCookie, len(s.ExtraCookies))
		copy(cp.ExtraCookies, s.ExtraCookies)
	}
	return &cp
}

// Clear removes all tracking identifiers and cookies from s (for example, when
// a visitor revokes consent).
func (s *TrackingSession) Clear() {
	if s == nil {
		return
	}
	*s = TrackingSession{}
}

// setCookieValue stores a single validated cookie name/value into s.
func (s *TrackingSession) setCookieValue(name, value string) {
	switch name {
	case CookieDeviceID:
		s.DeviceID = NewSecret(value)
	case CookieContactID:
		if id, err := strconv.Atoi(value); err == nil && id > 0 {
			s.ContactID = id
		}
	case CookieRefererID:
		s.RefererID = NewSecret(value)
	case CookieBlockedTracking:
		s.Blocked = value != "" && value != "0" && !strings.EqualFold(value, "false")
	default:
		for i := range s.ExtraCookies {
			if s.ExtraCookies[i].Name == name {
				s.ExtraCookies[i].Value = NewSecret(value)
				return
			}
		}
		s.ExtraCookies = append(s.ExtraCookies, TrackingCookie{
			Name:  name,
			Value: NewSecret(value),
		})
	}
}

// deleteCookie removes a cookie from s when Mautic expires or clears it.
func (s *TrackingSession) deleteCookie(name string) {
	switch name {
	case CookieDeviceID:
		s.DeviceID = Secret{}
	case CookieContactID:
		s.ContactID = 0
	case CookieRefererID:
		s.RefererID = Secret{}
	case CookieBlockedTracking:
		s.Blocked = false
	default:
		s.ExtraCookies = slices.DeleteFunc(s.ExtraCookies, func(c TrackingCookie) bool {
			return c.Name == name
		})
	}
}

// applyResponseCookies updates s from Set-Cookie headers returned by Mautic.
func (s *TrackingSession) applyResponseCookies(cookies []*http.Cookie, now time.Time) {
	if s == nil || len(cookies) == 0 {
		return
	}
	for _, c := range cookies {
		expired := c.MaxAge < 0 || (!c.Expires.IsZero() && !c.Expires.After(now))
		if expired || c.Value == "" {
			s.deleteCookie(c.Name)
			continue
		}
		if isValidCookieName(c.Name) && isValidHeaderValue(c.Value) {
			s.setCookieValue(c.Name, c.Value)
		}
	}
}

// updateFromIdentity updates ContactID and DeviceID from a JSON tracking
// response when non-empty values are returned.
func (s *TrackingSession) updateFromIdentity(contactID int, deviceID Secret) {
	if s == nil {
		return
	}
	if contactID > 0 {
		s.ContactID = contactID
	}
	if !deviceID.IsZero() {
		s.DeviceID = deviceID
	}
}

// cookieHeader formats the Cookie request header value for s.
func (s *TrackingSession) cookieHeader() string {
	cookies := s.ExportCookies()
	if len(cookies) == 0 {
		return ""
	}
	parts := make([]string, 0, len(cookies))
	for _, c := range cookies {
		parts = append(parts, c.Name+"="+c.Value.Reveal())
	}
	return strings.Join(parts, "; ")
}

// secretsForRedaction returns raw cookie values held in s so error builders
// can scrub them if echoed by the server.
func (s *TrackingSession) secretsForRedaction() []string {
	if s == nil {
		return nil
	}
	cookies := s.ExportCookies()
	out := make([]string, 0, len(cookies))
	for _, c := range cookies {
		if v := c.Value.Reveal(); len(v) >= minRedactedSecretLen {
			out = append(out, v)
		}
	}
	return out
}

// isKnownMauticCookie reports whether name is a recognized Mautic tracking
// cookie.
func isKnownMauticCookie(name string) bool {
	switch name {
	case CookieDeviceID, CookieContactID, CookieRefererID, CookieLegacySessionID, CookieBlockedTracking:
		return true
	default:
		return false
	}
}

// isValidCookieName reports whether name is a non-empty RFC 6265 cookie-name
// (HTTP token).
func isValidCookieName(name string) bool {
	return isValidHeaderName(name)
}
