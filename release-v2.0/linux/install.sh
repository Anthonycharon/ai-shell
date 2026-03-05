#!/bin/bash

# ai-shell v2.0 Linux Installation Script
# Supports: Ubuntu, Debian, CentOS, Fedora, Arch Linux

set -e

echo "========================================"
echo "  ai-shell v2.0 Linux Installer"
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

echo ""
echo "========================================"
echo "  Installing..."
echo "========================================"
echo ""

# Create config directory
CONFIG_DIR="$HOME/.ai-shell"
mkdir -p "$CONFIG_DIR"

# Save configuration
cat > "$CONFIG_DIR/.env" << EOF
AI_SHELL_API_KEY=$API_KEY
AI_SHELL_API_URL=$API_URL
AI_SHELL_MODEL=$MODEL_NAME
EOF

echo "Configuration saved to: $CONFIG_DIR/.env"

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
echo "  - $CONFIG_DIR/.env (configuration)"
echo ""
echo "Environment variables configured:"
echo "  - AI_SHELL_API_KEY: [set]"
echo "  - AI_SHELL_API_URL: $API_URL"
echo "  - AI_SHELL_MODEL: $MODEL_NAME"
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
echo "========================================"
