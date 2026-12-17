#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 022
source scripts/go-env.sh

plist_version="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' packaging/Info.plist)"
version="${1:-v${plist_version}}"
out_dir="dist/release/${version}"

mkdir -p build "$out_dir"
stage="$(mktemp -d build/release.XXXXXX)"
trap 'rm -rf "$stage"' EXIT

plutil -lint packaging/Info.plist

# Build shared icons once
icons_dir="$stage/icons"
mkdir -p "$icons_dir"
for icon in Tacode TXT MD; do
    dir="$stage/$icon.iconset"
    mkdir "$dir"
    for size in 16 32 128 256 512; do
        for scale in 1 2; do
            pixels=$((size * scale))
            suffix=""
            if [[ $scale == 2 ]]; then suffix="@2x"; fi
            dest="$dir/icon_${size}x${size}${suffix}.png"
            sips -s format png -z "$pixels" "$pixels" "assets/$icon.png" --out "$dest" >/dev/null
        done
    done
    iconutil -c icns -o "$icons_dir/$icon.icns" "$dir"
done

# Compile arm64, amd64, and universal Mach-O binaries
GOOS=darwin GOARCH=arm64 "$GO" build -trimpath -ldflags="-s -w" -o "$stage/Tacode-arm64" .
GOOS=darwin GOARCH=amd64 "$GO" build -trimpath -ldflags="-s -w" -o "$stage/Tacode-x86_64" .
lipo -create -output "$stage/Tacode-universal" "$stage/Tacode-arm64" "$stage/Tacode-x86_64"
lipo -info "$stage/Tacode-universal"

package_target() {
    local arch="$1"
    local bin="$stage/Tacode-${arch}"
    local dmg_root="$stage/dmg-${arch}"
    local app="$dmg_root/Tacode.app"
    local resources="$app/Contents/Resources"
    local dmg_path="$out_dir/Tacode-${version}-macOS-${arch}.dmg"

    mkdir -p "$app/Contents/MacOS" "$resources"
    cp packaging/Info.plist "$app/Contents/"
    cp "$bin" "$app/Contents/MacOS/Tacode"
    cp "$icons_dir"/*.icns "$resources/"
    cp packaging/Notices.txt "$resources/"
    cp assets/fonts/OFL.txt "$resources/TacodeMono-OFL.txt"
    chmod -R u+rwX,go+rX "$app"
    chmod 755 "$app/Contents/MacOS/Tacode"

    codesign --force --sign - --timestamp=none "$app"
    codesign --verify --strict --verbose "$app"

    ln -s /Applications "$dmg_root/Applications"
    rm -f "$dmg_path"
    hdiutil create \
        -volname "Tacode ${version}" \
        -srcfolder "$dmg_root" \
        -ov \
        -format UDZO \
        "$dmg_path" >/dev/null
}

for arch in arm64 x86_64 universal; do
    package_target "$arch"
done

(
    cd "$out_dir"
    shasum -a 256 Tacode-*.dmg > SHA256SUMS.txt
)

ls -lh "$out_dir"
cat "$out_dir/SHA256SUMS.txt"
