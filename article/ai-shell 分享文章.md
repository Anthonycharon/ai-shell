# 我用 Go 写了个 AI Shell 工具，把自然语言变成命令行！

> **简介**：这是一个基于 LLM 的跨平台命令行工具，只需输入自然语言描述，就能自动生成并执行 Shell 命令。支持智能缓存、自我纠错、历史记录等高级特性。

---

## 🎯 为什么要做这个工具？

作为开发者，我们每天都要在终端中输入大量的命令。但有些命令的细节总是记不住：

- "查看磁盘空间是 `df -h` 还是 `df -hT` 来着？"
- "怎么查找大于 100MB 的文件来着？"
- "Git 查看最近 10 条提交是什么命令？"

于是我开始想：**能不能直接用自然语言描述需求，让 AI 帮我生成命令？**

这就是 `ai-shell` 的由来。

---

## 🚀 快速上手

### 安装（Windows）

1. 解压下载的压缩包
2. 右键运行 `install.ps1`
3. 配置 API Key（支持 DeepSeek、OpenAI、通义千问等）
4. 重启终端，开用！

### 安装（Linux/macOS）

```bash
# 1. 复制二进制文件
sudo cp ai /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 2. 配置环境变量
export AI_SHELL_API_KEY="你的 API 密钥"
export AI_SHELL_API_URL="https://api.deepseek.com/chat/completions"
export AI_SHELL_MODEL="deepseek-chat"

# 3. 测试
ai list files in current directory
```

---

## ✨ 核心功能

### 1. 自然语言 → Shell 命令

这是最基本的功能。你只需描述想要做什么：

```bash
# 文件操作
ai list files in current directory
ai find files larger than 100MB
ai delete all txt files

# 系统信息
ai show system memory usage
ai show disk space
ai show CPU usage

# Git 操作
ai show last 10 commits
ai create a new branch develop
ai commit all changes
```

**实际效果**：
```
╔════════════════════════════════════════╗
║   🚀 AI Shell Assistant           ║
║   Natural Language → Shell Commands    ║
╚════════════════════════════════════════╝

ℹ️ INFO Environment: OS=windows, Shell=cmd
⏳ Calling LLM API...

Generated command:
dir

[?] Execute this command? (y/N): y
✅ Command executed successfully
```

---

### 2. 💾 智能缓存系统

这是 v2.0 新增的**杀手级特性**！

**工作原理**：
- 每次执行的命令都会被缓存到本地 JSON 文件
- 下次输入相似描述时（相似度 > 85%），直接返回缓存的命令
- **无需调用 API，响应速度从 2-3 秒提升到毫秒级**

```bash
# 第一次：调用 API（2-3 秒）
$ ai list files in current directory
⏳ Calling LLM API...
Generated command: dir
✅ Command executed successfully

# 第二次：命中缓存（毫秒级）
$ ai list files in current directory
💾 CACHE Found in cache: dir
✅ Command executed successfully

# 查看缓存统计
$ ai cache --stats

📊 STATS Cache Statistics
----------------------------------------
Total cached commands: 15
Total cache hits:      42
Average uses per cmd:  2.80
----------------------------------------
```

**技术实现**：
```go
// storage.go - 使用 Levenshtein 距离算法计算相似度
func (s *Storage) SearchCache(userInput string) (string, bool) {
    // 计算输入与缓存的相似度
    // 相似度 > 85% 则返回缓存命令
}
```

---

### 3. 🔄 自我纠错功能

这个功能真的能"救命"！

**场景**：AI 生成的命令在 Windows 上执行失败（比如用了 Linux 的 `touch` 命令）

**传统方式**：手动修改命令 → 重新执行

**ai-shell 方式**：自动把错误信息发给 AI → AI 生成修正命令 → 重新执行

