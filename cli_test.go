package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigSetAndPrint(t *testing.T) {
	dir := withTempConfigDir(t)

	// 每项设置都经 CLI 写入，再读回验证，确保覆盖 GUI 的全部设置项。
	cases := [][]string{
		{"set", "workMinutes", "30"},
		{"set", "breakMinutes", "7"},
		{"set", "endBreakKey", "esc"},
		{"set", "openAtLogin", "true"},
		{"set", "language", "en"},
	}
	for _, args := range cases {
		if code := runConfigCLI(args); code != 0 {
			t.Fatalf("config %v = %d, want 0", args, code)
		}
	}

	cfg := LoadConfig()
	if cfg.WorkMinutes != 30 || cfg.BreakMinutes != 7 || cfg.EndBreakKey != endBreakEsc {
		t.Errorf("config.json = %+v", cfg)
	}
	if !readOpenAtLogin() {
		t.Error("openAtLogin not written to autostart entry")
	}
	if got := readLocale(); got != localeEnglish {
		t.Errorf("locale = %q, want %q", got, localeEnglish)
	}

	// 自启入口路径与格式应与 MyGo 一致。
	entry := filepath.Join(dir, "autostart", appIdentifier+".desktop")
	data, err := os.ReadFile(entry)
	if err != nil {
		t.Fatalf("autostart entry missing: %v", err)
	}
	for _, want := range []string{"Type=Application", "Name=" + appName, mygoLoginArg, "X-GNOME-Autostart-enabled=true"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("autostart entry missing %q: %s", want, data)
		}
	}
	localeEntry := filepath.Join(dir, appName, "locale")
	if data, err := os.ReadFile(localeEntry); err != nil || strings.TrimSpace(string(data)) != "en" {
		t.Errorf("locale file = %q, err=%v", data, err)
	}

	// 关闭自启、恢复跟随系统语言。
	if code := runConfigCLI([]string{"set", "openAtLogin", "false"}); code != 0 {
		t.Fatalf("disable openAtLogin = %d", code)
	}
	if readOpenAtLogin() {
		t.Error("openAtLogin still enabled after disabling")
	}
	if code := runConfigCLI([]string{"set", "language", "system"}); code != 0 {
		t.Fatalf("reset language = %d", code)
	}
	if got := readLocale(); got != "" {
		t.Errorf("locale after system = %q, want empty", got)
	}
}

func TestConfigInvalidArgs(t *testing.T) {
	withTempConfigDir(t)
	cases := [][]string{
		{"set", "unknown", "1"},
		{"set", "workMinutes", "0"},
		{"set", "workMinutes", "1441"},
		{"set", "endBreakKey", "bogus"},
		{"set", "openAtLogin", "maybe"},
		{"set", "language", "fr"},
		{"set", "workMinutes"},
		{"bogus"},
	}
	for _, args := range cases {
		if code := runConfigCLI(args); code != 2 {
			t.Errorf("config %v = %d, want 2", args, code)
		}
	}
}

func TestRunCLIRouting(t *testing.T) {
	withTempConfigDir(t)
	cases := []struct {
		args    []string
		handled bool
		code    int
	}{
		{nil, false, 0},
		{[]string{"-d"}, false, 0},
		{[]string{"--daemon", "--fg"}, false, 0},
		{[]string{"--help"}, true, 0},
		{[]string{"unknown"}, true, 2},
		{[]string{"config", "show"}, true, 0},
		{[]string{"stats", "today"}, true, 0},
		{[]string{"stats", "days"}, true, 0},
		{[]string{"stats", "bogus"}, true, 2},
	}
	for _, tc := range cases {
		handled, code := runCLI(tc.args)
		if handled != tc.handled || code != tc.code {
			t.Errorf("runCLI(%v) = (%t, %d), want (%t, %d)",
				tc.args, handled, code, tc.handled, tc.code)
		}
	}
}

func TestLanguageTagFromValue(t *testing.T) {
	cases := map[string]string{
		"system":  localeSystem,
		"en":      localeEnglish,
		"zh-Hans": localeChinese,
	}
	for in, want := range cases {
		got, ok := languageTagFromValue(in)
		if !ok || got != want {
			t.Errorf("languageTagFromValue(%q) = (%q, %t), want (%q, true)", in, got, ok, want)
		}
	}
	if _, ok := languageTagFromValue("de"); ok {
		t.Error("unsupported language accepted")
	}
}
