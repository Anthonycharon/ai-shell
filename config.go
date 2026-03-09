package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"
)

// Config 配置结构
type Config struct {
	APIKey     string `json:"api_key,omitempty"`
	APIURL     string `json:"api_url,omitempty"`
	Model      string `json:"model,omitempty"`
	BeautyMode bool   `json:"beauty_mode,omitempty"`
	Editor     string `json:"editor,omitempty"`
}

// ConfigManager 配置管理器
type ConfigManager struct {
	configPath string
	config     *Config
}

// 默认配置
var defaultConfig = &Config{
	APIURL: "https://api.deepseek.com/chat/completions",
	Model:  "deepseek-chat",
	Editor: "", // 空表示使用环境变量 EDITOR
}

// NewConfigManager 创建配置管理器
func NewConfigManager() (*ConfigManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configPath := filepath.Join(homeDir, ".ai_shell_config.json")
	return &ConfigManager{
		configPath: configPath,
		config:     nil,
	}, nil
}

// Load 加载配置
func (cm *ConfigManager) Load() (*Config, error) {
	if cm.config != nil {
		return cm.config, nil
	}

	// 尝试读取配置文件
	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// 配置文件不存在，使用默认配置
			cm.config = defaultConfig
			return cm.config, nil
		}
		return nil, err
	}

	// 去除 UTF-8 BOM（Windows PowerShell Out-File 默认会写入 BOM）
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	// 也检查 UTF-16 LE BOM（PowerShell 的默认编码）
	if !utf8.Valid(data) && len(data) >= 2 && data[0] == 0xff && data[1] == 0xfe {
		// UTF-16 LE 转 UTF-8
		utf16le := data[2:]
		utf8Bytes, err := decodeUTF16LE(utf16le)
		if err == nil {
			data = utf8Bytes
		}
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("配置文件解析失败：%v", err)
	}

	// 合并默认配置
	if config.APIURL == "" {
		config.APIURL = defaultConfig.APIURL
	}
	if config.Model == "" {
		config.Model = defaultConfig.Model
	}

	cm.config = &config
	return cm.config, nil
}

// Save 保存配置
func (cm *ConfigManager) Save() error {
	if cm.config == nil {
		return fmt.Errorf("配置未加载")
	}

	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(cm.configPath, data, 0600)
}

// Get 获取配置值
func (cm *ConfigManager) Get(key string) (string, error) {
	if cm.config == nil {
		if _, err := cm.Load(); err != nil {
			return "", err
		}
	}

	switch key {
	case "api_key":
		return cm.config.APIKey, nil
	case "api_url":
		return cm.config.APIURL, nil
	case "model":
		return cm.config.Model, nil
	case "beauty_mode":
		if cm.config.BeautyMode {
			return "true", nil
		}
		return "false", nil
	case "editor":
		return cm.config.Editor, nil
	default:
		return "", fmt.Errorf("未知配置项：%s", key)
	}
}

// Set 设置配置值
func (cm *ConfigManager) Set(key, value string) error {
	if cm.config == nil {
		if _, err := cm.Load(); err != nil {
			return err
		}
	}

	switch key {
	case "api_key":
		cm.config.APIKey = value
	case "api_url":
		cm.config.APIURL = value
	case "model":
		cm.config.Model = value
	case "beauty_mode":
		cm.config.BeautyMode = (value == "true" || value == "1" || value == "yes")
	case "editor":
		cm.config.Editor = value
	default:
		return fmt.Errorf("未知配置项：%s", key)
	}

	return cm.Save()
}

// GetConfigPath 返回配置文件路径
func (cm *ConfigManager) GetConfigPath() string {
	return cm.configPath
}

// InitInteractive 交互式初始化配置
func (cm *ConfigManager) InitInteractive() error {
	fmt.Println("========================================")
	fmt.Println("  AI Shell 配置初始化")
	fmt.Println("========================================")
	fmt.Println()

	// 设置 API Key
	fmt.Print("请输入 API Key（必需）：")
	var apiKey string
	fmt.Scanln(&apiKey)
	if apiKey == "" {
		return fmt.Errorf("API Key 不能为空")
	}
	cm.config.APIKey = apiKey

	// 设置 API URL
	fmt.Printf("请输入 API URL（默认：%s）：", defaultConfig.APIURL)
	var apiURL string
	fmt.Scanln(&apiURL)
	if apiURL == "" {
		cm.config.APIURL = defaultConfig.APIURL
	} else {
		cm.config.APIURL = apiURL
	}

	// 设置模型
	fmt.Printf("请输入模型名称（默认：%s）：", defaultConfig.Model)
	var model string
	fmt.Scanln(&model)
	if model == "" {
		cm.config.Model = defaultConfig.Model
	} else {
		cm.config.Model = model
	}

	// 设置美观模式
	fmt.Print("是否启用美观输出模式？(y/N): ")
	var beauty string
	fmt.Scanln(&beauty)
	cm.config.BeautyMode = (beauty == "y" || beauty == "Y" || beauty == "yes")

	// 设置编辑器
	fmt.Print("请输入编辑器命令（可选，如 vim/nano/code，留空使用环境变量）：")
	var editor string
	fmt.Scanln(&editor)
	cm.config.Editor = editor

	// 保存配置
	if err := cm.Save(); err != nil {
		return fmt.Errorf("保存配置失败：%v", err)
	}

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("  配置已保存！")
	fmt.Println("========================================")
	fmt.Printf("  配置文件：%s\n", cm.configPath)
	fmt.Printf("  API Key:   %s...（已隐藏）\n", maskString(cm.config.APIKey))
	fmt.Printf("  API URL:   %s\n", cm.config.APIURL)
	fmt.Printf("  Model:     %s\n", cm.config.Model)
	fmt.Printf("  Beauty:    %v\n", cm.config.BeautyMode)
	fmt.Printf("  Editor:    %s\n", cm.config.Editor)
	fmt.Println("========================================")

	return nil
}

// maskString 隐藏字符串中间部分
func maskString(s string) string {
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}

// decodeUTF16LE 将 UTF-16 LE 字节解码为 UTF-8
func decodeUTF16LE(data []byte) ([]byte, error) {
	if len(data)%2 != 0 {
		return nil, fmt.Errorf("invalid UTF-16 LE data")
	}

	var runes []rune
	for i := 0; i < len(data); i += 2 {
		r := rune(data[i]) | (rune(data[i+1]) << 8)
		runes = append(runes, r)
	}

	return []byte(string(runes)), nil
}
