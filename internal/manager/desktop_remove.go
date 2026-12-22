package manager

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ResolveDesktop identifies the package owning the actual desktop launcher,
// never its display name or arbitrary Exec command. It registers only a
// verified removal target with the existing removal backend.
func (m *Manager) ResolveDesktop(path string) (App, error) {
	fail := func(s string) (App, error) { return App{}, errors.New(s) }
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || !strings.HasSuffix(path, ".desktop") {
		return fail("This is not a recognized application launcher.")
	}
	userApps := filepath.Join(dataHome(), "applications")
	userFlat := filepath.Join(dataHome(), "flatpak/exports/share/applications")
	systemFlat := "/var/lib/flatpak/exports/share/applications"
	snapDir := "/var/lib/snapd/desktop/applications"
	dirs := []string{userApps, "/usr/local/share/applications", "/usr/share/applications", userFlat, systemFlat, snapDir}
	for _, d := range strings.Split(os.Getenv("XDG_DATA_DIRS"), ":") {
		if filepath.IsAbs(d) {
			dirs = append(dirs, filepath.Join(d, "applications"))
		}
	}
	within := func(dir string) bool {
		r, e := filepath.Rel(dir, path)
		return e == nil && r != "." && r != ".." && !strings.HasPrefix(r, ".."+string(os.PathSeparator))
	}
	allowed := false
	for _, d := range dirs {
		if within(d) {
			allowed = true
			break
		}
	}
	if !allowed {
		return fail("This launcher is outside the recognized application directories.")
	}
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() {
		return fail("The application launcher is no longer available.")
	}
	v := desktopFields(path)
	if v["Type"] != "Application" || v["Name"] == "" || v["Hidden"] == "true" {
		return fail("This is not an installed application.")
	}
	register := func(a App) (App, error) {
		if !a.Removable || !packageRE.MatchString(a.Package) {
			return fail("Ease cannot safely remove this application. Use your system software manager.")
		}
		m.mu.Lock()
		m.apps[a.ID] = a
		m.mu.Unlock()
		return a, nil
	}
	base := filepath.Base(path)
	if base == "ease-app-manager.desktop" {
		return fail("To remove Ease itself, use your system software manager.")
	}
	if filepath.Dir(path) == userApps && strings.HasPrefix(base, "ease-managed-") {
		id := strings.TrimSuffix(strings.TrimPrefix(base, "ease-managed-"), ".desktop")
		if !idRE.MatchString(id) {
			return fail("Invalid portable application launcher.")
		}
		b, e := os.ReadFile(filepath.Join(m.Data, id, "manifest.json"))
		var a App
		if e != nil || json.Unmarshal(b, &a) != nil || a.ID != "managed:"+id || a.Package != id || (a.Source != "Portable" && a.Source != "AppImage") {
			return fail("This portable application is not registered with Ease.")
		}
		return register(a)
	}
	if within(userFlat) || within(systemFlat) {
		id := v["X-Flatpak"]
		if id == "" {
			return fail("Could not identify the Flatpak application.")
		}
		scope := "system"
		if within(userFlat) {
			scope = "user"
		}
		var matches []App
		for _, l := range strings.Split(output("flatpak", "list", "--app", "--"+scope, "--columns=application,name,version,arch,branch"), "\n") {
			p := strings.Split(l, "\t")
			if len(p) < 5 || p[0] != id {
				continue
			}
			ref := p[0] + "/" + p[3] + "/" + p[4]
			matches = append(matches, App{ID: "flatpak:" + scope + ":" + ref, Name: v["Name"], Source: "Flatpak", Version: p[2], Package: ref, Scope: scope, Removable: true, Icon: v["Icon"]})
		}
		if len(matches) != 1 {
			return fail("Could not uniquely identify the installed Flatpak version. Use Ease's main app list instead.")
		}
		return register(matches[0])
	}
	if within(snapDir) {
		id := v["X-SnapInstanceName"]
		if id == "" || !packageRE.MatchString(id) {
			return fail("Could not identify the Snap application.")
		}
		for _, l := range strings.Split(output("snap", "list", id), "\n") {
			p := strings.Fields(l)
			if len(p) >= 3 && p[0] == id {
				return register(App{ID: "snap:" + id, Name: v["Name"], Source: "Snap", Version: p[1], Package: id, Scope: "system", Removable: true, Icon: v["Icon"]})
			}
		}
		return fail("The Snap application could not be found.")
	}
	pkg, ver := m.nativeOwner(path)
	source := map[string]string{"deb": "DEB", "rpm": "RPM", "suse": "RPM", "arch": "Arch"}[m.System.Family]
	if pkg == "" || source == "" {
		return fail("This application is not owned by a supported package manager. Nothing has been removed.")
	}
	switch pkg {
	case "gnome-shell", "gnome-session", "gnome-session-wayland-session", "plasma-workspace", "plasma-desktop", "systemd", "rpm", "dnf", "dnf5", "apt", "pacman", "ease-app-manager":
		return fail("This is a core system component. Ease will not remove it.")
	}
	return register(App{ID: "native:" + pkg, Name: v["Name"], Source: source, Version: ver, Package: pkg, Scope: "system", Removable: !m.System.Immutable, Icon: v["Icon"]})
}
