# ai-shell v3.0 Installation Script
# Universal installer with configuration file support

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  ai-shell v3.0 Installer" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# 1. Create user bin directory
$binPath = "$env:USERPROFILE\bin"
if (-not (Test-Path $binPath)) {
    New-Item -ItemType Directory -Force -Path $binPath | Out-Null
    Write-Host "Created directory: $binPath" -ForegroundColor Green
} else {
    Write-Host "Directory exists: $binPath" -ForegroundColor Green
}

# 2. Copy program
$sourcePath = "$PSScriptRoot\ai.exe"
$targetPath = "$binPath\ai.exe"
if (Test-Path $sourcePath) {
    Copy-Item $sourcePath -Destination $targetPath -Force
    Write-Host "Program copied: $targetPath" -ForegroundColor Green
} else {
    Write-Host "ERROR: ai.exe not found" -ForegroundColor Red
    Write-Host "Please ensure ai.exe is in the same directory as this script" -ForegroundColor Yellow
    pause
    exit 1
}

# 3. Add to PATH
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$binPath*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$binPath", "User")
    Write-Host "Added to PATH: $binPath" -ForegroundColor Green
} else {
    Write-Host "PATH already contains: $binPath" -ForegroundColor Green
}

# 4. Configure API
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  API Configuration" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Please configure your LLM API:" -ForegroundColor Yellow
Write-Host ""

# API Key
Write-Host "1. API Key (Required)" -ForegroundColor Cyan
Write-Host "   Example: sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx" -ForegroundColor Gray
$apiKey = Read-Host "   Enter API Key"
while ([string]::IsNullOrWhiteSpace($apiKey)) {
    Write-Host "   ERROR: API Key cannot be empty" -ForegroundColor Red
    $apiKey = Read-Host "   Enter API Key"
}

# API URL
Write-Host ""
Write-Host "2. API URL (Optional, press Enter for DeepSeek)" -ForegroundColor Cyan
Write-Host "   DeepSeek: https://api.deepseek.com/chat/completions (Recommended)" -ForegroundColor Gray
Write-Host "   OpenAI: https://api.openai.com/v1/chat/completions" -ForegroundColor Gray
Write-Host "   Qwen: https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions" -ForegroundColor Gray
$apiUrl = Read-Host "   Enter API URL"
if ([string]::IsNullOrWhiteSpace($apiUrl)) {
    $apiUrl = "https://api.deepseek.com/chat/completions"
    Write-Host "   Using default: $apiUrl" -ForegroundColor Gray
}

# Model
Write-Host ""
Write-Host "3. Model Name (Optional, press Enter for default)" -ForegroundColor Cyan
Write-Host "   DeepSeek: deepseek-chat" -ForegroundColor Gray
Write-Host "   OpenAI: gpt-3.5-turbo, gpt-4" -ForegroundColor Gray
Write-Host "   Qwen: qwen-turbo, qwen-plus" -ForegroundColor Gray
$model = Read-Host "   Enter Model Name"
if ([string]::IsNullOrWhiteSpace($model)) {
    if ($apiUrl -like "*deepseek*") {
        $model = "deepseek-chat"
    } elseif ($apiUrl -like "*dashscope*") {
        $model = "qwen-turbo"
    } else {
        $model = "gpt-3.5-turbo"
    }
    Write-Host "   Using default: $model" -ForegroundColor Gray
}

# Beauty Mode
Write-Host ""
Write-Host "4. Enable Beautiful Output Mode? (y/N)" -ForegroundColor Cyan
Write-Host "   Adds colors and emoji to output (recommended for modern terminals)" -ForegroundColor Gray
$beautyInput = Read-Host "   Enable beauty mode"
$beautyMode = if ($beautyInput -eq "y" -or $beautyInput -eq "Y") { "true" } else { "false" }

# Editor
Write-Host ""
Write-Host "5. Default Editor (Optional, press Enter for system default)" -ForegroundColor Cyan
Write-Host "   Examples: notepad, vim, code, nano" -ForegroundColor Gray
$editor = Read-Host "   Enter editor command"

# Save configuration to JSON file (使用 NoNewline 避免写入 BOM)
$homeDir = [Environment]::GetEnvironmentVariable("USERPROFILE")
$configDir = "$homeDir\.ai_shell"
$configFile = "$homeDir\.ai_shell_config.json"

if (-not (Test-Path $configDir)) {
    New-Item -ItemType Directory -Force -Path $configDir | Out-Null
}

$configJson = @{
    api_key = $apiKey
    api_url = $apiUrl
    model = $model
    beauty_mode = ($beautyMode -eq "true")
    editor = $editor
} | ConvertTo-Json

# 使用 -NoNewline 参数避免写入 BOM
$configJson | Out-File -FilePath $configFile -Encoding utf8 -NoNewline -Force
Write-Host ""
Write-Host "Configuration saved to: $configFile" -ForegroundColor Green

# Also save legacy environment variables for compatibility
[Environment]::SetEnvironmentVariable("AI_SHELL_API_KEY", $apiKey, "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_API_URL", $apiUrl, "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_MODEL", $model, "User")

Write-Host ""
Write-Host "Legacy environment variables also configured for compatibility" -ForegroundColor Green

# 5. Complete
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Installation Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Configuration Summary:" -ForegroundColor Yellow
$keyPreview = $apiKey.Substring(0, [Math]::Min(10, $apiKey.Length))
Write-Host "  API Key: $keyPreview..." -ForegroundColor White
Write-Host "  API URL: $apiUrl" -ForegroundColor White
Write-Host "  Model: $model" -ForegroundColor White
Write-Host "  Beauty Mode: $beautyMode" -ForegroundColor White
Write-Host "  Editor: $(if ($editor) { $editor } else { '(system default)' })" -ForegroundColor White
Write-Host ""
Write-Host "IMPORTANT:" -ForegroundColor Yellow
Write-Host "   1. Please restart your terminal for changes to take effect" -ForegroundColor Yellow
Write-Host "   2. After restart, run: ai --help" -ForegroundColor Yellow
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  What's New in v3.0" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "  [CONFIG] Configuration file support (~/.ai_shell_config.json)" -ForegroundColor Green
Write-Host "  [EDIT] Command editing - press 'e' to edit before execute" -ForegroundColor Green
Write-Host "  [CONTEXT] Conversation context - multi-turn dialogue support" -ForegroundColor Green
Write-Host ""
Write-Host "Usage Examples:" -ForegroundColor Cyan
Write-Host "   ai list files in current directory" -ForegroundColor White
Write-Host "   ai -b show system memory usage     # with beauty mode" -ForegroundColor White
Write-Host "   ai config show                     # view configuration" -ForegroundColor White
Write-Host "   ai config set model gpt-4          # change model" -ForegroundColor White
Write-Host "   ai conversation --show             # view conversation history" -ForegroundColor White
Write-Host ""
Write-Host "To modify configuration later:" -ForegroundColor Gray
Write-Host "   ai config init    # Re-run interactive setup" -ForegroundColor Gray
Write-Host "   ai config set <key> <value>  # Update specific setting" -ForegroundColor Gray
Write-Host ""
pause
