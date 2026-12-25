// 统计功能：把完成的工作期和跳过的休息追加到本地事件文件，并提供查询。
//
// 这一层不依赖 MyGo：记录点挂在回调上，CLI 可在 GUI 启动前运行。
// 文件按行追加，坏行直接跳过——统计数据损坏不应该影响提醒本身。
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kasamorin/digital-wellbeing/locales"
)

const (
	// eventDone 表示工作期跑满；eventSkipped 表示用户提前跳过休息。
	eventDone    = "done"
	eventSkipped = "skipped"
	// chartDays 是统计窗口固定显示的天数，空缺日期由聚合层补零。
	chartDays = 14
)

// statEvent 是历史文件中的一行。Minutes 只对完成事件有意义。
type statEvent struct {
	At      time.Time `json:"t"`
	Kind    string    `json:"k"`
	Minutes int       `json:"m,omitempty"`
}

// 计时线程和主线程都可能记录事件，追加写必须串行化。
var statsMu sync.Mutex

// historyPath 返回 XDG 数据目录下的历史文件。
// Go 标准库没有 UserDataDir，这里按 XDG 规范自行解析。
func historyPath() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); dir != "" {
		return filepath.Join(dir, "digital-wellbeing", "history.jsonl"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "digital-wellbeing", "history.jsonl"), nil
}

// recordEvent 追加一条事件。写失败只返回错误，调用方决定是否记日志。
func recordEvent(kind string, minutes int) error {
	statsMu.Lock()
	defer statsMu.Unlock()

	path, err := historyPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	data, err := json.Marshal(statEvent{At: time.Now(), Kind: kind, Minutes: minutes})
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	return err
}

// readEvents 读取全部事件。文件不存在返回空结果，不是错误。
func readEvents() ([]statEvent, error) {
	statsMu.Lock()
	defer statsMu.Unlock()
	return readEventsUnlocked()
}

// readEventsUnlocked 是 readEvents 的内部版本，调用方持有 statsMu。
func readEventsUnlocked() ([]statEvent, error) {
	path, err := historyPath()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var events []statEvent
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var event statEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			continue
		}
		if event.At.IsZero() || (event.Kind != eventDone && event.Kind != eventSkipped) {
			continue
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return events, err
	}
	return events, nil
}

// localDay 把时间点归一到本地时区的当天零点。
// 用 Date + Date 构造而不是 Truncate(24h)，避免夏令时切换时错位。
func localDay(t time.Time) time.Time {
	year, month, day := t.In(time.Local).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

// recentDays 返回从最早到今天共 n 天的本地零点，供图表补齐空缺日期。
func recentDays(n int, now time.Time) []time.Time {
	if n <= 0 {
		return nil
	}
	today := localDay(now)
	days := make([]time.Time, 0, n)
	for i := n - 1; i >= 0; i-- {
		days = append(days, today.AddDate(0, 0, -i))
	}
	return days
}

// dayKey 是本地日期的字符串键，只用于分桶，不用于展示。
func dayKey(t time.Time) string {
	return t.In(time.Local).Format("2006-01-02")
}

// DayStats 是一天的汇总。跳过次数单独统计，不计入完成数和专注分钟。
type DayStats struct {
	Date      time.Time
	Completed int
	Minutes   int
	Skipped   int
}

// aggregateByDay 把事件按 given days 分桶；范围外的事件被忽略。
func aggregateByDay(events []statEvent, days []time.Time) []DayStats {
	index := make(map[string]int, len(days))
	result := make([]DayStats, len(days))
	for i, day := range days {
		index[dayKey(day)] = i
		result[i].Date = day
	}
	for _, event := range events {
		i, ok := index[dayKey(event.At)]
		if !ok {
			continue
		}
		switch event.Kind {
		case eventDone:
			result[i].Completed++
			result[i].Minutes += event.Minutes
		case eventSkipped:
			result[i].Skipped++
		}
	}
	return result
}

// summarize 统计 since（含）之后的事件。since 为零值表示全部历史。
func summarize(events []statEvent, since time.Time) (completed, minutes, skipped int) {
	for _, event := range events {
		if !since.IsZero() && event.At.Before(since) {
			continue
		}
		switch event.Kind {
		case eventDone:
			completed++
			minutes += event.Minutes
		case eventSkipped:
			skipped++
		}
	}
	return
}

// cliLocale 让 CLI 在没有 MyGo 应用上下文时也能输出中文或英文。
// 只做 zh / 非 zh 的二分，避免复制 MyGo 的完整语言匹配规则。
func cliLocale() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(name); value != "" {
			if strings.HasPrefix(strings.ToLower(value), "zh") {
				return "zh-Hans"
			}
			return ""
		}
	}
	return ""
}

// runStatsCLI 实现 `digital-wellbeing stats [today|week|all|days]`。
// days 输出与 GUI 明细表一致的 14 天逐日数据；其余按范围输出三行汇总。
// 返回进程退出码：0 成功，1 读取失败，2 参数错误。
func runStatsCLI(args []string) int {
	msgs := locales.In(cliLocale())
	period := "week"
	if len(args) > 0 {
		period = args[0]
	}
	if period == "-h" || period == "--help" {
		fmt.Println(msgs.StatsUsage())
		return 0
	}
	if len(args) > 1 || (period != "today" && period != "week" && period != "all" && period != "days") {
		fmt.Fprintln(os.Stderr, msgs.StatsUsage())
		return 2
	}

	events, err := readEvents()
	if err != nil {
		fmt.Fprintln(os.Stderr, msgs.StatsReadFailed())
		return 1
	}
	if period == "days" {
		printDailyTable(msgs, aggregateByDay(events, recentDays(chartDays, time.Now())))
		return 0
	}

	var since time.Time
	switch period {
	case "today":
		since = localDay(time.Now())
	case "week":
		since = localDay(time.Now()).AddDate(0, 0, -6)
	}
	completed, minutes, skipped := summarize(events, since)
	fmt.Printf("%s: %d\n", msgs.StatsCompleted(), completed)
	fmt.Printf("%s: %d\n", msgs.StatsFocusMinutes(), minutes)
	fmt.Printf("%s: %d\n", msgs.StatsSkipped(), skipped)
	return 0
}

// printDailyTable 按 GUI 明细表的列顺序输出逐日统计与合计行，制表符分隔便于脚本解析。
func printDailyTable(msgs locales.Messages, days []DayStats) {
	fmt.Printf("%s\t%s\t%s\t%s\n",
		msgs.StatsDate(), msgs.StatsCompleted(), msgs.StatsMinutes(), msgs.StatsSkipped())
	for _, day := range days {
		fmt.Printf("%s\t%d\t%d\t%d\n",
			day.Date.Format("2006-01-02"), day.Completed, day.Minutes, day.Skipped)
	}
	completed, minutes, skipped := totals(days)
	fmt.Printf("%s\t%d\t%d\t%d\n",
		msgs.StatsTotal(), completed, minutes, skipped)
}
