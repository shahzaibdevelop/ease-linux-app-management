<p align="center">
  <img src="internal/window/ease-logo.png" alt="Ease logo" width="88" />
</p>

<h1 align="center">Ease</h1>
<p align="center"><strong>Installing apps on Linux should be easy.</strong></p>
<p align="center">A minimal, native desktop application for installing, managing and removing Linux apps.</p>
<p align="center">
  <a href="#get-started">Get started</a> ·
  <a href="#features">Features</a> ·
  <a href="#supported-formats">Supported formats</a> ·
  <a href="#build-from-source">Build from source</a> ·
  <a href="#build-native-packages">Build packages</a>
</p>
<p align="center"><sub>v0.2.0 · Go · GTK 3 · Linux</sub></p>

<p align="center">
  <img src="docs/screenshots/manager.png" alt="Ease app manager showing installed applications, search and removal controls" width="800" />
</p>

## Why Ease?

Linux gives you plenty of ways to install software, but knowing which package to download and which command to run shouldn't be a prerequisite for using your computer.

Ease brings those workflows into a single, approachable native interface. Open a downloaded package, review the application, and install it. If the file is intended for another distribution, Ease explains why and suggests the appropriate format.

Built with Go and real GTK widgets. No Electron, embedded browser or local web server.

## Features

- **Double-click to install.** Open supported downloads in a dedicated installer, without navigating through the main manager.
- **Manage installed apps.** Search, filter by package source, view versions and remove supported applications in one compact list.
- **Understand compatibility.** Detect the Linux distribution and check package metadata and architecture where available. Recommend a suitable file format when a package is incompatible.
- **Follow installation progress.** Native progress indicators, clear completion and failure screens, and technical logs that remain collapsed until needed.
- **Install portable apps.** Register AppImages and suitable extracted ZIP/TAR applications in the desktop menu.
- **Remove from your desktop menu.** Optional GNOME and KDE Plasma integrations open a dedicated removal confirmation.
- **Find familiar icons.** Discover local icons from desktop launchers, icon themes, web apps and Flatpak/Snap exports.
- **Feel at home.** Compact windows, a forest-green accent and system light/dark theme support.

## A simpler installation experience

<table>
  <tr>
    <td align="center" width="50%"><strong>Review and install</strong></td>
    <td align="center" width="50%"><strong>Installation complete</strong></td>
  </tr>
  <tr>
    <td valign="top"><img src="docs/screenshots/installer.png" alt="Native Ease installer with application name, package information and Install button" width="100%" /></td>
    <td valign="top"><img src="docs/screenshots/installation-complete.png" alt="Installation complete with Done button" width="100%" /></td>
  </tr>
</table>

Ease uses the existing package manager on your system. Administrator approval is requested when required, and installation progress stays indeterminate when the underlying tool cannot report a reliable percentage.

<details>
<summary>More screenshots — dark mode, portable apps and removal</summary>
<br />

**Dark mode**

<img src="docs/screenshots/manager-dark.png" alt="Dark mode app manager" width="800" />

<table>
  <tr>
    <td valign="top" width="50%"><img src="docs/screenshots/installer-dark.png" alt="Installer in dark mode" width="100%" /></td>
    <td valign="top" width="50%"><img src="docs/screenshots/uninstaller.png" alt="Dedicated uninstaller" width="100%" /></td>
  </tr>
  <tr>
    <td valign="top"><img src="docs/screenshots/portable-installer.png" alt="Portable app launcher selection" width="100%" /></td>
    <td valign="top"><img src="docs/screenshots/installer-details.png" alt="Expanded technical details" width="100%" /></td>
  </tr>
</table>

</details>

Screenshots are from the native GTK application, running on a test Linux desktop.

## Get started

### Fedora (RPM)

If you have the v0.2.0 RPM, open it using your existing software installer or install it from the download directory:

```bash
sudo dnf install ./ease-app-manager-0.2.0-1.x86_64.rpm
```

