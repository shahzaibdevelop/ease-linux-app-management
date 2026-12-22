package manager

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDistro(t *testing.T) {
	for _, c := range []struct{ id, family, good, bad string }{{"ID=fedora\nPRETTY_NAME=Fedora Linux", "rpm", "rpm", "deb"}, {"ID=ubuntu", "deb", "deb", "rpm"}, {"ID=manjaro", "arch", "arch", "deb"}, {"ID=opensuse-tumbleweed", "suse", "rpm", "deb"}, {"ID=custom\nID_LIKE=debian", "deb", "deb", "rpm"}} {
		s := ParseOS(c.id)
		if s.Family != c.family || !compatible(s, c.good) || compatible(s, c.bad) {
			t.Fatalf("unexpected distro: %+v", s)
		}
	}
	s := ParseOS("ID=fedora")
	s.Immutable = true
	if compatible(s, "rpm") || !compatible(s, "appimage") {
		t.Fatal("immutable logic")
	}
}
func TestKind(t *testing.T) {
	for f, w := range map[string]string{"a.DEB": "deb", "a.rpm": "rpm", "a.AppImage": "appimage", "a.pkg.tar.zst": "arch", "a.tar.gz": "archive", "a.aur": "archive", "PKGBUILD": "pkgbuild", "a.zip": "archive", "a.flatpakref": "flatpak", "x.exe": "unknown"} {
		if Kind(f) != w {
			t.Errorf("%s: %s", f, Kind(f))
		}
	}
}
func zipFile(t *testing.T, root, name string) string {
	t.Helper()
	p := filepath.Join(root, "app.zip")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	h := &zip.FileHeader{Name: name, Method: zip.Deflate}
	h.SetMode(0755)
	w, e := z.CreateHeader(h)
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte("#!/bin/sh\nexit 0\n"))
	z.Close()
	f.Close()
	return p
}
func TestTraversal(t *testing.T) {
	d := t.TempDir()
	p := zipFile(t, d, "../outside")
	out := filepath.Join(d, "out")
	os.Mkdir(out, 0700)
	if extract(p, out) == nil {
		t.Fatal("traversal accepted")
	}
	if _, e := os.Stat(filepath.Join(d, "outside")); !os.IsNotExist(e) {
		t.Fatal("unexpected file")
	}
}
func TestPortableLifecycle(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_DATA_HOME", d)
	m, e := New()
	if e != nil {
		t.Fatal(e)
	}
	p := zipFile(t, d, "Example/start.sh")
	r := m.Inspect(p, false)
	if !r.Allowed || len(r.Choices) != 1 {
		t.Fatalf("bad review: %+v", r)
	}
	j, e := m.Install(r.ID, r.Choices[0])
	if e != nil {
		t.Fatal(e)
	}
	wait := func(j Job) {
		for i := 0; i < 200; i++ {
			v, _ := m.Job(j.ID)
			if v.State == "done" {
				return
			}
			if v.State == "error" {
				t.Fatal(v.Message)
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("job timed out")
	}
	wait(j)
	entries, _ := os.ReadDir(m.Data)
	var id string
	for _, a := range entries {
		if idRE.MatchString(a.Name()) {
			id = a.Name()
		}
	}
	if id == "" {
		t.Fatal("missing manifest")
	}
	desktop := filepath.Join(d, "applications", "ease-managed-"+id+".desktop")
	b, e := os.ReadFile(desktop)
	if e != nil || !strings.Contains(string(b), "start.sh") {
		t.Fatal("missing desktop entry")
	}
	m.apps["managed:"+id] = App{ID: "managed:" + id, Source: "Portable", Package: id, Removable: true}
	j, e = m.Remove("managed:" + id)
	if e != nil {
		t.Fatal(e)
	}
	wait(j)
	if _, e = os.Stat(desktop); !os.IsNotExist(e) {
		t.Fatal("desktop entry remains")
	}
}
func TestWrongDistro(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	m, _ := New()
	m.System = ParseOS("ID=fedora\nPRETTY_NAME=Fedora Linux")
	p := filepath.Join(m.Data, "thing.deb")
	os.WriteFile(p, []byte("not a deb"), 0600)
	r := m.Inspect(p, false)
	if r.Allowed || !strings.Contains(r.Message, ".rpm") {
		t.Fatalf("bad review: %+v", r)
	}
}
