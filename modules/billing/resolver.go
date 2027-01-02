package billing

import (
	"context"
	"errors"
)

// ResolutionPolicy defines how features and quotas are resolved when both a
// user subject and an account/team subject may be present.
type ResolutionPolicy struct {
	FeatureScopes       map[string]FeatureScope
	DefaultFeatureScope FeatureScope
	QuotaSources        map[string]QuotaSource
	DefaultQuotaSource  QuotaSource
}

// Resolver evaluates entitlements and consumes quotas across user and account
// subjects according to a ResolutionPolicy.
type Resolver struct {
	service *Service
	policy  ResolutionPolicy
}

// NewResolver creates a Resolver backed by svc and policy.
func NewResolver(svc *Service, policy ResolutionPolicy) *Resolver {
	if policy.DefaultFeatureScope == "" {
		policy.DefaultFeatureScope = ScopeAccountOnly
	}
	if policy.DefaultQuotaSource == "" {
		policy.DefaultQuotaSource = QuotaSourceAccountOnly
	}
	return &Resolver{
		service: svc,
		policy:  policy,
	}
}

func (r *Resolver) featureScope(feature string) FeatureScope {
	if sc, ok := r.policy.FeatureScopes[feature]; ok && sc != "" {
		return sc
	}
	return r.policy.DefaultFeatureScope
}

func (r *Resolver) quotaSource(metric string) QuotaSource {
	if src, ok := r.policy.QuotaSources[metric]; ok && src != "" {
		return src
	}
	return r.policy.DefaultQuotaSource
}

// HasFeature checks whether feature is enabled according to the configured FeatureScope.
func (r *Resolver) HasFeature(ctx context.Context, userSub, accountSub *Subject, feature string) (bool, error) {
	switch r.featureScope(feature) {
	case ScopeUserOnly:
		if userSub == nil {
			return false, nil
		}
		return r.service.HasFeature(ctx, *userSub, feature)
	case ScopeAccountOnly:
		if accountSub == nil {
			return false, nil
		}
		return r.service.HasFeature(ctx, *accountSub, feature)
	case ScopeEither:
		if accountSub != nil {
			ok, err := r.service.HasFeature(ctx, *accountSub, feature)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
		if userSub != nil {
			return r.service.HasFeature(ctx, *userSub, feature)
		}
		return false, nil
	default:
		return false, nil
	}
}

// GetLimit returns the effective limit for metric according to the configured QuotaSource.
// For fallback sources (user_then_account / account_then_user), returns the sum of limits
// (or -1 if either is unlimited).
func (r *Resolver) GetLimit(ctx context.Context, userSub, accountSub *Subject, metric string) (int64, error) {
	switch r.quotaSource(metric) {
	case QuotaSourceUserOnly:
		if userSub == nil {
			return 0, nil
		}
		return r.service.GetLimit(ctx, *userSub, metric)
	case QuotaSourceAccountOnly:
		if accountSub == nil {
			return 0, nil
		}
		return r.service.GetLimit(ctx, *accountSub, metric)
	case QuotaSourceUserThenAccount, QuotaSourceAccountThenUser:
		var total int64
		if userSub != nil {
			lim, err := r.service.GetLimit(ctx, *userSub, metric)
			if err != nil {
				return 0, err
			}
			if lim < 0 {
				return -1, nil
			}
			total += lim
		}
		if accountSub != nil {
			lim, err := r.service.GetLimit(ctx, *accountSub, metric)
			if err != nil {
				return 0, err
			}
			if lim < 0 {
				return -1, nil
			}
			total += lim
		}
		return total, nil
	default:
		return 0, nil
	}
}

// Consume consumes quota for metric from the subject(s) defined by the configured QuotaSource.
func (r *Resolver) Consume(ctx context.Context, userSub, accountSub *Subject, req ConsumeRequest) (ConsumeResult, error) {
	switch r.quotaSource(req.Metric) {
	case QuotaSourceUserOnly:
		if userSub == nil {
			return ConsumeResult{}, ErrQuotaExceeded
		}
		return r.service.ConsumeQuota(ctx, *userSub, req)
	case QuotaSourceAccountOnly:
		if accountSub == nil {
			return ConsumeResult{}, ErrQuotaExceeded
		}
		return r.service.ConsumeQuota(ctx, *accountSub, req)
	case QuotaSourceUserThenAccount:
		return r.consumeWithFallback(ctx, userSub, accountSub, req)
	case QuotaSourceAccountThenUser:
		return r.consumeWithFallback(ctx, accountSub, userSub, req)
	default:
		return ConsumeResult{}, ErrInvalidInput
	}
}

func (r *Resolver) consumeWithFallback(ctx context.Context, primary, secondary *Subject, req ConsumeRequest) (ConsumeResult, error) {
	if primary != nil {
		res, err := r.service.ConsumeQuota(ctx, *primary, req)
		if err == nil {
			return res, nil
		}
		if !errors.Is(err, ErrQuotaExceeded) && !errors.Is(err, ErrSubscriptionInactive) && !errors.Is(err, ErrNotFound) {
			return ConsumeResult{}, err
		}
	}
	if secondary != nil {
		return r.service.ConsumeQuota(ctx, *secondary, req)
	}
	return ConsumeResult{}, ErrQuotaExceeded
}
