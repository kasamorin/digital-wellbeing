// 命令行入口：在 MyGo 应用启动前处理只读统计与设置子命令。
//
// 按项目规则，CLI 能力必须覆盖 GUI：设置窗口的五项（工作/休息分钟、
// 结束休息快捷键、开机自启、语言）都能通过 `config` 读写，统计窗口的
// 14 天明细通过 `stats days` 输出。设置命令直接操作与 GUI 相同的文件，
// 不依赖 MyGo 事件循环，因此对正在运行的实例在下次启动/下个周期生效。
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/kasamorin/digital-wellbeing/locales"
)

// runCLI 处理所有 CLI 参数；handled 为 false 表示应正常启动 GUI。
// 退出码约定：0 成功，1 读写失败，2 参数错误。
func runCLI(args []string) (handled bool, code int) {
	msgs := locales.In(cliLocale())
	if len(args) == 0 {
		return false, 0
	}
	switch args[0] {
	case "-h", "--help":
		fmt.Println(msgs.CliHelp())
		return true, 0
	case "stats":
		return true, runStatsCLI(args[1:])
	case "config":
		return true, runConfigCLI(args[1:])
	}
	// -d/--daemon 与 -f/--fg 是废弃的兼容参数，交给 GUI 启动。
	for _, arg := range args {
		switch arg {
		case "-d", "--daemon", "-f", "--fg":
		default:
			fmt.Fprintln(os.Stderr, msgs.CliHelp())
			return true, 2
		}
	}
	return false, 0
}

// runConfigCLI 实现 `config [show|set <键> <值>]`。
func runConfigCLI(args []string) int {
	msgs := locales.In(cliLocale())
	if len(args) == 0 {
		printConfig()
		return 0
	}
	switch args[0] {
	case "show":
		if len(args) > 1 {
			fmt.Fprintln(os.Stderr, msgs.ConfigUsage())
			return 2
		}
		printConfig()
		return 0
	case "set":
		if len(args) != 3 {
			fmt.Fprintln(os.Stderr, msgs.ConfigUsage())
			return 2
		}
		return setConfigValue(args[1], args[2])
	case "-h", "--help":
		fmt.Println(msgs.ConfigUsage())
		return 0
	default:
		fmt.Fprintln(os.Stderr, msgs.ConfigUsage())
		return 2
	}
}

// printConfig 以稳定的 key=value 形式打印全部设置，方便人读与脚本解析。
// 字段名与 config.json 一致；语言用 system 表示空标签（跟随系统）。
func printConfig() {
	cfg := LoadConfig()
	lang := readLocale()
	if lang == "" {
		lang = "system"
	}
	fmt.Printf("workMinutes=%d\n", cfg.WorkMinutes)
	fmt.Printf("breakMinutes=%d\n", cfg.BreakMinutes)
	fmt.Printf("endBreakKey=%s\n", cfg.EndBreakKey)
	fmt.Printf("openAtLogin=%t\n", readOpenAtLogin())
	fmt.Printf("language=%s\n", lang)
}

// setConfigValue 校验并保存单项设置；错误只返回退出码并打印到 stderr。
func setConfigValue(key, value string) int {
	msgs := locales.In(cliLocale())
	cfg := LoadConfig()
	switch key {
	case "workMinutes", "breakMinutes":
		minutes, err := parseMinutes(value)
		if err != nil {
			fmt.Fprintln(os.Stderr, msgs.InvalidMinutes())
			return 2
		}
		if key == "workMinutes" {
			cfg.WorkMinutes = minutes
		} else {
			cfg.BreakMinutes = minutes
		}
		if err := SaveConfig(cfg); err != nil {
			fmt.Fprintln(os.Stderr, msgs.SaveFailed())
			return 1
		}
	case "endBreakKey":
		v := strings.TrimSpace(value)
		if v != endBreakCtrlQ && v != endBreakEsc && v != endBreakButtonOnly {
			fmt.Fprintln(os.Stderr, msgs.InvalidConfigValue())
			return 2
		}
		cfg.EndBreakKey = v
		if err := SaveConfig(cfg); err != nil {
			fmt.Fprintln(os.Stderr, msgs.SaveFailed())
			return 1
		}
	case "openAtLogin":
		open, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			fmt.Fprintln(os.Stderr, msgs.InvalidConfigValue())
			return 2
		}
		if err := writeOpenAtLogin(open); err != nil {
			fmt.Fprintln(os.Stderr, msgs.SaveFailed())
			return 1
		}
	case "language":
		tag, ok := languageTagFromValue(strings.TrimSpace(value))
		if !ok {
			fmt.Fprintln(os.Stderr, msgs.InvalidConfigValue())
			return 2
		}
		if err := writeLocale(tag); err != nil {
			fmt.Fprintln(os.Stderr, msgs.SaveFailed())
			return 1
		}
	default:
		fmt.Fprintln(os.Stderr, msgs.InvalidConfigKey())
		return 2
	}
	return 0
}

// languageTagFromValue 把 CLI 的 language 值映射到 MyGo 语言标签。
func languageTagFromValue(value string) (string, bool) {
	switch value {
	case "system":
		return localeSystem, true
	case "en":
		return localeEnglish, true
	case "zh-Hans":
		return localeChinese, true
	default:
		return "", false
	}
}
