package main

import (
	"fmt"
	"strings"
)

// ANSI颜色码 - 禁用以兼容所有终端
const (
	colorReset  = ""
	colorRed    = ""
	colorGreen  = ""
	colorYellow = ""
	colorBlue   = ""
	colorPurple = ""
	colorCyan   = ""
	colorGray   = ""
	colorBold   = ""
)

// printBanner 打印启动横幅
func printBanner() {
	banner := `
========================================
        AI Shell Assistant
   Natural Language -> Shell Commands
========================================
`
	fmt.Println(colorCyan + banner + colorReset)
}

// printCachedCommand 显示缓存命令
func printCachedCommand(cmd string) {
	fmt.Println(colorGreen + "[CACHE] Found in cache:" + colorReset)
	fmt.Printf("%s%s%s\n\n", colorGreen, cmd, colorReset)
}

// printRetrying 显示重试提示
func printRetrying(attempt, maxRetries int) {
	fmt.Printf("\n%s[RETRY] Attempt %d/%d...%s\n\n", colorYellow, attempt, maxRetries, colorReset)
}

// printHistory 表格显示历史记录
func printHistory(entries []HistoryEntry) {
	if len(entries) == 0 {
		fmt.Println(colorYellow + "No history found." + colorReset)
		return
	}

	fmt.Println(colorCyan + colorBold + "\n[HISTORY] Command History" + colorReset)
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
		if entry.ExitCode == 0 {
			status = colorGreen + "[OK] Success" + colorReset
		} else {
			status = colorRed + "[FAIL] Failed" + colorReset
		}

		fmt.Printf("%-4d %-25s %-40s %-20s %-20s\n",
			i+1, timeStr, cmd, status, input)

		// 如果有错误信息，显示在下一行
		if entry.ErrorMessage != "" {
			errMsg := entry.ErrorMessage
			if len(errMsg) > 90 {
				errMsg = errMsg[:87] + "..."
			}
			fmt.Printf("     %s└─ Error: %s%s\n", colorRed, errMsg, colorReset)
		}
	}

	fmt.Println(strings.Repeat("─", 100))
	fmt.Printf("\nTotal: %d commands\n\n", len(entries))
}

// printCacheStats 显示缓存统计
func printCacheStats(totalCommands, totalUses int) {
	fmt.Println(colorCyan + colorBold + "\n[STATS] Cache Statistics" + colorReset)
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
	fmt.Printf("%s[...] %s...%s\n", colorCyan, message, colorReset)
}

// printSuccess 显示成功消息
func printSuccess(message string) {
	fmt.Printf("%s[OK] %s%s\n", colorGreen, message, colorReset)
}

// printError 显示错误消息
func printError(message string) {
	fmt.Printf("%s[ERROR] %s%s\n", colorRed, message, colorReset)
}

// printWarning 显示警告消息
func printWarning(message string) {
	fmt.Printf("%s[WARN] %s%s\n", colorYellow, message, colorReset)
}

// printInfo 显示信息消息
func printInfo(message string) {
	fmt.Printf("%s[INFO] %s%s\n", colorBlue, message, colorReset)
}

// printHelp 显示帮助信息
func printHelp() {
	help := `
Usage:
  ai <natural language request>     Execute a command from natural language
  ai history                         Show command history
  ai history --clear                 Clear command history
  ai cache --stats                   Show cache statistics
  ai cache --clear                   Clear command cache
  ai --help                          Show this help message

Examples:
  ai list files in current directory
  ai show system memory usage
  ai create a directory named test
  ai find files larger than 100MB

Features:
  [CACHE] Smart caching - Frequently used commands are cached locally
  [RETRY] Auto-retry - Failed commands are automatically corrected
  [HISTORY] History tracking - All commands are logged for review
  [UI] Beautiful output - Colorful and easy-to-read interface
`
	fmt.Println(colorCyan + help + colorReset)
}
