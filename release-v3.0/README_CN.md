# ai-shell v3.0 - AI 命令行助手

🚀 **高级 CLI 工具**：自然语言 → Shell 命令，智能生成

---

## 🎉 v3.0 新功能

### 核心特性

- ✅ **自然语言转 Shell 命令** - 只需描述你想要做什么
- 💾 **智能缓存** - 常用命令本地缓存（85% 相似度匹配）
- 🔄 **自动重试** - 失败命令自动修正（最多 3 次尝试）
- 📜 **历史记录** - 所有命令带结果记录
- 🎨 **美观输出** - 彩色界面，带 emoji 和进度指示器
- ⚙️ **配置管理** - 配置文件支持，`ai config` 命令管理
- ✏️ **命令编辑** - 按 `e` 键编辑生成的命令
- 💬 **上下文记忆** - 多轮对话支持，记住之前的对话

---

## 📦 系统要求

- **操作系统**：Windows 10/11、macOS、Linux
- **必需**：有效的 LLM API 密钥（OpenAI/DeepSeek/通义千问）

---

## 🚀 快速安装

### Windows 安装

1. **解压文件** 到任意目录
2. **右键点击** `install.ps1` → "使用 PowerShell 运行"
3. **输入 API 配置**：
   - API 密钥（必需）
   - API 地址（可选，默认 DeepSeek）
   - 模型名称（可选，自动检测）
   - 美观模式（可选）
   - 编辑器（可选）
4. **重启终端**
5. **测试**：`ai --help`

### Linux 安装

#### 方法 1：自动安装（推荐）

```bash
# 1. 进入 linux 目录
cd release-v3.0/linux

# 2. 运行安装脚本
chmod +x install.sh
./install.sh

# 3. 重启终端或执行
source ~/.ai-shell/.env

# 4. 测试
ai --help
```

#### 方法 2：手动安装

```bash
# 1. 复制程序到系统路径
sudo cp ai /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 2. 创建配置目录
mkdir -p ~/.ai-shell

# 3. 创建配置文件
cat > ~/.ai_shell_config.json << EOF
{
  "api_key": "你的 API 密钥",
  "api_url": "https://api.deepseek.com/chat/completions",
  "model": "deepseek-chat",
  "beauty_mode": true,
  "editor": "vim"
}
EOF

# 4. 测试
ai list files in current directory
```

### macOS 安装

```bash
# 1. 复制程序到系统路径
sudo cp ai /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 2. 创建配置文件
cat > ~/.ai_shell_config.json << EOF
{
  "api_key": "你的 API 密钥",
  "api_url": "https://api.deepseek.com/chat/completions",
  "model": "deepseek-chat"
}
EOF

# 3. 测试
ai list files in current directory
```

---

## 🔑 支持的 AI 服务

| 服务提供商 | API 地址 | 模型示例 |
|----------|---------|---------|
| **DeepSeek**（推荐） | `https://api.deepseek.com/chat/completions` | `deepseek-chat` |
| **OpenAI** | `https://api.openai.com/v1/chat/completions` | `gpt-3.5-turbo`, `gpt-4` |
| **通义千问** | `https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions` | `qwen-turbo`, `qwen-plus` |

### 获取 API 密钥

