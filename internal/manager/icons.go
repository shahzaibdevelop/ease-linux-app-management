package manager

import (
	"os"
	"path/filepath"
	"strings"
)

// Data directories are ordered like the desktop specification: user overrides first.
func desktopDataDirs() []string {
	dirs := []string{dataHome()}
	x := os.Getenv("XDG_DATA_DIRS")
	if x == "" {
		x = "/usr/local/share:/usr/share"
	}
	dirs = append(dirs, strings.Split(x, ":")...)
	dirs = append(dirs, filepath.Join(dataHome(), "flatpak/exports/share"), "/var/lib/flatpak/exports/share", "/var/lib/snapd/desktop")
	seen := map[string]bool{}
	var result []string
	for _, d := range dirs {
		if filepath.IsAbs(d) {
			d = filepath.Clean(d)
			if !seen[d] {
				seen[d] = true
				result = append(result, d)
			}
		}
	}
	return result
}

// IconSearchPaths exposes application icon roots to GTK, including Flatpak exports.
func IconSearchPaths() []string {
	var paths []string
	if h, e := os.UserHomeDir(); e == nil {
		paths = append(paths, filepath.Join(h, ".icons"))
	}
	for _, d := range desktopDataDirs() {
		paths = append(paths, filepath.Join(d, "icons"), filepath.Join(d, "pixmaps"))
	}
	return paths
}

// Plasma and GTK can use different themes. Keep GTK's theme first, and try the
// user's KDE theme as a secondary lookup, without changing their UI settings.
func PlasmaIconTheme() string {
	if !strings.Contains(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), "kde") && !strings.Contains(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), "plasma") {
		return ""
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		h, _ := os.UserHomeDir()
		dir = filepath.Join(h, ".config")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "kdeglobals"))
	section := ""
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		if section == "[Icons]" {
			k, v, ok := strings.Cut(line, "=")
			if ok && strings.TrimSpace(k) == "Theme" {
				v = strings.TrimSpace(v)
				if v != "" && filepath.Base(v) == v {
					return v
				}
			}
		}
	}
	return "breeze"
}

func iconValue(raw, launcher string) string {
	// Desktop Entry string escapes (not shell evaluation).
	v := strings.NewReplacer(`\\`, `\`, `\s`, " ", `\n`, "\n", `\t`, "\t", `\r`, "\r").Replace(strings.TrimSpace(raw))
	if strings.ContainsAny(v, "\x00\r\n") {
		return ""
	}
	if strings.HasPrefix(v, "file://") {
		v = LocalPath(v)
	}
	if h, e := os.UserHomeDir(); e == nil {
		if strings.HasPrefix(v, "~/") {
			v = filepath.Join(h, v[2:])
		}
		if strings.HasPrefix(v, "$HOME/") {
			v = filepath.Join(h, v[6:])
		}
	}
	if strings.Contains(v, "/") && !filepath.IsAbs(v) && launcher != "" {
		v = filepath.Join(filepath.Dir(launcher), v)
	}
	return v
}

func iconCandidates(raw, launcher, fallback string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(v string) {
		if v != "" && !seen[v] && v != "application-x-executable" {
			seen[v] = true
			out = append(out, v)
		}
	}
	v := iconValue(raw, launcher)
	add(v)
	if v != "" && !filepath.IsAbs(v) {
		switch strings.ToLower(filepath.Ext(v)) {
		case ".png", ".svg", ".xpm", ".ico", ".webp":
			add(strings.TrimSuffix(v, filepath.Ext(v)))
		}
	}
	if launcher != "" {
		add(strings.TrimSuffix(filepath.Base(launcher), ".desktop"))
	}
	add(fallback)
	return out
}

func setLauncherIcon(a *App, raw, launcher string) {
	a.Icons = iconCandidates(raw, launcher, a.Icon)
	if v := iconValue(raw, launcher); v != "" {
		a.Icon = v
	}
}

// Only use exact icon names in standard icon trees. Some browser launchers
// install icons without a theme index or before the icon cache is rebuilt.
// This is a last-resort local lookup, not a network search or name guess.
func LooseIconPaths(name string) []string {
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, "*?[]\\") {
		return nil
	}
	names := []string{name}
	if filepath.Ext(name) != ".png" && filepath.Ext(name) != ".svg" && filepath.Ext(name) != ".xpm" && filepath.Ext(name) != ".ico" && filepath.Ext(name) != ".webp" {
		names = nil
		for _, ext := range []string{".png", ".svg", ".xpm", ".ico", ".webp"} {
			names = append(names, name+ext)
		}
	}
	var out []string
	add := func(p string) {
		if st, e := os.Stat(p); e == nil && st.Mode().IsRegular() {
			out = append(out, p)
		}
	}
	for _, root := range IconSearchPaths() {
		for _, n := range names {
			add(filepath.Join(root, n))
			for _, size := range []string{"48x48", "64x64", "128x128", "256x256", "scalable", "32x32", "96x96", "512x512", "16x16", "24x24", "22x22", "192x192"} {
				add(filepath.Join(root, "hicolor", size, "apps", n))
			}
		}
	}
	return out
}
