package manager

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestResolveDesktopManaged(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m, e := New()
	if e != nil {
		t.Fatal(e)
	}
	id := "0123456789abcdef0123456789abcdef"
	a := App{ID: "managed:" + id, Package: id, Name: "Example", Source: "Portable", Scope: "user", Removable: true}
	dir := filepath.Join(m.Data, id)
	os.MkdirAll(dir, 0700)
	b, _ := json.Marshal(a)
	os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0600)
	apps := filepath.Join(dataHome(), "applications")
	os.MkdirAll(apps, 0700)
	p := filepath.Join(apps, "ease-managed-"+id+".desktop")
	os.WriteFile(p, []byte("[Desktop Entry]\nType=Application\nName=Example\nExec=/bin/true\n"), 0600)
	got, e := m.ResolveDesktop(p)
	if e != nil || got.ID != a.ID {
		t.Fatalf("%+v %v", got, e)
	}
	if _, e = m.ResolveDesktop(filepath.Join(t.TempDir(), filepath.Base(p))); e == nil {
		t.Fatal("accepted unknown path")
	}
	j, e := m.Remove(got.ID)
	if e != nil {
		t.Fatal(e)
	}
	for n := 0; n < 100; n++ {
		v, _ := m.Job(j.ID)
		if v.State == "done" {
			if _, e = os.Stat(p); !os.IsNotExist(e) {
				t.Fatal("launcher remains")
			}
			return
		}
		if v.State == "error" {
			t.Fatal(v.Message)
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out")
}
func TestResolveDesktopUnknown(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m, _ := New()
	m.System.Family = "unknown"
	apps := filepath.Join(dataHome(), "applications")
	os.MkdirAll(apps, 0700)
	p := filepath.Join(apps, "fake.desktop")
	os.WriteFile(p, []byte("[Desktop Entry]\nType=Application\nName=Firefox\nExec=/bin/true\nX-Flatpak=org.mozilla.firefox\n"), 0600)
	if _, e := m.ResolveDesktop(p); e == nil {
		t.Fatal("matched arbitrary launcher by display name or metadata")
	}
}
