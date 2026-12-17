#!/usr/bin/env bash
set -euo pipefail

# Build an unsigned arm64 iPadOS/iOS .ipa for Prep9 using MyGo's iOS Swift host.
# Intended for GitHub Actions release builds (and local macOS builds with Xcode)
# so users can sideload via AltStore / SideStore / Sideloadly / TrollStore or
# re-sign with their own Apple Developer certificate.
#
# Usage: scripts/build_ios_ipa.sh [output.ipa]

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

NAME="$(jq -r '.name' mygo.json)"
SLUG="$(jq -r '.slug' mygo.json)"
IDENTIFIER="$(jq -r '.identifier' mygo.json)"
VERSION="$(jq -r '.version' mygo.json)"
COPYRIGHT="$(jq -r '.copyright // ""' mygo.json)"
MAIN_PKG="$(jq -r '.main // "."' mygo.json)"
ICON_PATH="$(jq -r '.icon // ""' mygo.json)"
MIN_VER="$(jq -r '.ios.minimumSystemVersion // "17.0"' mygo.json)"
MULTI_WIN="$(jq -r 'if .ios.multipleWindows == true then "true" else "false" end' mygo.json)"

OUT_IPA="${1:-$ROOT_DIR/build/ios-arm64/${SLUG}-${VERSION}-ipados-unsigned.ipa}"
mkdir -p "$(dirname "$OUT_IPA")"
OUT_IPA="$(cd "$(dirname "$OUT_IPA")" && pwd)/$(basename "$OUT_IPA")"

SDK="$(xcrun --sdk iphoneos --show-sdk-path)"
SDK_VER="$(xcrun --sdk iphoneos --show-sdk-version)"
SDK_BUILD="$(xcrun --sdk iphoneos --show-sdk-build-version || true)"
CLANG="$(xcrun --sdk iphoneos --find clang)"
TARGET="arm64-apple-ios${MIN_VER}"

go mod download github.com/egoist/mygo
MYGO_DIR="$(go list -m -f '{{.Dir}}' github.com/egoist/mygo)"
HOST_SRC="${MYGO_DIR}/internal/mobile/ios"
if [ ! -d "$HOST_SRC/Sources/MyGoHost" ]; then
  echo "error: MyGo iOS host sources not found at $HOST_SRC" >&2
  exit 1
fi

WORK="$(mktemp -d "${TMPDIR:-/tmp}/prep9-ios-build.XXXXXX")"
trap 'chmod -R u+w "$WORK" 2>/dev/null || true; rm -rf "$WORK"' EXIT

echo "==> Building ${NAME} ${VERSION} (${IDENTIFIER}) for iPadOS/iOS (${TARGET})"

# 1. Compile Go code into a static c-archive for GOOS=ios GOARCH=arm64.
echo "==> [1/5] Compiling Go c-archive..."
LDFLAGS="-s -w -X github.com/egoist/mygo.production=1"
LDFLAGS="${LDFLAGS} -X 'github.com/egoist/mygo.packageName=${NAME}'"
LDFLAGS="${LDFLAGS} -X 'github.com/egoist/mygo.packageVersion=${VERSION}'"
LDFLAGS="${LDFLAGS} -X 'github.com/egoist/mygo.packageIdentifier=${IDENTIFIER}'"

GOOS=ios \
GOARCH=arm64 \
CGO_ENABLED=1 \
CC="${CLANG} -target ${TARGET} -isysroot ${SDK}" \
go build -trimpath -buildmode=c-archive -tags production \
  -ldflags "$LDFLAGS" \
  -o "$WORK/libapp.a" \
  "$MAIN_PKG"

# 2. Compile MyGo's Swift iOS host and link with libapp.a.
echo "==> [2/5] Compiling and linking Swift host..."
HOST_WORK="$WORK/host"
cp -R "$HOST_SRC" "$HOST_WORK"

BUNDLE="$WORK/Payload/${NAME}.app"
mkdir -p "$BUNDLE"

