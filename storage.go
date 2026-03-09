package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CacheEntry 缓存条目
type CacheEntry struct {
	UserInput  string    `json:"user_input"`
	Command    string    `json:"command"`
	Success    bool      `json:"success"`
	UsedCount  int       `json:"used_count"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
}

// HistoryEntry 历史记录条目
type HistoryEntry struct {
	UserInput    string    `json:"user_input"`
	Command      string    `json:"command"`
	ExitCode     int       `json:"exit_code"`
	ErrorMessage string    `json:"error_message"`
	ExecutedAt   time.Time `json:"executed_at"`
}

// ConversationEntry 对话记录条目（用于上下文记忆）
type ConversationEntry struct {
	UserInput    string    `json:"user_input"`
	GeneratedCmd string    `json:"generated_cmd"`
	Executed     bool      `json:"executed"`
	Timestamp    time.Time `json:"timestamp"`
}

// Storage 存储管理器
type Storage struct {
	dataDir           string
	cacheFile         string
	historyFile       string
	conversationFile  string
}

// NewStorage 创建存储管理器
func NewStorage() (*Storage, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dataDir := filepath.Join(homeDir, ".ai_shell")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	return &Storage{
		dataDir:          dataDir,
		cacheFile:        filepath.Join(dataDir, "cache.json"),
		historyFile:      filepath.Join(dataDir, "history.json"),
		conversationFile: filepath.Join(dataDir, "conversation.json"),
	}, nil
}

// SaveToCache 保存到缓存
func (s *Storage) SaveToCache(userInput, command string, success bool) error {
	cache, err := s.loadCache()
	if err != nil {
		cache = []CacheEntry{}
	}

	// 检查是否已存在
	found := false
	for i := range cache {
		if cache[i].UserInput == userInput && cache[i].Command == command {
			cache[i].UsedCount++
			cache[i].LastUsedAt = time.Now()
			cache[i].Success = success
			found = true
			break
		}
	}

	if !found {
		cache = append(cache, CacheEntry{
			UserInput:  userInput,
			Command:    command,
			Success:    success,
			UsedCount:  1,
			CreatedAt:  time.Now(),
			LastUsedAt: time.Now(),
		})
	}

	return s.saveCache(cache)
}

// SearchCache 搜索缓存
func (s *Storage) SearchCache(userInput string) (string, bool) {
	cache, err := s.loadCache()
	if err != nil {
		return "", false
	}

	// 精确匹配
	for _, entry := range cache {
		if entry.UserInput == userInput && entry.Success {
			return entry.Command, true
		}
	}

	// 模糊匹配（相似度>85%）
	bestMatch := ""
	bestScore := 0.0
	for _, entry := range cache {
		if !entry.Success {
			continue
		}
		score := calculateSimilarity(userInput, entry.UserInput)
		if score > 0.85 && score > bestScore {
			bestScore = score
			bestMatch = entry.Command
		}
	}

	if bestMatch != "" {
		return bestMatch, true
	}

	return "", false
}

// SaveToHistory 保存到历史
func (s *Storage) SaveToHistory(userInput, command string, exitCode int, errorMsg string) error {
	history, err := s.loadHistory()
	if err != nil {
		history = []HistoryEntry{}
	}

	history = append(history, HistoryEntry{
		UserInput:    userInput,
		Command:      command,
		ExitCode:     exitCode,
		ErrorMessage: errorMsg,
		ExecutedAt:   time.Now(),
	})

	// 限制历史记录数量（最多1000条）
	if len(history) > 1000 {
		history = history[len(history)-1000:]
	}

	return s.saveHistory(history)
}

// GetHistory 获取历史记录
func (s *Storage) GetHistory(limit int) ([]HistoryEntry, error) {
	history, err := s.loadHistory()
	if err != nil {
		return nil, err
	}

	if limit > 0 && len(history) > limit {
		return history[len(history)-limit:], nil
	}

	return history, nil
}

// ClearCache 清空缓存
func (s *Storage) ClearCache() error {
	return os.Remove(s.cacheFile)
}

// ClearHistory 清空历史
func (s *Storage) ClearHistory() error {
	return os.Remove(s.historyFile)
}

// GetCacheStats 获取缓存统计
func (s *Storage) GetCacheStats() (int, int, error) {
	cache, err := s.loadCache()
	if err != nil {
		return 0, 0, err
	}

	totalCommands := len(cache)
	totalUses := 0
	for _, entry := range cache {
		totalUses += entry.UsedCount
	}

	return totalCommands, totalUses, nil
}

// loadCache 加载缓存
func (s *Storage) loadCache() ([]CacheEntry, error) {
	data, err := os.ReadFile(s.cacheFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []CacheEntry{}, nil
		}
		return nil, err
	}

	var cache []CacheEntry
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, err
	}

	return cache, nil
}

// saveCache 保存缓存
func (s *Storage) saveCache(cache []CacheEntry) error {
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}

	return os.WriteFile(s.cacheFile, data, 0644)
}

// loadHistory 加载历史
func (s *Storage) loadHistory() ([]HistoryEntry, error) {
	data, err := os.ReadFile(s.historyFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []HistoryEntry{}, nil
		}
		return nil, err
	}

	var history []HistoryEntry
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}

	return history, nil
}

// saveHistory 保存历史
func (s *Storage) saveHistory(history []HistoryEntry) error {
	data, err := json.Marshal(history)
	if err != nil {
		return err
	}

	return os.WriteFile(s.historyFile, data, 0644)
}

// calculateSimilarity 计算字符串相似度（Levenshtein距离）
func calculateSimilarity(s1, s2 string) float64 {
	s1 = strings.ToLower(strings.TrimSpace(s1))
	s2 = strings.ToLower(strings.TrimSpace(s2))

	if s1 == s2 {
		return 1.0
	}

	len1, len2 := len(s1), len(s2)
	if len1 == 0 || len2 == 0 {
		return 0.0
	}

	// Levenshtein距离算法
	matrix := make([][]int, len1+1)
	for i := range matrix {
		matrix[i] = make([]int, len2+1)
		matrix[i][0] = i
	}
	for j := range matrix[0] {
		matrix[0][j] = j
	}

	for i := 1; i <= len1; i++ {
		for j := 1; j <= len2; j++ {
			cost := 1
			if s1[i-1] == s2[j-1] {
				cost = 0
			}

			matrix[i][j] = min(
				matrix[i-1][j]+1,      // 删除
				matrix[i][j-1]+1,      // 插入
				matrix[i-1][j-1]+cost, // 替换
			)
		}
	}

	distance := matrix[len1][len2]
	maxLen := max(len1, len2)
	similarity := 1.0 - float64(distance)/float64(maxLen)

	return similarity
}

func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// SaveConversation 保存对话记录
func (s *Storage) SaveConversation(userInput, generatedCmd string, executed bool) error {
	conversations, err := s.loadConversations()
	if err != nil {
		conversations = []ConversationEntry{}
	}

	conversations = append(conversations, ConversationEntry{
		UserInput:    userInput,
		GeneratedCmd: generatedCmd,
		Executed:     executed,
		Timestamp:    time.Now(),
	})

	// 限制对话数量（最多 20 条，用于上下文记忆）
	if len(conversations) > 20 {
		conversations = conversations[len(conversations)-20:]
	}

	return s.saveConversations(conversations)
}

// GetRecentConversations 获取最近 N 轮对话
func (s *Storage) GetRecentConversations(limit int) ([]ConversationEntry, error) {
	conversations, err := s.loadConversations()
	if err != nil {
		return nil, err
	}

	if limit > 0 && len(conversations) > limit {
		return conversations[len(conversations)-limit:], nil
	}

	return conversations, nil
}

// ClearConversations 清空对话记录
func (s *Storage) ClearConversations() error {
	return os.Remove(s.conversationFile)
}

// loadConversations 加载对话记录
func (s *Storage) loadConversations() ([]ConversationEntry, error) {
	data, err := os.ReadFile(s.conversationFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []ConversationEntry{}, nil
		}
		return nil, err
	}

	var conversations []ConversationEntry
	if err := json.Unmarshal(data, &conversations); err != nil {
		return nil, err
	}

	return conversations, nil
}

// saveConversations 保存对话记录
func (s *Storage) saveConversations(conversations []ConversationEntry) error {
	data, err := json.Marshal(conversations)
	if err != nil {
		return err
	}

	return os.WriteFile(s.conversationFile, data, 0644)
}
