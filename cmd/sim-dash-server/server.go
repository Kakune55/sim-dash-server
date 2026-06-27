package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

func runServer() error {
	cfg := loadConfig()
	configureLogFile(cfg.LogFile)

	portName := cfg.SerialPort
	if portName == "" {
		detected, err := detectDashboardPort(cfg.BaudRate)
		if err != nil {
			return err
		}
		portName = detected
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := NewSerialClient(portName, cfg.BaudRate)
	if err := client.Open(); err != nil {
		return err
	}
	defer client.Close()

	if err := runStartupSelfTest(client, cfg); err != nil {
		return fmt.Errorf("startup self-test failed: %w", err)
	}

	stateMaxAge := time.Duration(cfg.StateMaxAgeSeconds) * time.Second
	if err := refreshStateQuota(cfg, stateMaxAge); err != nil {
		log.Printf("initial quota refresh failed: %v", err)
	}
	log.Printf("config %s", cfg.ConfigPath)
	log.Printf("watching %s", cfg.StateFile)
	log.Printf("serial %s @ %d", portName, cfg.BaudRate)
	log.Printf("state max age %s", stateMaxAge)
	log.Printf("display brightness %d smooth %dms device sleep timeout %ds", cfg.DisplayBrightness, cfg.MeterSmoothMS, cfg.DeviceSleepTimeoutSecs)

	stateChanges, closeWatcher, err := watchStateFile(ctx, cfg.StateFile)
	if err != nil {
		return err
	}
	defer closeWatcher()

	heartbeat := time.NewTicker(defaultHeartbeatInterval)
	defer heartbeat.Stop()

	var lastStatus string
	var lastMeter *int
	var idleSleep <-chan time.Time
	displayState := func() {
		state, err := readCurrentState(cfg.StateFile, stateMaxAge)
		if err != nil {
			log.Printf("state read failed: %v", err)
			return
		}
		plan := planForState(state)
		if state.Status == lastStatus && sameOptionalInt(plan.Meter, lastMeter) {
			return
		}
		lastStatus = state.Status
		lastMeter = cloneOptionalInt(plan.Meter)
		if state.Status == "idle" {
			idleSleep = time.After(defaultIdleSleepDelay)
		} else {
			idleSleep = nil
		}

		if err := applyPlan(client, plan, cfg); err != nil {
			log.Printf("apply state %q failed: %v", state.Status, err)
			client.Reopen()
			lastStatus = ""
			lastMeter = nil
		} else {
			log.Printf("displayed status=%s event=%s tool=%s quota=%s", state.Status, state.Event, state.Tool, formatOptionalInt(plan.Meter))
		}
	}
	displayState()

	for {
		select {
		case <-ctx.Done():
			_ = client.Send("SET SIM 0")
			_ = client.Send("FX OFF")
			return nil
		case <-heartbeat.C:
			if err := client.SendExpect("PING", "OK PONG"); err != nil {
				log.Printf("heartbeat failed: %v", err)
				client.Reopen()
				lastStatus = ""
				lastMeter = nil
			}
		case _, ok := <-stateChanges:
			if !ok {
				return nil
			}
			displayState()
		case <-idleSleep:
			if lastStatus == "idle" {
				if err := sleepDisplay(client, cfg); err != nil {
					log.Printf("idle sleep failed: %v", err)
					client.Reopen()
					lastStatus = ""
					lastMeter = nil
				} else {
					log.Printf("display slept after idle")
				}
			}
			idleSleep = nil
		}
	}
}

func watchStateFile(ctx context.Context, statePath string) (<-chan struct{}, func(), error) {
	dir := filepath.Dir(statePath)
	name := filepath.Base(statePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, nil, err
	}
	if err := watcher.Add(dir); err != nil {
		_ = watcher.Close()
		return nil, nil, err
	}

	changes := make(chan struct{}, 1)
	notify := func() {
		select {
		case changes <- struct{}{}:
		default:
		}
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if !isStateFileEvent(event.Name, name) {
					continue
				}
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) || event.Has(fsnotify.Rename) {
					time.AfterFunc(50*time.Millisecond, notify)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("state watcher failed: %v", err)
			}
		}
	}()

	notify()
	return changes, func() { _ = watcher.Close() }, nil
}

func isStateFileEvent(eventPath, stateName string) bool {
	base := filepath.Base(eventPath)
	return base == stateName || strings.HasPrefix(base, ".sim-dash-state-")
}

func readCurrentState(statePath string, maxAge time.Duration) (DashState, error) {
	if _, err := os.Stat(statePath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DashState{SchemaVersion: 1, Adapter: "codex", Status: "idle", Event: "MissingState", UpdatedAt: time.Now().UTC()}, nil
		}
		return DashState{}, err
	}

	state, err := readState(statePath)
	if err != nil {
		return DashState{}, err
	}
	return applyStateFreshness(state, maxAge), nil
}

func configureLogFile(path string) {
	if path == "" {
		return
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("open log file failed: %v", err)
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, file))
}

func applyStateFreshness(state DashState, maxAge time.Duration) DashState {
	if maxAge <= 0 || state.UpdatedAt.IsZero() {
		return state
	}
	age := time.Since(state.UpdatedAt)
	if age <= maxAge {
		return state
	}
	return DashState{
		SchemaVersion:         1,
		Adapter:               state.Adapter,
		Status:                "idle",
		Event:                 "StaleState",
		Tool:                  state.Tool,
		Message:               fmt.Sprintf("state is stale: %s old", age.Round(time.Second)),
		QuotaRemainingPercent: state.QuotaRemainingPercent,
		QuotaSource:           state.QuotaSource,
		QuotaUpdatedAt:        state.QuotaUpdatedAt,
		QuotaWindowStartedAt:  state.QuotaWindowStartedAt,
		QuotaWindowEndsAt:     state.QuotaWindowEndsAt,
		UpdatedAt:             time.Now().UTC(),
	}
}

func refreshStateQuota(cfg AppConfig, stateMaxAge time.Duration) error {
	quota, err := readQuotaSnapshot(cfg)
	if err != nil {
		return err
	}

	state, err := readState(cfg.StateFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		state = DashState{
			SchemaVersion: 1,
			Adapter:       "codex",
			Status:        "idle",
			Event:         "Startup",
			UpdatedAt:     time.Now().UTC(),
		}
	} else {
		state = applyStateFreshness(state, stateMaxAge)
	}

	attachQuota(&state, quota)
	state.UpdatedAt = time.Now().UTC()
	return writeStateAtomic(cfg.StateFile, state)
}
