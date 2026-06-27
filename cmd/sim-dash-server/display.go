package main

import (
	"fmt"
	"log"
	"strings"
	"time"
)

func applyPlan(client *SerialClient, plan DisplayPlan, cfg AppConfig) error {
	if err := client.Send(fmt.Sprintf("SET BRIGHTNESS %d", cfg.DisplayBrightness)); err != nil {
		return err
	}
	if plan.Meter != nil {
		if err := client.Send(meterCommand(*plan.Meter, cfg.MeterSmoothMS)); err != nil {
			return err
		}
	}
	for _, command := range plan.Commands {
		if err := client.Send(command); err != nil {
			return err
		}
	}
	return nil
}

func runStartupSelfTest(client *SerialClient, cfg AppConfig) error {
	log.Printf("running startup self-test")

	steps := []struct {
		command        string
		expectedPrefix string
		delay          time.Duration
	}{
		{command: "PING", expectedPrefix: "OK PONG", delay: 120 * time.Millisecond},
		{command: "GET", delay: 120 * time.Millisecond},
		{command: fmt.Sprintf("SET SLEEP_TIMEOUT %d", cfg.DeviceSleepTimeoutSecs), delay: 120 * time.Millisecond},
		{command: fmt.Sprintf("SET BRIGHTNESS %d", cfg.DisplayBrightness), delay: 120 * time.Millisecond},
		{command: "SELFTEST", expectedPrefix: "OK SELFTEST", delay: 220 * time.Millisecond},
		{command: meterCommand(8, cfg.MeterSmoothMS), delay: 120 * time.Millisecond},
		{command: "SET ALL GREEN", delay: 0},
	}

	for _, step := range steps {
		if err := client.SendExpect(step.command, step.expectedPrefix); err != nil {
			return fmt.Errorf("%s: %w", step.command, err)
		}
		if step.delay > 0 {
			time.Sleep(step.delay)
		}
	}

	log.Printf("startup self-test passed")
	return nil
}

func sleepDisplay(client *SerialClient, cfg AppConfig) error {
	for brightness := cfg.DisplayBrightness - 1; brightness >= 1; brightness-- {
		if err := client.Send(fmt.Sprintf("SET BRIGHTNESS %d", brightness)); err != nil {
			return err
		}
		time.Sleep(90 * time.Millisecond)
	}
	if err := client.Send("FX OFF"); err != nil {
		return err
	}
	return client.Send(fmt.Sprintf("SET BRIGHTNESS %d", cfg.DisplayBrightness))
}

func planForState(state DashState) DisplayPlan {
	meter := meterForState(state)
	switch strings.ToLower(state.Status) {
	case "idle":
		return DisplayPlan{Meter: meter, Commands: []string{"SET ALL GREEN"}}
	case "tool":
		return DisplayPlan{Meter: meter, Commands: []string{"FX FLOW CYAN 900"}}
	case "waiting_permission":
		return DisplayPlan{Meter: meter, Commands: []string{"FX BREATH ORANGE 700"}}
	case "error":
		return DisplayPlan{Meter: meter, Commands: []string{"FX BREATH RED 600"}}
	default:
		return DisplayPlan{Meter: meter, Commands: []string{"FX FLOW WHITE 1200"}}
	}
}

func meterForState(state DashState) *int {
	if state.QuotaRemainingPercent != nil && state.QuotaSource == "app_server" {
		meter := clamp(*state.QuotaRemainingPercent, 0, 100)
		return &meter
	}
	return nil
}

func meterCommand(percent, smoothMS int) string {
	percent = clamp(percent, 0, 100)
	if smoothMS <= 0 {
		return fmt.Sprintf("SET SIM %d", percent)
	}
	return fmt.Sprintf("SET SIM %d SMOOTH %d", percent, clamp(smoothMS, 0, 60000))
}
