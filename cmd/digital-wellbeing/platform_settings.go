// 平台级设置（开机自启、语言）的底层文件读写。
//
// MyGo 把这两项持久化到 XDG 文件，但其 SetOpenAtLogin / SetLocale API
// 需要主线程事件循环；CLI 在 MyGo 启动前运行，无法调用它们。这里直接读写
// 同一份文件，格式对齐 MyGo v1.0.0-beta.16，保证 CLI 与 GUI 完全同源：
//   - 自启：$XDG_CONFIG_HOME/autostart/<identifier>.desktop
//   - 语言：$XDG_CONFIG_HOME/<name>/locale
package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// 与 mygo.json 的 identifier / name 保持一致；MyGo 用它们推导下面的路径。
const (
	appIdentifier = "dev.kasamorin.digital-wellbeing"
	appName       = "Digital Wellbeing"
	mygoLoginArg  = "--mygo-opened-at-login"
)

// xdgConfigHome 返回用户配置根目录，遵循 XDG_CONFIG_HOME。
// os.UserConfigDir 在 Linux 上正是这个语义，与 MyGo 一致。
func xdgConfigHome() (string, error) {
	return os.UserConfigDir()
}

// autostartPath 返回 XDG autostart 桌面入口路径。
// identifier 只含 "." 和 "-"，MyGo 的 desktopName 映射后保持不变。
func autostartPath() (string, error) {
	base, err := xdgConfigHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "autostart", appIdentifier+".desktop"), nil
}

// readOpenAtLogin 报告自启入口是否存在且未被桌面环境禁用。
// 与 MyGo internal/linux/login.go 的 OpenAtLogin 判定一致。
func readOpenAtLogin() bool {
	path, err := autostartPath()
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		switch strings.TrimSpace(line) {
		case "Hidden=true", "X-GNOME-Autostart-enabled=false":
			return false
		}
	}
	return true
}

// writeOpenAtLogin 写入或删除 XDG autostart 入口。
// 格式与 MyGo SetOpenAtLogin 一致，GUI 与 CLI 可互相读写。
func writeOpenAtLogin(open bool) error {
	path, err := autostartPath()
	if err != nil {
		return err
	}
	if !open {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	entry := "[Desktop Entry]\nType=Application\nName=" + appName +
		"\nExec=" + desktopExecArg(exe) + " " + mygoLoginArg +
		"\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
	return os.WriteFile(path, []byte(entry), 0o644)
}

// desktopExecArg 按桌面入口规范给 Exec 参数加引号并转义特殊字符，
// 与 MyGo internal/linux/deeplink.go 的 execArg 保持一致。
func desktopExecArg(arg string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range arg {
		switch r {
		case '"', '`', '$':
			b.WriteString(`\\`)
			b.WriteRune(r)
		case '\\':
			b.WriteString(`\\\\`)
		case '%':
			b.WriteString("%%")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// localeFilePath 返回 MyGo 保存所选语言的文件路径。
// MyGo 的 PathUserData 默认是 os.UserConfigDir()/<name>，文件名为 "locale"。
func localeFilePath() (string, error) {
	base, err := xdgConfigHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appName, "locale"), nil
}

// readLocale 返回已保存的语言标签；空串表示跟随系统。
func readLocale() string {
	path, err := localeFilePath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// writeLocale 保存语言标签；空串表示跟随系统，对应删除文件。
// 与 MyGo saveLocale / writeLocaleFile 的格式一致。
func writeLocale(tag string) error {
	path, err := localeFilePath()
	if err != nil {
		return err
	}
	if tag == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(tag+"\n"), 0o644)
}
