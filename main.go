package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func main() {
	// 初始化美观模式（检查命令行参数）
	initBeautyMode()

	// 解析命令行参数
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	// 过滤掉美观模式参数，获取实际命令
	args := filterBeautyArgs(os.Args[1:])

	if len(args) == 0 {
		printHelp()
		os.Exit(1)
	}

	// 处理子命令
	command := args[0]
	switch command {
	case "history":
		handleHistoryWithArgs(args)
		return
	case "cache":
		handleCacheWithArgs(args)
		return
	case "config":
		handleConfig(args)
		return
	case "conversation":
		handleConversation(args)
		return
	case "--help", "-h":
		printHelp()
		return
	}

	// 正常命令执行流程
	userInput := strings.Join(args, " ")
	executeCommandFlow(userInput)
}

// filterBeautyArgs 过滤掉美观模式参数，返回实际参数
func filterBeautyArgs(args []string) []string {
	var filtered []string
	for _, arg := range args {
		if arg != "-beauty" && arg != "-b" && arg != "--beauty" {
			filtered = append(filtered, arg)
		}
	}
	return filtered
}

// executeCommandFlow 执行命令生成流程
func executeCommandFlow(userInput string) {
	// 初始化存储
	storage, err := NewStorage()
	if err != nil {
		printError(fmt.Sprintf("Failed to initialize storage: %v", err))
		os.Exit(1)
	}

	// 打印横幅
	printBanner()

	// 环境检测
	osType := detectOS()
	shell := detectShell()
	printInfo(fmt.Sprintf("Environment: OS=%s, Shell=%s", osType, shell))

	// 检查缓存
	if cachedCmd, found := storage.SearchCache(userInput); found {
		printCachedCommand(cachedCmd)
		if confirmExecution() {
			printProgress("Executing cached command")
			exitCode, errMsg, err := executeWithRetry(userInput, cachedCmd, shell, 1)
			storage.SaveToHistory(userInput, cachedCmd, exitCode, errMsg)
			if err != nil {
				printError(fmt.Sprintf("Execution failed: %v", err))
				os.Exit(1)
			}
			printSuccess("Command executed successfully")
			return
		}
		fmt.Println("Cancelled. Generating new command...")
	}

	// 调用 LLM 生成命令
	printProgress("Calling LLM API")

	// 获取最近 5 轮对话作为上下文
	contextConversations, _ := storage.GetRecentConversations(5)
	var contextMessages []Message
	for _, conv := range contextConversations {
		contextMessages = append(contextMessages,
			Message{Role: "user", Content: conv.UserInput},
			Message{Role: "assistant", Content: conv.GeneratedCmd},
		)
	}

	messages := buildPrompt(osType, shell, userInput, contextMessages)
	generatedCmd, err := callLLM(messages)
	if err != nil {
		printError(fmt.Sprintf("LLM API error: %v", err))
		os.Exit(1)
	}
	generatedCmd = cleanCommand(generatedCmd)

	// 显示命令并确认
	fmt.Println("\n" + colorCyan + "Generated command:" + colorReset)
	displayCommand(generatedCmd)

	// 确认执行（支持编辑）
	finalCmd, confirmed := ConfirmAndEdit(generatedCmd)
	if !confirmed {
		fmt.Println("Cancelled")
		os.Exit(0)
	}

	// 执行命令（带重试）
	printProgress("Executing command")
	exitCode, errMsg, err := executeWithRetry(userInput, finalCmd, shell, 3)

	// 保存结果
	if err == nil && exitCode == 0 {
		storage.SaveToCache(userInput, finalCmd, true)
		printSuccess("Command executed successfully")
	} else {
		storage.SaveToCache(userInput, finalCmd, false)
		printError("Command execution failed")
	}

	storage.SaveToHistory(userInput, finalCmd, exitCode, errMsg)
	storage.SaveConversation(userInput, finalCmd, err == nil && exitCode == 0)

	if err != nil {
		os.Exit(1)
	}
}

// handleHistory 处理 history 子命令
func handleHistory() {
	handleHistoryWithArgs(os.Args[1:])
}

// handleHistoryWithArgs 处理 history 子命令（带参数）
func handleHistoryWithArgs(args []string) {
	storage, err := NewStorage()
	if err != nil {
		printError(fmt.Sprintf("Failed to initialize storage: %v", err))
		os.Exit(1)
	}

	if len(args) > 1 && args[1] == "--clear" {
		if err := storage.ClearHistory(); err != nil {
			printError(fmt.Sprintf("Failed to clear history: %v", err))
			os.Exit(1)
		}
		printSuccess("History cleared")
		return
	}

	history, err := storage.GetHistory(50) // 显示最近 50 条
	if err != nil {
		printError(fmt.Sprintf("Failed to load history: %v", err))
		os.Exit(1)
	}

	printHistory(history)
}

