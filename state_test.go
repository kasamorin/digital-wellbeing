package main

import (
	"context"
	"testing"
	"time"
)

func TestNewTimings(t *testing.T) {
	// 工作期 >5 分钟：提前 5 分钟提醒。
	got := NewTimings(&Config{WorkMinutes: 25, BreakMinutes: 5})
	if got.Work != 25*time.Minute || got.Break != 5*time.Minute {
		t.Errorf("timings = %+v", got)
	}
	if got.PreNotify != 20*time.Minute {
		t.Errorf("PreNotify = %v, want 20m", got.PreNotify)
	}

	// 工作期 ≤5 分钟：不发提醒，避免提醒与休息通知重叠。
	short := NewTimings(&Config{WorkMinutes: 5, BreakMinutes: 5})
	if short.PreNotify != 0 {
		t.Errorf("short work PreNotify = %v, want 0", short.PreNotify)
	}
}

func TestMachineRunCallsCallbacksInOrder(t *testing.T) {
	// 用极短时长验证完整周期：提醒 → 休息 → 休息结束。
	order := []string{}
	m := NewMachine(
		Timings{Work: 90 * time.Millisecond, Break: 60 * time.Millisecond,
			PreNotify: 40 * time.Millisecond, NotifyAt: 50 * time.Millisecond},
		func() { order = append(order, "notify") },
		func() { order = append(order, "break") },
		func() { order = append(order, "breakEnd") },
		time.Now,
	)
	start := time.Now()
	if !m.Run(context.Background()) {
		t.Fatal("Run returned cancelled")
	}
	// 三段等待 40 + 50 + 60 ms；下限留调度余量，防止误判为跳过休息。
	if elapsed := time.Since(start); elapsed < 130*time.Millisecond {
		t.Errorf("Run too fast: %v", elapsed)
	}
	want := []string{"notify", "break", "breakEnd"}
	if len(order) != len(want) {
		t.Fatalf("callbacks = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("callbacks = %v, want %v", order, want)
		}
	}
}

func TestMachineRunShortWorkSkipsNotification(t *testing.T) {
	// 工作期 ≤5 分钟时 PreNotify=0，不应触发通知回调。
	m := NewMachine(
		Timings{Work: 20 * time.Millisecond, Break: 20 * time.Millisecond,
			NotifyAt: 5 * time.Minute},
		func() { t.Error("notification should not fire for short work") },
		func() {},
		func() {},
		time.Now,
	)
	if !m.Run(context.Background()) {
		t.Fatal("Run returned cancelled")
	}
}

func TestMachineRunCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m := NewMachine(
		Timings{Work: time.Hour, NotifyAt: 5 * time.Minute},
		func() { t.Error("notification should not fire") },
		func() { t.Error("break should not start") },
		func() { t.Error("break should not end") },
		time.Now,
	)
	start := time.Now()
	if m.Run(ctx) {
		t.Error("Run should report cancellation")
	}
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Errorf("cancel took too long: %v", elapsed)
	}
}
