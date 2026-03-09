# ai-shell v3.0 - AI Shell Assistant

🚀 **Advanced CLI Tool**: Natural Language → Shell Commands with Smart Features

## 🎉 What's New in v3.0

### Core Features

- ✅ **Natural Language to Shell Commands** - Just describe what you want
- 💾 **Smart Caching** - Frequently used commands cached locally (85% similarity matching)
- 🔄 **Auto-Retry** - Failed commands automatically corrected (up to 3 attempts)
- 📜 **History Tracking** - All commands logged with results
- 🎨 **Beautiful Output** - Colorful interface with emoji and progress indicators
- ⚙️ **Configuration Management** - Config file support with `ai config` command
- ✏️ **Command Editing** - Press 'e' to edit command before execution
- 💬 **Context Memory** - Multi-turn conversation support

---

## 📦 System Requirements

- **OS**: Linux (Ubuntu, Debian, CentOS, Fedora, Arch)
- **Required**: Valid LLM API Key (OpenAI/DeepSeek/Qwen)

---

## 🚀 Installation

### Automated Installation (Recommended)

```bash
# 1. Navigate to the linux folder
cd release-v3.0/linux

# 2. Run the installer
chmod +x install.sh
./install.sh

# 3. Restart terminal or run:
source ~/.ai-shell/.env

# 4. Test
ai --help
```

### Manual Installation

```bash
# 1. Copy program to system path
sudo cp ai /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 2. Create configuration directory
mkdir -p ~/.ai-shell

# 3. Create configuration file
cat > ~/.ai_shell_config.json << EOF
{
  "api_key": "your_api_key_here",
  "api_url": "https://api.deepseek.com/chat/completions",
  "model": "deepseek-chat",
  "beauty_mode": true,
  "editor": "vim"
}
EOF

# 4. Test
ai list files in current directory
```

---

## 🔑 Supported LLM Services

| Provider | API URL | Model Examples |
|----------|---------|----------------|
| **DeepSeek** (Recommended) | `https://api.deepseek.com/chat/completions` | `deepseek-chat` |
| **OpenAI** | `https://api.openai.com/v1/chat/completions` | `gpt-3.5-turbo`, `gpt-4` |
| **Qwen** | `https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions` | `qwen-turbo`, `qwen-plus` |

### Get API Keys

