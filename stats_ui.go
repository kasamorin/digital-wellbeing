// 统计窗口：只读展示最近 14 天的专注柱状图与每日明细。
//
// 图表用 MyGo 1.0 的 Element.Draw 原生绘制，不引入 WebView 或第三方图表库。
// 这里不写历史数据：记录点集中在 main.go 的回调里。
package main

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kasamorin/digital-wellbeing/locales"
)

// statsState 保存窗口当前显示的数据。days 是信号：view 只运行一次，
// 刷新历史时只更新这个信号，表格、卡片和图表都会跟着重绘。
type statsState struct {
	app  *app
	days *ui.Signal[[]DayStats]
}

// newStatsState 创建统计状态。切片不能用 == 比较，因此用 NewSignalFunc。
func newStatsState(a *app) *statsState {
	return &statsState{
		app:  a,
		days: ui.NewSignalFunc([]DayStats(nil), nil),
	}
}

// refresh 在每次打开窗口时重新读取历史，避免长时间运行时数据变旧。
func (s *statsState) refresh() {
	events, err := readEvents()
	if err != nil {
		log.Printf("读取统计数据失败: %v", err)
	}
	s.days.Set(aggregateByDay(events, recentDays(chartDays, time.Now())))
}

// view 构建统计窗口。所有显示值都从 days 信号派生，不直接读可变切片。
func (s *statsState) view() {
	today := func(field func(DayStats) int) func() string {
		return func() string {
			days := s.days.Get()
			if len(days) == 0 {
				return "0"
			}
			return strconv.Itoa(field(days[len(days)-1]))
		}
	}

	// 外层撑满窗口，内层 ScrollView 承载全部内容：14 行明细加上图表在
	// 默认窗口高度下放不全，用滚轮滚动即可看全，不必手动拉大窗口。
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.ScrollView().Style(style.Grow(1), style.Gap(12), style.Padding(20)).Children(func() {
			ui.Text(locales.StatsTitle()).Style(style.FontSize(22), style.FontWeight(style.Bold))

			ui.Row().Style(style.Gap(12)).Children(func() {
				s.card(locales.StatsToday(), today(func(d DayStats) int { return d.Completed }))
				s.card(locales.StatsFocus(), today(func(d DayStats) int { return d.Minutes }))
				s.card(locales.StatsSkipped(), today(func(d DayStats) int { return d.Skipped }))
			})

			ui.Text(locales.StatsChartTitle()).Style(style.FontWeight(style.Bold))
			var chart ui.Element
			ui.Box().Ref(&chart).Style(style.Height(220)).Draw(s.drawChart)
			// Draw 不跟踪信号；数据变化时显式请求这一块重绘。
			ui.Effect(func() {
				s.days.Get()
				chart.Repaint()
			})

			ui.Text(locales.StatsDetailTitle()).Style(style.FontWeight(style.Bold))
			columns := []ui.TableColumn{
				{Title: locales.StatsDate()},
				{Title: locales.StatsCompleted(), Align: style.End},
				{Title: locales.StatsMinutes(), Align: style.End},
				{Title: locales.StatsSkipped(), Align: style.End},
			}
			// 表格在滚动视图内按自然高度展开全部 14 行，不单独占用 Grow，
			// 避免内外两层滚动互相争夺。
			ui.Table(s.days,
				func(day DayStats) string { return day.Date.Format("2006-01-02") },
				columns,
				func(day DayStats, col int) {
					switch col {
					case 0:
						ui.Text(day.Date.Format("2006-01-02"))
					case 1:
						ui.Text(strconv.Itoa(day.Completed))
					case 2:
						ui.Text(strconv.Itoa(day.Minutes))
					case 3:
						ui.Text(strconv.Itoa(day.Skipped))
					}
				},
			)

			ui.Text(func() string {
				completed, minutes, skipped := totals(s.days.Get())
				return fmt.Sprintf("%s %d · %s %d · %s %d",
					locales.StatsTotal(), completed, locales.StatsMinutes(), minutes,
					locales.StatsSkipped(), skipped)
			}).Style(style.TextColor(style.Palette.TextMuted))
		})
	})
}

