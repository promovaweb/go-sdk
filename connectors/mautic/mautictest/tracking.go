package mautictest

import (
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

// trackingPixelGIF is Mautic's exact 43-byte 1x1 transparent GIF from
// CoreBundle\Helper\TrackingPixelHelper::getImage().
var trackingPixelGIF = mustDecodeGIF()

// mustDecodeGIF decodes Mautic's fixed base64 1x1 transparent GIF constant.
func mustDecodeGIF() []byte {
	b, _ := base64.StdEncoding.DecodeString("R0lGODlhAQABAJAAAP8AAAAAACH5BAUQAAAALAAAAAABAAEAAAICBAEAOw==")
	return b
}

// defaultDeviceID is the 23-character device tracking ID emitted by [Server]
// when a visitor has no mautic_device_id cookie yet.
const defaultDeviceID = "dev_mautictest_00000001"

// Tracker constructs a credential-free [*mautic.Tracker] preconfigured to talk
// to s with any additional opts.
func (s *Server) Tracker(opts ...mautic.TrackerOption) (*mautic.Tracker, error) {
	base := []mautic.TrackerOption{
		mautic.WithTrackerBaseURL(s.httpServer.URL),
		mautic.WithTrackerHTTPClient(s.httpServer.Client()),
	}
	base = append(base, opts...)
	return mautic.NewTracker(base...)
}

// handleTrackingRoute handles Mautic's public tracking endpoints before API
// authentication is checked. It returns true when r matched a public tracking
// route.
func (s *Server) handleTrackingRoute(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	switch {
	case p == "/mtc/event":
		s.handleTrackEvent(w, r)
		return true
	case p == "/mtracking.gif":
		s.handleTrackingPixel(w, r)
		return true
	case p == "/mtc":
		s.handleGetTrackedContact(w, r)
		return true
	case p == "/form/submit":
		s.handlePublicFormSubmit(w, r)
		return true
	case strings.HasPrefix(p, "/email/") && strings.HasSuffix(p, ".gif"):
		s.handleEmailOpenPixel(w, r)
		return true
	case strings.HasPrefix(p, "/r/") || strings.HasPrefix(p, "/redirect/"):
		s.handleTrackedRedirect(w, r)
		return true
	case strings.HasPrefix(p, "/dwc/") && len(p) > len("/dwc/"):
		s.handlePublicDWC(w, r, strings.TrimPrefix(p, "/dwc/"))
		return true
	default:
		return false
	}
}

// handleTrackEvent serves POST /mtc/event.
func (s *Server) handleTrackEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	if r.Header.Get("Authorization") != "" {
		writeJSON(w, http.StatusOK, map[string]any{"success": 0})
		return
	}
	if isPrivacyBlocked(r) {
		writeJSON(w, http.StatusOK, map[string]any{
			"id":        nil,
			"sid":       nil,
			"device_id": nil,
			"events":    []any{},
		})
		return
	}
	_ = r.ParseForm()
	devID := resolveDeviceID(r)
	setMauticTrackingCookies(w, devID, "501")
	writeJSON(w, http.StatusOK, map[string]any{
		"success":   1,
		"id":        101,
		"sid":       devID,
		"device_id": devID,
		"events":    map[string]any{},
	})
}

// handleTrackingPixel serves GET /mtracking.gif.
func (s *Server) handleTrackingPixel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	devID := resolveDeviceID(r)
	setMauticTrackingCookies(w, devID, "502")
	writeTrackingGIF(w)
}

// handleGetTrackedContact serves GET /mtc.
func (s *Server) handleGetTrackedContact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	if r.Header.Get("Authorization") != "" {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	if isPrivacyBlocked(r) {
		writeJSON(w, http.StatusOK, map[string]any{
			"id":        nil,
			"sid":       nil,
			"device_id": nil,
		})
		return
	}
	devID := resolveDeviceID(r)
	setMauticTrackingCookies(w, devID, "")
	writeJSON(w, http.StatusOK, map[string]any{
		"id":        101,
		"sid":       devID,
		"device_id": devID,
	})
}