- **DeepSeek**: [platform.deepseek.com](https://platform.deepseek.com)
- **OpenAI**: [platform.openai.com](https://platform.openai.com)
- **Qwen**: [dashscope.aliyun.com](https://dashscope.aliyun.com)

---

## 🎯 Usage Examples

### Basic Commands

```bash
# File operations
ai list files in current directory
ai create a directory named test
ai find files larger than 100MB
ai delete all txt files

# System information
ai show current time
ai show system memory usage
ai show disk space
ai show CPU usage

# Git operations
ai show last 10 commits
ai create a new branch develop
ai show current branch status
ai commit all changes
```

### v3.0 New Features

```bash
# Configuration management
ai config show                         # Show current configuration
ai config set model gpt-4              # Change model
ai config set beauty_mode true         # Enable beautiful output
ai config init                         # Re-run interactive setup

# Beautiful mode
ai -b list files                       # Enable beautiful output
ai --beauty show memory

# Command editing
ai create a test file                  # Press 'e' to edit generated command

# Multi-turn conversation (context memory)
ai create a directory named test
ai create a file inside it             # AI knows "it" = test
ai list files in it                    # AI still remembers context
```

### Conversation Commands

```bash
# View conversation history (last 20 entries)
ai conversation --show

# Clear conversation context
ai conversation --clear
```

---

## 💬 Multi-turn Conversation Guide

### Automatic Context Memory

v3.0's context memory is **automatically enabled**. The system retains the last 5 successful conversations and passes them to the LLM.

### Basic Example

```bash
# First turn
$ ai create a directory named test
✅ Command executed successfully

# Second turn (AI automatically remembers context)
$ ai create a file inside it
# AI knows "it" refers to the test directory
✅ Command executed successfully

# Third turn
$ ai list files in it
# AI still knows "it" = test directory
✅ Command executed successfully
```

### Complete Scenario

```bash
# Scenario: Create a project structure

$ ai create a directory named myproject
✅ Success

$ ai create a README.md file inside it
# AI knows "it" = myproject
✅ Success

$ ai create a src folder inside it
✅ Success

$ ai list all files in it
# Output: myproject/README.md, myproject/src/
✅ Success
```

### Related Commands

```bash
# View conversation history (last 20 entries)
ai conversation --show

# Clear conversation context
ai conversation --clear

# With beautiful mode
ai -b create a directory named project
ai -b create a README file inside it
ai -b add a src folder
```

### Technical Details

| Item | Description |
|------|-------------|
| **Context Range** | Last 5 successfully executed conversations |
| **Storage Location** | `~/.ai_shell/conversation.json` |
| **Message Format** | Alternating user/assistant messages |
| **Auto Cleanup** | Automatically removes oldest entries beyond 20 |

### Notes

- Context memory depends on **successful command execution**
- If a command fails or is cancelled, it won't be recorded in context
- Use `ai conversation --clear` to manually clear context

---

## 💾 Smart Caching Example

```bash
$ ai list files in current directory
⏳ Calling LLM API...

Generated command:
ls -la

[?] Execute this command? (y/N/e): y
✅ Command executed successfully

# Second time - cached!
$ ai list files in current directory
💾 Found in cache:
ls -la

[?] Execute this command? (y/N/e): y
✅ Command executed successfully
```

---

## ✏️ Command Editing Example

```bash
$ ai create a file named test.txt

Generated command:
touch test.txt

[?] Execute this command? (y/N/e): e
# Opens editor, modify command to:
echo. > test.txt

Edited command: echo. > test.txt
[?] Execute this command? (y/N): y
✅ Command executed successfully
```

---

## 🔧 Configuration Management

### View Configuration

```bash
ai config show
```

### Modify Configuration

```bash
# Change model
ai config set model gpt-4

# Enable beauty mode
ai config set beauty_mode true

# Change editor
ai config set editor vim

# Change API URL
ai config set api_url https://api.openai.com/v1/chat/completions
```

### Interactive Setup

```bash
ai config init
```

### Configuration File Location

- **Linux/macOS**: `~/.ai_shell_config.json`

---

## ❓ FAQ

**Q: Command not found?**

**A**:
1. Restart terminal
2. Check PATH: `echo $PATH`
3. Re-run installation script
4. Verify binary is in system path: `which ai`

**Q: "API Key not set" error?**

**A**:
1. Run `ai config show` to check configuration
2. Run `ai config init` to reconfigure
3. Restart terminal

**Q: API call failed?**

**A**:
1. Check API Key is correct
2. Check network connection
3. Verify API URL format
4. Check error message details

**Q: How to uninstall?**

**A**:
```bash
# Delete program
sudo rm /usr/local/bin/ai

# Delete data (optional)
rm -rf ~/.ai_shell
rm ~/.ai_shell_config.json
```

---

## 📊 v2.0 vs v3.0 Comparison

| Feature | v2.0 | v3.0 |
|---------|:----:|:----:|
| Basic command generation | ✅ | ✅ |
| Smart caching | ✅ | ✅ |
| Auto-retry | ✅ | ✅ |
| History tracking | ✅ | ✅ |
| Beautiful output | ✅ | ✅ |
| Configuration file support | ❌ | ✅ |
| Command editing | ❌ | ✅ |
| Context memory | ❌ | ✅ |

---

## 🔮 Roadmap

### v3.1 (Planned)
- [ ] Multi-language support
- [ ] Command aliases
- [ ] Custom prompt templates

### v3.2 (Planned)
- [ ] Plugin system
- [ ] Web interface preview

### v4.0 (Planned)
- [ ] Enhanced AI conversation mode
- [ ] Deep context memory for multi-turn dialogue
- [ ] Team collaboration features

---

## 📄 License

MIT License

---

## 📞 Support

For detailed documentation, see the main `README_CN.md` in the parent directory.

---

**Version**: v3.0.0
**Release Date**: 2026-03-09
**File Size**: ~9MB
