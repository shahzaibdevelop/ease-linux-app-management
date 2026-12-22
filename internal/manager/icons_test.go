package manager

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestIconResolution(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("XDG_DATA_DIRS", filepath.Join(home, "extra"))
	launch := filepath.Join(dataHome(), "applications", "chrome-test-Default.desktop")
	icon := filepath.Join(dataHome(), "icons", "hicolor", "48x48", "apps", "chrome-test-Default.png")
	if e := os.MkdirAll(filepath.Dir(icon), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(icon, []byte("fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	c := iconCandidates("chrome-test-Default.png", launch, "")
	if !slices.Equal(c, []string{"chrome-test-Default.png", "chrome-test-Default"}) {
		t.Fatal(c)
	}
	if !slices.Contains(LooseIconPaths("chrome-test-Default"), icon) {
		t.Fatal("web app icon not found")
	}
	if v := iconValue(`~/my\sicons/chatgpt.png`, launch); v != filepath.Join(home, "my icons/chatgpt.png") {
		t.Fatal(v)
	}
	if v := iconValue("file:///tmp/icon%20name.png", launch); v != "/tmp/icon name.png" {
		t.Fatal(v)
	}
	if !slices.Contains(IconSearchPaths(), filepath.Join(dataHome(), "flatpak/exports/share/icons")) {
		t.Fatal("missing Flatpak icon root")
	}
	if !slices.Contains(IconSearchPaths(), "/var/lib/snapd/desktop/icons") {
		t.Fatal("missing Snap icon root")
	}
}
func TestPlasmaIconTheme(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	os.WriteFile(filepath.Join(d, "kdeglobals"), []byte("[General]\nTheme=other\n[Icons]\nTheme=breeze-dark\n"), 0600)
	if PlasmaIconTheme() != "breeze-dark" {
		t.Fatal(PlasmaIconTheme())
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	if PlasmaIconTheme() != "" {
		t.Fatal("KDE theme on GNOME")
	}
}
func TestCustomLauncherIconList(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(d, "empty"))
	m, e := New()
	if e != nil {
		t.Fatal(e)
	}
	m.System.Family = "unknown"
	dir := filepath.Join(d, "applications")
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, "chrome-test-Default.desktop"), []byte("[Desktop Entry]\nType=Application\nName=ChatGPT\nExec=browser --app-id=test\nIcon=chrome-test-Default\n"), 0600)
	for _, a := range m.List() {
		if a.Name == "ChatGPT" {
			if !slices.Contains(a.Icons, "chrome-test-Default") {
				t.Fatal(a)
			}
			return
		}
	}
	t.Fatal("launcher missing")
}

func TestPortableDeclaredIcon(t *testing.T) {
	d := t.TempDir()
	root := filepath.Join(d, "files", "app")
	os.MkdirAll(root, 0755)
	p := filepath.Join(root, "app.png")
	os.WriteFile(p, []byte("fixture"), 0600)
	os.WriteFile(filepath.Join(root, "app.desktop"), []byte("[Desktop Entry]\nIcon=app\n"), 0600)
	if got := portableIcon(d, "Portable"); got != p {
		t.Fatal(got)
	}
	os.Remove(p)
	os.Symlink("/etc/passwd", p)
	if got := portableIcon(d, "Portable"); got != "" {
		t.Fatal("external icon accepted", got)
	}
}
