// Command tracking demonstrates server-side Mautic tracking with explicit
// consent checking and a clean no-tracking path when the visitor declines.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

// errOut is the error writer used by main; overridden in tests.
var errOut io.Writer = os.Stderr

// exitFunc terminates the process on error; overridden in tests.
var exitFunc = os.Exit

// handlePageVisit processes a visitor request and only calls tracker when
// hasConsent is true and the browser did not signal DNT=1 or Sec-GPC=1.
// When tracking is declined, it clears any local Mautic tracking session and
// skips every network call to Mautic.
func handlePageVisit(ctx context.Context, tracker *mautic.Tracker, session *mautic.TrackingSession, hasConsent bool, r *http.Request) (bool, error) {
	if !hasConsent || r.Header.Get("DNT") == "1" || r.Header.Get("Sec-GPC") == "1" {
		session.Clear()
		return false, nil
	}

	res, _, err := tracker.TrackPageView(ctx, session, mautic.PageViewEvent{
		PageURL:   "https://app.suaempresa.com.br" + r.URL.Path,
		PageTitle: "Planos",
		Visitor: mautic.VisitorContext{
			UserAgent: r.UserAgent(),
		},
	})
	if err != nil {
		return false, err
	}
	return res.Tracked, nil
}

// main initializes a credential-free Tracker from MAUTIC_BASE_URL.
func main() {
	baseURL := os.Getenv("MAUTIC_BASE_URL")
	if baseURL == "" {
		_, _ = fmt.Fprintln(errOut, "MAUTIC_BASE_URL is required")
		exitFunc(1)
		return
	}
	if _, err := mautic.NewTracker(mautic.WithTrackerBaseURL(baseURL)); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		exitFunc(1)
		return
	}
}
