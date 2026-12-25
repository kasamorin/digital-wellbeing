// Package main 实现 Linux 桌面的番茄工作法休息提醒。
//
// 工作期没有窗口；休息开始时弹出全屏覆盖层，显示倒计时并允许跳过。
// 覆盖层关闭后程序继续运行，退出入口是系统托盘菜单。
package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kasamorin/digital-wellbeing/locales"
)

//go:embed resources/tray.png
var trayIcon []byte

// app 保存所有可变状态。MyGo 1.0 的 view 只在开窗时运行一次，倒计时因此
// 放进信号里；计时 goroutine 通过 RunOnMain 更新信号，避免数据竞争。
type app struct {
	// mu 保护配置：计时 goroutine 读快照，设置窗口在主线程写回。
	mu  sync.RWMutex
	cfg *Config

	win         *mygo.Window
	tray        *mygo.Tray
	settingsWin *mygo.Window
	settings    *settingsState
	statsWin    *mygo.Window
	stats       *statsState

	// 休息截止时间在主线程设置，倒计时信号由 ticker 按秒更新。
	// 用时间点而不是逐秒递减，窗口重绘早晚都不会让倒计时漂移。
	breakEndsAt time.Time
	countdown   *ui.Signal[string]
	hint        *ui.Signal[string]
	tickStop    chan struct{}
	cancel      context.CancelFunc
}

// endBreakHint 返回当前配置下的跳过提示文案；仅按钮模式没有快捷键提示。
func endBreakHint(key string) string {
	switch key {
	case endBreakEsc:
		return locales.PressEscToSkip()
	case endBreakCtrlQ:
		return locales.PressCtrlQToSkip()
	default:
		return ""
	}
}

// view 构建全屏覆盖层。窗口只创建一次；倒计时文本绑定到 countdown 信号，
// 每次信号变化只更新那一个 Text，不重建整棵树。
func (a *app) view() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(24),
		s.Padding(48),
	).Children(func() {
		ui.Text(locales.TakeABreak()).Style(s.FontSize(28))
		ui.Text(a.countdown).Style(s.FontSize(96), s.FontWeight(s.Bold))
		ui.PrimaryButton(locales.SkipBreak()).OnClick(func() {
			a.skipBreak()
		})
		ui.Text(a.hint).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})

	// 按当前配置决定哪个快捷键与"跳过休息"按钮等价；仅按钮模式两者都不触发。
	// 配置在运行时变化，因此回调里读取最新配置而不是捕获旧值。
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.currentConfig().EndBreakKey == endBreakEsc {
			a.skipBreak()
		}
	})
	ui.Shortcut(ui.Ctrl, ui.KeyQ, func() {
		if a.currentConfig().EndBreakKey == endBreakCtrlQ {
			a.skipBreak()
		}
	})
}

// refreshHint 按当前配置和语言刷新休息覆盖层底部的快捷键提示。只从主线程调用。
func (a *app) refreshHint() {
	a.hint.Set(endBreakHint(a.currentConfig().EndBreakKey))
}

// updateCountdown 按截止时间重算倒计时。只从主线程调用。
func (a *app) updateCountdown() {
	remaining := int(time.Until(a.breakEndsAt) / time.Second)
	if remaining < 0 {
		remaining = 0
	}
	a.countdown.Set(fmt.Sprintf("%d:%02d", remaining/60, remaining%60))
}

// stopTicker 停止当前倒计时 ticker。只从主线程调用。
func (a *app) stopTicker() {
	if a.tickStop != nil {
		close(a.tickStop)
		a.tickStop = nil
	}
}

// startTicker 每秒把倒计时更新 posted 回主线程。窗口隐藏或退出时会停止。
func (a *app) startTicker() {
	a.stopTicker()
	stop := make(chan struct{})
	a.tickStop = stop
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				mygo.RunOnMain(a.updateCountdown)
			}
		}
	}()
}

// skipBreak 记录一次跳过并隐藏覆盖层。
// 计时周期不受影响，休息结束后照常进入工作期。
func (a *app) skipBreak() {
	if err := recordEvent(eventSkipped, 0); err != nil {
		log.Printf("记录跳过休息失败: %v", err)
	}
	a.hideBreak()
}

// hideBreak 隐藏覆盖层并停止倒计时；在窗口尚未创建时是空操作。
func (a *app) hideBreak() {
	a.stopTicker()
	if a.win != nil && a.win.IsVisible() {
		a.win.Hide()
	}
}

// showBreak 在主线程进入休息期：记录截止时间并显示覆盖层。
func (a *app) showBreak(d time.Duration) {
	a.breakEndsAt = time.Now().Add(d)
	a.updateCountdown()
	if a.win == nil {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:        "Digital Wellbeing",
			FullScreen:   true,
			AlwaysOnTop:  true, // X11 下保持置顶；Wayland 由合成器决定
			SkipTaskbar:  true,
			DisableClose: true, // 只能跳过或倒计时结束，避免误关后无法重新显示
			Content:      ui.View(a.view),
		})
	} else {
		a.win.Show()
	}
	a.startTicker()
}

