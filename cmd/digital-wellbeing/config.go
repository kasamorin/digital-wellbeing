// Package main implements a pomodoro-style break reminder for Linux desktops.
//
// The app keeps no window during work periods. When a work period ends, a
// fullscreen overlay shows a countdown and lets the user skip the break.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// 配置项取值范围。上限 1440（24h）同时防止 workMinutes*60 溢出。
const (
	defaultWorkMinutes  = 25
	defaultBreakMinutes = 5
	minMinutes          = 1
	maxMinutes          = 1440
)

// 结束休息界面的快捷键取值。默认是 Ctrl+Q，避免全屏休息被误触的 Esc 绕过。
const (
	endBreakCtrlQ      = "ctrl+q"
	endBreakEsc        = "esc"
	endBreakButtonOnly = "button"
	defaultEndBreakKey = endBreakCtrlQ
)

// Config holds the work, break and end-break-shortcut settings.
type Config struct {
	WorkMinutes  int    `json:"workMinutes"`
	BreakMinutes int    `json:"breakMinutes"`
	EndBreakKey  string `json:"endBreakKey"`
}

// normalizeEndBreakKey 把非法或缺失的快捷键值回退到默认值。
func normalizeEndBreakKey(v string) string {
	switch v {
	case endBreakCtrlQ, endBreakEsc, endBreakButtonOnly:
		return v
	default:
		return defaultEndBreakKey
	}
}

// configPath returns ~/.config/digital-wellbeing/config.json via XDG.
// os.UserConfigDir honours $XDG_CONFIG_HOME, so every user gets a path
// inside their own config directory.
func configPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "digital-wellbeing", "config.json"), nil
}

// clampMinutes returns fallback when v is outside [minMinutes, maxMinutes].
// A zero or negative value would make the state machine spin in a busy loop,
// so out-of-range values are replaced with the default instead of capped.
func clampMinutes(v, fallback int) int {
	if v < minMinutes || v > maxMinutes {
		log.Printf("配置值 %d 超出范围 [%d, %d]，使用默认值 %d",
			v, minMinutes, maxMinutes, fallback)
		return fallback
	}
	return v
}

// LoadConfig reads the config file, creating it with defaults when missing.
// An unreadable or malformed file falls back to defaults rather than failing
// startup: a broken config should never leave the user without reminders.
func LoadConfig() *Config {
	cfg := &Config{
		WorkMinutes:  defaultWorkMinutes,
		BreakMinutes: defaultBreakMinutes,
		EndBreakKey:  defaultEndBreakKey,
	}

	path, err := configPath()
	if err != nil {
		log.Printf("无法定位配置目录: %v，使用默认值", err)
		return cfg
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if err := writeDefaultConfig(path); err != nil {
			log.Printf("无法写入默认配置: %v", err)
		}
		return cfg
	}
	if err != nil {
		log.Printf("无法读取配置 %s: %v，使用默认值", path, err)
		return cfg
	}

	// 只解析已知字段；未知字段被忽略，便于以后增加配置项而不破坏老文件。
	var raw struct {
		WorkMinutes  *int    `json:"workMinutes"`
		BreakMinutes *int    `json:"breakMinutes"`
		EndBreakKey  *string `json:"endBreakKey"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		log.Printf("配置 %s 解析失败: %v，使用默认值", path, err)
		return cfg
	}
	if raw.WorkMinutes != nil {
		cfg.WorkMinutes = clampMinutes(*raw.WorkMinutes, defaultWorkMinutes)
	}
	if raw.BreakMinutes != nil {
		cfg.BreakMinutes = clampMinutes(*raw.BreakMinutes, defaultBreakMinutes)
	}
	if raw.EndBreakKey != nil {
		cfg.EndBreakKey = normalizeEndBreakKey(*raw.EndBreakKey)
	}
	return cfg
}

// writeDefaultConfig persists the default config with parents created.
func writeDefaultConfig(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建配置目录: %w", err)
	}
	data, err := json.MarshalIndent(&Config{
		WorkMinutes:  defaultWorkMinutes,
		BreakMinutes: defaultBreakMinutes,
		EndBreakKey:  defaultEndBreakKey,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// SaveConfig writes cfg to the config file, creating parents if needed.
func SaveConfig(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("nil config")
	}
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