```bash
$ ai create a file named test.txt

Generated command:
touch test.txt

[?] Execute this command? (y/N): y
⏳ Executing command...
❌ Command failed. Attempting to fix...
Error: 'touch' is not recognized as an internal or external command

🔄 Retry attempt 1/3...

Generated new command:
echo. > test.txt

[?] Execute this command? (y/N): y
⏳ Executing command...
✅ Command executed successfully
```

**工作流程**：
```
1. 执行命令
2. 如果失败（exit code != 0）：
   - 捕获错误信息
   - 发送给 LLM："这个命令失败了：{错误信息}，请修复"
   - LLM 返回修正后的命令
   - 重新执行
3. 最多重试 3 次
```

---

### 4. 📜 历史记录系统

所有执行过的命令都有记录，带执行结果和错误信息：

```bash
$ ai history

📜 HISTORY Command History
────────────────────────────────────────────────────────────────────────────────────────────────────
#    Time                      Command                                  Status      Input
────────────────────────────────────────────────────────────────────────────────────────────────────
1    2026-03-05 19:30:15      dir                                      ✓ Success   list files
2    2026-03-05 19:31:22      time /t                                  ✓ Success   show time
3    2026-03-05 19:32:10      mkdir test                               ✗ Failed    create test dir
     └─ Error: A subdirectory or file test already exists.
────────────────────────────────────────────────────────────────────────────────────────────────────
Total: 3 commands
```

**用途**：
- 回顾之前执行过的命令
- 查看失败原因
- 快速复制命令重新执行

---

### 5. 🎨 美观输出模式（v2.0 新增）

默认模式下为纯文本输出（兼容所有终端），使用 `-beauty` 或 `-b` 参数可开启美观模式：

```bash
# 普通模式
$ ai -h

Usage:
  ai <natural language request>     Execute a command from natural language
  ai history                         Show command history
  ai cache --stats                   Show cache statistics
  ...

# 美观模式
$ ai -b -h

╔══════════════════════════════════════════════════════════════╗
║🚀 AI Shell Assistant - Help                              ║
╠══════════════════════════════════════════════════════════════╣
║  Usage:                                                      ║
║    ai <natural language request>  Execute command            ║
║    ai history                        Show command history    ║
║    ai cache --stats                  Show cache stats        ║
║    ai -beauty, -b                    Enable beautiful mode   ║
╚══════════════════════════════════════════════════════════════╝
```

**支持的平台**：
- Windows（PowerShell/CMD）
- Linux（bash/zsh）
- macOS（bash/zsh）

---

## 🛠️ 技术架构

### 项目结构

```
ai-shell/
├── main.go           # 主程序（参数解析、流程控制）
├── ui.go             # 美化输出（颜色、emoji、格式化）
├── storage.go        # 存储管理（缓存 + 历史记录）
├── retry.go          # 错误重试逻辑
├── go.mod
└── release-v2.0/     # 发布包目录
    ├── ai.exe        # Windows 二进制
    ├── linux/ai      # Linux 二进制
    └── ...
```

### 核心流程

```
┌─────────────┐
│  用户输入   │
└──────┬──────┘
       │
       ▼
┌─────────────┐     是      ┌─────────────┐
│ 缓存中存在？ │──────────▶│ 使用缓存命令 │
└──────┬──────┘            └──────┬──────┘
       │ 否                       │
       ▼                          │
┌─────────────┐                   │
│ 调用 LLM API │                   │
└──────┬──────┘                   │
       │                          │
       ▼                          ▼
┌─────────────┐            ┌─────────────┐
│ 显示并确认  │──────────▶│  执行命令   │
└─────────────┘            └──────┬──────┘
                                  │
                    ┌─────────────┴─────────────┐
                    │                           │
                    ▼ 成功                      ▼ 失败
           ┌─────────────┐              ┌─────────────┐
           │ 保存到缓存  │              │ 自动重试    │
           │ 保存到历史  │              │ (最多 3 次)    │
           └─────────────┘              └─────────────┘
```