// handleEmailOpenPixel serves GET /email/{idHash}.gif.
func (s *Server) handleEmailOpenPixel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	writeTrackingGIF(w)
}

// handleTrackedRedirect serves GET /r/{redirectId} and GET /redirect/{redirectId}.
func (s *Server) handleTrackedRedirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/r/")
	id = strings.TrimPrefix(id, "/redirect/")
	blocked := "0"
	if isPrivacyBlocked(r) {
		blocked = "1"
	}
	http.SetCookie(w, &http.Cookie{
		Name:     mautic.CookieBlockedTracking,
		Value:    blocked,
		Path:     "/",
		MaxAge:   15,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	w.Header().Set("Location", "https://example.com/landing/"+id)
	w.WriteHeader(http.StatusFound)
}

// handlePublicFormSubmit serves POST /form/submit?ajax=1.
func (s *Server) handlePublicFormSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	_ = r.ParseForm()
	formID := r.PostFormValue("mauticform[formId]")
	formName := r.PostFormValue("mauticform[formName]")
	if formID == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"success":      0,
			"errorMessage": "Form is no longer available.",
		})
		return
	}
	results := make(map[string]any)
	for k, vals := range r.PostForm {
		if strings.HasPrefix(k, "mauticform[") && strings.HasSuffix(k, "]") {
			alias := strings.TrimSuffix(strings.TrimPrefix(k, "mauticform["), "]")
			if alias == "formId" || alias == "formName" || alias == "messenger" || alias == "return" {
				continue
			}
			results[alias] = vals[0]
		}
	}
	devID := resolveDeviceID(r)
	setMauticTrackingCookies(w, devID, "")
	writeJSON(w, http.StatusOK, map[string]any{
		"success":        1,
		"formName":       formName,
		"successMessage": "Thank you",
		"results":        results,
	})
}

// handlePublicDWC serves GET /dwc/{objectAlias}.
func (s *Server) handlePublicDWC(w http.ResponseWriter, r *http.Request, slotAlias string) {
	if r.Method != http.MethodGet {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	if slotAlias == "empty" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	devID := resolveDeviceID(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"content":   "<p>Dynamic content for " + slotAlias + "</p>",
		"id":        101,
		"sid":       devID,
		"device_id": devID,
	})
}

// isPrivacyBlocked reports whether r carries DNT: 1 or Sec-GPC: 1.
func isPrivacyBlocked(r *http.Request) bool {
	return strings.TrimSpace(r.Header.Get("DNT")) == "1" || strings.TrimSpace(r.Header.Get("Sec-GPC")) == "1"
}

// resolveDeviceID extracts mautic_device_id from cookie or request parameters,
// falling back to defaultDeviceID.
func resolveDeviceID(r *http.Request) string {
	if c, err := r.Cookie(mautic.CookieDeviceID); err == nil && c.Value != "" {
		return c.Value
	}
	if v := r.FormValue(mautic.CookieDeviceID); v != "" {
		return v
	}
	return defaultDeviceID
}

// setMauticTrackingCookies writes Mautic's tracking Set-Cookie headers.
func setMauticTrackingCookies(w http.ResponseWriter, deviceID, refererID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     mautic.CookieDeviceID,
		Value:    deviceID,
		Path:     "/",
		MaxAge:   31536000,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     mautic.CookieContactID,
		Value:    "101",
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	if refererID != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     mautic.CookieRefererID,
			Value:    refererID,
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
	}
}

// writeTrackingGIF writes Mautic's 43-byte 1x1 transparent GIF response.
func writeTrackingGIF(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "image/gif")
	w.Header().Set("Cache-Control", "private, no-cache, no-cache=Set-Cookie, proxy-revalidate")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(trackingPixelGIF)
}
