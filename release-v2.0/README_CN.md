# ai-shell v2.0 - AI 命令行助手

🚀 **高级 CLI 工具**：自然语言 → Shell 命令，智能生成

---

## 🎉 v2.0 新功能

### 核心特性

- ✅ **自然语言转 Shell 命令** - 只需描述你想要做什么
- 💾 **智能缓存** - 常用命令本地缓存（85% 相似度匹配）
- 🔄 **自动重试** - 失败命令自动修正（最多 3 次尝试）
- 📜 **历史记录** - 所有命令带结果记录
- 🎨 **美观输出** - 彩色界面，带 emoji 和进度指示器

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
   - API 地址（可选，默认使用 DeepSeek）
   - 模型名称（可选，自动检测）
4. **重启终端**
5. **测试**：`ai list files in current directory`

### Linux 安装

#### 方法 1：自动安装（推荐）

```bash
# 1. 进入 linux 目录
cd release-v2.0/linux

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
cat > ~/.ai-shell/.env << EOF
AI_SHELL_API_KEY="你的 API 密钥"
AI_SHELL_API_URL="https://api.deepseek.com/chat/completions"
AI_SHELL_MODEL="deepseek-chat"
EOF

# 4. 加载配置（或重启终端）
source ~/.ai-shell/.env

# 5. 测试
ai list files in current directory
```

### macOS 安装

```bash
# 1. 复制程序到系统路径
sudo cp ai /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 2. 设置环境变量（添加到 ~/.bashrc 或 ~/.zshrc）
export AI_SHELL_API_KEY="你的 API 密钥"
export AI_SHELL_API_URL="https://api.deepseek.com/chat/completions"
export AI_SHELL_MODEL="deepseek-chat"

# 3. 重新加载配置
source ~/.bashrc  # 或 source ~/.zshrc

# 4. 测试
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

# 网络操作
ai test network connection             # 测试网络连接
ai show local IP address               # 显示本地 IP 地址
ai download file from URL              # 从 URL 下载文件
```

### v2.0 新功能

```bash
# 查看缓存统计
ai cache --stats

# 查看命令历史
ai history

# 清除缓存
ai cache --clear

# 清除历史
ai history --clear

# 显示帮助
ai --help
```

---

## 💾 智能缓存示例

```bash
$ ai list files in current directory
⏳ 正在调用 LLM API...

生成的命令：
ls -la

[?] 是否执行此命令？(y/N): y
✅ 命令执行成功

# 第二次 - 使用缓存！
$ ai list files in current directory
💾 缓存中找到：
ls -la

[?] 是否执行此命令？(y/N): y
✅ 命令执行成功
```

---

## 🔄 自动重试示例

```bash
$ ai create a file named test.txt

生成的命令：
touch test.txt

[?] 是否执行此命令？(y/N): y
⏳ 正在执行命令...
❌ 命令失败，正在尝试修复...
错误：'touch' 不是内部或外部命令

🔄 重试 1/3...

生成新命令：
echo. > test.txt

[?] 是否执行此命令？(y/N): y
⏳ 正在执行命令...
✅ 命令执行成功
```

---

## 📜 历史记录示例

```bash
$ ai history

📜 命令历史
────────────────────────────────────────────────────────────────────────────────────────────────────
#    时间                      命令                                  状态        输入
────────────────────────────────────────────────────────────────────────────────────────────────────
1    2026-03-05 14:30:15      ls -la                               ✓ 成功      列出文件
2    2026-03-05 14:31:22      time /t                              ✓ 成功      显示时间
3    2026-03-05 14:32:10      mkdir test                           ✗ 失败      创建测试目录
     └─ 错误：子目录或文件 test 已存在。
────────────────────────────────────────────────────────────────────────────────────────────────────
总计：3 条命令
```

---

## 🔧 配置管理

### 方法 1：重新运行安装脚本

**Windows**:
```bash
powershell -ExecutionPolicy Bypass -File install.ps1
```

**Linux/macOS**:
```bash
./install.sh
```

### 方法 2：手动设置环境变量

**Windows**:
1. 按 `Win + R`，输入 `sysdm.cpl`
2. 高级 → 环境变量
3. 编辑用户变量：
   - `AI_SHELL_API_KEY`
   - `AI_SHELL_API_URL`
   - `AI_SHELL_MODEL`
4. 重启终端

**Linux/macOS**:
```bash
# 编辑配置文件
nano ~/.ai-shell/.env

# 或添加到 shell 配置文件（~/.bashrc 或 ~/.zshrc）
export AI_SHELL_API_KEY="你的 API 密钥"
export AI_SHELL_API_URL="https://api.deepseek.com/chat/completions"
export AI_SHELL_MODEL="deepseek-chat"

# 重新加载
source ~/.bashrc  # 或 source ~/.zshrc
```

### 方法 3：PowerShell 命令（Windows）

```powershell
[Environment]::SetEnvironmentVariable("AI_SHELL_API_KEY", "新密钥", "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_API_URL", "新地址", "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_MODEL", "新模型", "User")
```

---

## ❓ 常见问题

**Q: 提示 "command not found" 或 "找不到命令"？**

**A**:
1. 重启终端
2. 检查 PATH：`echo %PATH%`（Windows）或 `echo $PATH`（Linux/macOS）
3. 重新运行安装脚本
4. 确认二进制文件在系统路径中：`which ai`（Linux/macOS）

**Q: 报错 "AI_SHELL_API_KEY not set" 或 "API 密钥未设置"？**

**A**:
1. 检查环境变量：`echo %AI_SHELL_API_KEY%`（Windows）或 `echo $AI_SHELL_API_KEY`（Linux/macOS）
2. 如果为空，重新运行安装脚本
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
```

---

## ⚠️ 重要说明

1. **数据存储位置**：
   - Windows：`%USERPROFILE%\.ai_shell\`
   - macOS/Linux：`~/.ai_shell/`

2. **缓存文件**：
   - `cache.json` - 命令缓存
   - `history.json` - 命令历史

3. **隐私保护**：
   - 所有数据本地存储
   - 不会上传任何数据到服务器

4. **兼容性**：
   - 完全向后兼容 v1.0
   - 可与 v1.0 共存（使用不同的文件名）

---

## 📊 v1.0 vs v2.0 对比

| 功能 | v1.0 | v2.0 |
|-----|:----:|:----:|
| 基础命令生成 | ✅ | ✅ |
| 智能缓存 | ❌ | ✅ |
| 自动重试 | ❌ | ✅ |
| 历史记录 | ❌ | ✅ |
| 美观输出 | ⚪ 基础 | ✅ 完整 |
| 子命令 | ❌ | ✅ |
| 文件大小 | 8.5MB | 8.6MB |

---

## 🔮 开发路线图

### v2.1（计划中）
- [ ] 配置文件支持（~/.ai_shell_config）
- [ ] 命令编辑功能（e 选项）
- [ ] 多语言支持

### v2.2（计划中）
- [ ] 插件系统
- [ ] 自定义提示模板
- [ ] 命令别名

### v3.0（计划中）
- [ ] AI 对话模式
- [ ] 上下文记忆
- [ ] Web 界面

---

## 📄 许可证

MIT License

---

## 📞 技术支持

详细文档请查看 `QUICKSTART.md`

---

**版本**：v2.0.0
**发布日期**：2026-03-05
**文件大小**：8.6MB
