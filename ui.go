package main

import (
	"fmt"
	"os"
	"strings"
)

// 全局变量：是否启用美观输出
var beautyMode = false

// 检查是否启用美观输出（通过命令行参数）
func initBeautyMode() {
	for _, arg := range os.Args {
		if arg == "-beauty" || arg == "-b" || arg == "--beauty" {
			beautyMode = true
			break
		}
	}
}

// ANSI 颜色码
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
)

// emoji 定义（仅在美观模式下显示）
const (
	emojiStar       = "🚀"
	emojiCache      = "💾"
	emojiRetry      = "🔄"
	emojiHistory    = "📜"
	emojiSuccess    = "✅"
	emojiError      = "❌"
	emojiWarning    = "⚠️"
	emojiInfo       = "ℹ️"
	emojiProgress   = "⏳"
	emojiCheck      = "✓"
	emojiCross      = "✗"
	emojiFire       = "🔥"
	emojiLightning  = "⚡"
)

// printBanner 打印启动横幅
func printBanner() {
	if !beautyMode {
		banner := `
========================================
        AI Shell Assistant
   Natural Language -> Shell Commands
========================================
`
		fmt.Println(banner)
		return
	}

	banner := `
╔════════════════════════════════════════╗
║   ` + emojiStar + ` AI Shell Assistant           ║
║   Natural Language → Shell Commands    ║
╚════════════════════════════════════════╝
`
	fmt.Println(colorCyan + colorBold + banner + colorReset)
}

// printCachedCommand 显示缓存命令
func printCachedCommand(cmd string) {
	prefix := "[CACHE]"
	emoji := ""
	if beautyMode {
		prefix = emojiCache + " CACHE"
		emoji = emojiCache + " "
	}
	fmt.Println(colorGreen + prefix + " Found in cache:" + colorReset)
	fmt.Printf("%s%s%s%s\n\n", colorGreen, emoji, cmd, colorReset)
}

// printRetrying 显示重试提示
func printRetrying(attempt, maxRetries int) {
	prefix := "[RETRY]"
	if beautyMode {
		prefix = emojiRetry + " RETRY"
	}
	fmt.Printf("\n%s%s Attempt %d/%d...%s\n\n", colorYellow, prefix, attempt, maxRetries, colorReset)
}

// printHistory 表格显示历史记录
func printHistory(entries []HistoryEntry) {
	if len(entries) == 0 {
		msg := "No history found."
		if beautyMode {
			msg = emojiHistory + " No history found."
		}
		fmt.Println(colorYellow + msg + colorReset)
		return
	}

	title := "[HISTORY] Command History"
	if beautyMode {
		title = emojiHistory + " HISTORY Command History"
	}
	fmt.Println(colorCyan + colorBold + "\n" + title + colorReset)
	fmt.Println(strings.Repeat("─", 100))

	// 表头
	fmt.Printf("%-4s %-25s %-40s %-10s %-20s\n",
		"#", "Time", "Command", "Status", "Input")
	fmt.Println(strings.Repeat("─", 100))

	// 数据行
	for i, entry := range entries {
		// 格式化时间
		timeStr := entry.ExecutedAt.Format("2006-01-02 15:04:05")

		// 截断过长的字符串
		cmd := entry.Command
		if len(cmd) > 38 {
			cmd = cmd[:35] + "..."
		}

		input := entry.UserInput
		if len(input) > 18 {
			input = input[:15] + "..."
		}

		// 状态颜色
		status := ""
		if beautyMode {
			if entry.ExitCode == 0 {
				status = colorGreen + emojiCheck + " Success" + colorReset
			} else {
				status = colorRed + emojiCross + " Failed" + colorReset
			}
		} else {
			if entry.ExitCode == 0 {
				status = colorGreen + "[OK] Success" + colorReset
			} else {
				status = colorRed + "[FAIL] Failed" + colorReset
			}
		}

		fmt.Printf("%-4d %-25s %-40s %-20s %-20s\n",
			i+1, timeStr, cmd, status, input)

		// 如果有错误信息，显示在下一行
		if entry.ErrorMessage != "" {
			errMsg := entry.ErrorMessage
			if len(errMsg) > 90 {
				errMsg = errMsg[:87] + "..."
			}
			errPrefix := "└─ Error:"
			if beautyMode {
				errPrefix = "   " + emojiError + " Error:"
			}
			fmt.Printf("     %s %s%s\n", colorRed, errPrefix, errMsg)
		}
	}

	fmt.Println(strings.Repeat("─", 100))
	totalMsg := fmt.Sprintf("Total: %d commands", len(entries))
	if beautyMode {
		totalMsg = fmt.Sprintf("%s Total: %d commands", emojiFire, len(entries))
	}
	fmt.Printf("\n%s\n\n", totalMsg)
}

