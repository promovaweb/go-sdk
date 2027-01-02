package webinars

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// ResolveRedirect calcula a fase atual (pre, live, replay, expired) e a URL de destino
// para o webinar informado no instante now.
func (s *Service) ResolveRedirect(ctx context.Context, webinarID string, now time.Time) (RedirectResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return RedirectResult{}, err
	}
	if strings.TrimSpace(webinarID) == "" {
		return RedirectResult{}, ErrInvalidInput
	}
	w, err := s.store.GetWebinar(ctx, tenantID, webinarID)
	if err != nil {
		return RedirectResult{}, err
	}
	if now.IsZero() {
		now = s.now()
	}
	return resolveWebinarRedirect(w, now)
}

func resolveWebinarRedirect(w Webinar, now time.Time) (RedirectResult, error) {
	if w.Status == StatusCanceled {
		if w.ExpiredURL == "" {
			return RedirectResult{}, ErrRedirectUnavailable
		}
		return RedirectResult{
			Phase:     PhaseExpired,
			TargetURL: w.ExpiredURL,
			WebinarID: w.ID,
		}, nil
	}

	liveAt := w.StartsAt
	if w.LiveRedirectAt != nil && !w.LiveRedirectAt.IsZero() {
		liveAt = *w.LiveRedirectAt
	}
	replayAt := w.EndsAt
	if w.ReplayRedirectAt != nil && !w.ReplayRedirectAt.IsZero() {
		replayAt = *w.ReplayRedirectAt
	}

	var phase RedirectPhase
	var target string

	switch {
	case now.Before(liveAt):
		phase = PhasePre
		target = w.RegistrationURL
	case replayAt.IsZero() || now.Before(replayAt):
		phase = PhaseLive
		target = w.LiveURL
	case w.ReplayExpiresAt != nil && !w.ReplayExpiresAt.IsZero() && !now.Before(*w.ReplayExpiresAt):
		phase = PhaseExpired
		target = w.ExpiredURL
	default:
		phase = PhaseReplay
		target = w.ReplayURL
	}

	if strings.TrimSpace(target) == "" {
		return RedirectResult{}, ErrRedirectUnavailable
	}
	return RedirectResult{
		Phase:     phase,
		TargetURL: target,
		WebinarID: w.ID,
	}, nil
}

// RedirectOption configura o RedirectHandler HTTP.
type RedirectOption func(*redirectConfig)

type redirectConfig struct {
	webinarIDFn      func(*http.Request) string
	registrationIDFn func(*http.Request) string
	trackCheckIn     bool
	clock            func() time.Time
}

// WithRedirectWebinarID define como extrair o webinarID da requisição HTTP.
func WithRedirectWebinarID(fn func(*http.Request) string) RedirectOption {
	return func(c *redirectConfig) {
		if fn != nil {
			c.webinarIDFn = fn
		}
	}
}

// WithRedirectCheckIn ativa o tracking automático de check-in (fase live) ou replay (fase replay)
// quando o registration_id estiver presente na requisição.
func WithRedirectCheckIn(registrationIDFn func(*http.Request) string) RedirectOption {
	return func(c *redirectConfig) {
		c.trackCheckIn = true
		if registrationIDFn != nil {
			c.registrationIDFn = registrationIDFn
		}
	}
}

// WithRedirectClock sobrescreve o relógio usado pelo RedirectHandler.
func WithRedirectClock(fn func() time.Time) RedirectOption {
	return func(c *redirectConfig) {
		if fn != nil {
			c.clock = fn
		}
	}
}

// RedirectHandler retorna um http.Handler que resolve o redirecionamento do webinar
// e responde com HTTP 302 (Found), com suporte opcional a tracking de check-in.
func RedirectHandler(svc *Service, opts ...RedirectOption) http.Handler {
	cfg := &redirectConfig{
		webinarIDFn: defaultWebinarIDFromRequest,
		registrationIDFn: func(r *http.Request) string {
			return strings.TrimSpace(r.URL.Query().Get("registration_id"))
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if svc == nil {
			http.Error(w, "webinars service unavailable", http.StatusInternalServerError)
			return
		}
		webinarID := strings.TrimSpace(cfg.webinarIDFn(r))
		if webinarID == "" {
			http.Error(w, "missing webinar id", http.StatusBadRequest)
			return
		}

		now := svc.now()
		if cfg.clock != nil {
			now = cfg.clock()
		}

		res, err := svc.ResolveRedirect(r.Context(), webinarID, now)
		if err != nil {
			switch {
			case errors.Is(err, tenant.ErrMissingTenant):
				http.Error(w, err.Error(), http.StatusUnauthorized)
			case errors.Is(err, ErrNotFound):
				http.Error(w, err.Error(), http.StatusNotFound)
			case errors.Is(err, ErrRedirectUnavailable):
				http.Error(w, err.Error(), http.StatusGone)
			default:
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			return
		}

		if cfg.trackCheckIn && cfg.registrationIDFn != nil {
			if regID := strings.TrimSpace(cfg.registrationIDFn(r)); regID != "" {
				switch res.Phase {
				case PhaseLive:
					_, _ = svc.CheckIn(r.Context(), regID)
				case PhaseReplay:
					_, _ = svc.RecordReplayView(r.Context(), regID, 0)
				}
			}
		}

		w.Header().Set("X-Webinar-Phase", string(res.Phase))
		http.Redirect(w, r, res.TargetURL, http.StatusFound)
	})
}

func defaultWebinarIDFromRequest(r *http.Request) string {
	if id := strings.TrimSpace(r.URL.Query().Get("webinar_id")); id != "" {
		return id
	}
	if id := strings.TrimSpace(r.URL.Query().Get("id")); id != "" {
		return id
	}
	trimmed := strings.Trim(r.URL.Path, "/")
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "/")
	return parts[len(parts)-1]
}