// handleCache 处理 cache 子命令
func handleCache() {
	handleCacheWithArgs(os.Args[1:])
}

// handleCacheWithArgs 处理 cache 子命令（带参数）
func handleCacheWithArgs(args []string) {
	storage, err := NewStorage()
	if err != nil {
		printError(fmt.Sprintf("Failed to initialize storage: %v", err))
		os.Exit(1)
	}

	if len(args) < 2 {
		printError("Usage: ai cache --stats | --clear")
		os.Exit(1)
	}

	switch args[1] {
	case "--stats":
		totalCommands, totalUses, err := storage.GetCacheStats()
		if err != nil {
			printError(fmt.Sprintf("Failed to get cache stats: %v", err))
			os.Exit(1)
		}
		printCacheStats(totalCommands, totalUses)

	case "--clear":
		if err := storage.ClearCache(); err != nil {
			printError(fmt.Sprintf("Failed to clear cache: %v", err))
			os.Exit(1)
		}
		printSuccess("Cache cleared")

	default:
		printError("Unknown cache command. Use --stats or --clear")
		os.Exit(1)
	}
}

// handleConfig 处理 config 子命令
func handleConfig(args []string) {
	cm, err := NewConfigManager()
	if err != nil {
		printError(fmt.Sprintf("Failed to create config manager: %v", err))
		os.Exit(1)
	}

	if len(args) < 2 {
		printConfigHelp()
		os.Exit(1)
	}

	switch args[1] {
	case "show":
		config, err := cm.Load()
		if err != nil {
			printError(fmt.Sprintf("Failed to load config: %v", err))
			os.Exit(1)
		}
		printConfigShow(config, cm.GetConfigPath())

	case "get":
		if len(args) < 3 {
			printError("Usage: ai config get <key>")
			os.Exit(1)
		}
		value, err := cm.Get(args[2])
		if err != nil {
			printError(err.Error())
			os.Exit(1)
		}
		fmt.Println(value)

	case "set":
		if len(args) < 4 {
			printError("Usage: ai config set <key> <value>")
			os.Exit(1)
		}
		err := cm.Set(args[2], args[3])
		if err != nil {
			printError(err.Error())
			os.Exit(1)
		}
		printSuccess(fmt.Sprintf("Config '%s' updated", args[2]))

	case "init":
		err := cm.InitInteractive()
		if err != nil {
			printError(err.Error())
			os.Exit(1)
		}

	default:
		printError("Unknown config command. Use: show, get, set, init")
		os.Exit(1)
	}
}

// handleConversation 处理 conversation 子命令
func handleConversation(args []string) {
	storage, err := NewStorage()
	if err != nil {
		printError(fmt.Sprintf("Failed to initialize storage: %v", err))
		os.Exit(1)
	}

	if len(args) < 2 {
		printConversationHelp()
		os.Exit(1)
	}

	switch args[1] {
	case "--show", "-s":
		conversations, err := storage.GetRecentConversations(20)
		if err != nil {
			printError(fmt.Sprintf("Failed to load conversations: %v", err))
			os.Exit(1)
		}
		printConversations(conversations)

	case "--clear", "-c":
		if err := storage.ClearConversations(); err != nil {
			printError(fmt.Sprintf("Failed to clear conversations: %v", err))
			os.Exit(1)
		}
		printSuccess("Conversations cleared")

	default:
		printError("Unknown conversation command. Use: --show, --clear")
		os.Exit(1)
	}
}

// printConversationHelp 打印对话帮助
func printConversationHelp() {
	help := `
Usage:
  ai conversation --show, -s         Show recent conversations
  ai conversation --clear, -c        Clear conversation history

Examples:
  ai conversation --show
  ai conversation -s
  ai conversation --clear
`
	fmt.Println(help)
}