// card 画一张摘要卡。卡片高度一致，数字用大字号突出。
func (s *statsState) card(label string, value func() string) {
	ui.Box().Style(
		style.Background(style.Palette.Surface),
		style.Radius(10),
		style.Padding(12),
		style.Grow(1),
	).Children(func() {
		ui.Text(label).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		ui.Text(value).Style(style.FontSize(26), style.FontWeight(style.Bold))
	})
}

// drawChart 画 14 天柱状图：蓝色柱高是当天专注分钟，柱顶琥珀色短条是跳过次数。
// r 是元素在窗口中的绝对坐标，Painter 的 Fill/Text 也使用同一坐标系。
func (s *statsState) drawChart(p *ui.Painter, r ui.Rect) {
	days := s.days.Peek()
	if len(days) == 0 || r.W < 140 || r.H < 90 {
		return
	}
	plot := ui.Rect{X: r.X + 42, Y: r.Y + 8, W: r.W - 54, H: r.H - 34}
	if plot.W <= 0 || plot.H <= 0 {
		return
	}

	maxMinutes := 0
	for _, day := range days {
		if day.Minutes > maxMinutes {
			maxMinutes = day.Minutes
		}
	}
	// 至少留出一小时的刻度，零数据日的图也不会显得除零或空白。
	scale := float32(max(maxMinutes, 60)) * 1.1
	grid := style.Palette.TextMuted.Alpha(0.25)
	labelStyle := style.FontSize(11)

	// 三条水平参考线与左侧刻度。
	for i := 0; i <= 2; i++ {
		y := plot.Y + plot.H - plot.H*float32(i)/2
		p.Fill(ui.Rect{X: plot.X, Y: y, W: plot.W, H: 1}, grid, 0)
		label := p.ShapeText(strconv.Itoa(int(scale*float32(i)/2)), labelStyle, 0)
		p.Text(label, r.X, max(y-label.Height, r.Y), style.Palette.TextMuted)
	}

	slot := plot.W / float32(len(days))
	barWidth := min(slot*0.6, 32)
	barMaxHeight := plot.H - 18
	skipColor := style.RGBA(239, 159, 39, 1)
	for i, day := range days {
		center := plot.X + slot*(float32(i)+0.5)
		barHeight := float32(day.Minutes) / scale * barMaxHeight
		p.Fill(ui.Rect{
			X: center - barWidth/2,
			Y: plot.Y + plot.H - barHeight,
			W: barWidth,
			H: barHeight,
		}, style.Palette.Accent, 4)

		if day.Skipped > 0 {
			markHeight := min(float32(day.Skipped)*3, 14)
			p.Fill(ui.Rect{
				X: center - barWidth/4,
				Y: plot.Y + plot.H - barHeight - markHeight - 2,
				W: barWidth / 2,
				H: markHeight,
			}, skipColor, 2)
		}

		// 标签隔天画一次，14 天在普通窗口宽度下不会挤在一起。
		if i%2 == 0 || i == len(days)-1 {
			text := day.Date.Format("01-02")
			label := p.ShapeText(text, labelStyle, 0)
			p.Text(label, center-label.Width/2, plot.Y+plot.H+8, style.Palette.TextMuted)
		}
	}
}

// totals 汇总当前显示的日期范围，不重新读文件。
func totals(days []DayStats) (completed, minutes, skipped int) {
	for _, day := range days {
		completed += day.Completed
		minutes += day.Minutes
		skipped += day.Skipped
	}
	return
}

// openStats 在主线程显示统计窗口，重复点击只刷新已有窗口。
func (a *app) openStats() {
	if a.statsWin != nil {
		a.stats.refresh()
		a.statsWin.Show()
		return
	}

	s := newStatsState(a)
	s.refresh()
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:   locales.StatsTitle(),
		Width:   760,
		Height:  640,
		Content: ui.View(s.view),
	})
	win.OnClosed(func() {
		a.statsWin = nil
		a.stats = nil
	})
	a.statsWin = win
	a.stats = s
}
