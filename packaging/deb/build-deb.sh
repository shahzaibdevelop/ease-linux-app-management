#!/usr/bin/env bash
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$root"
version=0.2.0-1
arch=$(dpkg --print-architecture)
case "$arch" in amd64|arm64) ;; *) echo "Unsupported package architecture: $arch" >&2; exit 1;; esac
# Build natively against the target release's libc.
work=$(mktemp -d); trap 'rm -rf -- "$work"' EXIT
GOOS=linux GOARCH=$(go env GOHOSTARCH) CGO_ENABLED=1 go build -trimpath -ldflags='-s -w' -o "$work/ease" ./cmd/ease
libc=$(objdump -T "$work/ease" | grep -oE 'GLIBC_[0-9]+(\.[0-9]+)+' | sed 's/GLIBC_//' | sort -Vu | tail -1)
[[ -n "$libc" ]] || { echo 'Unable to determine glibc requirement' >&2; exit 1; }
package="$work/pkg"
bash packaging/stage.sh "$package" "$work/ease"
mkdir -p "$package/DEBIAN" dist
cat > "$package/DEBIAN/control" <<CONTROL
Package: ease-app-manager
Version: $version
Architecture: $arch
Maintainer: Ease project
Section: utils
Priority: optional
Depends: libc6 (>= $libc), libgtk-3-0t64 | libgtk-3-0, pkexec | policykit-1, apt, python3, shared-mime-info, desktop-file-utils, xdg-utils, util-linux
Recommends: xz-utils, zstd, squashfs-tools
Description: Native Linux application installer and manager
 Ease provides a graphical interface for installing and removing desktop apps.
CONTROL
for hook in postinst postrm; do
  { printf '#!/bin/sh\n'; if [[ $hook == postinst ]]; then cat packaging/rpm/post.sh; else cat packaging/rpm/postun.sh; fi; } > "$package/DEBIAN/$hook"
  chmod 755 "$package/DEBIAN/$hook"
done
dpkg-deb --root-owner-group --build "$package" "dist/ease-app-manager_${version}_${arch}.deb"
