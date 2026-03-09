#!/bin/bash

# ai-shell v3.0 Linux Installation Script
# Supports: Ubuntu, Debian, CentOS, Fedora, Arch Linux

set -e

echo "========================================"
echo "  ai-shell v3.0 Linux Installer"
echo "========================================"
echo ""

# Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$NAME
    echo "Detected OS: $OS"
elif [ -f /etc/redhat-release ]; then
    OS=$(cat /etc/redhat-release)
    echo "Detected OS: $OS"
else
    OS="Unknown Linux"
    echo "Detected OS: $OS (generic)"
fi

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo ""
echo "Installation directory: /usr/local/bin"
echo ""

# Configure API
echo "========================================"
echo "  API Configuration"
echo "========================================"
echo ""

read -p "Enter API Key (required): " API_KEY
if [ -z "$API_KEY" ]; then
    echo "Error: API Key is required"
    exit 1
fi

read -p "Enter API URL (optional, press Enter for DeepSeek): " API_URL
if [ -z "$API_URL" ]; then
    API_URL="https://api.deepseek.com/chat/completions"
fi

read -p "Enter Model Name (optional, press Enter for deepseek-chat): " MODEL_NAME
if [ -z "$MODEL_NAME" ]; then
    MODEL_NAME="deepseek-chat"
fi

# Beauty Mode
echo ""
read -p "Enable beautiful output mode? (y/N): " BEAUTY_MODE
if [ "$BEAUTY_MODE" = "y" ] || [ "$BEAUTY_MODE" = "Y" ]; then
    BEAUTY_MODE="true"
else
    BEAUTY_MODE="false"
fi

# Editor
echo ""
read -p "Enter default editor (optional, press Enter for system default): " EDITOR
if [ -z "$EDITOR" ]; then
    EDITOR=""
fi

echo ""
echo "========================================"
echo "  Installing..."
echo "========================================"
echo ""

# Create config directory
CONFIG_DIR="$HOME/.ai-shell"
mkdir -p "$CONFIG_DIR"

# Save configuration to JSON file (v3.0 format)
cat > "$HOME/.ai_shell_config.json" << EOF
{
  "api_key": "$API_KEY",
  "api_url": "$API_URL",
  "model": "$MODEL_NAME",
  "beauty_mode": $BEAUTY_MODE,
  "editor": "$EDITOR"
}
EOF

echo "Configuration saved to: $HOME/.ai_shell_config.json"

# Also save legacy environment variables for compatibility
cat > "$CONFIG_DIR/.env" << EOF
AI_SHELL_API_KEY=$API_KEY
AI_SHELL_API_URL=$API_URL
AI_SHELL_MODEL=$MODEL_NAME
EOF

echo "Legacy environment variables saved to: $CONFIG_DIR/.env"

# Install binary (require sudo)
echo ""
echo "Installing ai command to /usr/local/bin..."
sudo cp "$SCRIPT_DIR/ai" /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

echo ""
echo "========================================"
echo "  Installation Complete!"
echo "========================================"
echo ""
echo "Installed files:"
echo "  - /usr/local/bin/ai (executable)"
echo "  - $HOME/.ai_shell_config.json (configuration)"
echo "  - $CONFIG_DIR/.env (legacy compatibility)"
echo ""
echo "Configuration Summary:"
echo "  - API Key: ${API_KEY:0:10}..."
echo "  - API URL: $API_URL"
echo "  - Model: $MODEL_NAME"
echo "  - Beauty Mode: $BEAUTY_MODE"
echo "  - Editor: ${EDITOR:-<system default>}"
echo ""
echo "========================================"
echo "  What's New in v3.0"
echo "========================================"
echo ""
echo "  [CONFIG] Configuration file support (~/.ai_shell_config.json)"
echo "  [EDIT] Command editing - press 'e' to edit before execute"
echo "  [CONTEXT] Conversation context - multi-turn dialogue support"
echo ""
echo "========================================"
echo "  Quick Start"
echo "========================================"
echo ""
echo "1. Restart your terminal or run:"
echo "   source $CONFIG_DIR/.env"
echo ""
echo "2. Test the installation:"
echo "   ai --help"
echo ""
echo "3. Try your first command:"
echo "   ai list files in current directory"
echo ""
echo "4. Configure settings:"
echo "   ai config show"
echo "   ai config set model gpt-4"
echo ""
echo "5. Multi-turn conversation:"
echo "   ai create a directory named test"
echo "   ai create a file inside it"
echo ""
echo "========================================"
