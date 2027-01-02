package notify

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// ChannelResult captures the outcome of dispatching a notification to a single channel.
type ChannelResult struct {
	Channel  string        `json:"channel"`
	Duration time.Duration `json:"duration"`
	Err      error         `json:"-"`
}

// DispatchReport summarizes the results of a Router.Dispatch call across all targeted channels.
type DispatchReport struct {
	NotificationID string          `json:"notification_id,omitempty"`
	Results        []ChannelResult `json:"results"`
}

// Succeeded returns the number of channels that delivered the notification without error.
func (r DispatchReport) Succeeded() int {
	count := 0
	for _, res := range r.Results {
		if res.Err == nil {
			count++
		}
	}
	return count
}

// Failed returns the number of channels that failed to deliver the notification.
func (r DispatchReport) Failed() int {
	count := 0
	for _, res := range r.Results {
		if res.Err != nil {
			count++
		}
	}
	return count
}

// AllSucceeded reports whether at least one channel was targeted and all succeeded.
func (r DispatchReport) AllSucceeded() bool {
	return len(r.Results) > 0 && r.Failed() == 0
}

// Router dispatches notifications to registered channels, isolating failures per channel.
type Router struct {
	mu       sync.RWMutex
	channels map[string]Channel
	order    []string
}

// NewRouter creates a Router and registers the provided channels.
func NewRouter(channels ...Channel) (*Router, error) {
	r := &Router{
		channels: make(map[string]Channel, len(channels)),
	}
	for _, ch := range channels {
		if err := r.Register(ch); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Register adds a channel to the router.
// It returns ErrInvalidChannel if ch is nil or has an empty name,
// and ErrDuplicateChannel if a channel with the same name is already registered.
func (r *Router) Register(ch Channel) error {
	if ch == nil {
		return fmt.Errorf("%w: nil channel", ErrInvalidChannel)
	}
	name := strings.TrimSpace(ch.Name())
	if name == "" {
		return fmt.Errorf("%w: empty channel name", ErrInvalidChannel)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.channels[name]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateChannel, name)
	}
	r.channels[name] = ch
	r.order = append(r.order, name)
	return nil
}

// Channels returns the names of all registered channels in registration order.
func (r *Router) Channels() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Clone(r.order)
}

// Dispatch validates and sends n to all channels listed in n.Channels,
// or to all registered channels if n.Channels is empty.
//
// Partial failures do not abort delivery to the remaining channels;
// all channel errors are recorded in the returned DispatchReport and
// aggregated with errors.Join.
func (r *Router) Dispatch(ctx context.Context, recipient Recipient, n Notification) (DispatchReport, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := n.Validate(); err != nil {
		return DispatchReport{NotificationID: n.ID}, err
	}

	prepared := n.Clone()
	if prepared.Level == "" {
		prepared.Level = LevelInfo
	}
	if prepared.CreatedAt.IsZero() {
		prepared.CreatedAt = time.Now().UTC()
	}
	rec := recipient.Clone()

	targets, resolved := r.resolveTargets(prepared.Channels)
	if len(targets) == 0 {
		return DispatchReport{NotificationID: prepared.ID}, ErrNoChannels
	}

	report := DispatchReport{
		NotificationID: prepared.ID,
		Results:        make([]ChannelResult, 0, len(targets)),
	}
	var errs []error

	for _, name := range targets {
		ch, ok := resolved[name]
		if !ok {
			err := fmt.Errorf("%w: %s", ErrUnknownChannel, name)
			report.Results = append(report.Results, ChannelResult{
				Channel: name,
				Err:     err,
			})
			errs = append(errs, err)
			continue
		}

		start := time.Now()
		err := ch.Send(ctx, rec.Clone(), prepared.Clone())
		duration := time.Since(start)

		if err != nil {
			wrapped := fmt.Errorf("notify: channel %q: %w", name, err)
			report.Results = append(report.Results, ChannelResult{
				Channel:  name,
				Duration: duration,
				Err:      wrapped,
			})
			errs = append(errs, wrapped)
			continue
		}

		report.Results = append(report.Results, ChannelResult{
			Channel:  name,
			Duration: duration,
		})
	}

	return report, errors.Join(errs...)
}

func (r *Router) resolveTargets(requested []string) ([]string, map[string]Channel) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var targets []string
	if len(requested) == 0 {
		targets = slices.Clone(r.order)
	} else {
		seen := make(map[string]struct{}, len(requested))
		for _, raw := range requested {
			name := strings.TrimSpace(raw)
			if _, dup := seen[name]; dup {
				continue
			}
			seen[name] = struct{}{}
			targets = append(targets, name)
		}
	}

	resolved := make(map[string]Channel, len(targets))
	for _, name := range targets {
		if ch, ok := r.channels[name]; ok {
			resolved[name] = ch
		}
	}
	return targets, resolved
}
