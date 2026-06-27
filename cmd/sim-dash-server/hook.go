package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

func runHook(stdin io.Reader, stdout io.Writer) error {
	cfg := loadConfig()
	payload, err := io.ReadAll(io.LimitReader(stdin, 1<<20))
	if err != nil {
		return err
	}
	payload = bytes.TrimSpace(payload)

	var input HookInput
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &input); err != nil {
			input = HookInput{"unparsed_stdin": string(payload)}
		}
	}

	state := stateFromHook(input, payload)
	if quota, ok := cachedQuotaSnapshot(cfg.StateFile, defaultQuotaTTL); ok {
		attachQuota(&state, quota)
		appendMessage(&state, "rate_limit_cached=true")
	} else {
		preservePreviousQuota(&state, cfg.StateFile)
		appendMessage(&state, "rate_limit_refresh=async")
	}
	if err := writeStateAtomic(cfg.StateFile, state); err != nil {
		return err
	}
	if _, ok := cachedQuotaSnapshot(cfg.StateFile, defaultQuotaTTL); !ok {
		if err := startAsyncQuotaRefresh(); err != nil {
			appendMessage(&state, "rate_limit_async_error="+compactMessage(err.Error(), 120))
			_ = writeStateAtomic(cfg.StateFile, state)
		}
	}

	_, _ = fmt.Fprintln(stdout, `{"ok":true}`)
	return nil
}

func stateFromHook(input HookInput, raw []byte) DashState {
	event := firstString(input, "hook_event_name", "event", "hook_event", "type", "name")
	tool := firstString(input, "tool", "tool_name", "matcher", "command")
	matcher := firstString(input, "matcher")
	sessionID := firstString(input, "session_id", "sessionId", "conversation_id", "thread_id")
	cwd := firstString(input, "cwd", "working_directory", "workspace")
	message := firstString(input, "message", "prompt", "reason", "status")

	if event == "" {
		event = inferEvent(input)
	}

	return DashState{
		SchemaVersion: 1,
		Adapter:       "codex",
		Status:        statusForEvent(event, input),
		Event:         event,
		Tool:          tool,
		Matcher:       matcher,
		SessionID:     sessionID,
		CWD:           cwd,
		Message:       compactMessage(message, 180),
		UpdatedAt:     time.Now().UTC(),
		Raw:           cloneRaw(raw),
	}
}

func inferEvent(input HookInput) string {
	for _, key := range []string{"tool_input", "tool_response", "permission", "prompt"} {
		if _, ok := input[key]; ok {
			return key
		}
	}
	return "Hook"
}

func statusForEvent(event string, input HookInput) string {
	lowerEvent := strings.ToLower(event)
	rawStatus := strings.ToLower(firstString(input, "status", "state", "result", "outcome"))

	switch {
	case strings.Contains(rawStatus, "error"), strings.Contains(rawStatus, "fail"), strings.Contains(rawStatus, "denied"):
		return "error"
	case strings.Contains(lowerEvent, "permission"):
		return "waiting_permission"
	case strings.Contains(lowerEvent, "pretool"):
		return "tool"
	case strings.Contains(lowerEvent, "posttool"):
		return "working"
	case strings.Contains(lowerEvent, "userprompt"),
		strings.Contains(lowerEvent, "sessionstart"),
		strings.Contains(lowerEvent, "subagentstart"),
		strings.Contains(lowerEvent, "subagentstop"),
		strings.Contains(lowerEvent, "precompact"),
		strings.Contains(lowerEvent, "postcompact"):
		return "working"
	case strings.Contains(lowerEvent, "stop"):
		return "idle"
	default:
		return "working"
	}
}
