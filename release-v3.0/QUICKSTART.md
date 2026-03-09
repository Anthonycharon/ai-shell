# Quick Start Guide - ai-shell v3.0

## 🚀 5-Minute Setup

### Step 1: Install (Windows)

1. Extract all files to any directory
2. Right-click `install.ps1` → "Run with PowerShell"
3. Follow the prompts

### Step 2: Configure API

When prompted, enter:

```
1. API Key (Required)
   Enter API Key: sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx

2. API URL (Optional, press Enter for DeepSeek)
   Enter API URL: [press Enter or paste URL]

3. Model Name (Optional, press Enter for auto-detect)
   Enter Model Name: [press Enter or type model name]

4. Beauty Mode (Optional)
   Enable beautiful output mode? (y/N): y

5. Editor (Optional)
   Enter default editor: vim
```

### Step 3: Restart Terminal

Close and reopen your terminal window.

### Step 4: Test

```bash
ai list files in current directory
```

---

## 💡 Quick Examples

### File Operations
```bash
ai list files
ai create directory named test
ai find large files
ai delete temp files
```

### System Info
```bash
ai show time
ai show memory
ai show disk space
```

### Git Commands
```bash
ai show git status
ai show recent commits
ai create new branch
```

### Multi-turn Conversation (New!)
```bash
# First turn
ai create a directory named test

# Second turn (AI remembers context)
ai create a file inside it
# AI knows "it" = test directory

# Third turn
ai list files in it
# AI still remembers context
```

---

## 🎯 New Features Quick Reference

### Configuration Management (v3.0 New!)
```bash
ai config show              # View current configuration
ai config set model gpt-4   # Change model
ai config set beauty_mode true  # Enable beauty mode
ai config init              # Re-run interactive setup
```

### Cache Management
```bash
ai cache --stats    # View cache statistics
ai cache --clear    # Clear cache
```

### History Management
```bash
ai history          # View command history
ai history --clear  # Clear history
```

### Conversation Management (v3.0 New!)
```bash
ai conversation --show    # View recent conversations
ai conversation --clear   # Clear conversation context
```

### Command Editing (v3.0 New!)
```bash
ai create a test file
# When prompted, press 'e' to edit the generated command
```

### Beauty Mode
```bash
ai -b list files       # Enable beautiful output
ai --beauty show memory
```

### Help
```bash
ai --help          # Show help message
```

---

## 🔑 API Configuration Examples

### DeepSeek (Recommended - Cost-effective)
```
API Key: sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
API URL: https://api.deepseek.com/chat/completions
Model: deepseek-chat
```

### OpenAI
```
API Key: sk-proj-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
API URL: https://api.openai.com/v1/chat/completions
Model: gpt-3.5-turbo
```

### Qwen
```
API Key: sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
API URL: https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions
Model: qwen-turbo
```

---

## ⚡ Tips & Tricks

1. **Use Natural Language**: Don't worry about exact syntax
   - ✅ "show me files"
   - ✅ "list all files"
   - ✅ "what files are here"

2. **Cache Speeds Things Up**: Repeated commands are instant
   - First time: Calls API (~2-3 seconds)
   - Second time: From cache (instant)

3. **Auto-Retry Fixes Errors**: Failed commands are automatically corrected
   - No need to manually fix errors
   - Up to 3 automatic retry attempts

4. **Check History**: Review what you've done
   ```bash
   ai history
   ```

5. **Multi-turn Conversation**: AI remembers context
   ```bash
   ai create a directory named project
   ai create a README inside it    # "it" = project
   ai add a src folder inside it   # Still remembers
   ```

6. **Edit Commands**: Press 'e' to edit before execution
   ```bash
   ai create a file named test.txt
   # Press 'e' to modify the generated command
   ```

---

## 🐛 Troubleshooting

### "Command not found"
```bash
# Check if ai is in PATH
where ai      # Windows
which ai      # Linux/macOS

# If not found, re-run install script
```

### "API Key not set"
```bash
# Check configuration
ai config show

# Re-run interactive setup
ai config init
```

### "API call failed"
- Check internet connection
- Verify API Key is correct
- Check API URL format

### Config file parsing error (Windows)
```bash
# If you see "invalid character" error, the config file may have BOM
# Delete and recreate the config file:
del %USERPROFILE%\.ai_shell_config.json
ai config init
```

---

## 📚 More Information

- Full documentation: `README_CN.md`
- Linux installation: `linux/LINUX-INSTALL.md`
- Changelog: `CHANGELOG.md`
- License: `LICENSE`

---

**Need Help?** Check the FAQ section in README_CN.md
