# ai-shell

🚀 **跨平台CLI工具**：将自然语言转换为Shell命令并执行

## 功能特性

- ✅ 自然语言转Shell命令
- ✅ 跨平台支持（Windows/macOS/Linux）
- ✅ 自动检测OS和Shell环境
- ✅ 安全确认机制（防止误执行）
- ✅ 零外部依赖（纯Go标准库）
- ✅ 单文件二进制（约2-3MB）

## 快速开始

### 1. 安装

**方法1：从源码编译**
```bash
git clone https://github.com/yourusername/ai-shell.git
cd ai-shell
go build -o ai main.go
```

**方法2：直接安装**
```bash
go install github.com/yourusername/ai-shell@latest
```

### 2. 配置

设置环境变量（必需）：

**Windows (PowerShell)**：
```powershell
$env:AI_SHELL_API_KEY="your_api_key_here"
```

**Windows (CMD)**：
```cmd
set AI_SHELL_API_KEY=your_api_key_here
```

**macOS/Linux**：
```bash
export AI_SHELL_API_KEY="your_api_key_here"
```

**可选配置**：
```bash
# 自定义API端点
export AI_SHELL_API_URL="https://api.deepseek.com/v1/chat/completions"

# 自定义模型
export AI_SHELL_MODEL="deepseek-chat"
```

### 3. 使用

```bash
# 基础用法
ai 列出当前目录的文件

# 更多示例
ai 查看系统内存使用情况
ai 找出当前目录下大于100M的文件
ai 创建一个名为test的目录
ai 查看最近10条Git提交记录
```

## 工作流程

1. **输入**：用户输入自然语言需求
2. **检测**：自动检测OS类型和Shell环境
3. **转换**：调用LLM API生成Shell命令
4. **展示**：高亮显示生成的命令
5. **确认**：等待用户确认（y/N）
6. **执行**：执行命令并实时显示输出

## 支持的环境

| 操作系统 | Shell环境 | 状态 |
|---------|----------|:----:|
| Windows | CMD | ✅ |
| Windows | PowerShell | ✅ |
| macOS | Bash | ✅ |
| macOS | Zsh | ✅ |
| Linux | Bash | ✅ |
| Linux | Zsh | ✅ |

## 兼容的LLM服务

- OpenAI (GPT-3.5/GPT-4)
- DeepSeek
- 通义千问
- 任何兼容OpenAI API格式的服务

## 安全特性

- ✅ 命令执行前必须用户确认
- ✅ 高亮显示生成的命令
- ✅ 支持取消执行（输入N）
- ✅ 错误处理完善

## 常见问题

**Q: 如何永久设置环境变量？**

A:
- Windows: 系统设置 → 环境变量
- macOS/Linux: 添加到 `~/.bashrc` 或 `~/.zshrc`

**Q: 支持哪些LLM服务？**

A: 支持所有兼容OpenAI API格式的服务，只需设置对应的API_URL和API_KEY。

**Q: 命令执行失败怎么办？**

A: 检查生成的命令是否正确，或尝试重新描述需求。

## 开发

```bash
# 克隆仓库
git clone https://github.com/yourusername/ai-shell.git
cd ai-shell

# 运行
go run main.go 你的需求

# 编译
go build -o ai main.go

# 测试
./ai 列出当前目录的文件
```

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

## 作者

Your Name
