package manager

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

type System struct {
	Name      string `json:"name"`
	Family    string `json:"family"`
	Format    string `json:"format"`
	Arch      string `json:"arch"`
	Immutable bool   `json:"immutable"`
}
type App struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Source    string   `json:"source"`
	Version   string   `json:"version"`
	Package   string   `json:"package"`
	Scope     string   `json:"scope"`
	Removable bool     `json:"removable"`
	Detail    string   `json:"detail"`
	Icon      string   `json:"icon,omitempty"`
	Icons     []string `json:"icons,omitempty"`
}
type Review struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name,omitempty"`
	Version     string   `json:"version,omitempty"`
	Size        int64    `json:"size,omitempty"`
	Kind        string   `json:"kind"`
	Message     string   `json:"message"`
	Allowed     bool     `json:"allowed"`
	Choices     []string `json:"choices,omitempty"`
	Script      string   `json:"script,omitempty"`
	Meta        string   `json:"meta,omitempty"`
	Path        string   `json:"-"`
	Work        string   `json:"-"`
	Owned       bool     `json:"-"`
}
type Job struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Log     string `json:"log"`
	Message string `json:"message"`
}
type Manager struct {
	System  System
	Data    string
	mu      sync.Mutex
	reviews map[string]Review
	jobs    map[string]Job
	apps    map[string]App
	busy    bool
}

