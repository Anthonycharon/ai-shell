# ai-shell Installation Script
# Universal installer with custom API configuration support

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  ai-shell Installer" -ForegroundColor Cyan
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
Write-Host "2. API URL (Optional, press Enter for OpenAI)" -ForegroundColor Cyan
Write-Host "   OpenAI: https://api.openai.com/v1/chat/completions" -ForegroundColor Gray
Write-Host "   DeepSeek: https://api.deepseek.com/chat/completions" -ForegroundColor Gray
Write-Host "   Qwen: https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions" -ForegroundColor Gray
$apiUrl = Read-Host "   Enter API URL"
if ([string]::IsNullOrWhiteSpace($apiUrl)) {
    $apiUrl = "https://api.openai.com/v1/chat/completions"
    Write-Host "   Using default: $apiUrl" -ForegroundColor Gray
}

# Model
Write-Host ""
Write-Host "3. Model Name (Optional, press Enter for auto-detect)" -ForegroundColor Cyan
Write-Host "   OpenAI: gpt-3.5-turbo, gpt-4" -ForegroundColor Gray
Write-Host "   DeepSeek: deepseek-chat" -ForegroundColor Gray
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

# Save environment variables
[Environment]::SetEnvironmentVariable("AI_SHELL_API_KEY", $apiKey, "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_API_URL", $apiUrl, "User")
[Environment]::SetEnvironmentVariable("AI_SHELL_MODEL", $model, "User")

Write-Host ""
Write-Host "Environment variables configured successfully" -ForegroundColor Green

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
Write-Host ""
Write-Host "IMPORTANT:" -ForegroundColor Yellow
Write-Host "   1. Please restart your terminal for changes to take effect" -ForegroundColor Yellow
Write-Host "   2. After restart, run: ai" -ForegroundColor Yellow
Write-Host ""
Write-Host "Usage Examples:" -ForegroundColor Cyan
Write-Host "   ai list files in current directory" -ForegroundColor White
Write-Host "   ai show system memory usage" -ForegroundColor White
Write-Host "   ai create a directory named test" -ForegroundColor White
Write-Host ""
Write-Host "New in v2.0:" -ForegroundColor Cyan
Write-Host "   ai cache --stats    # View cache statistics" -ForegroundColor White
Write-Host "   ai history          # View command history" -ForegroundColor White
Write-Host "   ai --help           # Show help message" -ForegroundColor White
Write-Host ""
Write-Host "To modify configuration, re-run this script or edit environment variables manually" -ForegroundColor Gray
Write-Host ""
pause
