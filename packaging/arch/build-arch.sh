#!/usr/bin/env bash
set -euo pipefail
[[ $(id -u) != 0 ]] || { echo 'Run makepkg as a regular user.' >&2; exit 1; }
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
work=$(mktemp -d); trap 'rm -rf -- "$work"' EXIT
version=0.2.0
mkdir -p "$root/dist" "$work/ease-$version"
# Copy only source and packaging files, not .git, dist, or local binaries.
for f in cmd internal packaging scripts go.mod README.md; do cp -a "$root/$f" "$work/ease-$version/"; done
cd "$work"
tar -czf "ease-$version.tar.gz" "ease-$version"
sum=$(sha256sum "ease-$version.tar.gz" | cut -d' ' -f1)
sed "s/REPLACE_SHA256/$sum/" "$root/packaging/arch/PKGBUILD" > PKGBUILD
cp "$root/packaging/arch/ease.install" .
PKGDEST="$root/dist" makepkg --syncdeps --cleanbuild --force
