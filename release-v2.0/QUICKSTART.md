# Quick Start Guide - ai-shell v2.0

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

2. API URL (Optional, press Enter for OpenAI)
   Enter API URL: [press Enter or paste URL]

3. Model Name (Optional, press Enter for auto-detect)
   Enter Model Name: [press Enter or type model name]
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

---

## 🎯 New Features Quick Reference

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

### Help
```bash
ai --help          # Show help message
```

---

## 🔑 API Configuration Examples

### OpenAI
```
API Key: sk-proj-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
API URL: https://api.openai.com/v1/chat/completions
Model: gpt-3.5-turbo
```

### DeepSeek (Recommended - Cost-effective)
```
API Key: sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
API URL: https://api.deepseek.com/chat/completions
Model: deepseek-chat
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

---

## 🐛 Troubleshooting

### "Command not found"
```bash
# Check if ai is in PATH
where ai

# If not found, re-run install.ps1
```

### "API Key not set"
```bash
# Check environment variable
echo %AI_SHELL_API_KEY%

# If empty, re-run install.ps1
```

### "API call failed"
- Check internet connection
- Verify API Key is correct
- Check API URL format

---

## 📚 More Information

- Full documentation: `README.md`
- Changelog: `CHANGELOG.md`
- License: `LICENSE`

---

**Need Help?** Check the FAQ section in README.md