### 关键技术点

**1. Levenshtein 距离算法**（缓存匹配）

```go
// 计算两个字符串的编辑距离
func levenshteinDistance(s1, s2 string) int {
    // 动态规划实现
    // 相似度 = 1 - (距离 / max(len(s1), len(s2)))
}
```

**2. 错误重试机制**

```go
// retry.go
func executeWithRetry(userInput, command, shell string, maxRetries int) (int, string, error) {
    for attempt := 1; attempt <= maxRetries; attempt++ {
        // 执行命令
        // 如果失败，将错误信息发给 LLM 请求修正
        // LLM 返回新命令，继续下一轮
    }
}
```

**3. 跨平台兼容**

```go
// 检测 Shell 环境
func detectShell() string {
    if runtime.GOOS == "windows" {
        // 检测 PowerShell 或 CMD
        return "powershell" // 或 "cmd"
    }
    // Linux/macOS 检测 bash/zsh
    return os.Getenv("SHELL")
}
```

---

## 📊 性能对比

| 场景 | 无缓存 | 有缓存 |
|-----|:------:|:------:|
| 响应时间 | 2-3 秒 | < 100ms |
| API 调用 | ✅ | ❌ |
| 网络依赖 | ✅ | ❌ |

**实际使用体验**：
- 第一次使用：2-3 秒（调用 API）
- 第二次使用：毫秒级（命中缓存）
- 常用命令基本都是一次缓存，终身受益 😄

---

## 🔑 API 配置

支持多个 LLM 服务商：

| 服务商 | API URL | 推荐模型 |
|--------|---------|----------|
| **DeepSeek** | `https://api.deepseek.com/chat/completions` | deepseek-chat |
| OpenAI | `https://api.openai.com/v1/chat/completions` | gpt-3.5-turbo |
| 通义千问 | `https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions` | qwen-turbo |

**推荐 DeepSeek**，原因：
- 价格便宜（约 OpenAI 的 1/10）
- 响应速度快
- 中文支持好

---

## 💡 使用技巧

### 1. 命令越简洁越好

```bash
# ✅ 好的写法
ai list files
ai show time
ai create dir test

# ❌ 过于复杂
ai please help me list all the files in the current directory thank you
```

### 2. 善用缓存

经常使用的命令会被自动缓存，第二次开始都是毫秒级响应。

### 3. 查看历史找灵感

```bash
# 看看之前都执行过什么命令
ai history
```

### 4. 跨平台使用

同样的自然语言描述，在 Windows、Linux、macOS 上都能工作，AI 会自动生成适合当前平台的命令。

---

## 📦 下载地址

| 平台 | 文件 | 大小 |
|------|------|------|
| Windows | `release-v2.0-windows.zip` | 4.8MB |
| Linux | `release-v2.0-linux.zip` | 4.8MB |

**GitHub 仓库**：[待添加]

---

## 🚀 未来计划

### v2.1（计划中）
- [ ] 配置文件支持（`~/.ai_shell_config`）
- [ ] 命令编辑功能（生成后可手动修改）
- [ ] 多语言支持

### v2.2（计划中）
- [ ] 插件系统
- [ ] 自定义 Prompt 模板
- [ ] 命令别名

### v3.0（计划中）
- [ ] AI 对话模式（多轮交互）
- [ ] 上下文记忆
- [ ] Web 界面

---

## 🤝 贡献

欢迎提 Issue 和 PR！

**可以贡献的方向**：
- 报告 Bug
- 建议新功能
- 改进文档
- 添加测试用例
- 优化性能

---

## 📄 许可证

MIT License

---

## 🙏 致谢

感谢以下开源项目：
- Go 语言（编程语言）
- DeepSeek / OpenAI（LLM 服务）
- 所有贡献者

---

**如果你觉得这个项目有用，欢迎 Star ⭐️ 和分享给更多人！**
