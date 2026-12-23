#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p ../../dist
out=$(cd ../../dist && pwd)
work=$(mktemp -d "$out/.m1.XXXXXX")
trap 'rm -rf -- "$work"' EXIT

CGO_ENABLED=0 go test -c -tags=integration -o "$work/probe.test" .
podman build --quiet --layers --iidfile "$work/image" .
podman run --rm --network=none -v "$work:/out:Z" "$(cat "$work/image")" \
    sh -ec '/out/probe.test -test.v -test.timeout=3m && cp builder.iso /out/'
mv "$work/builder.iso" "$out/builder.iso"
sha256sum "$out/builder.iso"
