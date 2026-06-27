package main

import "testing"

func TestStatusForEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
		input HookInput
		want  string
	}{
		{name: "prompt starts working", event: "UserPromptSubmit", want: "working"},
		{name: "tool starts tool state", event: "PreToolUse", want: "tool"},
		{name: "tool completion returns working", event: "PostToolUse", want: "working"},
		{name: "permission waits", event: "PermissionRequest", want: "waiting_permission"},
		{name: "stop idles", event: "Stop", want: "idle"},
		{name: "failure wins", event: "PostToolUse", input: HookInput{"status": "failed"}, want: "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusForEvent(tt.event, tt.input); got != tt.want {
				t.Fatalf("statusForEvent(%q) = %q, want %q", tt.event, got, tt.want)
			}
		})
	}
}

func TestStateFromHookUsesCodexHookFields(t *testing.T) {
	state := stateFromHook(HookInput{
		"hook_event_name": "PreToolUse",
		"tool_name":       "Bash",
		"cwd":             "C:\\work",
	}, nil)

	if state.Event != "PreToolUse" {
		t.Fatalf("event = %q", state.Event)
	}
	if state.Tool != "Bash" {
		t.Fatalf("tool = %q", state.Tool)
	}
	if state.Status != "tool" {
		t.Fatalf("status = %q", state.Status)
	}
}