// printCacheStats 显示缓存统计
func printCacheStats(totalCommands, totalUses int) {
	title := "[STATS] Cache Statistics"
	if beautyMode {
		title = emojiFire + " STATS Cache Statistics"
	}
	fmt.Println(colorCyan + colorBold + "\n" + title + colorReset)
	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("Total cached commands: %s%d%s\n", colorGreen, totalCommands, colorReset)
	fmt.Printf("Total cache hits:      %s%d%s\n", colorGreen, totalUses, colorReset)
	if totalCommands > 0 {
		avgUses := float64(totalUses) / float64(totalCommands)
		fmt.Printf("Average uses per cmd:  %s%.2f%s\n", colorGreen, avgUses, colorReset)
	}
	fmt.Println(strings.Repeat("-", 40) + "\n")
}

// printProgress 显示进度提示
func printProgress(message string) {
	prefix := "[...]"
	if beautyMode {
		prefix = emojiProgress
	}
	fmt.Printf("%s%s %s...%s\n", colorCyan, prefix, message, colorReset)
}

// printSuccess 显示成功消息
func printSuccess(message string) {
	prefix := "[OK]"
	if beautyMode {
		prefix = emojiSuccess
	}
	fmt.Printf("%s%s %s%s\n", colorGreen, prefix, message, colorReset)
}

// printError 显示错误消息
func printError(message string) {
	prefix := "[ERROR]"
	if beautyMode {
		prefix = emojiError + " ERROR"
	}
	fmt.Printf("%s%s %s%s\n", colorRed, prefix, message, colorReset)
}

// printWarning 显示警告消息
func printWarning(message string) {
	prefix := "[WARN]"
	if beautyMode {
		prefix = emojiWarning + " WARN"
	}
	fmt.Printf("%s%s %s%s\n", colorYellow, prefix, message, colorReset)
}

// printInfo 显示信息消息
func printInfo(message string) {
	prefix := "[INFO]"
	if beautyMode {
		prefix = emojiInfo + " INFO"
	}
	fmt.Printf("%s%s %s%s\n", colorBlue, prefix, message, colorReset)
}

// printHelp 显示帮助信息
func printHelp() {
	if !beautyMode {
		help := `
Usage:
  ai <natural language request>     Execute a command from natural language
  ai history                         Show command history
  ai history --clear                 Clear command history
  ai cache --stats                   Show cache statistics
  ai cache --clear                   Clear command cache
  ai config show                     Show current configuration
  ai config set <key> <value>        Set a config value
  ai conversation --show             Show recent conversations
  ai conversation --clear            Clear conversation context
  ai --help                          Show this help message
  ai -beauty, -b                     Enable beautiful output mode

Examples:
  ai list files in current directory
  ai show system memory usage
  ai create a directory named test
  ai find files larger than 100MB

Features:
  [CACHE] Smart caching - Frequently used commands are cached locally
  [RETRY] Auto-retry - Failed commands are automatically corrected
  [HISTORY] History tracking - All commands are logged for review
  [UI] Beautiful output - Colorful and easy-to-read interface (use -beauty to enable)
  [CONFIG] Configuration management - Manage API key, model, and settings
  [CONTEXT] Conversation context - Multi-turn dialogue with context memory
`
		fmt.Println(help)
		return
	}

	help := `
╔══════════════════════════════════════════════════════════════╗
║` + emojiStar + ` AI Shell Assistant - Help                              ║
╠══════════════════════════════════════════════════════════════╣
║  Usage:                                                      ║
║    ai <natural language request>  Execute command            ║
║    ai history                        Show command history    ║
║    ai history --clear                Clear history           ║
║    ai cache --stats                  Show cache stats        ║
║    ai cache --clear                  Clear cache             ║
║    ai config show                    Show configuration      ║
║    ai config set <key> <value>     Set config value          ║
║    ai conversation --show          Show conversations        ║
║    ai conversation --clear         Clear conversation ctx    ║
║    ai --help                         Show this help          ║
║    ai -beauty, -b                    Enable beautiful mode   ║
╠══════════════════════════════════════════════════════════════╣
║  Examples:                                                   ║
║    ` + emojiLightning + ` ai list files in current directory                   ║
║    ` + emojiLightning + ` ai show system memory usage                          ║
║    ` + emojiLightning + ` ai create a directory named test                     ║
║    ` + emojiLightning + ` ai find files larger than 100MB                      ║
╠══════════════════════════════════════════════════════════════╣
║  Features:                                                   ║
║    ` + emojiCache + ` Smart caching    - Commands cached locally           ║
║    ` + emojiRetry + ` Auto-retry       - Failed commands corrected         ║
║    ` + emojiHistory + ` History tracking - All commands logged               ║
║    ` + emojiStar + ` Beautiful output  - Colorful interface (-beauty)      ║
║    ` + emojiStar + ` Config management - API key, model, settings          ║
║    ` + emojiStar + ` Context memory    - Multi-turn conversation           ║
╚══════════════════════════════════════════════════════════════╝
`
	fmt.Println(colorCyan + help + colorReset)
}
