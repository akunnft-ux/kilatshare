#!/usr/bin/env bash
set -e

APP_DIR="$HOME/.local/bin"
BIN_SRC="$(cd "$(dirname "$0")" && pwd)/KilatShare-Lubuntu-x64"
BIN_DST="$APP_DIR/kilatshare"
DESKTOP_FILE="$HOME/Desktop/KilatShare.desktop"

if [ ! -f "$BIN_SRC" ]; then
  echo "File KilatShare-Lubuntu-x64 tidak ditemukan di folder ini."
  exit 1
fi

mkdir -p "$APP_DIR"
cp "$BIN_SRC" "$BIN_DST"
chmod +x "$BIN_DST"

cat > "$DESKTOP_FILE" <<EOF
[Desktop Entry]
Type=Application
Name=KilatShare
Comment=Transfer file cepat via Hotspot HP / Wi-Fi
Exec=$BIN_DST
Icon=folder-remote
Terminal=true
Categories=Network;FileTransfer;
EOF

chmod +x "$DESKTOP_FILE"
echo "Selesai! Ikon KilatShare sudah terpasang di Desktop kamu."
echo "Klik 2 kali ikon KilatShare di Desktop untuk mulai."
