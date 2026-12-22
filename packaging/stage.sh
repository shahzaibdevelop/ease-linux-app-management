#!/usr/bin/env bash
# Stage the native app and desktop integration in a package root (never /).
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
: "${1:?Usage: stage.sh PACKAGE_ROOT BINARY}" "${2:?Binary required}"
stage=$(realpath -m -- "$1")
[[ "$stage" != / ]] || exit 1
binary=$2
assets=$root/packaging/rpm
put() { install -D -m "$1" "$2" "$stage/$3"; }
put 755 "$binary" usr/bin/ease
for f in ease-associate ease-enable-menu; do put 755 "$assets/$f" "usr/bin/$f"; done
put 755 "$assets/ease-register-sessions" usr/libexec/ease-register-sessions
put 644 "$assets/ease-app-manager.desktop" usr/share/applications/ease-app-manager.desktop
put 644 "$root/scripts/ease.svg" usr/share/icons/hicolor/scalable/apps/ease-app-manager.svg
put 644 "$assets/ease-app-manager.xml" usr/share/mime/packages/ease-app-manager.xml
put 644 "$assets/ease-remove-kicker.desktop" usr/share/plasma/kickeractions/ease-remove-kicker.desktop
for f in ease-associate.desktop ease-enable-menu.desktop; do put 644 "$assets/$f" "etc/xdg/autostart/$f"; done
for f in extension.js metadata.json; do put 644 "$assets/gnome-extension/$f" "usr/share/gnome-shell/extensions/ease-remove@ease.local/$f"; done
put 644 "$root/README.md" usr/share/doc/ease-app-manager/README.md
