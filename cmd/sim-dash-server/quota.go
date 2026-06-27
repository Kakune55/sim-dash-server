package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

func readQuotaSnapshot(cfg AppConfig) (QuotaSnapshot, error) {
	timeout := time.Duration(cfg.AppServerTimeoutSeconds) * time.Second
	return readAppServerRateLimit(cfg.RateLimitID, timeout)
}

func readQuotaSnapshotCached(cfg AppConfig, ttl time.Duration) (QuotaSnapshot, bool, error) {
	if quota, ok := cachedQuotaSnapshot(cfg.StateFile, ttl); ok {
		return quota, true, nil
	}
	quota, err := readQuotaSnapshot(cfg)
	return quota, false, err
}

func cachedQuotaSnapshot(statePath string, ttl time.Duration) (QuotaSnapshot, bool) {
	if ttl <= 0 {
		return QuotaSnapshot{}, false
	}
	state, err := readState(statePath)
	if err != nil || state.QuotaSource != "app_server" || state.QuotaRemainingPercent == nil {
		return QuotaSnapshot{}, false
	}
	if state.QuotaUpdatedAt == nil || time.Since(*state.QuotaUpdatedAt) > ttl {
		return QuotaSnapshot{}, false
	}
	return QuotaSnapshot{
		RemainingPercent: *state.QuotaRemainingPercent,
		UpdatedAt:        state.QuotaUpdatedAt,
		WindowStartedAt:  state.QuotaWindowStartedAt,
		WindowEndsAt:     state.QuotaWindowEndsAt,
		Source:           state.QuotaSource,
	}, true
}

func attachQuota(state *DashState, quota QuotaSnapshot) {
	percent := clamp(quota.RemainingPercent, 0, 100)
	now := time.Now().UTC()
	if quota.UpdatedAt != nil {
		now = *quota.UpdatedAt
	}
	state.QuotaRemainingPercent = &percent
	state.QuotaSource = quota.Source
	state.QuotaUpdatedAt = &now
	state.QuotaWindowStartedAt = quota.WindowStartedAt
	state.QuotaWindowEndsAt = quota.WindowEndsAt
	if quota.Source != "" {
		appendMessage(state, "rate_limit_source="+quota.Source)
	}
}

func preservePreviousQuota(state *DashState, statePath string) {
	previous, err := readState(statePath)
	if err != nil || previous.QuotaSource != "app_server" || previous.QuotaRemainingPercent == nil {
		return
	}
	state.QuotaRemainingPercent = previous.QuotaRemainingPercent
	state.QuotaSource = previous.QuotaSource
	state.QuotaUpdatedAt = previous.QuotaUpdatedAt
	state.QuotaWindowStartedAt = previous.QuotaWindowStartedAt
	state.QuotaWindowEndsAt = previous.QuotaWindowEndsAt
}

func startAsyncQuotaRefresh() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, internalQuotaRefreshCommand)
	cmd.Stdin = nil
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func runQuotaRefresh() error {
	cfg := loadConfig()
	if _, ok := cachedQuotaSnapshot(cfg.StateFile, defaultQuotaTTL); ok {
		return nil
	}

	quota, err := readQuotaSnapshot(cfg)
	if err != nil {
		return err
	}

	state, err := readState(cfg.StateFile)
	if err != nil {
		return err
	}
	attachQuota(&state, quota)
	return writeStateAtomic(cfg.StateFile, state)
}

