#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p ../../dist/m3/boot
out=$(cd ../../dist/m3/boot && pwd)
work=$(mktemp -d "$out/.probe.XXXXXX")
trap 'rm -rf -- "$work"' EXIT

base=ubuntu-base-24.04.5-base-amd64.tar.gz
cp "../../downloads/$base" "$work/rootfs.tar.gz"
echo "e77b6f10c2590cef872b33ee9f635a0e3fd1f57fb074c0e52b5c7f56147a0c86  $work/rootfs.tar.gz" | sha256sum -c -
CGO_ENABLED=0 go test -c -tags=integration -o "$work/probe.test" .
podman build --quiet --layers --iidfile "$work/image" .
podman run --rm --network=none -v "$work:/out:Z" "$(cat "$work/image")" \
    sh -ec '/out/probe.test -test.v -test.failfast -test.timeout=6m && cp builder.iso /out/'
hash=$(sha256sum "$work/builder.iso")
printf '{"arch":"amd64","sha256":"%s"}\n' "${hash%% *}" >"$work/manifest.json"
mv "$work/builder.iso" "$out/builder.iso"
mv "$work/manifest.json" "$out/manifest.json"
sha256sum "$out/builder.iso"