func ID() string {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
func dataHome() string {
	if v := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(v) {
		return v
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "share")
}
func New() (*Manager, error) {
	d := filepath.Join(dataHome(), "ease-app-manager")
	if e := os.MkdirAll(d, 0700); e != nil {
		return nil, e
	}
	return &Manager{System: Detect(), Data: d, reviews: map[string]Review{}, jobs: map[string]Job{}, apps: map[string]App{}}, nil
}
func Detect() System {
	b, _ := os.ReadFile("/etc/os-release")
	if len(b) == 0 {
		b, _ = os.ReadFile("/usr/lib/os-release")
	}
	s := ParseOS(string(b))
	if _, e := os.Stat("/run/ostree-booted"); e == nil {
		s.Immutable = true
	}
	return s
}
func ParseOS(raw string) System {
	m := map[string]string{}
	for _, l := range strings.Split(raw, "\n") {
		k, v, ok := strings.Cut(l, "=")
		if ok {
			m[k] = strings.Trim(strings.TrimSpace(v), "\"'")
		}
	}
	s := System{Name: m["PRETTY_NAME"], Family: "unknown", Format: ".AppImage or Flatpak", Arch: runtime.GOARCH}
	if s.Name == "" {
		s.Name = "Linux"
	}
	for _, v := range strings.Fields(strings.ToLower(m["ID"] + " " + m["ID_LIKE"])) {
		switch v {
		case "debian", "ubuntu", "linuxmint", "pop", "kali", "neon", "elementary", "zorin":
			s.Family = "deb"
			s.Format = ".deb"
		case "fedora", "rhel", "centos", "rocky", "almalinux", "nobara", "ol":
			s.Family = "rpm"
			s.Format = ".rpm"
		case "opensuse", "opensuse-tumbleweed", "opensuse-leap", "suse", "sles":
			s.Family = "suse"
			s.Format = ".rpm"
		case "arch", "manjaro", "endeavouros", "garuda", "cachyos":
			s.Family = "arch"
			s.Format = ".pkg.tar.zst or AUR"
		}
		if s.Family != "unknown" {
			break
		}
	}
	return s
}
func Kind(name string) string {
	n := strings.ToLower(name)
	switch {
	case strings.HasSuffix(n, ".deb"), strings.HasSuffix(n, ".udeb"):
		return "deb"
	case strings.HasSuffix(n, ".rpm"):
		return "rpm"
	case strings.HasSuffix(n, ".appimage"):
		return "appimage"
	case strings.HasSuffix(n, ".pkg.tar.zst"), strings.HasSuffix(n, ".pkg.tar.xz"), strings.HasSuffix(n, ".pkg.tar.gz"), strings.HasSuffix(n, ".pkg.tar"):
		return "arch"
	case strings.HasSuffix(n, ".flatpak"), strings.HasSuffix(n, ".flatpakref"):
		return "flatpak"
	case strings.HasSuffix(n, ".zip"), strings.HasSuffix(n, ".tar"), strings.HasSuffix(n, ".tar.gz"), strings.HasSuffix(n, ".tgz"), strings.HasSuffix(n, ".tar.xz"), strings.HasSuffix(n, ".txz"), strings.HasSuffix(n, ".tar.bz2"), strings.HasSuffix(n, ".tbz2"), strings.HasSuffix(n, ".tar.zst"), strings.HasSuffix(n, ".tzst"), strings.HasSuffix(n, ".aur"):
		return "archive"
	case strings.EqualFold(filepath.Base(name), "PKGBUILD"):
		return "pkgbuild"
	}
	return "unknown"
}
func compatible(s System, k string) bool {
	if k == "deb" || k == "rpm" || k == "arch" || k == "aur" {
		if s.Immutable {
			return false
		}
		return (k == "deb" && s.Family == "deb") || (k == "rpm" && (s.Family == "rpm" || s.Family == "suse")) || ((k == "arch" || k == "aur") && s.Family == "arch")
	}
	return true
}
func tool(n string) string {
	for _, d := range []string{"/usr/bin", "/bin", "/usr/sbin", "/sbin"} {
		p := filepath.Join(d, n)
		if st, e := os.Stat(p); e == nil && st.Mode().IsRegular() && st.Mode()&0111 != 0 {
			return p
		}
	}
	return ""
}
func output(n string, args ...string) string {
	p := tool(n)
	if p == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, p, args...).Output()
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func desktopFields(path string) map[string]string {
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	m := map[string]string{}
	s := bufio.NewScanner(f)
	active := false
	for s.Scan() {
		l := s.Text()
		if strings.HasPrefix(l, "[") {
			active = l == "[Desktop Entry]"
			continue
		}
		if active {
			k, v, ok := strings.Cut(l, "=")
			if ok {
				m[k] = v
			}
		}
	}
	return m
}
func (m *Manager) nativeOwner(path string) (string, string) {
	switch m.System.Family {
	case "deb":
		for _, p := range []string{path, strings.TrimPrefix(path, "/usr")} {
			if x := output("dpkg-query", "-S", p); x != "" {
				a, _, _ := strings.Cut(strings.Split(x, "\n")[0], ": ")
				if a != "" && !strings.Contains(a, ", ") {
					return a, output("dpkg-query", "-W", "-f=${Version}", a)
				}
			}
		}
	case "rpm", "suse":
		x := output("rpm", "-qf", "--qf", "%{NAME}\t%{VERSION}-%{RELEASE}", path)
		a, b, _ := strings.Cut(x, "\t")
		return a, b
	case "arch":
		x := output("pacman", "-Qoq", path)
		if x != "" {
			v := strings.Fields(output("pacman", "-Q", x))
			if len(v) > 1 {
				return x, v[1]
			}
			return x, ""
		}
	}
	return "", ""
}
func (m *Manager) List() []App {
	result := []App{}
	seen := map[string]bool{}
	add := func(a App) {
		if !seen[a.ID] {
			seen[a.ID] = true
			result = append(result, a)
		}
	}
	entries, _ := os.ReadDir(m.Data)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(m.Data, e.Name(), "manifest.json"))
		if err == nil {
			var a App
			if json.Unmarshal(b, &a) == nil && a.ID == "managed:"+e.Name() {
				launcher := filepath.Join(dataHome(), "applications", "ease-managed-"+e.Name()+".desktop")
				raw := desktopFields(launcher)["Icon"]
				if raw == "" || raw == "application-x-executable" {
					if p := portableIcon(filepath.Join(m.Data, e.Name()), a.Source); p != "" {
						raw = p
					}
				}
				setLauncherIcon(&a, raw, "")
				add(a)
			}
		}
	}
	for _, scope := range []string{"user", "system"} {
		x := output("flatpak", "list", "--app", "--"+scope, "--columns=application,name,version,arch,branch")
		for _, l := range strings.Split(x, "\n") {
			p := strings.Split(l, "\t")
			if len(p) < 5 || p[0] == "" {
				continue
			}
			ref := p[0] + "/" + p[3] + "/" + p[4]
			add(App{ID: "flatpak:" + scope + ":" + ref, Name: p[1], Source: "Flatpak", Version: p[2], Package: ref, Scope: scope, Removable: true, Detail: p[0], Icon: p[0]})
		}
	}
	for _, l := range strings.Split(output("snap", "list"), "\n") {
		p := strings.Fields(l)
		if len(p) < 3 || p[0] == "Name" {
			continue
		}
		if p[0] == "snapd" || p[0] == "bare" || strings.HasPrefix(p[0], "core") {
			continue
		}
		if len(p) > 5 && (strings.Contains(p[len(p)-1], "base") || strings.Contains(p[len(p)-1], "kernel") || strings.Contains(p[len(p)-1], "gadget")) {
			continue
		}
		add(App{ID: "snap:" + p[0], Name: p[0], Source: "Snap", Version: p[1], Package: p[0], Scope: "system", Removable: true, Detail: p[0], Icon: p[0]})
	}
	var dirs []string
	for _, d := range desktopDataDirs() {
		dirs = append(dirs, filepath.Join(d, "applications"))
	}
	// Package listings supply IDs, while exported launchers supply the real icons.
	byFlat := map[string][]int{}
	bySnap := map[string]int{}
	for i, a := range result {
		if a.Source == "Flatpak" {
			id, _, _ := strings.Cut(a.Package, "/")
			byFlat[a.Scope+":"+id] = append(byFlat[a.Scope+":"+id], i)
		}
		if a.Source == "Snap" {
			bySnap[a.Package] = i
		}
	}
	desktopSeen := map[string]bool{}
	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
			if e != nil || d.IsDir() || !strings.HasSuffix(path, ".desktop") {
				return nil
			}
			rel, _ := filepath.Rel(dir, path)
			key := strings.ReplaceAll(rel, string(os.PathSeparator), "-")
			if strings.HasPrefix(key, "ease-managed-") || key == "ease-app-manager.desktop" {
				return nil
			}
			v := desktopFields(path)
			if v["X-Flatpak"] == "" && v["X-SnapInstanceName"] == "" {
				if desktopSeen[key] {
					return nil
				}
				desktopSeen[key] = true
			}
			if v["Type"] != "Application" || v["Name"] == "" || v["Hidden"] == "true" || v["NoDisplay"] == "true" || v["Exec"] == "" {
				return nil
			}
			if id := v["X-Flatpak"]; id != "" {
				scope := "system"
				if strings.HasPrefix(path, dataHome()+"/") {
					scope = "user"
				}
				for _, i := range byFlat[scope+":"+id] {
					if len(result[i].Icons) == 0 {
						setLauncherIcon(&result[i], v["Icon"], path)
					}
				}
				return nil
			}
			if id := v["X-SnapInstanceName"]; id != "" {
				if i, ok := bySnap[id]; ok && len(result[i].Icons) == 0 {
					setLauncherIcon(&result[i], v["Icon"], path)
				}
				return nil
			}
			pkg, ver := m.nativeOwner(path)
			source := "Other"
			if pkg != "" {
				source = map[string]string{"deb": "DEB", "rpm": "RPM", "suse": "RPM", "arch": "Arch"}[m.System.Family]
				add(App{ID: "native:" + pkg, Name: v["Name"], Source: source, Version: ver, Package: pkg, Scope: "system", Removable: !m.System.Immutable, Detail: v["Comment"], Icon: iconValue(v["Icon"], path), Icons: iconCandidates(v["Icon"], path, pkg)})
			} else {
				add(App{ID: "desktop:" + key, Name: v["Name"], Source: source, Scope: "unknown", Detail: "Installed outside a recognized package manager; removal is not available.", Icon: iconValue(v["Icon"], path), Icons: iconCandidates(v["Icon"], path, pkg)})
			}
			return nil
		})
	}
	sort.Slice(result, func(i, j int) bool { return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name) })
	m.mu.Lock()
	m.apps = map[string]App{}
	for _, a := range result {
		m.apps[a.ID] = a
	}
	m.mu.Unlock()
	return result
}
func (m *Manager) Review(id string) (Review, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.reviews[id]
	return r, ok
}
func (m *Manager) store(r Review) Review {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reviews[r.ID] = r
	return r
}
func (m *Manager) Discard(id string) {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return
	}
	r, ok := m.reviews[id]
	delete(m.reviews, id)
	m.mu.Unlock()
	if ok && r.Work != "" {
		os.RemoveAll(r.Work)
	}
	if ok && r.Owned {
		os.RemoveAll(filepath.Dir(r.Path))
	}
}
func (m *Manager) Close() {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return
	}
	ids := []string{}
	for id := range m.reviews {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.Discard(id)
	}
}
func (m *Manager) Job(id string) (Job, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	j, ok := m.jobs[id]
	return j, ok
}
func (m *Manager) start(fn func(func(string)) error) (Job, error) {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return Job{}, errors.New("Another operation is running.")
	}
	lock, err := os.OpenFile(filepath.Join(m.Data, ".operation.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		m.mu.Unlock()
		return Job{}, err
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		m.mu.Unlock()
		return Job{}, errors.New("Another Ease window is performing an operation.")
	}
	j := Job{ID: ID(), State: "running", Message: "Working…"}
	m.jobs[j.ID] = j
	m.busy = true
	m.mu.Unlock()
	go func() {
		defer lock.Close()
		log := func(v string) {
			m.mu.Lock()
			q := m.jobs[j.ID]
			q.Log += v
			if len(q.Log) > 100000 {
				q.Log = q.Log[len(q.Log)-100000:]
			}
			m.jobs[j.ID] = q
			m.mu.Unlock()
		}
		e := fn(log)
		m.mu.Lock()
		q := m.jobs[j.ID]
		q.State = "done"
		q.Message = "Completed successfully."
		if e != nil {
			q.State = "error"
			q.Message = e.Error()
		}
		m.jobs[j.ID] = q
		m.busy = false
		m.mu.Unlock()
	}()
	return j, nil
}
func (m *Manager) Busy() bool { m.mu.Lock(); defer m.mu.Unlock(); return m.busy }
func run(log func(string), dir, n string, args ...string) error {
	p := tool(n)
	if p == "" {
		return fmt.Errorf("%s is not installed", n)
	}
	cmd := exec.Command(p, args...)
	cmd.Dir = dir
	w := logWriter{log}
	cmd.Stdout = w
	cmd.Stderr = w
	log("\n› " + n + " " + strings.Join(args, " ") + "\n")
	if e := cmd.Run(); e != nil {
		return fmt.Errorf("%s did not complete (%v). See details below.", n, e)
	}
	return nil
}

type logWriter struct{ f func(string) }

func (w logWriter) Write(p []byte) (int, error) { w.f(string(p)); return len(p), nil }
func privileged(log func(string), n string, args ...string) error {
	p := tool(n)
	if p == "" {
		return fmt.Errorf("%s is not installed", n)
	}
	return run(log, "", "pkexec", append([]string{p}, args...)...)
}