// notifyBreakSoon 发送"5 分钟后休息"通知。MyGo 的通知 API 可跨 goroutine 调用。
func (a *app) notifyBreakSoon() {
	if err := mygo.NewNotification(mygo.NotificationOptions{
		Title: "Digital Wellbeing",
		Body:  locales.FiveMinutesUntilBreak(),
	}).Show(); err != nil {
		log.Printf("通知发送失败: %v", err)
	}
}

// runTimer 在 goroutine 中驱动工作/休息循环。所有会改变窗口状态的回调
// 都通过 RunOnMain 切回主线程执行。
func (a *app) runTimer(ctx context.Context) {
	for ctx.Err() == nil {
		// 每个周期读一次快照：设置窗口保存的新时长从下一周期生效。
		cfg := a.currentConfig()
		t := NewTimings(&cfg)
		machine := NewMachine(t,
			a.notifyBreakSoon,
			func() {
				log.Printf("休息期开始 — %d 分钟", cfg.BreakMinutes)
				// 工作期跑满即记为完成，即使随后跳过休息。
				// 统计只反馈专注时间，不惩罚跳过这个合法操作。
				if err := recordEvent(eventDone, cfg.WorkMinutes); err != nil {
					log.Printf("记录完成工作期失败: %v", err)
				}
				mygo.RunOnMain(func() { a.showBreak(t.Break) })
			},
			func() { mygo.RunOnMain(a.hideBreak) },
			time.Now,
		)

		log.Printf("工作期开始 — %d 分钟", cfg.WorkMinutes)
		if !machine.Run(ctx) {
			return
		}
		log.Printf("休息结束，开始新的工作期")
	}
}

// setupTray 构建托盘图标和菜单。托盘是程序的主要退出入口。
// 托盘贯穿整个进程，语言在设置里可随时切换，因此菜单打开时按当前语言刷新标签。
func (a *app) setupTray() {
	settingsItem := &mygo.MenuItem{Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }}
	statsItem := &mygo.MenuItem{Click: func(*mygo.MenuItem, *mygo.Window) { a.openStats() }}
	quitItem := &mygo.MenuItem{Role: mygo.RoleQuit}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		settingsItem,
		statsItem,
		mygo.Separator(),
		quitItem,
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:    trayIcon,
		ToolTip: "Digital Wellbeing",
		Menu:    menu,
	})
	if err != nil {
		log.Printf("托盘图标创建失败: %v", err)
		return
	}
	tray.OnMenuWillOpen(func() {
		settingsItem.SetLabel(locales.Settings())
		statsItem.SetLabel(locales.Stats())
		quitItem.SetLabel(locales.Quit())
	})
	a.tray = tray
}

func main() {
	// stats 是只读子命令，在 MyGo 应用启动前运行；输出不混入托盘日志。
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		os.Exit(runStatsCLI(os.Args[2:]))
	}

	// 命令行兼容：旧版的 -d/--daemon 与 -f/--fg 不再改变行为，
	// 保留参数避免老脚本报错；--help 打印用法。
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-h", "--help":
			fmt.Println("用法: digital-wellbeing [选项]")
			fmt.Println("  -d, --daemon  已废弃，程序始终前台运行")
			fmt.Println("  -f, --fg      已废弃，程序始终前台运行")
			fmt.Println("  -h, --help    显示本帮助")
			fmt.Println("  stats [today|week|all]  显示统计（只读）")
			return
		}
	}

	// 单实例锁在 Run 之前取得：重复启动直接退出，避免两个计时器同时弹窗。
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	cfg := LoadConfig()
	log.Printf("启动 digital-wellbeing — %d 分钟工作，%d 分钟休息",
		cfg.WorkMinutes, cfg.BreakMinutes)

	a := &app{
		cfg:       cfg,
		countdown: ui.NewSignal("0:00"),
		hint:      ui.NewSignal(endBreakHint(cfg.EndBreakKey)),
	}

	// 覆盖层隐藏后 App 仍然运行；托盘负责退出。
	mygo.App.OnWindowAllClosed(func() {})

	mygo.App.WhenReady(func() {
		a.setupTray()

		// 自启动是用户设置项：首次运行时开启，之后尊重用户选择。
		// 使用 XDG autostart（Linux）/ Run 项（Windows）/ login item（macOS），
		// 不依赖 systemd，兼容 OpenRC 等其他 init 系统。
		if !mygo.App.OpenAtLogin() {
			if err := mygo.App.SetOpenAtLogin(true); err != nil {
				log.Printf("无法设置开机自启: %v", err)
			}
		}

		ctx, cancel := context.WithCancel(context.Background())
		a.cancel = cancel
		go a.runTimer(ctx)
	})

	// MyGo 把 SIGINT/SIGTERM 接到 Quit 流程；退出前停掉计时器和倒计时 ticker。
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		if a.cancel != nil {
			a.cancel()
		}
		a.stopTicker()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
