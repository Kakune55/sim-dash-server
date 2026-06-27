package main

import (
	"encoding/json"
	"time"
)

type DashState struct {
	SchemaVersion         int             `json:"schema_version"`
	Adapter               string          `json:"adapter"`
	Status                string          `json:"status"`
	Event                 string          `json:"event,omitempty"`
	Tool                  string          `json:"tool,omitempty"`
	Matcher               string          `json:"matcher,omitempty"`
	SessionID             string          `json:"session_id,omitempty"`
	CWD                   string          `json:"cwd,omitempty"`
	Message               string          `json:"message,omitempty"`
	QuotaRemainingPercent *int            `json:"quota_remaining_percent,omitempty"`
	QuotaSource           string          `json:"quota_source,omitempty"`
	QuotaUpdatedAt        *time.Time      `json:"quota_updated_at,omitempty"`
	QuotaWindowStartedAt  *time.Time      `json:"quota_window_started_at,omitempty"`
	QuotaWindowEndsAt     *time.Time      `json:"quota_window_ends_at,omitempty"`
	UpdatedAt             time.Time       `json:"updated_at"`
	Raw                   json.RawMessage `json:"raw,omitempty"`
}

type DisplayPlan struct {
	Meter    *int
	Commands []string
}

type HookInput map[string]any

type AppConfig struct {
	SerialPort              string `json:"serial_port"`
	BaudRate                int    `json:"baud_rate"`
	StateFile               string `json:"state_file"`
	RateLimitID             string `json:"rate_limit_id"`
	AppServerTimeoutSeconds int    `json:"app_server_timeout_seconds"`
	LogFile                 string `json:"log_file"`
	StateMaxAgeSeconds      int    `json:"state_max_age_seconds"`
	DisplayBrightness       int    `json:"display_brightness"`
	MeterSmoothMS           int    `json:"meter_smooth_ms"`
	DeviceSleepTimeoutSecs  int    `json:"device_sleep_timeout_seconds"`
	ConfigPath              string `json:"-"`
}

type QuotaSnapshot struct {
	RemainingPercent int
	UpdatedAt        *time.Time
	WindowStartedAt  *time.Time
	WindowEndsAt     *time.Time
	Source           string
}
