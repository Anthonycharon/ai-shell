# ai-shell v2.0 更新日志

## [v2.0.0] - 2026-03-04

### 🎉 重大更新

这是ai-shell的重大版本更新，添加了三个核心高级特性，大幅提升用户体验和实用性。

---

## ✨ 新增功能

### 1. 💾 智能缓存系统

**功能描述**：
- 自动缓存常用命令到本地JSON文件
- 智能模糊匹配（相似度>85%）
- 减少API调用，提升响应速度

**使用方法**：
```bash
# 查看缓存统计
ai cache --stats

# 清空缓存
ai cache --clear
```

**技术实现**：
- 使用Levenshtein距离算法计算相似度
- JSON文件存储（~/.ai_shell/cache.json）
- 自动记录使用次数和成功率

---

### 2. 🔄 自我纠错功能

**功能描述**：
- 命令执行失败后自动重试
- 将错误信息发送给LLM生成修正命令
- 最多重试3次，智能修复

**工作流程**：
```
1. 执行命令
2. 如果失败（exit code != 0）：
   - 捕获错误信息
   - 发送给LLM请求修正
   - 显示新命令并确认
   - 重新执行
3. 最多重试3次
```

**用户体验**：
- 自动显示重试进度
- 彩色错误提示
- 用户可随时取消重试

---

### 3. 📜 历史记录系统

**功能描述**：
- 记录所有执行的命令
- 包含执行结果和错误信息
- 表格化美观展示

**使用方法**：
```bash
# 查看历史记录（最近50条）
ai history

# 清空历史记录
ai history --clear
```

**记录内容**：
- 用户输入
- 生成的命令
- 执行时间
- 退出码
- 错误信息（如果有）

---

### 4. 🎨 美化输出

**新增元素**：
- ✅ 彩色输出（绿色=成功，红色=错误，黄色=警告）
- ✅ Emoji图标（💾 🔄 📜 ✅ ❌）
- ✅ 进度提示（"正在调用API..."）
- ✅ 表格展示历史记录
- ✅ 启动横幅

**颜色方案**：
- 绿色：成功、缓存命中
- 红色：错误、失败
- 黄色：警告、确认提示
- 青色：信息、标题
- 灰色：次要信息

---

## 🔧 技术改进

### 代码结构重构

**新增文件**：
- `storage.go` - 存储管理（缓存+历史）
- `retry.go` - 错误重试逻辑
- `ui.go` - 美化输出

**优化**：
- 模块化设计，职责清晰
- 零外部依赖（使用JSON存储）
- 完善的错误处理

### 性能优化

- 缓存命中时跳过API调用
- 智能相似度匹配算法
- 历史记录限制（最多1000条）

---

## 📊 对比v1.0

| 特性 | v1.0 | v2.0 |
|-----|:----:|:----:|
| 基础命令生成 | ✅ | ✅ |
| 智能缓存 | ❌ | ✅ |
| 自我纠错 | ❌ | ✅ |
| 历史记录 | ❌ | ✅ |
| 美化输出 | ⚪ 基础 | ✅ 完整 |
| 子命令 | ❌ | ✅ |
| 文件大小 | 8.5MB | 8.6MB |

---

## 🚀 使用示例

### 基础使用（与v1.0相同）
```bash
ai list files in current directory
ai show system memory usage
ai create a directory named test
```

### 新功能使用

**查看缓存统计**：
```bash
$ ai cache --stats

📊 Cache Statistics
────────────────────────────────────────
Total cached commands: 15
Total cache hits:      42
Average uses per cmd:  2.80
────────────────────────────────────────
```

**查看历史记录**：
```bash
$ ai history

📜 Command History
────────────────────────────────────────────────────────────────────────────────────────────────────
#    Time                      Command                                  Status      Input
────────────────────────────────────────────────────────────────────────────────────────────────────
1    2026-03-04 19:30:15      dir                                      ✓ Success   list files
2    2026-03-04 19:31:22      time /t                                  ✓ Success   show time
3    2026-03-04 19:32:10      mkdir test                               ✗ Failed    create test dir
     └─ Error: A subdirectory or file test already exists.
────────────────────────────────────────────────────────────────────────────────────────────────────
Total: 3 commands
```

**自动重试示例**：
```bash
$ ai create a file named test.txt

Generated command:
touch test.txt

[?] Execute this command? (y/N): y
⏳ Executing command...
❌ Command failed. Attempting to fix...
Error: 'touch' is not recognized as an internal or external command

🔄 Generated new command:
echo. > test.txt

[?] Execute this command? (y/N): y
⏳ Executing command...
✅ Command executed successfully
```

---

## 📝 升级指南

### 从v1.0升级到v2.0

1. **下载新版本**：
   - 下载 `ai-v2.exe`（或对应平台版本）

2. **替换旧版本**：
   ```bash
   # Windows
   copy ai-v2.exe %USERPROFILE%\bin\ai.exe

   # macOS/Linux
   cp ai-v2 /usr/local/bin/ai
   ```

3. **测试新功能**：
   ```bash
   ai --help
   ai cache --stats
   ai history
   ```

4. **环境变量**：
   - 无需修改，与v1.0完全兼容

---

## ⚠️ 注意事项

1. **数据存储位置**：
   - Windows: `%USERPROFILE%\.ai_shell\`
   - macOS/Linux: `~/.ai_shell/`

2. **缓存文件**：
   - `cache.json` - 命令缓存
   - `history.json` - 历史记录

3. **隐私**：
   - 所有数据存储在本地
   - 不会上传到任何服务器

4. **兼容性**：
   - 完全向后兼容v1.0
   - 可以与v1.0共存（使用不同文件名）

---

## 🐛 已知问题

1. **网络依赖**：
   - 首次使用仍需调用LLM API
   - 缓存命中后无需网络

2. **缓存准确性**：
   - 相似度匹配可能不完美
   - 可以手动清空缓存重新生成

---

## 🔮 未来计划

### v2.1（计划中）
- [ ] 配置文件支持（~/.ai_shell_config）
- [ ] 命令编辑功能（e选项）
- [ ] 多语言支持

### v2.2（计划中）
- [ ] 插件系统
- [ ] 自定义Prompt模板
- [ ] 命令别名

### v3.0（计划中）
- [ ] AI对话模式
- [ ] 上下文记忆
- [ ] Web界面

---

## 📄 许可证

MIT License - 与v1.0相同

---

## 👥 贡献者

感谢所有为ai-shell v2.0做出贡献的开发者！

---

**版本**: v2.0.0
**发布日期**: 2026-03-04
**文件大小**: 8.6MB
