#!/bin/sh
set -e

REPO="VirusLamber/shark-drop"
BIN_NAME="shark-drop"
INSTALL_DIR="/usr/local/bin"

URL="https://github.com{REPO}/releases/latest/download/shark-drop-linux-amd64"

echo "🦈 Downloading ${BIN_NAME}..."
curl -fsSL "$URL" -o "/tmp/${BIN_NAME}"
chmod +x "/tmp/${BIN_NAME}"

if [ "$(id -u)" -eq 0 ]; then
    mv "/tmp/${BIN_NAME}" "${INSTALL_DIR}/${BIN_NAME}"
else
    sudo mv "/tmp/${BIN_NAME}" "${INSTALL_DIR}/${BIN_NAME}"
fi

echo "✅ Installed! Run '${BIN_NAME}' to get started."
