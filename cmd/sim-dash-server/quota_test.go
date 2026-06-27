package main

import (
	"testing"
	"time"
)

func TestQuotaFromRateLimitResultPrefersConfiguredFiveHourBucket(t *testing.T) {
	result := map[string]any{
		"rateLimitsByLimitId": map[string]any{
			"other": map[string]any{
				"primary": map[string]any{
					"usedPercent":        float64(2),
					"windowDurationMins": float64(300),
				},
			},
			"codex": map[string]any{
				"primary": map[string]any{
					"usedPercent":        float64(99),
					"windowDurationMins": float64(60),
				},
				"secondary": map[string]any{
					"usedPercent":        float64(64),
					"windowDurationMins": float64(300),
				},
			},
		},
	}

	quota, err := quotaFromRateLimitResult(result, "codex")
	if err != nil {
		t.Fatal(err)
	}
	if quota.RemainingPercent != 36 {
		t.Fatalf("remaining = %d, want 36", quota.RemainingPercent)
	}
}

func TestQuotaFromRateLimitResultRequiresFiveHourWindow(t *testing.T) {
	result := map[string]any{
		"rateLimitsByLimitId": map[string]any{
			"codex": map[string]any{
				"primary": map[string]any{
					"usedPercent":        float64(2),
					"windowDurationMins": float64(60),
				},
			},
		},
	}

	if _, err := quotaFromRateLimitResult(result, "codex"); err == nil {
		t.Fatal("expected error for missing 5h window")
	}
}

func TestCachedQuotaSnapshotUsesOneMinuteTTL(t *testing.T) {
	statePath := t.TempDir() + "/state.json"
	quota := 73
	state := DashState{
		SchemaVersion:         1,
		Adapter:               "codex",
		Status:                "working",
		QuotaRemainingPercent: &quota,
		QuotaSource:           "app_server",
		QuotaUpdatedAt:        timePtr(time.Now().UTC().Add(-30 * time.Second)),
		UpdatedAt:             time.Now().UTC(),
	}
	if err := writeStateAtomic(statePath, state); err != nil {
		t.Fatal(err)
	}

	cached, ok := cachedQuotaSnapshot(statePath, time.Minute)
	if !ok {
		t.Fatal("expected cached quota")
	}
	if cached.RemainingPercent != 73 {
		t.Fatalf("remaining = %d, want 73", cached.RemainingPercent)
	}

	state.QuotaUpdatedAt = timePtr(time.Now().UTC().Add(-61 * time.Second))
	if err := writeStateAtomic(statePath, state); err != nil {
		t.Fatal(err)
	}
	if _, ok := cachedQuotaSnapshot(statePath, time.Minute); ok {
		t.Fatal("expected expired quota cache")
	}
}

func TestAttachCachedQuotaPreservesQuotaUpdatedAt(t *testing.T) {
	updatedAt := time.Now().UTC().Add(-30 * time.Second)
	quota := QuotaSnapshot{
		RemainingPercent: 82,
		UpdatedAt:        &updatedAt,
		Source:           "app_server",
	}
	var state DashState
	attachQuota(&state, quota)
	if state.QuotaUpdatedAt == nil || !state.QuotaUpdatedAt.Equal(updatedAt) {
		t.Fatalf("quota updated at = %v, want %v", state.QuotaUpdatedAt, updatedAt)
	}
}

func timePtr(value time.Time) *time.Time {
	return &value
}
