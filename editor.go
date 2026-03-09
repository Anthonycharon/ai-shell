package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// GetDefaultEditor 获取默认编辑器
func GetDefaultEditor() string {
	// 1. 优先使用配置文件中设置的编辑器
	config, err := NewConfigManager()
	if err == nil {
		editor, _ := config.Get("editor")
		if editor != "" {
			return editor
		}
	}

	// 2. 使用环境变量 EDITOR
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}

	// 3. 使用环境变量 VISUAL
	if editor := os.Getenv("VISUAL"); editor != "" {
		return editor
	}

	// 4. 根据操作系统返回默认编辑器
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	return "vi"
}

// EditCommand 打开编辑器编辑命令
func EditCommand(original string) (string, error) {
	editor := GetDefaultEditor()

	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "ai-shell-cmd-*.txt")
	if err != nil {
		return original, fmt.Errorf("无法创建临时文件：%v", err)
	}
	tmpFileName := tmpFile.Name()
	defer os.Remove(tmpFileName)

	// 写入原始命令到临时文件
	if _, err := tmpFile.WriteString("# 编辑命令，保存后退出\n# 删除此行和以#开头的注释行\n" + original); err != nil {
		tmpFile.Close()
		return original, fmt.Errorf("无法写入临时文件：%v", err)
	}
	tmpFile.Close()

	// 构建编辑器命令
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		if editor == "notepad" {
			cmd = exec.Command(editor, tmpFileName)
		} else {
			cmd = exec.Command("cmd", "/C", editor, tmpFileName)
		}
	} else {
		cmd = exec.Command(editor, tmpFileName)
	}

	// 设置标准输入输出
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 执行编辑器
	if err := cmd.Run(); err != nil {
		return original, fmt.Errorf("编辑器执行失败：%v", err)
	}

	// 读取编辑后的内容
	data, err := os.ReadFile(tmpFileName)
	if err != nil {
		return original, fmt.Errorf("无法读取编辑后的文件：%v", err)
	}

	// 处理内容：删除注释行
	lines := strings.Split(string(data), "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// 跳过空行和注释行
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		result = append(result, strings.TrimSpace(line))
	}

	editedCmd := strings.Join(result, " ")
	if editedCmd == "" {
		return original, fmt.Errorf("编辑后命令为空")
	}

	return editedCmd, nil
}

// EditCommandSimple 简单行编辑（不依赖外部编辑器）
func EditCommandSimple(original string) (string, error) {
	fmt.Println()
	fmt.Println(colorYellow + "[EDIT] Simple line editor:" + colorReset)
	fmt.Println("  - Type your command and press Enter")
	fmt.Println("  - Press Enter with empty input to keep original")
	fmt.Println()
	fmt.Printf("Command: %s\n", original)
	fmt.Print(colorCyan + "Edit> " + colorReset)

	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			return original, nil
		}
		return input, nil
	}

	return original, scanner.Err()
}

// ConfirmAndEdit 确认并编辑（用于 executeCommandFlow）
func ConfirmAndEdit(cmd string) (string, bool) {
	fmt.Print(colorYellow + "[?] Execute this command? (y/N/e) " + colorReset)
	if beautyMode {
		fmt.Print("(e to edit) ")
	}
	fmt.Print(": ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return cmd, false
	}

	input := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if input == "y" || input == "yes" {
		return cmd, true
	}

	if input == "e" || input == "edit" {
		// 尝试使用外部编辑器，失败则使用简单编辑
		editedCmd, err := EditCommand(cmd)
		if err != nil {
			fmt.Println(colorYellow + "[INFO] Using simple editor: " + err.Error() + colorReset)
			editedCmd, err = EditCommandSimple(cmd)
			if err != nil {
				return cmd, false
			}
		}
		fmt.Println(colorGreen + "Edited command: " + editedCmd + colorReset)
		return editedCmd, true
	}

	return cmd, false
}
