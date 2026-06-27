package main

import "testing"

func TestPlanForStateLighting(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{status: "working", want: "FX FLOW WHITE 1200"},
		{status: "tool", want: "FX FLOW CYAN 900"},
		{status: "waiting_permission", want: "FX BREATH ORANGE 700"},
		{status: "idle", want: "SET ALL GREEN"},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			plan := planForState(DashState{Status: tt.status})
			if len(plan.Commands) != 1 || plan.Commands[0] != tt.want {
				t.Fatalf("commands = %#v, want %q", plan.Commands, tt.want)
			}
		})
	}
}

func TestPlanForStateOnlyUsesTrustedQuotaForMeter(t *testing.T) {
	withoutQuota := planForState(DashState{Status: "tool"})
	if withoutQuota.Meter != nil {
		t.Fatalf("meter without trusted quota = %v, want nil", *withoutQuota.Meter)
	}

	quota := 41
	withQuota := planForState(DashState{
		Status:                "tool",
		QuotaRemainingPercent: &quota,
		QuotaSource:           "app_server",
	})
	if withQuota.Meter == nil || *withQuota.Meter != 41 {
		t.Fatalf("meter with trusted quota = %v, want 41", withQuota.Meter)
	}
}

func TestMeterCommand(t *testing.T) {
	if got := meterCommand(41, 450); got != "SET SIM 41 SMOOTH 450" {
		t.Fatalf("meterCommand with smoothing = %q", got)
	}
	if got := meterCommand(120, 0); got != "SET SIM 100" {
		t.Fatalf("meterCommand without smoothing = %q", got)
	}
}
