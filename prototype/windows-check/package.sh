#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
out=dist/m3
base=ubuntu-base-24.04.5-base-amd64.tar.gz
cp "downloads/$base" "$out/$base"
export GOARCH=amd64 CGO_ENABLED=0
GOOS=${GOOS:-windows}
export GOOS
ext=
if [ "$GOOS" = windows ]; then ext=.exe; fi
go build -trimpath -o "$out/boxdwel$ext" ./cmd/boxdwel
cli=$(sha256sum "$out/boxdwel$ext")
iso=$(sha256sum "$out/boot/builder.iso")
grep -qF "${iso%% *}" "$out/boot/manifest.json"
rev=$(git rev-parse --short HEAD)
go build -trimpath -ldflags "-X main.revision=$rev -X main.cliHash=${cli%% *} -X main.isoHash=${iso%% *}" \
    -o "$out/boxdwel-check$ext" ./prototype/windows-check
sha256sum "$out/boxdwel$ext" "$out/boxdwel-check$ext" "$out/$base" "$out/boot/builder.iso"