The RPM is built for traditional x86-64 Fedora systems. It registers Ease in the application menu and attempts to set it as the default opener for supported packages **and ordinary ZIP/TAR archives**. Log out and back in if associations or menu actions are not immediately available.

The RPM is not included in this source repository. See [Build native packages](#build-native-packages) for instructions to create it locally. The current RPM builder produces an unsigned package.

### Other distributions

Build a native package using the [distribution-specific commands](#build-native-packages) below, or install directly from source.

### Install from source (all supported Linux distributions)

Install the [build requirements](#build-from-source), then open a terminal in the project directory and run as your regular user:

```bash
./scripts/install.sh --associate-packages
```

This builds and installs Ease in your user account, adds a desktop launcher and configures supported package file associations. Existing archive defaults are kept unless you explicitly add `--associate-archives`.

Open **Ease App Manager** from your application menu, or run `~/.local/bin/ease`.

### Open a downloaded package

Double-click a supported file, drag it into Ease, or select **Install app…** in the manager. You can also use **Open With → Ease App Manager** if your desktop keeps another default handler.

Some file managers execute executable AppImages directly. Use Open With if needed. Importing ordinary archives is optional with the source installer because they may contain documents rather than applications.

## Supported formats

| Format | Installation | Removal | Platform / notes |
| --- | --- | --- | --- |
| `.deb` | APT | Yes | Debian, Ubuntu and compatible derivatives |
| `.rpm` | DNF / Zypper | Yes | Fedora, RHEL-family and openSUSE |
| `.pkg.tar.zst` / `.pkg.tar.xz` | Pacman | Yes | Arch-based distributions |
| `.aur` / `PKGBUILD` | Makepkg | Yes | Arch-based distributions; reviewed build recipe |
| `.AppImage` | Portable registration | Yes* | Compatible Linux systems; runtime/FUSE may be required |
| `.zip` / `.tar` and compressed TAR variants | Extract and select launcher | Yes* | Archives containing a usable Linux executable |
| `.flatpak` / `.flatpakref` | Flatpak | Yes | Flatpak tooling and configured remotes required |
| Snap | — | Yes | Existing Snap applications |

\* For portable applications managed by Ease. TAR compression support includes gzip, bzip2, xz and zstd. AUR is a repository, not a standardized package format; Ease handles imported sources and build recipes, not online AUR searches. Existing build dependencies are required. Format compatibility does not guarantee that an application will run on every supported distribution.

## Desktop integration

| Desktop | Application menu action |
| --- | --- |
| KDE Plasma | **Remove with Ease** (separate from Discover's existing uninstall action) |
| GNOME | **Remove application** (Shell extension targeting GNOME 45–50, included in native packages) |
| Other desktops | Use the Ease manager or file associations |

The removal flow resolves the selected launcher's actual package owner before requesting confirmation. Unknown or ambiguous ownership is refused. Multiple launchers may belong to the same package.

<details>
<summary>Troubleshooting desktop integration</summary>

For native package installations, reapply file associations as your regular user:

```bash
ease-associate
```

On KDE Plasma 6, refresh the application cache if the menu action does not appear:

```bash
kbuildsycoca6 --noincremental
```

On GNOME, log out and back in, then enable the installed extension if necessary:

```bash
gnome-extensions enable ease-remove@ease.local
```

The user-local source installation includes the KDE action; the GNOME extension and automatic session helpers are included in the RPM, DEB and Arch packaging recipes. Desktop menu integration depends on the launcher and desktop version.

</details>

## Build from source

### Requirements

- Linux with a graphical desktop session and GTK 3 runtime.
- Go 1.23 or newer and a C compiler (CGO enabled).
- Polkit, `pkexec` and a graphical authentication agent for native package transactions.
- The relevant package management tools for your distribution.
- Optional: Flatpak, xz, zstd, and squashfs-tools for related formats and embedded AppImage icon lookup.

GTK is loaded dynamically, so GTK development headers and external Go modules are not required. Run the commands for your distribution below. **Go 1.23+ is required**: check `go version` after installation; if your distribution ships an older version, install a newer Go release from [go.dev/dl](https://go.dev/dl/) before building.

| Distribution family | Build output |
| --- | --- |
| Fedora, Nobara, RHEL, Rocky Linux, AlmaLinux, CentOS Stream | `.rpm` (x86-64) |
| Debian, Ubuntu, Linux Mint, Pop!_OS, Zorin OS, KDE neon, Kali | `.deb` (amd64 / arm64) |
| Arch Linux, Manjaro, EndeavourOS, CachyOS | `.pkg.tar.zst` (x86-64, default makepkg compression) |
| openSUSE Leap / Tumbleweed | `.rpm` (x86-64, SUSE dependencies) |
| Other glibc-based Linux desktops | Native executable / user-local installation |

These are build targets, not a claim that all releases or architectures have been tested. Build on the intended target distribution (or a matching VM/container) to avoid glibc and dependency incompatibilities. Immutable systems such as Fedora Silverblue/Kinoite, NixOS and musl-based distributions such as Alpine need separate integration and are not currently supported package targets.

### Run or compile

From the repository root:

```bash
CGO_ENABLED=1 go run ./cmd/ease
```

```bash
CGO_ENABLED=1 go build -o ease ./cmd/ease
./ease
```

Run Ease as your regular user, not root. In GoLand, open the repository and create a Go build configuration for `cmd/ease` with `CGO_ENABLED=1`.

## Build native packages

Run all commands from the repository root. Build as a normal user; only installing dependencies and the final package requires `sudo`. The resulting packages are written to `dist/` and are unsigned local builds. Native packages include the desktop launcher, MIME handlers, KDE/GNOME removal integrations and session registration helpers. They attempt to set Ease as the default opener for packages **and ordinary ZIP/TAR archives**.

### Fedora / RHEL / Rocky / AlmaLinux / CentOS Stream / Nobara (RPM)

```bash
sudo dnf install golang gcc glibc-devel binutils python3 gtk3

go version
CGO_ENABLED=1 go build -trimpath -ldflags='-s -w' -o ease ./cmd/ease
python3 packaging/rpm/build-rpm.py --target fedora --output-dir dist

sudo dnf install ./dist/ease-app-manager-0.2.0-1.x86_64.rpm
```

The included Python RPM builder is x86-64 only and uses the locally compiled binary. It does not require `rpmbuild`. On RHEL-family systems, availability of build/runtime dependencies varies by release and enabled repositories. The original command `python3 packaging/rpm/build-rpm.py` still writes to the parent directory for compatibility.

### Debian / Ubuntu / Linux Mint / Pop!_OS / Zorin / KDE neon / Kali (DEB)

```bash
sudo apt update
sudo apt install golang-go build-essential binutils dpkg-dev

go version
./packaging/deb/build-deb.sh

sudo apt install "./dist/ease-app-manager_0.2.0-1_$(dpkg --print-architecture).deb"
```

The DEB builder supports native amd64 and arm64 builds. GTK runtime dependencies handle both `libgtk-3-0` and `libgtk-3-0t64`; APT installs runtime dependencies when installing the package. The builder derives the minimum glibc version from the executable. No cross-compilation is implied.

### Arch Linux / Manjaro / EndeavourOS / CachyOS (Arch package)

```bash
sudo pacman -Syu --needed base-devel go

go version
./packaging/arch/build-arch.sh

sudo pacman -U ./dist/ease-app-manager-0.2.0-1-x86_64.pkg.tar.zst
```

The script prepares a local source archive and checksum, then runs `makepkg` with the included PKGBUILD. It must not be run as root. If your makepkg configuration uses a different compression suffix, install the actual package printed by the builder instead. The recipe is for x86-64; it is not an AUR publication.

### openSUSE Leap / Tumbleweed (RPM)

```bash
sudo zypper install go gcc glibc-devel binutils python3 libgtk-3-0

go version
CGO_ENABLED=1 go build -trimpath -ldflags='-s -w' -o ease ./cmd/ease
python3 packaging/rpm/build-rpm.py --target suse --output-dir dist

sudo zypper install ./dist/ease-app-manager-0.2.0-1.suse.x86_64.rpm
```

Use the SUSE build, not the Fedora RPM: it declares Zypper and SUSE GTK dependencies. Package availability and Go versions depend on the openSUSE release. If prompted about the unsigned local package, review the package source before accepting it.

### Other Linux distributions (generic build)

Install Go 1.23+, a C compiler and development libc, GTK 3 runtime, Polkit (`pkexec` plus a graphical authentication agent), XDG utilities and desktop/MIME database tools using your distribution's package manager. Optional archive and icon support uses `xz`, `zstd` and `unsquashfs`.

```bash
CGO_ENABLED=1 go build -trimpath -ldflags='-s -w' -o ease ./cmd/ease
./ease

# Optional: install for the current desktop user
EASE_BUILD_FROM_SOURCE=1 ./scripts/install.sh --associate-packages
```

This produces a native executable, not an AppImage, Flatpak or Snap. Native package transactions depend on the package managers recognized by Ease. The generic build does not guarantee support for every distribution's package management system.

### Build checksums for GitHub Releases

```bash
(cd dist && for file in *.rpm *.deb *.pkg.tar.*; do
  [ -f "$file" ] || continue
  case "$file" in *.sha256|*.sig) continue;; esac
  sha256sum "$file" > "$file.sha256"
done)
```

Upload the packages and matching checksum files to GitHub Releases. A checksum detects accidental changes but does not authenticate the publisher.

### Tests

```bash
CGO_ENABLED=1 go test -race ./...
go vet ./...
```

The Go tests cover compatibility detection, archive safety, portable installation and removal, icon discovery and desktop package ownership. An optional simulated GNOME menu test can be run with Node.js:

```bash
node packaging/rpm/gnome-extension/test-menu.cjs
```

Node.js is only used for the optional extension test, not the native application.

## Project structure

```text
.
├── cmd/ease/               # Application entry point
├── internal/
│   ├── manager/            # Package discovery, compatibility and install/remove jobs
│   └── window/             # Native GTK interface, installer and uninstaller
├── packaging/
│   ├── rpm/                # Fedora/SUSE RPM builder and desktop integrations
│   ├── deb/                # Debian/Ubuntu package builder
│   ├── arch/               # PKGBUILD and Arch package builder
│   └── stage.sh            # Shared native package installation layout
├── scripts/                # User-local install/uninstall scripts and logo
├── docs/screenshots/       # Application screenshots
├── go.mod
└── README.md
```

## Safety and current limitations

Ease is an early-stage desktop utility. Package compatibility is checked before installation, imports are staged privately, archives are checked for unsafe paths, and removal requires confirmation. These safeguards do not make untrusted software safe: native packages and AUR recipes may execute code. Only install software from sources you trust.

The application focuses on desktop apps, not a complete inventory of command-line packages or manually installed programs. Independently installed portable apps and some browser web apps may be listed without supported removal. ZIP/TAR files require a suitable executable; unsupported archives and unknown package ownership are rejected. Some icons may still fall back to a generic icon.

The native GUI, Go tests and portable install/remove workflow have been exercised in a Debian X11 test environment. Live privileged Fedora package transactions, KDE/GNOME context menus and Wayland behavior still need wider real-desktop testing.

## Remove Ease

For system package installations, use the command for your distribution:

```bash
# Fedora / RHEL family
sudo dnf remove ease-app-manager

# Debian / Ubuntu family
sudo apt remove ease-app-manager

# Arch family
sudo pacman -R ease-app-manager

# openSUSE
sudo zypper remove ease-app-manager
```

For user-local installations, run from the source directory:

```bash
./scripts/uninstall.sh
```

Applications installed through Ease and their data remain in place. If you changed file defaults, restore your preferred handlers in the desktop settings.

## Disclaimer

Ease is provided **as is**, without warranties of any kind. Use it at your own risk. Review package sources and back up important data before installing or removing software.

---

<p align="center"><strong>Less terminal. More doing.</strong></p>
