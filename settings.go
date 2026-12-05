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

var errInvalidMinutes = errors.New("invalid minutes")

// settingsState 是当前窗口的表单状态。所有字段都在主线程上读写。
type settingsState struct {
	app *app

	work        string
	rest        string
	openAtLogin bool
	language    int
	message     string
}

// newSettingsState 用当前配置和系统设置初始化表单。
func newSettingsState(a *app) *settingsState {
	cfg := a.currentConfig()
	return &settingsState{
		app:         a,
		work:        strconv.Itoa(cfg.WorkMinutes),
		rest:        strconv.Itoa(cfg.BreakMinutes),
		openAtLogin: mygo.App.OpenAtLogin(),
		language:    languageIndex(mygo.App.ChosenLocale()),
	}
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

// parseMinutes 校验用户输入的分钟数。错误只在这里产生，方便单测。
func parseMinutes(value string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < minMinutes || n > maxMinutes {
		return 0, errInvalidMinutes
	}
	return n, nil
}

// view 构建设置表单。MyGo 会在输入和按钮点击时重建界面。
func (s *settingsState) view(c *ui.Context) {
	ui.Column(c).Gap(16).Padding(24).Children(func() {
		ui.Text(c, locales.Settings()).FontSize(22).Bold()

		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, locales.WorkMinutes()).Width(130)
			ui.TextInput(c, &s.work)
		})
		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, locales.BreakMinutes()).Width(130)
			ui.TextInput(c, &s.rest)
		})
		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, locales.StartAtLogin()).Width(130)
			ui.Switch(c, &s.openAtLogin)
		})
		ui.Row(c).Gap(12).Children(func() {
			ui.Text(c, locales.Language()).Width(130)
			ui.Segmented(c, &s.language,
				locales.SystemLanguage(), locales.EnglishLanguage(), locales.ChineseLanguage())
		})

		if s.message != "" {
			ui.Text(c, s.message)
		}
		ui.Text(c, locales.ChangesNextCycle()).FontSize(12)

		ui.Spacer(c)
		ui.Row(c).Gap(12).Children(func() {
			if ui.PrimaryButton(c, locales.Save()).Clicked() {
				s.save()
			}
			if ui.Button(c, locales.Cancel()).Clicked() {
				s.app.hideSettings()
			}
		})
	})
}

// save 校验并保存表单。失败时把可理解的错误留在窗口里，不静默关闭。
func (s *settingsState) save() {
	work, err := parseMinutes(s.work)
	if err != nil {
		s.message = locales.InvalidMinutes()
		return
	}
	rest, err := parseMinutes(s.rest)
	if err != nil {
		s.message = locales.InvalidMinutes()
		return
	}

	cfg := s.app.currentConfig()
	cfg.WorkMinutes = work
	cfg.BreakMinutes = rest
	if err := SaveConfig(&cfg); err != nil {
		log.Printf("保存设置失败: %v", err)
		s.message = locales.SaveFailed()
		return
	}
	s.app.updateConfig(cfg)

	// 自启和语言由 MyGo 持久化到各平台的用户数据位置，不重复写 config.json。
	if err := mygo.App.SetOpenAtLogin(s.openAtLogin); err != nil {
		log.Printf("设置开机自启失败: %v", err)
		s.message = locales.SaveFailed()
		return
	}
	mygo.App.SetLocale(languageTags[s.language])

	s.message = ""
	s.app.hideSettings()
}

// openSettings 在主线程显示设置窗口，重复点击只复用同一个窗口。
func (a *app) openSettings() {
	if a.settingsWin == nil {
		s := newSettingsState(a)
		a.settings = s
		a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
			Title:   locales.Settings(),
			Width:   460,
			Height:  400,
			Content: ui.View(s.view),
		})
		// 关闭后丢弃状态，下次打开重新读取最新值。
		a.settingsWin.OnClosed(func() {
			a.settingsWin = nil
			a.settings = nil
		})
		return
	}

	*a.settings = *newSettingsState(a)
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
