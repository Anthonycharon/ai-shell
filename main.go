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
	messages := buildPrompt(osType, shell, userInput)
	generatedCmd, err := callLLM(messages)
	if err != nil {
		printError(fmt.Sprintf("LLM API error: %v", err))
		os.Exit(1)
	}
	generatedCmd = cleanCommand(generatedCmd)

	// 显示命令并确认
	fmt.Println("\n" + colorCyan + "Generated command:" + colorReset)
	displayCommand(generatedCmd)

	if !confirmExecution() {
		fmt.Println("Cancelled")
		os.Exit(0)
	}

	// 执行命令（带重试）
	printProgress("Executing command")
	exitCode, errMsg, err := executeWithRetry(userInput, generatedCmd, shell, 3)

	// 保存结果
	if err == nil && exitCode == 0 {
		storage.SaveToCache(userInput, generatedCmd, true)
		printSuccess("Command executed successfully")
	} else {
		storage.SaveToCache(userInput, generatedCmd, false)
		printError("Command execution failed")
	}

	storage.SaveToHistory(userInput, generatedCmd, exitCode, errMsg)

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
func buildPrompt(osType, shell, userInput string) []Message {
	systemPrompt := fmt.Sprintf(`You are a world-class command-line expert and system administrator.
User's OS: %s, Shell: %s.
Please provide the most concise and efficient command based on the user's natural language request.

【STRICT RULES】:
1. **Return ONLY the command itself**, no extra characters.
2. **DO NOT** use Markdown code blocks (no ` + "```bash" + ` or ` + "```" + `).
3. **DO NOT** include any explanations, greetings, or warnings.
4. If multiple commands are needed, use && or ; to connect them.`, osType, shell)

	return []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userInput},
	}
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
