package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type quotaRefreshUserSubRepoStub struct {
	userSubRepoNoop

	sub                *UserSubscription
	extendExpiryCalled bool
	resetDailyCalled   bool
}

func (r *quotaRefreshUserSubRepoStub) GetByID(_ context.Context, id int64) (*UserSubscription, error) {
	if r.sub == nil || r.sub.ID != id {
		return nil, ErrSubscriptionNotFound
	}
	cp := *r.sub
	return &cp, nil
}

func (r *quotaRefreshUserSubRepoStub) ExtendExpiry(_ context.Context, id int64, expiresAt time.Time) error {
	if r.sub == nil || r.sub.ID != id {
		return ErrSubscriptionNotFound
	}
	r.extendExpiryCalled = true
	r.sub.ExpiresAt = expiresAt
	return nil
}

func (r *quotaRefreshUserSubRepoStub) ResetDailyUsage(_ context.Context, id int64, windowStart time.Time) error {
	if r.sub == nil || r.sub.ID != id {
		return ErrSubscriptionNotFound
	}
	r.resetDailyCalled = true
	r.sub.DailyUsageUSD = 0
	r.sub.DailyWindowStart = &windowStart
	return nil
}

func TestRefreshUserQuotaDailyDeductsValidityAndResetsUsage(t *testing.T) {
	limit := 10.0
	start := startOfDay(time.Now())
	repo := &quotaRefreshUserSubRepoStub{
		sub: &UserSubscription{
			ID:               12,
			UserID:           34,
			GroupID:          56,
			Status:           SubscriptionStatusActive,
			StartsAt:         time.Now().Add(-time.Hour),
			ExpiresAt:        time.Now().Add(10 * 24 * time.Hour),
			DailyUsageUSD:    9,
			DailyWindowStart: &start,
			Group: &Group{
				ID:               56,
				SubscriptionType: SubscriptionTypeSubscription,
				DailyLimitUSD:    &limit,
			},
		},
	}
	svc := NewSubscriptionService(groupRepoNoop{}, repo, nil, nil, nil)
	previousExpiresAt := repo.sub.ExpiresAt

	result, err := svc.RefreshUserQuota(context.Background(), 34, 12, "daily", SubscriptionQuotaRefreshRuntime{
		Enabled:          true,
		ThresholdPercent: 80,
		DeductMultiplier: 2,
	})

	require.NoError(t, err)
	require.Equal(t, SubscriptionQuotaWindowDaily, result.Window)
	require.Equal(t, 2.0, result.DeductedDays)
	require.True(t, repo.extendExpiryCalled)
	require.True(t, repo.resetDailyCalled)
	require.Equal(t, 0.0, result.Subscription.DailyUsageUSD)
	require.WithinDuration(t, previousExpiresAt.Add(-48*time.Hour), result.ExpiresAt, time.Second)
	require.WithinDuration(t, result.ExpiresAt, result.Subscription.ExpiresAt, time.Second)
}

func TestRefreshUserQuotaDailyBelowThresholdDoesNotMutate(t *testing.T) {
	limit := 10.0
	start := startOfDay(time.Now())
	repo := &quotaRefreshUserSubRepoStub{
		sub: &UserSubscription{
			ID:               12,
			UserID:           34,
			GroupID:          56,
			Status:           SubscriptionStatusActive,
			StartsAt:         time.Now().Add(-time.Hour),
			ExpiresAt:        time.Now().Add(10 * 24 * time.Hour),
			DailyUsageUSD:    4,
			DailyWindowStart: &start,
			Group: &Group{
				ID:               56,
				SubscriptionType: SubscriptionTypeSubscription,
				DailyLimitUSD:    &limit,
			},
		},
	}
	svc := NewSubscriptionService(groupRepoNoop{}, repo, nil, nil, nil)

	_, err := svc.RefreshUserQuota(context.Background(), 34, 12, "daily", SubscriptionQuotaRefreshRuntime{
		Enabled:          true,
		ThresholdPercent: 80,
		DeductMultiplier: 1,
	})

	require.ErrorIs(t, err, ErrQuotaRefreshNotEligible)
	require.False(t, repo.extendExpiryCalled)
	require.False(t, repo.resetDailyCalled)
	require.Equal(t, 4.0, repo.sub.DailyUsageUSD)
}