SWIFT_FILES=("$HOST_WORK"/Sources/MyGoHost/*.swift)
xcrun --sdk iphoneos swiftc \
  -parse-as-library \
  -module-name MyGoHost \
  -target "$TARGET" \
  -sdk "$SDK" \
  -import-objc-header "$HOST_WORK/MyGo.h" \
  -wmo -O -c \
  -o "$WORK/host.o" \
  "${SWIFT_FILES[@]}"

xcrun --sdk iphoneos swiftc \
  -target "$TARGET" \
  -sdk "$SDK" \
  "$WORK/host.o" \
  "$WORK/libapp.a" \
  -o "$BUNDLE/$NAME" \
  -Xlinker -dead_strip \
  -lresolv \
  -framework UIKit \
  -framework WebKit \
  -framework Metal \
  -framework QuartzCore \
  -framework CoreText \
  -framework CoreGraphics \
  -framework Security \
  -framework CoreFoundation \
  -framework UserNotifications \
  -framework UniformTypeIdentifiers \
  -framework Network \
  -framework AVFoundation

# 3. Compile AppIcon asset catalog (1024x1024 opaque PNG for iPhone + iPad).
echo "==> [3/5] Compiling AppIcon assets..."
PARTIAL_PLIST="$WORK/assets-info.plist"
if [ -n "$ICON_PATH" ] && [ -f "$ICON_PATH" ]; then
  CATALOG="$WORK/Assets.xcassets"
  ICONSET="$CATALOG/AppIcon.appiconset"
  mkdir -p "$ICONSET"
  printf '%s' '{"info":{"author":"prep9","version":1}}' > "$CATALOG/Contents.json"
  printf '%s' '{"images":[{"filename":"icon.png","idiom":"universal","platform":"ios","size":"1024x1024"}],"info":{"author":"prep9","version":1}}' > "$ICONSET/Contents.json"
  # Resize to 1024x1024 and strip alpha losslessly (BMP -> PNG) for iOS/iPadOS AppIcon.
  sips -z 1024 1024 -s format bmp "$ICON_PATH" --out "$WORK/icon.bmp" >/dev/null
  sips -s format png "$WORK/icon.bmp" --out "$ICONSET/icon.png" >/dev/null

  xcrun actool \
    --compile "$BUNDLE" \
    --platform iphoneos \
    --minimum-deployment-target "$MIN_VER" \
    --target-device iphone \
    --target-device ipad \
    --app-icon AppIcon \
    --output-partial-info-plist "$PARTIAL_PLIST" \
    --output-format human-readable-text \
    "$CATALOG"
fi

# 4. Write Info.plist and PrivacyInfo.xcprivacy.
echo "==> [4/5] Generating Info.plist and PrivacyInfo.xcprivacy..."
python3 - "$BUNDLE/Info.plist" "$BUNDLE/PrivacyInfo.xcprivacy" "$PARTIAL_PLIST" "$ROOT_DIR/mygo.json" \
  "$NAME" "$IDENTIFIER" "$VERSION" "$COPYRIGHT" "$MIN_VER" "$MULTI_WIN" "$SDK_VER" "$SDK_BUILD" << 'PYEOF'
import json
import os
import plistlib
import subprocess
import sys

info_path, privacy_path, partial_path, mygo_json_path = sys.argv[1:5]
name, identifier, version, copyright_str, min_ver, multi_win, sdk_ver, sdk_build = sys.argv[5:13]

with open(mygo_json_path, "r", encoding="utf-8") as f:
    cfg = json.load(f)
ios_cfg = cfg.get("ios", {})

xcode_ver, xcode_build = "", ""
try:
    out = subprocess.check_output(["xcodebuild", "-version"], text=True)
    for line in out.splitlines():
        if line.startswith("Xcode "):
            parts = line.removeprefix("Xcode ").strip().split(".")
            while len(parts) < 3:
                parts.append("0")
            xcode_ver = f"{int(parts[0]):02d}{parts[1][:1]}{parts[2][:1]}"
        elif line.startswith("Build version "):
            xcode_build = line.removeprefix("Build version ").strip()
except Exception:
    pass

info = {
    "CFBundleIdentifier": identifier,
    "CFBundleExecutable": name,
    "CFBundleName": name,
    "CFBundleDisplayName": name,
    "CFBundlePackageType": "APPL",
    "CFBundleShortVersionString": version,
    "CFBundleVersion": ios_cfg.get("buildNumber") or version,
    "CFBundleInfoDictionaryVersion": "6.0",
    "CFBundleDevelopmentRegion": "en",
    "CFBundleSupportedPlatforms": ["iPhoneOS"],
    "MinimumOSVersion": min_ver,
    "LSRequiresIPhoneOS": True,
    "UIDeviceFamily": [1, 2],
    "UIRequiredDeviceCapabilities": ["arm64"],
    "UILaunchScreen": {},
    "CADisableMinimumFrameDurationOnPhone": True,
    "UIApplicationSupportsIndirectInputEvents": True,
    "UIApplicationSceneManifest": {
        "UIApplicationSupportsMultipleScenes": multi_win == "true",
    },
    "UISupportedInterfaceOrientations": [
        "UIInterfaceOrientationPortrait",
        "UIInterfaceOrientationLandscapeLeft",
        "UIInterfaceOrientationLandscapeRight",
    ],
    "UISupportedInterfaceOrientations~ipad": [
        "UIInterfaceOrientationPortrait",
        "UIInterfaceOrientationPortraitUpsideDown",
        "UIInterfaceOrientationLandscapeLeft",
        "UIInterfaceOrientationLandscapeRight",
    ],
    "ITSAppUsesNonExemptEncryption": False,
    "DTPlatformName": "iphoneos",
    "DTPlatformVersion": sdk_ver,
    "DTSDKName": f"iphoneos{sdk_ver}",
    "DTSDKBuild": sdk_build,
    "DTPlatformBuild": sdk_build,
    "DTXcode": xcode_ver,
    "DTXcodeBuild": xcode_build,
    "DTCompiler": "com.apple.compilers.llvm.clang.1_0",
}

if copyright_str:
    info["NSHumanReadableCopyright"] = copyright_str

if multi_win == "true":
    info["NSUserActivityTypes"] = ["dev.mygo.window"]

bg_modes = ios_cfg.get("backgroundModes") or []
if bg_modes:
    info["UIBackgroundModes"] = list(bg_modes)

if os.path.exists(partial_path):
    with open(partial_path, "rb") as f:
        partial = plistlib.load(f)
    info.update(partial)

for k, v in (ios_cfg.get("infoPlist") or {}).items():
    info[k] = v

with open(info_path, "wb") as f:
    plistlib.dump(info, f, fmt=plistlib.FMT_XML)

privacy = {
    "NSPrivacyTracking": False,
    "NSPrivacyTrackingDomains": [],
    "NSPrivacyCollectedDataTypes": [],
    "NSPrivacyAccessedAPITypes": [
        {
            "NSPrivacyAccessedAPIType": "NSPrivacyAccessedAPICategoryFileTimestamp",
            "NSPrivacyAccessedAPITypeReasons": ["C617.1"],
        },
        {
            "NSPrivacyAccessedAPIType": "NSPrivacyAccessedAPICategorySystemBootTime",
            "NSPrivacyAccessedAPITypeReasons": ["35F9.1"],
        },
        {
            "NSPrivacyAccessedAPIType": "NSPrivacyAccessedAPICategoryDiskSpace",
            "NSPrivacyAccessedAPITypeReasons": ["E174.1"],
        },
        {
            "NSPrivacyAccessedAPIType": "NSPrivacyAccessedAPICategoryUserDefaults",
            "NSPrivacyAccessedAPITypeReasons": ["CA92.1"],
        },
    ],
}
with open(privacy_path, "wb") as f:
    plistlib.dump(privacy, f, fmt=plistlib.FMT_XML)
PYEOF

# 5. Package Payload/Prep9.app into an unsigned .ipa.
echo "==> [5/5] Packaging IPA..."
rm -f "$OUT_IPA"
(cd "$WORK" && ditto -c -k --sequesterRsrc --keepParent Payload "$OUT_IPA")

echo "==> Built unsigned iPadOS/iOS IPA: $OUT_IPA"
ls -lh "$OUT_IPA"
