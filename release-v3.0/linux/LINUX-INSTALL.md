# ai-shell v3.0 Linux 安装指南

## 快速安装

### 方法 1：自动安装（推荐）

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

### 方法 2：手动安装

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

## 系统要求

- **操作系统**：Linux（Ubuntu、Debian、CentOS、Fedora、Arch）
- **必需**：有效的 LLM API 密钥（OpenAI/DeepSeek/通义千问）

## 获取 API 密钥

- **DeepSeek**（推荐）：[platform.deepseek.com](https://platform.deepseek.com)
- **OpenAI**：[platform.openai.com](https://platform.openai.com)
- **通义千问**：[dashscope.aliyun.com](https://dashscope.aliyun.com)

## 配置管理

安装完成后，可以使用以下命令管理配置：

```bash
# 查看配置
ai config show

# 修改配置
ai config set model gpt-4
ai config set beauty_mode true

# 重新配置
ai config init
```

## 多轮对话

v3.0 支持多轮对话，AI 会自动记住之前的对话内容：

```bash
# 第一轮
ai create a directory named test

# 第二轮（AI 知道"it"指的是 test）
ai create a file inside it
```

## 卸载

```bash
# 删除程序
sudo rm /usr/local/bin/ai

# 删除数据（可选）
rm -rf ~/.ai_shell
rm ~/.ai_shell_config.json
```
