# ai-shell v3.0 更新日志

## [v3.0.0] - 2026-03-09

### 🎉 重大更新

这是 ai-shell 的又一次重大版本更新，在 v2.0 的基础上添加了三个核心新功能，并修复了 Windows 平台上的配置文件兼容性问题。

---

## ✨ 新增功能

### 1. ⚙️ 配置文件管理

**功能描述**：
- 支持 JSON 格式的配置文件（`~/.ai_shell_config.json`）
- `ai config` 命令管理配置
- 支持交互式配置初始化

**使用方法**：
```bash
# 查看配置
ai config show

# 修改配置
ai config set model gpt-4
ai config set beauty_mode true
ai config set editor vim

# 交互式配置
ai config init
```

**配置项**：
- `api_key` - LLM API 密钥
- `api_url` - API 端点地址
- `model` - 模型名称
- `beauty_mode` - 是否启用美观输出
- `editor` - 默认编辑器

**技术实现**：
- 新增 `config.go` 模块
- 支持 UTF-8/UTF-16 BOM 兼容
- 向后兼容环境变量方式

---

### 2. ✏️ 命令编辑功能

**功能描述**：
- 在执行命令前可以编辑生成的命令
- 支持全编辑器编辑和简单行编辑
- 优先使用配置的编辑器，回退到环境变量

**使用方法**：
```bash
ai create a file named test.txt

# 生成命令后，提示：
[?] 是否执行此命令？(y/N/e): e

# 打开编辑器，修改后保存
```

**编辑器选择优先级**：
1. 配置的 `editor` 值
2. `$EDITOR` 环境变量
3. 简单行编辑模式

**技术实现**：
- 新增 `editor.go` 模块
- 使用临时文件进行编辑
- 支持 Windows/Linux/macOS 各平台

---

### 3. 💬 上下文记忆（多轮对话）

**功能描述**：
- 自动保留最近 5 轮成功执行的对话
- 将上下文传递给 LLM，实现连续对话
- AI 能够理解代词（如"it"）指代的对象

**使用方法**：
```bash
# 第一轮
$ ai create a directory named test
✅ 命令执行成功

# 第二轮（AI 自动记住上下文）
$ ai create a file inside it
# AI 知道"it"指的是 test 目录
✅ 命令执行成功

# 查看对话历史
$ ai conversation --show

# 清空对话上下文
$ ai conversation --clear
```

**技术实现**：
- `storage.go` 新增对话存储功能
- `conversation.json` 存储对话记录
- `buildPrompt()` 追加上下文消息
- 最多保留 20 条对话记录

---

### 4. 🔧 UTF-8 BOM 兼容修复

**问题描述**：
- Windows PowerShell 的 `Out-File` 默认写入 UTF-8 BOM
- Go 的 `json.Unmarshal` 无法解析带 BOM 的 JSON

**解决方案**：
- Go 代码自动检测并去除 BOM 标记
- install.ps1 使用 `-NoNewline` 参数避免写入 BOM
- 同时兼容 UTF-16 LE 编码（PowerShell 默认）

**受影响版本**：
- 修复了 `ai config show` 在 Windows 上的报错问题

---

## 🎨 美化输出增强

**新增内容**：
- 更新帮助信息，添加 config 和 conversation 命令说明
- 多轮对话使用示例文档
- README 中的详细使用指南

---

## 🔧 技术改进

### 代码结构

**新增文件**：
- `config.go` - 配置管理（ConfigManager）
- `editor.go` - 命令编辑（EditCommand, ConfirmAndEdit）

**修改文件**：
- `main.go` - 添加 handleConfig(), handleConversation()
- `ui.go` - 添加 config/conversation 帮助信息
- `storage.go` - 添加 SaveConversation(), GetRecentConversations()
- `install.ps1` - 支持配置生成，避免 BOM 写入

### 性能优化

- 上下文消息限制为最近 5 轮
- 对话记录限制为 20 条
- 配置加载后缓存到内存

---

## 📊 对比 v2.0

| 功能 | v2.0 | v3.0 |
|-----|:----:|:----:|
| 基础命令生成 | ✅ | ✅ |
| 智能缓存 | ✅ | ✅ |
| 自动重试 | ✅ | ✅ |
| 历史记录 | ✅ | ✅ |
| 美化输出 | ✅ | ✅ |
| 配置文件支持 | ❌ | ✅ |
| 命令编辑 | ❌ | ✅ |
| 上下文记忆 | ❌ | ✅ |
| BOM 兼容修复 | ❌ | ✅ |

---

## 🚀 使用示例

### 配置管理

```bash
$ ai config show

[CONFIG] Current Configuration
--------------------------------------------------
  Config File:  C:\Users\user\.ai_shell_config.json
  API Key:      sk-c****8a72
  API URL:      https://api.deepseek.com/chat/completions
  Model:        deepseek-chat
  Beauty Mode:  true
  Editor:       vim
--------------------------------------------------
```

### 多轮对话

```bash
# 场景：创建项目结构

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

# 查看对话历史
$ ai conversation --show
```

### 命令编辑

```bash
$ ai create a file named test.txt

Generated command:
touch test.txt

[?] 是否执行此命令？(y/N/e): e

# 打开 vim 编辑器
# 修改命令为：echo. > test.txt
# 保存退出

Edited command: echo. > test.txt
[?] Execute this command? (y/N): y
✅ 命令执行成功
```

---

## 📝 升级指南

### 从 v2.0 升级到 v3.0

**Windows 用户**：
1. 运行新的 `install.ps1` 脚本
2. 脚本会自动迁移配置到 JSON 格式
3. 环境变量仍然兼容，无需重新配置

**Linux 用户**：
1. 运行新的 `install.sh` 脚本
2. 或直接替换二进制文件：
   ```bash
   sudo cp ai /usr/local/bin/ai
   sudo chmod +x /usr/local/bin/ai
   ```
3. 手动创建配置文件：
   ```bash
   cat > ~/.ai_shell_config.json << EOF
   {
     "api_key": "你的 API 密钥",
     "api_url": "https://api.deepseek.com/chat/completions",
     "model": "deepseek-chat",
     "beauty_mode": true,
     "editor": "vim"
   }
   EOF
   ```

---

## ⚠️ 注意事项

1. **数据存储位置**：
   - Windows: `%USERPROFILE%\.ai_shell\`
   - macOS/Linux: `~/.ai_shell/`

2. **配置文件位置**：
   - 所有平台：`~/.ai_shell_config.json`

3. **缓存文件**：
   - `cache.json` - 命令缓存
   - `history.json` - 历史记录
   - `conversation.json` - 对话上下文（新增）

4. **隐私**：
   - 所有数据存储在本地
   - 不会上传到任何服务器

5. **兼容性**：
   - 完全向后兼容 v2.0
   - 环境变量仍然有效（向后兼容）

---

## 🐛 已知问题

1. **网络依赖**：
   - 首次使用仍需调用 LLM API
   - 缓存命中后无需网络

2. **上下文记忆**：
   - 仅保留最近 5 轮成功执行的对话
   - 失败的命令不会被记录到上下文

3. **编辑器兼容性**：
   - 某些编辑器可能不支持临时文件编辑
   - 可以使用简单行编辑模式作为备选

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

MIT License - 与之前版本相同

---

## 👥 贡献者

感谢所有为 ai-shell v3.0 做出贡献的开发者！

---

**版本**: v3.0.0
**发布日期**: 2026-03-09
**文件大小**: ~9MB
