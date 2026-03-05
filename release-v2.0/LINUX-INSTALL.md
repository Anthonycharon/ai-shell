# ai-shell Linux 安装指南

## 系统要求

- Linux (任何现代发行版)
- 有效的LLM API Key (OpenAI/DeepSeek/通义千问等)

---

## 安装步骤

### 方法1：系统级安装（推荐）

```bash
# 1. 复制程序到系统路径
sudo cp ai.exe /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 2. 设置环境变量（添加到 ~/.bashrc 或 ~/.zshrc）
echo 'export AI_SHELL_API_KEY="your_api_key_here"' >> ~/.bashrc
echo 'export AI_SHELL_API_URL="https://api.openai.com/v1/chat/completions"' >> ~/.bashrc
echo 'export AI_SHELL_MODEL="gpt-3.5-turbo"' >> ~/.bashrc

# 3. 重新加载配置
source ~/.bashrc

# 4. 测试
ai --help
```

### 方法2：用户级安装

```bash
# 1. 创建用户bin目录
mkdir -p ~/bin

# 2. 复制程序
cp ai.exe ~/bin/ai
chmod +x ~/bin/ai

# 3. 添加到PATH（如果~/bin不在PATH中）
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc

# 4. 设置环境变量
echo 'export AI_SHELL_API_KEY="your_api_key_here"' >> ~/.bashrc
echo 'export AI_SHELL_API_URL="https://api.openai.com/v1/chat/completions"' >> ~/.bashrc
echo 'export AI_SHELL_MODEL="gpt-3.5-turbo"' >> ~/.bashrc

# 5. 重新加载配置
source ~/.bashrc

# 6. 测试
ai --help
```

---

## API配置

### DeepSeek（推荐 - 性价比高）

```bash
export AI_SHELL_API_KEY="sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export AI_SHELL_API_URL="https://api.deepseek.com/chat/completions"
export AI_SHELL_MODEL="deepseek-chat"
```

### OpenAI

```bash
export AI_SHELL_API_KEY="sk-proj-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export AI_SHELL_API_URL="https://api.openai.com/v1/chat/completions"
export AI_SHELL_MODEL="gpt-3.5-turbo"
```

### 通义千问

```bash
export AI_SHELL_API_KEY="sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
export AI_SHELL_API_URL="https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions"
export AI_SHELL_MODEL="qwen-turbo"
```

---

## 使用方法

### 基础命令

```bash
# 文件操作
ai list files in current directory
ai create a directory named test
ai find files larger than 100MB

# 系统信息
ai show current time
ai show system memory usage
ai show disk space

# Git操作
ai show last 10 commits
ai create a new branch develop
ai show current branch status
```

### v2.0新功能

```bash
# 查看缓存统计
ai cache --stats

# 查看历史记录
ai history

# 清空缓存
ai cache --clear

# 清空历史
ai history --clear

# 查看帮助
ai --help
```

---

## 验证安装

```bash
# 1. 检查程序是否可执行
which ai
# 应该显示: /usr/local/bin/ai 或 ~/bin/ai

# 2. 检查环境变量
echo $AI_SHELL_API_KEY
# 应该显示你的API Key

# 3. 测试功能
ai --help
# 应该显示帮助信息

# 4. 测试命令生成
ai list files
# 应该生成命令并等待确认
```

---

## 不同Shell的配置

### Bash

```bash
# 编辑配置文件
nano ~/.bashrc

# 添加环境变量
export AI_SHELL_API_KEY="your_key"
export AI_SHELL_API_URL="your_url"
export AI_SHELL_MODEL="your_model"

# 保存后重新加载
source ~/.bashrc
```

### Zsh

```bash
# 编辑配置文件
nano ~/.zshrc

# 添加环境变量
export AI_SHELL_API_KEY="your_key"
export AI_SHELL_API_URL="your_url"
export AI_SHELL_MODEL="your_model"

# 保存后重新加载
source ~/.zshrc
```

### Fish

```bash
# 设置环境变量
set -Ux AI_SHELL_API_KEY "your_key"
set -Ux AI_SHELL_API_URL "your_url"
set -Ux AI_SHELL_MODEL "your_model"
```

---

## 数据存储

程序数据存储在：
```
~/.ai_shell/
├── cache.json      # 命令缓存
└── history.json    # 历史记录
```

---

## 卸载

```bash
# 删除程序
sudo rm /usr/local/bin/ai
# 或
rm ~/bin/ai

# 删除数据（可选）
rm -rf ~/.ai_shell

# 删除环境变量（手动编辑配置文件）
nano ~/.bashrc
# 删除相关的export行
```

---

## 常见问题

### Q: 提示"command not found"？

A:
```bash
# 检查程序位置
ls -l /usr/local/bin/ai
ls -l ~/bin/ai

# 检查PATH
echo $PATH

# 如果~/bin不在PATH中，添加：
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

### Q: 提示"permission denied"？

A:
```bash
# 添加执行权限
chmod +x /usr/local/bin/ai
# 或
chmod +x ~/bin/ai
```

### Q: 提示"AI_SHELL_API_KEY not set"？

A:
```bash
# 检查环境变量
echo $AI_SHELL_API_KEY

# 如果为空，重新设置
export AI_SHELL_API_KEY="your_key"

# 永久保存到配置文件
echo 'export AI_SHELL_API_KEY="your_key"' >> ~/.bashrc
source ~/.bashrc
```

### Q: 如何更新到新版本？

A:
```bash
# 下载新版本后，直接覆盖
sudo cp ai.exe /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 环境变量无需修改
```

---

## 不同发行版的注意事项

### Ubuntu/Debian

```bash
# 使用apt安装依赖（如果需要）
sudo apt update
sudo apt install curl

# 其他步骤相同
```

### CentOS/RHEL/Fedora

```bash
# 使用yum/dnf安装依赖（如果需要）
sudo yum install curl
# 或
sudo dnf install curl

# 其他步骤相同
```

### Arch Linux

```bash
# 使用pacman安装依赖（如果需要）
sudo pacman -S curl

# 其他步骤相同
```

---

## 安全建议

1. **保护API Key**
   ```bash
   # 设置配置文件权限
   chmod 600 ~/.bashrc
   ```

2. **不要在公共环境中暴露API Key**
   ```bash
   # 不要在命令历史中保存API Key
   # 使用配置文件而不是命令行
   ```

3. **定期更换API Key**

---

## 性能优化

### 启用缓存

缓存功能默认启用，常用命令会自动缓存，第二次执行时无需调用API。

### 查看缓存效果

```bash
# 第一次执行（调用API）
ai list files

# 第二次执行（从缓存读取，瞬间返回）
ai list files

# 查看缓存统计
ai cache --stats
```

---

## 高级用法

### 结合其他工具

```bash
# 与管道结合
ai list files | grep ".txt"

# 与脚本结合
#!/bin/bash
result=$(ai show disk space)
echo "Disk space: $result"
```

### 自定义别名

```bash
# 添加到 ~/.bashrc
alias ail='ai list files'
alias aih='ai history'
alias aic='ai cache --stats'
```

---

## 获取帮助

- 查看完整文档：`README.md`
- 查看快速入门：`QUICKSTART.md`
- 查看更新日志：`CHANGELOG.md`

---

**版本**: v2.0.0  
**更新日期**: 2026-03-05