- **DeepSeek**：[platform.deepseek.com](https://platform.deepseek.com)
- **OpenAI**：[platform.openai.com](https://platform.openai.com)
- **通义千问**：[dashscope.aliyun.com](https://dashscope.aliyun.com)

---

## 🎯 使用示例

### 基础命令

```bash
# 文件操作
ai list files in current directory     # 列出当前目录文件
ai create a directory named test       # 创建名为 test 的目录
ai find files larger than 100MB        # 查找大于 100MB 的文件
ai delete all txt files                # 删除所有 txt 文件

# 系统信息
ai show current time                   # 显示当前时间
ai show system memory usage            # 显示内存使用
ai show disk space                     # 显示磁盘空间
ai show CPU usage                      # 显示 CPU 使用率

# Git 操作
ai show last 10 commits                # 显示最近 10 条提交
ai create a new branch develop         # 创建 develop 分支
ai show current branch status          # 显示当前分支状态
ai commit all changes                  # 提交所有更改
```

### v3.0 新功能

```bash
# 配置管理
ai config show                         # 显示当前配置
ai config set model gpt-4              # 修改模型
ai config set beauty_mode true         # 启用美观输出
ai config init                         # 重新配置

# 美观模式
ai -b list files                       # 使用美观模式
ai --beauty show memory                # 使用美观模式

# 命令编辑
ai create a test file                  # 生成命令后按 'e' 编辑

# 上下文记忆
ai conversation --show                 # 查看对话历史
ai conversation --clear                # 清空对话上下文
```

---

## 💾 智能缓存示例

```bash
$ ai list files in current directory
⏳ 正在调用 LLM API...

生成的命令：
ls -la

[?] 是否执行此命令？(y/N/e): y
✅ 命令执行成功

# 第二次 - 使用缓存！
$ ai list files in current directory
💾 缓存中找到：
ls -la

[?] 是否执行此命令？(y/N/e): y
✅ 命令执行成功
```

---

## ✏️ 命令编辑示例

```bash
$ ai create a file named test.txt

生成的命令：
touch test.txt

[?] 是否执行此命令？(y/N/e): e
# 打开编辑器，修改命令为：
echo. > test.txt

Edited command: echo. > test.txt
[?] Execute this command? (y/N): y
✅ 命令执行成功
```

---

## 💬 多轮对话使用指南

### 自动上下文记忆

v3.0 的上下文记忆功能是**自动启用**的，无需特殊操作。系统会自动保留最近 5 轮对话并传递给 LLM。

### 基本示例

```bash
# 第一轮对话
$ ai create a directory named test
✅ 命令执行成功

# 第二轮对话（AI 自动记住上下文）
$ ai create a file inside it
# AI 知道"it"指的是 test 目录
✅ 命令执行成功

# 第三轮对话
$ ai list files in it
# AI 仍然知道"it"指的是 test 目录
✅ 命令执行成功
```

### 完整场景示例

```bash
# 场景：创建一个项目结构

$ ai create a directory named myproject
✅ 命令执行成功

$ ai create a README.md file inside it
# AI 知道"it"=myproject
✅ 命令执行成功

$ ai create a src folder inside it
✅ 命令执行成功

$ ai list all files in it
# 输出：myproject/README.md, myproject/src/
✅ 命令执行成功
```

### 相关命令

```bash
# 查看对话历史（最近 20 条）
ai conversation --show

# 清空对话上下文
ai conversation --clear

# 带美观模式的多轮对话
ai -b create a directory named project
ai -b create a README file inside it
ai -b add a src folder
```

### 技术细节

| 项目 | 说明 |
|-----|------|
| **上下文范围** | 最近 5 轮成功执行的对话 |
| **存储位置** | `~/.ai_shell/conversation.json` |
| **传递格式** | user/assistant 交替的消息格式 |
| **自动清理** | 超过 20 条记录时自动清理最早的记录 |

### 注意事项

- 上下文记忆依赖于命令的**成功执行**
- 如果命令执行失败或被取消，该轮对话不会被记录
- 使用 `ai conversation --clear` 可以手动清空上下文

---

## 🔧 配置管理

### 查看配置

```bash
ai config show
```

### 修改配置

```bash
# 修改模型
ai config set model gpt-4

# 启用美观模式
ai config set beauty_mode true

# 修改编辑器
ai config set editor vim

# 修改 API 地址
ai config set api_url https://api.openai.com/v1/chat/completions
```

### 交互式配置

```bash
ai config init
```

### 配置文件位置

- **Windows**: `C:\Users\你的用户名\.ai_shell_config.json`
- **Linux/macOS**: `~/.ai_shell_config.json`

---

## ❓ 常见问题

**Q: 提示 "command not found" 或 "找不到命令"？**

**A**:
1. 重启终端
2. 检查 PATH：`echo %PATH%`（Windows）或 `echo $PATH`（Linux/macOS）
3. 重新运行安装脚本
4. 确认二进制文件在系统路径中：`which ai`（Linux/macOS）

**Q: 报错 "API 密钥未设置"？**

**A**:
1. 运行 `ai config show` 检查配置
2. 运行 `ai config init` 重新配置
3. 重启终端

**Q: API 调用失败？**

**A**:
1. 检查 API 密钥是否正确
2. 检查网络连接
3. 验证 API 地址格式是否正确
4. 查看错误消息详情

**Q: 如何卸载？**

**A**:

**Windows**:
```bash
# 删除程序
del %USERPROFILE%\bin\ai.exe

# 删除数据（可选）
rmdir /s %USERPROFILE%\.ai_shell
```

**Linux/macOS**:
```bash
# 删除程序
sudo rm /usr/local/bin/ai

# 删除数据（可选）
rm -rf ~/.ai_shell
rm ~/.ai_shell_config.json
```

---

## 📊 v2.0 vs v3.0 对比

| 功能 | v2.0 | v3.0 |
|-----|:----:|:----:|
| 基础命令生成 | ✅ | ✅ |
| 智能缓存 | ✅ | ✅ |
| 自动重试 | ✅ | ✅ |
| 历史记录 | ✅ | ✅ |
| 美观输出 | ✅ | ✅ |
| 配置文件支持 | ❌ | ✅ |
| 命令编辑 | ❌ | ✅ |
| 上下文记忆 | ❌ | ✅ |

---

## 🔮 未来计划

### v3.1（计划中）
- [ ] 多语言支持
- [ ] 命令别名
- [ ] 自定义提示模板

### v3.2（计划中）
- [ ] 插件系统
- [ ] Web 界面预览

### v4.0（计划中）
- [ ] AI 对话模式增强
- [ ] 多轮上下文深度记忆
- [ ] 团队协作功能

---

## 📄 许可证

MIT License

---

## 📞 技术支持

详细文档请查看 `QUICKSTART.md`

---

**版本**：v3.0.0
**发布日期**：2026-03-09
**文件大小**：约 9MB