func readAppServerRateLimit(limitID string, timeout time.Duration) (QuotaSnapshot, error) {
	if timeout <= 0 {
		timeout = 4 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "codex", "app-server", "--stdio")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return QuotaSnapshot{}, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return QuotaSnapshot{}, err
	}
	cmd.Stderr = io.Discard

	if err := cmd.Start(); err != nil {
		return QuotaSnapshot{}, err
	}
	defer func() {
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	encoder := json.NewEncoder(stdin)
	if err := encoder.Encode(map[string]any{
		"id":     1,
		"method": "initialize",
		"params": map[string]any{
			"clientInfo": map[string]string{
				"name":    "sim_dash_server",
				"title":   "sim-dash-server",
				"version": "0.1.0",
			},
			"capabilities": map[string]any{
				"experimentalApi": true,
			},
		},
	}); err != nil {
		return QuotaSnapshot{}, err
	}
	if err := encoder.Encode(map[string]any{
		"method": "initialized",
		"params": map[string]any{},
	}); err != nil {
		return QuotaSnapshot{}, err
	}
	if err := encoder.Encode(map[string]any{
		"id":     2,
		"method": "account/rateLimits/read",
		"params": nil,
	}); err != nil {
		return QuotaSnapshot{}, err
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		var message map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &message); err != nil {
			continue
		}
		id, ok := numberAsInt(message["id"])
		if !ok || id != 2 {
			continue
		}
		if rawErr, ok := message["error"]; ok && rawErr != nil {
			return QuotaSnapshot{}, fmt.Errorf("app-server rate limit error: %v", rawErr)
		}
		result, ok := message["result"].(map[string]any)
		if !ok {
			return QuotaSnapshot{}, errors.New("app-server rate limit response missing result")
		}
		return quotaFromRateLimitResult(result, limitID)
	}
	if err := scanner.Err(); err != nil {
		return QuotaSnapshot{}, err
	}
	if ctx.Err() != nil {
		return QuotaSnapshot{}, ctx.Err()
	}
	return QuotaSnapshot{}, errors.New("app-server exited before rate limit response")
}

func quotaFromRateLimitResult(result map[string]any, limitID string) (QuotaSnapshot, error) {
	if quota, ok := fiveHourQuotaFromRateLimitResult(result, limitID); ok {
		return quota, nil
	}
	return QuotaSnapshot{}, errors.New("app-server rate limit response has no 5h Codex window")
}

func fiveHourQuotaFromRateLimitResult(result map[string]any, limitID string) (QuotaSnapshot, bool) {
	if buckets, ok := result["rateLimitsByLimitId"].(map[string]any); ok {
		if raw, ok := buckets[limitID]; ok {
			if snapshot, ok := raw.(map[string]any); ok {
				if quota, ok := fiveHourQuotaFromSnapshot(snapshot); ok {
					return quota, true
				}
			}
		}
		for _, raw := range buckets {
			snapshot, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if quota, ok := fiveHourQuotaFromSnapshot(snapshot); ok {
				return quota, true
			}
		}
	}
	if snapshot, ok := result["rateLimits"].(map[string]any); ok {
		return fiveHourQuotaFromSnapshot(snapshot)
	}
	return QuotaSnapshot{}, false
}

func fiveHourQuotaFromSnapshot(snapshot map[string]any) (QuotaSnapshot, bool) {
	for _, key := range []string{"primary", "secondary"} {
		window, ok := snapshot[key].(map[string]any)
		if !ok {
			continue
		}
		if mins, ok := numberAsInt64(window["windowDurationMins"]); ok && mins >= 295 && mins <= 305 {
			quota, err := quotaFromRateLimitWindow(window)
			if err != nil {
				return QuotaSnapshot{}, false
			}
			return quota, true
		}
	}
	return QuotaSnapshot{}, false
}

func quotaFromRateLimitWindow(window map[string]any) (QuotaSnapshot, error) {
	used, ok := numberAsInt(window["usedPercent"])
	if !ok {
		return QuotaSnapshot{}, errors.New("app-server rate limit window missing usedPercent")
	}

	quota := QuotaSnapshot{
		RemainingPercent: clamp(100-used, 0, 100),
		Source:           "app_server",
	}
	if resetUnix, ok := numberAsInt64(window["resetsAt"]); ok {
		end := time.Unix(resetUnix, 0).UTC()
		quota.WindowEndsAt = &end
		if mins, ok := numberAsInt64(window["windowDurationMins"]); ok && mins > 0 {
			start := end.Add(-time.Duration(mins) * time.Minute)
			quota.WindowStartedAt = &start
		}
	}
	return quota, nil
}
