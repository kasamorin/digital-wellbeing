// 统计窗口：只读展示最近 14 天的专注柱状图与每日明细。
//
// 图表用 MyGo 的 Element.Draw 原生绘制，不引入 WebView 或第三方图表库。
// 这里不写历史数据：记录点集中在 main.go 的回调里。
package main

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/kasamorin/digital-wellbeing/locales"
)

// statsState 保存窗口当前显示的数据。所有字段只在主线程上读写。
type statsState struct {
	app  *app
	days []DayStats
	list ui.ListState
}

// refresh 在每次打开窗口时重新读取历史，避免长时间运行时数据变旧。
func (s *statsState) refresh() {
	events, err := readEvents()
	if err != nil {
		log.Printf("读取统计数据失败: %v", err)
	}
	s.days = aggregateByDay(events, recentDays(chartDays, time.Now()))
}

// view 构建统计窗口。MyGo 在重绘时反复调用它，所以这里只读 s.days。
func (s *statsState) view(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Gap(12).Padding(20).Children(func() {
		ui.Text(c, locales.StatsTitle()).FontSize(22).Bold()

		today := s.days[len(s.days)-1]
		ui.Row(c).Gap(12).Children(func() {
			s.card(c, locales.StatsToday(), strconv.Itoa(today.Completed))
			s.card(c, locales.StatsFocus(), strconv.Itoa(today.Minutes))
			s.card(c, locales.StatsSkipped(), strconv.Itoa(today.Skipped))
		})

		ui.Text(c, locales.StatsChartTitle()).Bold()
		ui.Box(c).Height(220).Draw(s.drawChart)

		ui.Text(c, locales.StatsDetailTitle()).Bold()
		columns := []ui.TableColumn{
			{Title: locales.StatsDate()},
			{Title: locales.StatsCompleted(), Align: ui.End},
			{Title: locales.StatsMinutes(), Align: ui.End},
			{Title: locales.StatsSkipped(), Align: ui.End},
		}
		ui.Table(c, &s.list, columns, len(s.days), func(row, col int) {
			day := s.days[row]
			switch col {
			case 0:
				ui.Text(c, day.Date.Format("2006-01-02"))
			case 1:
				ui.Text(c, strconv.Itoa(day.Completed))
			case 2:
				ui.Text(c, strconv.Itoa(day.Minutes))
			case 3:
				ui.Text(c, strconv.Itoa(day.Skipped))
			}
		}).Grow(1)

		completed, minutes, skipped := totals(s.days)
		summary := fmt.Sprintf("%s %d · %s %d · %s %d",
			locales.StatsTotal(), completed, locales.StatsMinutes(), minutes,
			locales.StatsSkipped(), skipped)
		ui.Text(c, summary).TextColor(t.TextMuted)
	})
}

// card 画一张摘要卡。卡片高度一致，数字用大字号突出。
func (s *statsState) card(c *ui.Context, label, value string) {
	t := c.Theme()
	ui.Box(c).Background(t.Surface).Radius(t.Radius).Padding(12).Grow(1).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.TextMuted)
		ui.Text(c, value).FontSize(26).Bold()
	})
}

// drawChart 画 14 天柱状图：蓝色柱高是当天专注分钟，柱顶琥珀色短条是跳过次数。
// r 是元素在窗口中的绝对坐标，Painter 的 Fill/Text 也使用同一坐标系。
func (s *statsState) drawChart(p *ui.Painter, r ui.Rect) {
	t := p.Theme()
	if len(s.days) == 0 || r.W < 140 || r.H < 90 {
		return
	}
	plot := ui.Rect{X: r.X + 42, Y: r.Y + 8, W: r.W - 54, H: r.H - 34}
	if plot.W <= 0 || plot.H <= 0 {
		return
	}

	maxMinutes := 0
	for _, day := range s.days {
		if day.Minutes > maxMinutes {
			maxMinutes = day.Minutes
		}
	}
	// 至少留出一小时的刻度，零数据日的图也不会显得除零或空白。
	scale := float32(max(maxMinutes, 60)) * 1.1
	grid := ui.RGBA(t.TextMuted.R, t.TextMuted.G, t.TextMuted.B, 0.25)

	// 三条水平参考线与左侧刻度。
	for i := 0; i <= 2; i++ {
		y := plot.Y + plot.H - plot.H*float32(i)/2
		p.Fill(ui.Rect{X: plot.X, Y: y, W: plot.W, H: 1}, grid, 0)
		label := strconv.Itoa(int(scale * float32(i) / 2))
		p.Text(r.X, max(y-14, r.Y), label, 11, t.TextMuted)
	}

	slot := plot.W / float32(len(s.days))
	barWidth := min(slot*0.6, 32)
	barMaxHeight := plot.H - 18
	for i, day := range s.days {
		center := plot.X + slot*(float32(i)+0.5)
		barHeight := float32(day.Minutes) / scale * barMaxHeight
		p.Fill(ui.Rect{
			X: center - barWidth/2,
			Y: plot.Y + plot.H - barHeight,
			W: barWidth,
			H: barHeight,
		}, t.Accent, 4)

		if day.Skipped > 0 {
			markHeight := min(float32(day.Skipped)*3, 14)
			p.Fill(ui.Rect{
				X: center - barWidth/4,
				Y: plot.Y + plot.H - barHeight - markHeight - 2,
				W: barWidth / 2,
				H: markHeight,
			}, t.Warning, 2)
		}

		// 标签隔天画一次，14 天在普通窗口宽度下不会挤在一起。
		if i%2 == 0 || i == len(s.days)-1 {
			label := day.Date.Format("01-02")
			p.Text(center-float32(len(label))*3, plot.Y+plot.H+8, label, 11, t.TextMuted)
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

	s := &statsState{app: a}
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
