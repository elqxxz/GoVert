#!/usr/bin/env bash
set -e

REPO="elqxxz/GoVert"
BINARY_NAME="GoVert"
INSTALL_DIR="/usr/local/bin"

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
if [[ "$OS" != "linux" && "$OS" != "darwin" ]]; then
    echo "Unsupported OS: $OS"
    exit 1
fi

ARCH=$(uname -m)
case "$ARCH" in
    x86_64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

ASSET_NAME="${BINARY_NAME}_${OS}_${ARCH}"
DOWNLOAD_URL="https://github.com{REPO}/releases/latest/download/${ASSET_NAME}"

echo "Installing ${BINARY_NAME} (${OS}/${ARCH})..."

if [[ "$OS" == "darwin" ]] && command -v brew &> /dev/null; then
    brew install ffmpeg pandoc
elif command -v apt-get &> /dev/null; then
    sudo apt-get update && sudo apt-get install -y ffmpeg pandoc libgtk-3-0
elif command -v pacman &> /dev/null; then
    sudo pacman -S --noconfirm ffmpeg pandoc gtk3
fi

TMP_FILE=$(mktemp)
curl -fsSL "$DOWNLOAD_URL" -o "$TMP_FILE"
chmod +x "$TMP_FILE"
sudo mv "$TMP_FILE" "${INSTALL_DIR}/${BINARY_NAME}"

echo "Done! Run '${BINARY_NAME}' from anywhere."
