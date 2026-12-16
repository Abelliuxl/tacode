#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
umask 022
source scripts/go-env.sh
mkdir -p build dist
stage="$(mktemp -d build/package.XXXXXX)"
trap 'rm -rf "$stage"' EXIT
app="$stage/Tacode.app"
resources="$app/Contents/Resources"
mkdir -p "$app/Contents/MacOS" "$resources"
plutil -lint packaging/Info.plist
cp packaging/Info.plist "$app/Contents/"
"$GO" build -trimpath -ldflags="-s -w" -o "$app/Contents/MacOS/Tacode" .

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
    iconutil -c icns -o "$resources/$icon.icns" "$dir"
done
cp packaging/Notices.txt "$resources/"
cp assets/fonts/OFL.txt "$resources/TacodeMono-OFL.txt"
chmod -R u+rwX,go+rX "$app"
codesign --force --sign - --timestamp=none "$app"
codesign --verify --strict --verbose "$app"
rm -rf dist/Tacode.app
mv "$app" dist/
rm -rf /Applications/Tacode.app
ditto dist/Tacode.app /Applications/Tacode.app
codesign --verify --strict --verbose /Applications/Tacode.app
du -sh dist/Tacode.app /Applications/Tacode.app
