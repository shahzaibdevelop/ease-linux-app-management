#!/usr/bin/env bash
set -euo pipefail
if [[ $(id -u) == 0 ]]; then echo 'Run this as your regular user, without sudo.' >&2; exit 1; fi
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
share=${XDG_DATA_HOME:-$HOME/.local/share}; bin="$HOME/.local/bin/ease"
if [[ "$bin" == *'"'* || "$bin" == *'\'* || "$bin" == *'%'* || "$bin" == *'$'* || "$bin" == *'`'* || "$bin" == *$'\n'* ]]; then echo 'Unsupported home-directory characters.' >&2; exit 1; fi
mkdir -p "$HOME/.local/bin" "$share/applications" "$share/icons/hicolor/scalable/apps" "$share/mime/packages"
if [[ -x "$root/ease" && $(uname -m) == x86_64 && ${EASE_BUILD_FROM_SOURCE:-0} != 1 ]]; then install -m755 "$root/ease" "$bin"; else (cd "$root" && CGO_ENABLED=1 go build -o "$bin" ./cmd/ease); fi
install -m644 "$root/scripts/ease.svg" "$share/icons/hicolor/scalable/apps/ease-app-manager.svg"
install -m644 "$root/scripts/ease-mime.xml" "$share/mime/packages/ease-app-manager.xml"
packages='application/vnd.debian.binary-package application/x-deb application/x-rpm application/x-redhat-package-manager application/vnd.appimage application/x-iso9660-appimage application/x-arch-package application/x-ease-arch-package application/x-ease-aur application/x-flatpak application/vnd.flatpak application/vnd.flatpak.ref application/x-flatpak-ref'
archives='application/zip application/x-tar application/x-compressed-tar application/x-xz-compressed-tar application/x-bzip-compressed-tar application/x-zstd-compressed-tar'
mimes=$(printf '%s %s' "$packages" "$archives" | tr ' ' ';')
cat > "$share/applications/ease-app-manager.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Ease App Manager
Comment=Install and manage Linux applications
Exec="$bin" %F
Icon=ease-app-manager
StartupWMClass=ease-app-manager
Terminal=false
Categories=System;PackageManager;
MimeType=$mimes;
DESKTOP
# Plasma discovers these actions in the XDG data directories, not in application launchers.
mkdir -p "$share/plasma/kickeractions"
# Use the same user-local binary as the desktop entry, including paths with spaces.
while IFS= read -r line; do
 printf '%s\n' "${line//\/usr\/bin\/ease/"\"$bin\""}"
done < "$root/packaging/rpm/ease-remove-kicker.desktop" > "$share/plasma/kickeractions/ease-remove-kicker.desktop"
if command -v update-mime-database >/dev/null; then update-mime-database "$share/mime"; fi
if command -v update-desktop-database >/dev/null; then update-desktop-database "$share/applications"; fi
if command -v xdg-mime >/dev/null; then
 for arg in "$@"; do
  case "$arg" in
   --associate-packages) for mime in $packages; do xdg-mime default ease-app-manager.desktop "$mime" || true; done;;
   --associate-archives) for mime in $archives; do xdg-mime default ease-app-manager.desktop "$mime" || true; done;;
   *) echo "Unknown option: $arg"; exit 1;;
  esac
 done
fi
printf '\nEase is installed. Open it from your application menu.\nUse Open With → Ease App Manager for supported files.\n'
