package main

import (
	"os"
	"path/filepath"
	"testing"
)

// 用临时目录隔离 XDG_CONFIG_HOME，避免测试污染用户真实配置。
func withTempConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	return dir
}

func TestClampMinutes(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"正常值", 25, 25},
		{"下界", 1, 1},
		{"上界", 1440, 1440},
		{"零值回退", 0, defaultWorkMinutes},
		{"负值回退", -5, defaultWorkMinutes},
		{"超大值回退", 1441, defaultWorkMinutes},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := clampMinutes(tc.in, defaultWorkMinutes); got != tc.want {
				t.Errorf("clampMinutes(%d) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestLoadConfigCreatesDefault(t *testing.T) {
	dir := withTempConfigDir(t)
	cfg := LoadConfig()
	if cfg.WorkMinutes != defaultWorkMinutes || cfg.BreakMinutes != defaultBreakMinutes ||
		cfg.EndBreakKey != defaultEndBreakKey {
		t.Fatalf("default config = %+v", cfg)
	}
	path := filepath.Join(dir, "digital-wellbeing", "config.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("default config not written: %v", err)
	}
}

func TestNormalizeEndBreakKey(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{endBreakCtrlQ, endBreakCtrlQ},
		{endBreakEsc, endBreakEsc},
		{endBreakButtonOnly, endBreakButtonOnly},
		{"", defaultEndBreakKey},
		{"unknown", defaultEndBreakKey},
	}
	for _, tc := range cases {
		if got := normalizeEndBreakKey(tc.in); got != tc.want {
			t.Errorf("normalizeEndBreakKey(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLoadConfigNormalizesEndBreakKey(t *testing.T) {
	withTempConfigDir(t)
	dir, _ := os.UserConfigDir()
	path := filepath.Join(dir, "digital-wellbeing", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	// 老配置文件没有 endBreakKey：缺失应回退到默认；非法值也应回退。
	if err := os.WriteFile(path, []byte(`{"workMinutes":20,"breakMinutes":5}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LoadConfig().EndBreakKey; got != defaultEndBreakKey {
		t.Errorf("missing endBreakKey = %q, want %q", got, defaultEndBreakKey)
	}
	if err := os.WriteFile(path, []byte(`{"endBreakKey":"bogus"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LoadConfig().EndBreakKey; got != defaultEndBreakKey {
		t.Errorf("invalid endBreakKey = %q, want %q", got, defaultEndBreakKey)
	}
}

func TestLoadConfigClampsValues(t *testing.T) {
	dir := withTempConfigDir(t)
	path := filepath.Join(dir, "digital-wellbeing", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	// workMinutes=0 会触发忙循环，必须回退；breakMinutes=10 应保留。
	if err := os.WriteFile(path, []byte(`{"workMinutes":0,"breakMinutes":10}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := LoadConfig()
	if cfg.WorkMinutes != defaultWorkMinutes {
		t.Errorf("workMinutes = %d, want %d", cfg.WorkMinutes, defaultWorkMinutes)
	}
	if cfg.BreakMinutes != 10 {
		t.Errorf("breakMinutes = %d, want 10", cfg.BreakMinutes)
	}
}

func TestLoadConfigMalformedJSON(t *testing.T) {
	withTempConfigDir(t)
	dir, _ := os.UserConfigDir()
	path := filepath.Join(dir, "digital-wellbeing", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := LoadConfig()
	if cfg.WorkMinutes != defaultWorkMinutes || cfg.BreakMinutes != defaultBreakMinutes {
		t.Fatalf("malformed config did not fall back: %+v", cfg)
	}
}

func TestSaveAndReload(t *testing.T) {
	withTempConfigDir(t)
	want := &Config{WorkMinutes: 30, BreakMinutes: 7, EndBreakKey: endBreakEsc}
	if err := SaveConfig(want); err != nil {
		t.Fatal(err)
	}
	got := LoadConfig()
	if *got != *want {
		t.Errorf("reloaded config = %+v, want %+v", got, want)
	}
}
