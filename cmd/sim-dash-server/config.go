package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func loadConfig() AppConfig {
	cfg := AppConfig{
		BaudRate:                defaultBaudRate,
		StateFile:               defaultStateFilePath(),
		RateLimitID:             "codex",
		AppServerTimeoutSeconds: 4,
		StateMaxAgeSeconds:      int(defaultStateMaxAge.Seconds()),
		DisplayBrightness:       defaultDisplayBrightness,
		MeterSmoothMS:           defaultMeterSmoothMS,
		DeviceSleepTimeoutSecs:  defaultDeviceSleepTimeoutSeconds,
	}

	configPath := configFilePath()
	cfg.ConfigPath = configPath
	if data, err := os.ReadFile(configPath); err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			log.Printf("ignore invalid config %s: %v", configPath, err)
		}
	}

	cfg.SerialPort = strings.TrimSpace(cfg.SerialPort)
	cfg.StateFile = strings.TrimSpace(cfg.StateFile)
	cfg.RateLimitID = strings.TrimSpace(cfg.RateLimitID)
	cfg.LogFile = strings.TrimSpace(cfg.LogFile)
	if cfg.BaudRate <= 0 {
		cfg.BaudRate = defaultBaudRate
	}
	if cfg.StateMaxAgeSeconds <= 0 {
		cfg.StateMaxAgeSeconds = int(defaultStateMaxAge.Seconds())
	}
	if cfg.DisplayBrightness < 0 {
		cfg.DisplayBrightness = defaultDisplayBrightness
	}
	cfg.DisplayBrightness = clamp(cfg.DisplayBrightness, 0, 255)
	if cfg.MeterSmoothMS < 0 {
		cfg.MeterSmoothMS = defaultMeterSmoothMS
	}
	cfg.MeterSmoothMS = clamp(cfg.MeterSmoothMS, 0, 60000)
	if cfg.DeviceSleepTimeoutSecs < 0 {
		cfg.DeviceSleepTimeoutSecs = defaultDeviceSleepTimeoutSeconds
	}
	cfg.DeviceSleepTimeoutSecs = clamp(cfg.DeviceSleepTimeoutSecs, 0, 86400)
	if cfg.RateLimitID == "" {
		cfg.RateLimitID = "codex"
	}
	if cfg.AppServerTimeoutSeconds <= 0 {
		cfg.AppServerTimeoutSeconds = 4
	}
	if cfg.StateFile == "" {
		cfg.StateFile = defaultStateFilePath()
	}

	if value := strings.TrimSpace(os.Getenv("SIM_DASH_PORT")); value != "" {
		cfg.SerialPort = value
	}
	if value := envInt("SIM_DASH_BAUD", 0); value > 0 {
		cfg.BaudRate = value
	}
	if value := strings.TrimSpace(os.Getenv("SIM_DASH_STATE_FILE")); value != "" {
		cfg.StateFile = value
	}
	if value := strings.TrimSpace(os.Getenv("SIM_DASH_RATE_LIMIT_ID")); value != "" {
		cfg.RateLimitID = value
	}
	if value := envInt("SIM_DASH_APP_SERVER_TIMEOUT_SECONDS", 0); value > 0 {
		cfg.AppServerTimeoutSeconds = value
	}
	if value := strings.TrimSpace(os.Getenv("SIM_DASH_LOG_FILE")); value != "" {
		cfg.LogFile = value
	}
	if value := envInt("SIM_DASH_STATE_MAX_AGE_SECONDS", 0); value > 0 {
		cfg.StateMaxAgeSeconds = value
	}
	if value := envInt("SIM_DASH_DISPLAY_BRIGHTNESS", -1); value >= 0 {
		cfg.DisplayBrightness = clamp(value, 0, 255)
	}
	if value := envInt("SIM_DASH_METER_SMOOTH_MS", -1); value >= 0 {
		cfg.MeterSmoothMS = clamp(value, 0, 60000)
	}
	if value := envInt("SIM_DASH_DEVICE_SLEEP_TIMEOUT_SECONDS", -1); value >= 0 {
		cfg.DeviceSleepTimeoutSecs = clamp(value, 0, 86400)
	}

	cfg.StateFile = cleanPath(cfg.StateFile)
	cfg.LogFile = cleanPath(cfg.LogFile)
	return cfg
}

func configFilePath() string {
	if path := strings.TrimSpace(os.Getenv("SIM_DASH_CONFIG")); path != "" {
		return cleanPath(path)
	}
	return defaultConfigPath()
}

func defaultConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "sim-dash-server.json"
	}
	return filepath.Join(dir, "sim-dash-server", "config.json")
}

func defaultStateFilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "sim-dash-state.json"
	}
	return filepath.Join(dir, "sim-dash-server", "state.json")
}

func cleanPath(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			if path == "~" {
				return home
			}
			if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
				return filepath.Join(home, path[2:])
			}
		}
	}
	return filepath.Clean(os.ExpandEnv(path))
}

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
