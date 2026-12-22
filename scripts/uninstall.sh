#!/usr/bin/env bash
set -euo pipefail
[[ $(id -u) != 0 ]] || { echo 'Do not run as root.'; exit 1; }
share=${XDG_DATA_HOME:-$HOME/.local/share}
rm -f -- "$HOME/.local/bin/ease" "$share/applications/ease-app-manager.desktop" "$share/icons/hicolor/scalable/apps/ease-app-manager.svg" "$share/mime/packages/ease-app-manager.xml" "$share/plasma/kickeractions/ease-remove-kicker.desktop"
command -v update-mime-database >/dev/null && update-mime-database "$share/mime" || true
command -v update-desktop-database >/dev/null && update-desktop-database "$share/applications" || true
printf 'Ease removed. Portable apps and their data were retained. If you changed file defaults, choose your preferred app in your file manager.\n'