// printConversations 显示对话历史
func printConversations(conversations []ConversationEntry) {
	if len(conversations) == 0 {
		fmt.Println(colorYellow + "No conversation history found." + colorReset)
		return
	}

	fmt.Println()
	fmt.Println(colorCyan + colorBold + "[CONVERSATION] Recent Conversations" + colorReset)
	fmt.Println(strings.Repeat("-", 80))

	for i, conv := range conversations {
		timeStr := conv.Timestamp.Format("2006-01-02 15:04:05")
		status := ""
		if conv.Executed {
			status = colorGreen + "✓" + colorReset
		} else {
			status = colorRed + "✗" + colorReset
		}

		fmt.Printf("%s [%d] %s\n", status, i+1, timeStr)
		fmt.Printf("    Input:  %s\n", conv.UserInput)
		fmt.Printf("    Command:%s\n\n", conv.GeneratedCmd)
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Total: %d conversations\n\n", len(conversations))
}

// printConfigHelp 打印配置帮助
func printConfigHelp() {
	help := `
Usage:
  ai config show                     Show current configuration
  ai config get <key>                Get a config value
  ai config set <key> <value>        Set a config value
  ai config init                     Interactive config setup

Config keys:
  api_key       - LLM API key
  api_url       - LLM API endpoint
  model         - Model name to use
  beauty_mode   - Enable beautiful output (true/false)
  editor        - Default editor for command editing

Examples:
  ai config show
  ai config get api_url
  ai config set model gpt-4
  ai config set beauty_mode true
`
	fmt.Println(help)
}

// printConfigShow 显示配置信息
func printConfigShow(config *Config, configPath string) {
	fmt.Println()
	fmt.Println(colorCyan + colorBold + "[CONFIG] Current Configuration" + colorReset)
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("  Config File:  %s\n", configPath)
	fmt.Printf("  API Key:      %s\n", maskString(config.APIKey))
	fmt.Printf("  API URL:      %s\n", config.APIURL)
	fmt.Printf("  Model:        %s\n", config.Model)
	fmt.Printf("  Beauty Mode:  %v\n", config.BeautyMode)
	fmt.Printf("  Editor:       %s\n", config.Editor)
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println()
}

// detectOS 检测操作系统类型
func detectOS() string {
	return runtime.GOOS
}

// detectShell 检测当前 Shell 环境
func detectShell() string {
	if runtime.GOOS == "windows" {
		comspec := os.Getenv("COMSPEC")
		if strings.Contains(strings.ToLower(comspec), "powershell") {
			return "powershell"
		}
		return "cmd"
	}
	shell := os.Getenv("SHELL")
	if shell == "" {
		return "bash"
	}
	parts := strings.Split(shell, "/")
	return parts[len(parts)-1]
}

// Message LLM 消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// LLMRequest LLM 请求结构
type LLMRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// LLMResponse LLM 响应结构
type LLMResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

// buildPrompt 构建发送给 LLM 的 Prompt
func buildPrompt(osType, shell, userInput string, contextMessages []Message) []Message {
	systemPrompt := fmt.Sprintf(`You are a world-class command-line expert and system administrator.
User's OS: %s, Shell: %s.
Please provide the most concise and efficient command based on the user's natural language request.

【STRICT RULES】:
1. **Return ONLY the command itself**, no extra characters.
2. **DO NOT** use Markdown code blocks (no ` + "```bash" + ` or ` + "```" + `).
3. **DO NOT** include any explanations, greetings, or warnings.
4. If multiple commands are needed, use && or ; to connect them.`, osType, shell)

	messages := []Message{
		{Role: "system", Content: systemPrompt},
	}

	// 添加上下文消息
	if len(contextMessages) > 0 {
		messages = append(messages, contextMessages...)
	}

	// 添加当前用户输入
	messages = append(messages, Message{Role: "user", Content: userInput})

	return messages
}

// callLLM 调用 LLM API
func callLLM(messages []Message) (string, error) {
	apiKey := os.Getenv("AI_SHELL_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("AI_SHELL_API_KEY environment variable not set")
	}

	apiURL := os.Getenv("AI_SHELL_API_URL")
	if apiURL == "" {
		apiURL = "https://api.openai.com/v1/chat/completions"
	}

	model := os.Getenv("AI_SHELL_MODEL")
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	reqBody := LLMRequest{
		Model:    model,
		Messages: messages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("JSON marshal failed: %v", err)
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var llmResp LLMResponse
	if err := json.Unmarshal(body, &llmResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %v", err)
	}

	if len(llmResp.Choices) == 0 {
		return "", fmt.Errorf("API returned empty result")
	}

	return llmResp.Choices[0].Message.Content, nil
}

// cleanCommand 清理命令字符串
func cleanCommand(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	cmd = strings.TrimPrefix(cmd, "```bash")
	cmd = strings.TrimPrefix(cmd, "```sh")
	cmd = strings.TrimPrefix(cmd, "```")
	cmd = strings.TrimSuffix(cmd, "```")
	return strings.TrimSpace(cmd)
}

// displayCommand 高亮显示命令
func displayCommand(cmd string) {
	fmt.Printf("%s%s%s\n\n", colorGreen, cmd, colorReset)
}

// confirmExecution 用户确认是否执行
func confirmExecution() bool {
	fmt.Print(colorYellow + "[?] Execute this command? (y/N): " + colorReset)

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return false
	}

	input := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return input == "y" || input == "yes"
}

// executeCommand 执行 Shell 命令（保留用于兼容）
func executeCommand(command, shell string) error {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		if shell == "powershell" {
			cmd = exec.Command("powershell", "-Command", command)
		} else {
			cmd = exec.Command("cmd", "/C", command)
		}
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}
