// 设置窗口：把配置、自启和语言集中到一个轻量界面。
//
// 这里只做输入校验与保存，不碰计时循环：新的时长从下一个工作期开始生效。
package main

import (
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kasamorin/digital-wellbeing/locales"
)

// MyGo 的语言标签用空串表示"跟随系统"，选项索引用它做稳定映射。
const (
	localeSystem  = ""
	localeEnglish = "en"
	localeChinese = "zh-Hans"
)

var languageTags = []string{localeSystem, localeEnglish, localeChinese}

// 结束休息快捷键的选项顺序与配置值一一对应。
var endBreakKeys = []string{endBreakCtrlQ, endBreakEsc, endBreakButtonOnly}

var errInvalidMinutes = errors.New("invalid minutes")

// settingsState 是当前窗口的表单状态。MyGo 1.0 的 view 只运行一次，
// 所以表单值都是信号；复用窗口时重置信号，而不是替换整个 struct。
type settingsState struct {
	app *app

	work        *ui.Signal[string]
	rest        *ui.Signal[string]
	endBreakKey *ui.Signal[int]
	openAtLogin *ui.Signal[bool]
	language    *ui.Signal[int]
	message     *ui.Signal[string]
}

// newSettingsState 用当前配置和系统设置初始化表单。
func newSettingsState(a *app) *settingsState {
	s := &settingsState{
		app:         a,
		work:        ui.NewSignal(""),
		rest:        ui.NewSignal(""),
		endBreakKey: ui.NewSignal(0),
		openAtLogin: ui.NewSignal(false),
		language:    ui.NewSignal(0),
		message:     ui.NewSignal(""),
	}
	s.reset()
	return s
}

// reset 把复用窗口的表单恢复成当前配置，避免替换指针后旧绑定失效。
func (s *settingsState) reset() {
	cfg := s.app.currentConfig()
	s.work.Set(strconv.Itoa(cfg.WorkMinutes))
	s.rest.Set(strconv.Itoa(cfg.BreakMinutes))
	s.endBreakKey.Set(endBreakKeyIndex(cfg.EndBreakKey))
	s.openAtLogin.Set(mygo.App.OpenAtLogin())
	s.language.Set(languageIndex(mygo.App.ChosenLocale()))
	s.message.Set("")
}

// languageIndex 把 MyGo 保存的语言标签映射到选项索引。
func languageIndex(tag string) int {
	for i, candidate := range languageTags {
		if candidate == tag {
			return i
		}
	}
	return 0
}

// endBreakKeyIndex 把配置里的快捷键值映射到选项索引。
func endBreakKeyIndex(key string) int {
	for i, candidate := range endBreakKeys {
		if candidate == key {
			return i
		}
	}
	return 0
}

// parseMinutes 校验用户输入的分钟数。错误只在这里产生，方便单测。
func parseMinutes(value string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < minMinutes || n > maxMinutes {
		return 0, errInvalidMinutes
	}
	return n, nil
}

// view 构建设置表单。控件直接绑定信号，点击处理器只修改信号或保存配置。
func (s *settingsState) view() {
	ui.Column().Style(style.Gap(16), style.Padding(24)).Children(func() {
		ui.Text(locales.Settings()).Style(style.FontSize(22), style.FontWeight(style.Bold))

		ui.Row().Style(style.Gap(12)).Children(func() {
			ui.Text(locales.WorkMinutes()).Style(style.Width(130))
			ui.TextInput(s.work)
		})
		ui.Row().Style(style.Gap(12)).Children(func() {
			ui.Text(locales.BreakMinutes()).Style(style.Width(130))
			ui.TextInput(s.rest)
		})
		ui.Row().Style(style.Gap(12)).Children(func() {
			ui.Text(locales.EndBreakKey()).Style(style.Width(130))
			ui.Segmented(s.endBreakKey,
				locales.EndBreakCtrlQ(), locales.EndBreakEsc(), locales.EndBreakButtonOnly())
		})
		ui.Switch(s.openAtLogin, locales.StartAtLogin())
		ui.Row().Style(style.Gap(12)).Children(func() {
			ui.Text(locales.Language()).Style(style.Width(130))
			ui.Segmented(s.language,
				locales.SystemLanguage(), locales.EnglishLanguage(), locales.ChineseLanguage())
		})

		// 空串不占可见高度，因此不需要按状态增删这个元素。
		ui.Text(s.message)
		ui.Text(locales.ChangesNextCycle()).Style(style.FontSize(12))

		ui.Spacer()
		ui.Row().Style(style.Gap(12)).Children(func() {
			ui.PrimaryButton(locales.Save()).OnClick(func() {
				s.save()
			})
			ui.Button(locales.Cancel()).OnClick(func() {
				s.app.hideSettings()
			})
		})
	})
}

// save 校验并保存表单。失败时把可理解的错误留在窗口里，不静默关闭。
func (s *settingsState) save() {
	work, err := parseMinutes(s.work.Peek())
	if err != nil {
		s.message.Set(locales.InvalidMinutes())
		return
	}
	rest, err := parseMinutes(s.rest.Peek())
	if err != nil {
		s.message.Set(locales.InvalidMinutes())
		return
	}

	cfg := s.app.currentConfig()
	cfg.WorkMinutes = work
	cfg.BreakMinutes = rest
	cfg.EndBreakKey = endBreakKeys[s.endBreakKey.Peek()]
	if err := SaveConfig(&cfg); err != nil {
		log.Printf("保存设置失败: %v", err)
		s.message.Set(locales.SaveFailed())
		return
	}
	s.app.updateConfig(cfg)

	// 自启和语言由 MyGo 持久化到各平台的用户数据位置，不重复写 config.json。
	if err := mygo.App.SetOpenAtLogin(s.openAtLogin.Peek()); err != nil {
		log.Printf("设置开机自启失败: %v", err)
		s.message.Set(locales.SaveFailed())
		return
	}
	mygo.App.SetLocale(languageTags[s.language.Peek()])
	s.app.refreshHint()

	s.message.Set("")
	s.app.hideSettings()
}

// openSettings 在主线程显示设置窗口，重复点击只复用同一个窗口。
func (a *app) openSettings() {
	if a.settingsWin == nil {
		s := newSettingsState(a)
		a.settings = s
		a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
			Title:   locales.Settings(),
			Width:   480,
			Height:  450,
			Content: ui.View(s.view),
		})
		// 关闭后丢弃状态，下次打开重新读取最新值。
		a.settingsWin.OnClosed(func() {
			a.settingsWin = nil
			a.settings = nil
		})
		return
	}

	a.settings.reset()
	a.settingsWin.Show()
}

// hideSettings 只隐藏窗口，不销毁；托盘可以再次打开。
func (a *app) hideSettings() {
	if a.settingsWin != nil && a.settingsWin.IsVisible() {
		a.settingsWin.Hide()
	}
}

// currentConfig 返回配置副本，避免计时 goroutine 与主线程共享可变状态。
func (a *app) currentConfig() Config {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return *a.cfg
}

// updateConfig 用保存后的配置替换当前值。
func (a *app) updateConfig(cfg Config) {
	a.mu.Lock()
	defer a.mu.Unlock()
	*a.cfg = cfg
}
