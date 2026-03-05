package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"runtime"
)

// executeWithRetry 带重试的命令执行
func executeWithRetry(userInput, command, shell string, maxRetries int) (int, string, error) {
	attempt := 1
	var lastError string

	for attempt <= maxRetries {
		if attempt > 1 {
			printRetrying(attempt, maxRetries)
		}

		// 执行命令并捕获输出
		exitCode, errMsg, err := executeCommandWithCapture(command, shell)

		// 执行成功
		if err == nil && exitCode == 0 {
			return exitCode, "", nil
		}

		// 记录错误
		lastError = errMsg
		if lastError == "" && err != nil {
			lastError = err.Error()
		}

		// 达到最大重试次数
		if attempt >= maxRetries {
			return exitCode, lastError, fmt.Errorf("command failed after %d attempts", maxRetries)
		}

		// 构建重试Prompt
		fmt.Println("\n" + colorRed + "[FAIL] Command failed. Attempting to fix..." + colorReset)
		fmt.Printf("Error: %s\n\n", lastError)

		messages := buildRetryPrompt(userInput, command, lastError)
		newCommand, err := callLLM(messages)
		if err != nil {
			return exitCode, lastError, fmt.Errorf("failed to generate retry command: %v", err)
		}

		command = cleanCommand(newCommand)

		// 显示新命令并确认
		fmt.Println(colorYellow + "[RETRY] Generated new command:" + colorReset)
		displayCommand(command)

		if !confirmExecution() {
			return exitCode, lastError, fmt.Errorf("retry cancelled by user")
		}

		attempt++
	}

	return 1, lastError, fmt.Errorf("unexpected error in retry loop")
}

// executeCommandWithCapture 执行命令并捕获输出
func executeCommandWithCapture(command, shell string) (int, string, error) {
	var cmd *exec.Cmd

	// 根据Shell类型选择执行方式
	if runtime.GOOS == "windows" {
		if shell == "powershell" {
			cmd = exec.Command("powershell", "-Command", command)
		} else {
			cmd = exec.Command("cmd", "/C", command)
		}
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	// 捕获输出
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// 执行命令
	err := cmd.Run()

	// 获取exit code
	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		} else {
			exitCode = 1
		}
	}

	// 合并错误输出
	errorMsg := stderr.String()
	if errorMsg == "" && err != nil {
		errorMsg = err.Error()
	}

	// 显示输出
	if stdout.Len() > 0 {
		fmt.Print(stdout.String())
	}
	if stderr.Len() > 0 {
		fmt.Print(colorRed + stderr.String() + colorReset)
	}

	return exitCode, errorMsg, err
}

// buildRetryPrompt 构建重试Prompt
func buildRetryPrompt(userInput, failedCommand, errorMsg string) []Message {
	osType := detectOS()
	shell := detectShell()

	systemPrompt := fmt.Sprintf(`You are a world-class command-line expert and system administrator.
User's OS: %s, Shell: %s.

The previous command failed with an error. Please analyze the error and provide a corrected command.

【STRICT RULES】:
1. **Return ONLY the command itself**, no extra characters.
2. **DO NOT** use Markdown code blocks (no `+"```bash"+` or `+"```"+`).
3. **DO NOT** include any explanations, greetings, or warnings.
4. If multiple commands are needed, use && or ; to connect them.

Previous command: %s
Error message: %s

Please provide a corrected command that fixes this error.`, osType, shell, failedCommand, errorMsg)

	return []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userInput},
	}
}
