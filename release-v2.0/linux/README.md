# ai-shell v2.0 - AI Shell Assistant

🚀 **Advanced CLI Tool**: Natural Language → Shell Commands with Smart Features

## 🎉 What's New in v2.0

### Core Features

- ✅ **Natural Language to Shell Commands** - Just describe what you want
- 💾 **Smart Caching** - Frequently used commands cached locally (85% similarity matching)
- 🔄 **Auto-Retry** - Failed commands automatically corrected (up to 3 attempts)
- 📜 **History Tracking** - All commands logged with results
- 🎨 **Beautiful Output** - Colorful interface with emoji and progress indicators

---

## 📦 System Requirements

- **OS**: Windows 10/11, macOS, Linux
- **Required**: Valid LLM API Key (OpenAI/DeepSeek/Qwen)

---

## 🚀 Quick Installation (Windows)

1. **Extract files** to any directory
2. **Right-click** `install.ps1` → "Run with PowerShell"
3. **Enter your API configuration**:
   - API Key (required)
   - API URL (optional, defaults to OpenAI)
   - Model name (optional, auto-detected)
4. **Restart terminal**
5. **Test**: `ai list files in current directory`

### Linux Automated Installation (Recommended)

```bash
# 1. Navigate to the linux folder
cd release-v2.0/linux

# 2. Run the installer
chmod +x install.sh
./install.sh

# 3. Restart terminal or run:
source ~/.ai-shell/.env

# 4. Test
ai --help
```

### Linux Manual Installation

```bash
# 1. Copy program to system path
sudo cp ai /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# 2. Create configuration directory
mkdir -p ~/.ai-shell

# 3. Create configuration file
cat > ~/.ai-shell/.env << EOF
AI_SHELL_API_KEY="your_api_key_here"
AI_SHELL_API_URL="https://api.deepseek.com/chat/completions"
AI_SHELL_MODEL="deepseek-chat"
EOF

# 4. Load configuration (or restart terminal)
source ~/.ai-shell/.env

# 5. Test
ai list files in current directory
```

---

## 🔑 Supported LLM Services

| Provider | API URL | Model Examples |
|----------|---------|----------------|
| **OpenAI** | `https://api.openai.com/v1/chat/completions` | `gpt-3.5-turbo`, `gpt-4` |
| **DeepSeek** | `https://api.deepseek.com/chat/completions` | `deepseek-chat` |
| **Qwen** | `https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions` | `qwen-turbo`, `qwen-plus` |

### Get API Keys

- **OpenAI**: [platform.openai.com](https://platform.openai.com)
- **DeepSeek**: [platform.deepseek.com](https://platform.deepseek.com)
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

# Network operations
ai test network connection
ai show local IP address
ai download file from URL
```

### New Features (v2.0)

```bash
# View cache statistics
ai cache --stats

# View command history
ai history

# Clear cache
ai cache --clear

# Clear history
ai history --clear

# Show help
ai --help
```

---

## 💾 Smart Caching Example

```bash
$ ai list files in current directory
⏳ Calling LLM API...

Generated command:
dir

[?] Execute this command? (y/N): y
✅ Command executed successfully

# Second time - cached!
$ ai list files in current directory
💾 Found in cache:
dir

[?] Execute this command? (y/N): y
✅ Command executed successfully
```

---

## 🔄 Auto-Retry Example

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

---

## 📜 History Example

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

---

## 🔧 Configuration

### Method 1: Re-run Installation Script

```bash
powershell -ExecutionPolicy Bypass -File install.ps1
```

### Method 2: Manual Environment Variables

1. Press `Win + R`, type `sysdm.cpl`
2. Advanced → Environment Variables
3. Edit user variables:
   - `AI_SHELL_API_KEY`
   - `AI_SHELL_API_URL`
   - `AI_SHELL_MODEL`
4. Restart terminal

### Method 3: PowerShell Commands

```powershell
[Environment]::SetEnvironmentVariable("AI_SHELL_API_KEY", "new_key", "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_API_URL", "new_url", "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_MODEL", "new_model", "User")
```

---

## ❓ FAQ

**Q: Command not found?**

A:
1. Restart terminal
2. Check PATH: `echo %PATH%`
3. Re-run installation script

**Q: "AI_SHELL_API_KEY not set" error?**

A:
1. Check environment variable: `echo %AI_SHELL_API_KEY%`
2. Re-run installation script
3. Restart terminal

**Q: API call failed?**

A:
1. Check API Key is correct
2. Check network connection
3. Verify API URL format
4. Check error message details

**Q: How to uninstall?**

A:
```bash
# Delete program
del %USERPROFILE%\bin\ai.exe

# Delete data (optional)
rmdir /s %USERPROFILE%\.ai_shell

# Remove environment variables (optional)
# Via Environment Variables GUI
```

---

## ⚠️ Important Notes

1. **Data Storage**:
   - Windows: `%USERPROFILE%\.ai_shell\`
   - macOS/Linux: `~/.ai_shell/`

2. **Cache Files**:
   - `cache.json` - Command cache
   - `history.json` - Command history

3. **Privacy**:
   - All data stored locally
   - No data uploaded to any server

4. **Compatibility**:
   - Fully backward compatible with v1.0
   - Can coexist with v1.0 (use different filenames)

---

## 📊 v1.0 vs v2.0

| Feature | v1.0 | v2.0 |
|---------|:----:|:----:|
| Basic command generation | ✅ | ✅ |
| Smart caching | ❌ | ✅ |
| Auto-retry | ❌ | ✅ |
| History tracking | ❌ | ✅ |
| Beautiful output | ⚪ Basic | ✅ Full |
| Subcommands | ❌ | ✅ |
| File size | 8.5MB | 8.6MB |

---

## 🔮 Roadmap

### v2.1 (Planned)
- [ ] Config file support (~/.ai_shell_config)
- [ ] Command edit feature (e option)
- [ ] Multi-language support

### v2.2 (Planned)
- [ ] Plugin system
- [ ] Custom prompt templates
- [ ] Command aliases

### v3.0 (Planned)
- [ ] AI conversation mode
- [ ] Context memory
- [ ] Web interface

---

## 📄 License

MIT License

---

## 📞 Support

For detailed documentation, see `QUICKSTART.md`

---

**Version**: v2.0.0  
**Release Date**: 2026-03-04  
**File Size**: 8.6MB
