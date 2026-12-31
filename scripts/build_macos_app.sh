#!/usr/bin/env bash
set -euo pipefail

APP_NAME="Blind Typer"
APP_BUNDLE="${APP_NAME}.app"
CONTENTS="${APP_BUNDLE}/Contents"
MACOS="${CONTENTS}/MacOS"
RESOURCES="${CONTENTS}/Resources"

echo "🔨 Building ${APP_NAME} for macOS..."

# 1. Clean previous build
rm -rf "${APP_BUNDLE}" "${APP_NAME}.zip" "blindtyper-arm64" "blindtyper-amd64"

# 2. Create directory structure
mkdir -p "${MACOS}" "${RESOURCES}"

# 3. Ensure icon exists
if [ ! -f "assets/AppIcon.icns" ]; then
    echo "🎨 Generating AppIcon.icns..."
    export PATH=/opt/homebrew/bin:$PATH
    go run scripts/generate_icon.go
    mkdir -p AppIcon.iconset
    sips -z 16 16     icon_1024.png --out AppIcon.iconset/icon_16x16.png >/dev/null
    sips -z 32 32     icon_1024.png --out AppIcon.iconset/icon_16x16@2x.png >/dev/null
    sips -z 32 32     icon_1024.png --out AppIcon.iconset/icon_32x32.png >/dev/null
    sips -z 64 64     icon_1024.png --out AppIcon.iconset/icon_32x32@2x.png >/dev/null
    sips -z 128 128   icon_1024.png --out AppIcon.iconset/icon_128x128.png >/dev/null
    sips -z 256 256   icon_1024.png --out AppIcon.iconset/icon_128x128@2x.png >/dev/null
    sips -z 256 256   icon_1024.png --out AppIcon.iconset/icon_256x256.png >/dev/null
    sips -z 512 512   icon_1024.png --out AppIcon.iconset/icon_256x256@2x.png >/dev/null
    sips -z 512 512   icon_1024.png --out AppIcon.iconset/icon_512x512.png >/dev/null
    sips -z 1024 1024 icon_1024.png --out AppIcon.iconset/icon_512x512@2x.png >/dev/null
    iconutil -c icns AppIcon.iconset -o assets/AppIcon.icns
    rm -rf AppIcon.iconset icon_1024.png
fi

cp assets/AppIcon.icns "${RESOURCES}/AppIcon.icns"
cp LICENSE THIRD_PARTY_NOTICES.txt "${RESOURCES}/"

# 4. Create Info.plist
cat << 'EOF' > "${CONTENTS}/Info.plist"
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleExecutable</key>
    <string>blindtyper</string>
    <key>CFBundleIconFile</key>
    <string>AppIcon</string>
    <key>CFBundleIdentifier</key>
    <string>com.blindtyper.app</string>
    <key>CFBundleName</key>
    <string>Blind Typer</string>
    <key>CFBundleDisplayName</key>
    <string>Blind Typer</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>0.3.1</string>
    <key>CFBundleVersion</key>
    <string>0.3.1</string>
    <key>LSMinimumSystemVersion</key>
    <string>13.0</string>
    <key>NSHighResolutionCapable</key>
    <true/>
    <key>NSSupportsAutomaticGraphicsSwitching</key>
    <true/>
    <key>NSHumanReadableCopyright</key>
    <string>Copyright © 2026 Blind Typer. All rights reserved.</string>
</dict>
</plist>
EOF

# 5. Build Universal 2 Binary (Apple Silicon arm64 + Intel x86_64)
echo "📦 Compiling Universal 2 Binary (arm64 + amd64)..."
export PATH=/opt/homebrew/bin:$PATH
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o blindtyper-arm64 .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o blindtyper-amd64 .

lipo -create -output "${MACOS}/blindtyper" blindtyper-arm64 blindtyper-amd64
rm -f blindtyper-arm64 blindtyper-amd64
chmod +x "${MACOS}/blindtyper"

# 6. Apply a local signature to the universal bundle
echo "🔏 Signing application bundle (ad-hoc)..."
codesign --force --deep --sign - "${APP_BUNDLE}"

# 7. Create ZIP archive for easy sharing
echo "🗜️ Creating ${APP_NAME}.zip archive for sharing..."
zip -r -y -q "${APP_NAME}.zip" "${APP_BUNDLE}"

echo "✅ Done! Created '${APP_BUNDLE}' and '${APP_NAME}.zip'"
