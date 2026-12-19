package cost

import (
	"math"
	"testing"
	"time"
)

func TestEstimateCostSeparatesFixedAndVariable(t *testing.T) {
	card := RateCard{
		FlyWebHourlyUSD: 1, FlyWorkerHourlyUSD: 1, FlySympyHourlyUSD: 1,
		NeonCUHourUSD: 1, StorageGBMonthUSD: 1,
		AIInputPerMillionUSD: 2, AIOutputPerMillionUSD: 4,
	}
	est := EstimateCost(card, UsageInputs{
		WebMachineHours: 10, WorkerMachineHours: 5, SympyMachineHours: 2,
		NeonCUHours: 3, StorageGB: 4,
		AIInputTokens: 1_000_000, AIOutputTokens: 500_000,
	})
	if est.FixedUSD != 21 {
		t.Errorf("fixed = %v, want 21", est.FixedUSD)
	}
	if math.Abs(est.VariableUSD-7) > 1e-9 {
		t.Errorf("variable = %v, want 7", est.VariableUSD)
	}
	if math.Abs(est.TotalUSD-28) > 1e-9 {
		t.Errorf("total = %v, want 28", est.TotalUSD)
	}
}

func TestAllocationIsZeroWhenDenominatorIsZero(t *testing.T) {
	if got := AllocatePerSubject(100, 10, 0); got != 0 {
		t.Errorf("allocation with zero total = %v, want 0", got)
	}
	if got := PerUser(100, 0); got != 0 {
		t.Errorf("per user with zero users = %v, want 0", got)
	}
	if got := PerUser(100, 4); got != 25 {
		t.Errorf("per user = %v, want 25", got)
	}
}

func TestTrackBudgetConfiguredAndUnconfigured(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	notConfigured := TrackBudget(0, 250.5, now)
	if notConfigured.Configured || notConfigured.Status != "not_configured" {
		t.Fatalf("unconfigured tracking = %+v", notConfigured)
	}
	if notConfigured.MonthlyBudgetUSD != 0 || notConfigured.RemainingUSD != 0 || notConfigured.OverBudgetUSD != 0 || notConfigured.UsedPercent != 0 {
		t.Errorf("unconfigured amounts = %+v", notConfigured)
	}
	if notConfigured.CalendarMonth != "2026-12" || notConfigured.MonthStart != "2026-12-01" || notConfigured.MonthEnd != "2026-12-31" {
		t.Errorf("calendar dates = %+v", notConfigured)
	}
	if notConfigured.DaysInMonth != 31 || notConfigured.DaysElapsed != 19 || notConfigured.DaysRemaining != 12 {
		t.Errorf("calendar days = %+v", notConfigured)
	}
	if notConfigured.CalendarProgressPercent != 61.3 {
		t.Errorf("calendar progress = %v, want 61.3", notConfigured.CalendarProgressPercent)
	}

	within := TrackBudget(400, 250.5, now)
	if !within.Configured || within.Status != "within_budget" {
		t.Fatalf("within tracking = %+v", within)
	}
	if within.EstimatedMonthlyUSD != 250.5 || within.RemainingUSD != 149.5 || within.OverBudgetUSD != 0 || within.UsedPercent != 62.6 {
		t.Errorf("within amounts = %+v", within)
	}

	over := TrackBudget(200, 250.5, now)
	if !over.Configured || over.Status != "over_budget" {
		t.Fatalf("over tracking = %+v", over)
	}
	if over.RemainingUSD != 0 || over.OverBudgetUSD != 50.5 || over.UsedPercent != 125.3 {
		t.Errorf("over amounts = %+v", over)
	}
}
