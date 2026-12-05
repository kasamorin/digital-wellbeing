// Package main 的工作/休息状态机。
//
// Machine 只处理时间推进和阶段切换，不直接接触 UI：通知、弹窗、关窗都由
// 调用方通过回调注入。这样计时逻辑可以用短时长和假时钟单测。
package main

import (
	"context"
	"time"
)

// Timings 由 Config 派生，集中处理"提前 5 分钟提醒"的边界情况。
type Timings struct {
	Work      time.Duration
	Break     time.Duration
	PreNotify time.Duration // 工作期开始后多久发提醒；工作期 ≤5 分钟时为 0（不发）
	NotifyAt  time.Duration // 触发提醒时剩余的时间（固定 5 分钟）
}

// NewTimings 把分钟配置换算成时间常量。
// 工作期不超过 5 分钟时不发提前提醒，否则会和休息开始重合。
func NewTimings(cfg *Config) Timings {
	work := time.Duration(cfg.WorkMinutes) * time.Minute
	var pre time.Duration
	if cfg.WorkMinutes > 5 {
		pre = work - 5*time.Minute
	}
	return Timings{
		Work:      work,
		Break:     time.Duration(cfg.BreakMinutes) * time.Minute,
		PreNotify: pre,
		NotifyAt:  5 * time.Minute,
	}
}

// Machine 驱动一个完整的"工作 → 休息"周期。
// 回调都在调用 Machine.Run 的 goroutine 上执行；需要操作 UI 时，
// 调用方应像 main.go 那样用 mygo.RunOnMain 包一层。
type Machine struct {
	t          Timings
	onNotif    func()
	onBreak    func()
	onBreakEnd func()
	now        func() time.Time
}

// NewMachine 创建状态机。now 可注入假时钟，nil 时使用 time.Now。
func NewMachine(t Timings, onNotif, onBreak, onBreakEnd func(), now func() time.Time) *Machine {
	if now == nil {
		now = time.Now
	}
	return &Machine{t: t, onNotif: onNotif, onBreak: onBreak, onBreakEnd: onBreakEnd, now: now}
}

// Run 执行一个周期，返回 false 表示 ctx 已取消，调用方应停止整个循环。
func (m *Machine) Run(ctx context.Context) bool {
	if m.t.PreNotify > 0 {
		// 工作期到"剩余 5 分钟"处醒一次发通知，再等满 5 分钟。
		if !m.wait(ctx, m.t.Work, m.t.PreNotify) {
			return false
		}
		if m.onNotif != nil {
			m.onNotif()
		}
		if !m.wait(ctx, m.t.NotifyAt, 0) {
			return false
		}
	} else {
		// 短工作期不发通知，直接等满工作时间。
		if !m.wait(ctx, m.t.Work, 0) {
			return false
		}
	}

	if m.onBreak != nil {
		m.onBreak()
	}
	if !m.wait(ctx, m.t.Break, 0) {
		return false
	}
	if m.onBreakEnd != nil {
		m.onBreakEnd()
	}
	return true
}

// wait 等待 dur，并在距离结束 lead 时提前返回（用于发提醒）。
// 单个 timer 加可取消 select，取消时立即返回，不留 goroutine。
func (m *Machine) wait(ctx context.Context, dur, lead time.Duration) bool {
	if dur <= 0 {
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	}

	deadline := m.now().Add(dur)
	var notifyAt time.Time
	if lead > 0 {
		notifyAt = deadline.Add(-lead)
	}

	for {
		now := m.now()
		if !now.Before(deadline) || (!notifyAt.IsZero() && !now.Before(notifyAt)) {
			return true
		}

		sleep := deadline.Sub(now)
		if !notifyAt.IsZero() {
			if until := notifyAt.Sub(now); until > 0 && until < sleep {
				sleep = until
			}
		}

		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				// Go 1.23 之后 timer 通道不缓存已过期的事件；非阻塞排空即可。
				select {
				case <-timer.C:
				default:
				}
			}
			return false
		case <-timer.C:
			// 回到循环重新计算，可能只是提前唤醒点。
		}
	}
}
