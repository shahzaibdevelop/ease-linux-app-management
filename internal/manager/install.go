package manager

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

const maxExpanded int64 = 8 << 30

func copyFile(src, dst string, mode os.FileMode) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	o, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	_, e = io.Copy(o, f)
	c := o.Close()
	if e != nil {
		return e
	}
	return c
}
func safePath(root, name string) (string, error) {
	if strings.ContainsAny(name, "\x00\\") || filepath.IsAbs(name) {
		return "", errors.New("Unsafe archive path")
	}
	clean := filepath.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errors.New("Archive attempts to write outside its folder")
	}
	return filepath.Join(root, clean), nil
}
func extract(path, root string) error {
	var total int64
	count := 0
	put := func(name string, mode os.FileMode, size int64, r io.Reader) error {
		count++
		if count > 30000 || size < 0 || size > maxExpanded-total {
			return errors.New("Archive exceeds safety limits")
		}
		p, e := safePath(root, name)
		if e != nil {
			return e
		}
		if mode.IsDir() {
			return os.MkdirAll(p, 0700)
		}
		if !mode.IsRegular() {
			return fmt.Errorf("Archive contains a link or special file: %s", name)
		}
		if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			return e
		}
		f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600|mode&0100)
		if e != nil {
			return e
		}
		n, e := io.CopyN(f, r, size)
		ce := f.Close()
		total += n
		if e != nil {
			return e
		}
		return ce
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	var magic [4]byte
	f.Read(magic[:])
	f.Seek(0, 0)
	if string(magic[:2]) == "PK" {
		z, e := zip.OpenReader(path)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, v := range z.File {
			r, e := v.Open()
			if e != nil {
				return e
			}
			e = put(v.Name, v.Mode(), int64(v.UncompressedSize64), r)
			if e == nil && !v.FileInfo().IsDir() {
				var b [1]byte
				_, e = r.Read(b[:])
				if e == io.EOF {
					e = nil
				} else if e == nil {
					e = errors.New("Invalid ZIP entry size")
				}
			}
			r.Close()
			if e != nil {
				return e
			}
		}
		return nil
	}
	var r io.Reader = f
	var cmd *exec.Cmd
	switch {
	case magic[0] == 0x1f && magic[1] == 0x8b:
		g, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer g.Close()
		r = g
	case string(magic[:3]) == "BZh":
		r = bzip2.NewReader(f)
	case magic[0] == 0xfd && magic[1] == 0x37, magic[0] == 0x28 && magic[1] == 0xb5:
		n := "xz"
		if magic[0] == 0x28 {
			n = "zstd"
		}
		p := tool(n)
		if p == "" {
			return fmt.Errorf("Install %s to open this archive", n)
		}
		cmd = exec.Command(p, "-dc", "--", path)
		r, e = cmd.StdoutPipe()
		if e != nil {
			return e
		}
		if e = cmd.Start(); e != nil {
			return e
		}
		defer func() {
			if cmd.ProcessState == nil {
				cmd.Process.Kill()
				cmd.Wait()
			}
		}()
	}
	t := tar.NewReader(r)
	for {
		h, e := t.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA && h.Typeflag != tar.TypeDir {
			return fmt.Errorf("Archive contains a link or special file: %s", h.Name)
		}
		if e = put(h.Name, h.FileInfo().Mode(), h.Size, t); e != nil {
			return e
		}
	}
	if count == 0 {
		return errors.New("Archive is empty")
	}
	if cmd != nil {
		_, _ = io.Copy(io.Discard, r)
		return cmd.Wait()
	}
	return nil
}
func executable(path string) bool {
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	var b [4]byte
	n, _ := f.Read(b[:])
	return n >= 2 && (string(b[:2]) == "#!" || n == 4 && string(b[:]) == "\x7fELF")
}
func nativeArchOK(a string) bool {
	a = strings.TrimSpace(a)
	if a == "all" || a == "noarch" || a == "any" {
		return true
	}
	switch runtime.GOARCH {
	case "amd64":
		return a == "amd64" || a == "x86_64"
	case "arm64":
		return a == "arm64" || a == "aarch64"
	case "386":
		return a == "i386" || a == "i686"
	case "arm":
		return a == "armhf" || a == "armv7hl"
	}
	return a == runtime.GOARCH
}
func (m *Manager) Inspect(path string, owned bool) Review {
	path, _ = filepath.Abs(path)
	r := Review{ID: ID(), Name: filepath.Base(path), Kind: Kind(path), Path: path, Owned: owned}
	fail := func(msg string) Review { r.Message = msg; r.Allowed = false; return m.store(r) }
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() {
		return fail("Choose a regular local file.")
	}
	r.Size = st.Size()
	if !compatible(m.System, r.Kind) {
		if m.System.Immutable {
			return fail("This system uses an immutable base. Choose a Flatpak or AppImage instead.")
		}
		return fail("This package is not made for " + m.System.Name + ". Download " + m.System.Format + " instead, or use an AppImage or Flatpak.")
	}
	r.Allowed = true
	switch r.Kind {
	case "deb":
		r.Meta = output("dpkg-deb", "-f", path, "Package", "Version", "Architecture")
		a := output("dpkg-deb", "-f", path, "Architecture")
		if r.Meta == "" || a == "" {
			return fail("This is not a readable Debian package.")
		}
		if !nativeArchOK(a) {
			return fail("Package architecture " + a + " does not match your computer (" + m.System.Arch + ").")
		}
		r.DisplayName = output("dpkg-deb", "-f", path, "Package")
		r.Version = output("dpkg-deb", "-f", path, "Version")
		r.Message = "Install using your system package manager. Administrator approval is required."
	case "rpm":
		r.Meta = output("rpm", "-qp", "--qf", "%{NAME} %{VERSION}-%{RELEASE} (%{ARCH})", path)
		a := output("rpm", "-qp", "--qf", "%{ARCH}", path)
		if r.Meta == "" || a == "" {
			return fail("This is not a readable RPM package.")
		}
		if !nativeArchOK(a) {
			return fail("Package architecture " + a + " does not match your computer.")
		}
		r.DisplayName = output("rpm", "-qp", "--qf", "%{NAME}", path)
		r.Version = output("rpm", "-qp", "--qf", "%{VERSION}-%{RELEASE}", path)
		r.Message = "Install using your system package manager. Administrator approval is required."
	case "arch":
		r.Meta = output("pacman", "-Qip", path)
		if r.Meta == "" {
			return fail("This is not a readable Arch package.")
		}
		r.Message = "Install an Arch binary package using pacman. Administrator approval is required."
	case "flatpak":
		if tool("flatpak") == "" {
			return fail("Flatpak is not installed. Enable Flatpak on your system first.")
		}
		r.Message = "Install for your account using Flatpak. A configured remote and dependencies may be required."
	case "appimage":
		f, e := os.Open(path)
		if e != nil {
			return fail(e.Error())
		}
		var b [20]byte
		n, _ := io.ReadFull(f, b[:])
		f.Close()
		if n != 20 || string(b[:4]) != "\x7fELF" || string(b[8:10]) != "AI" || (b[10] != 1 && b[10] != 2) {
			return fail("This file does not look like a valid AppImage.")
		}
		if b[5] == 1 {
			machine := int(b[18]) + int(b[19])*256
			if (runtime.GOARCH == "amd64" && machine != 62) || (runtime.GOARCH == "arm64" && machine != 183) {
				return fail("AppImage architecture does not match your computer.")
			}
		}
		r.Message = "Copy this portable app into your account and add it to the application menu. No administrator access needed."
	case "archive", "pkgbuild":
		work, e := os.MkdirTemp(m.Data, ".review-")
		if e != nil {
			return fail(e.Error())
		}
		r.Work = work
		if r.Kind == "pkgbuild" {
			e = copyFile(path, filepath.Join(work, "PKGBUILD"), 0600)
		} else {
			e = extract(path, work)
		}
		if e != nil {
			return fail("Could not unpack this file: " + e.Error())
		}
		var scripts []string
		filepath.WalkDir(work, func(p string, d os.DirEntry, e error) error {
			if e != nil || d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(work, p)
			if d.Name() == "PKGBUILD" {
				scripts = append(scripts, p)
			}
			if executable(p) {
				r.Choices = append(r.Choices, rel)
			}
			return nil
		})
		if len(scripts) > 0 {
			r.Kind = "aur"
			r.Choices = nil
			if !compatible(m.System, "aur") {
				return fail("This is an Arch/AUR build recipe, not an installer for " + m.System.Name + ". Look for " + m.System.Format + " instead.")
			}
			if len(scripts) != 1 {
				return fail("Multiple PKGBUILD recipes found. Import a single AUR source package.")
			}
			b, e := os.ReadFile(scripts[0])
			if e != nil || len(b) > 128000 {
				return fail("Cannot safely display this build recipe.")
			}
			r.Script = string(b)
			r.Choices = []string{strings.TrimPrefix(scripts[0], work+string(os.PathSeparator))}
			r.Message = "AUR recipes execute code as your user. Review the recipe and source files. Build dependencies must already be installed."
			if tool("makepkg") == "" {
				return fail("makepkg is not installed. Install Arch's base-devel tools first.")
			}
		} else {
			sort.Strings(r.Choices)
			if len(r.Choices) == 0 {
				return fail("No Linux launcher was found. This may be source code or a data archive. Download a packaged Linux version instead.")
			}
			if len(r.Choices) > 250 {
				return fail("Too many possible launchers. Choose a packaged version instead.")
			}
			r.Message = "This is a portable archive. Choose the app's executable below; files will be copied into your account, not run during installation."
		}
	default:
		return fail("This format is not supported. Choose a DEB, RPM, AppImage, Arch package, Flatpak, ZIP or TAR archive.")
	}
	return m.store(r)
}
func quoteExec(s string) string {
	s = strings.ReplaceAll(s, "%", "%%")
	s = strings.NewReplacer("\\", "\\\\\\\\", "\"", "\\\\\"", "`", "\\\\`", "$", "\\\\$").Replace(s)
	return "\"" + s + "\""
}
func desktopText(s string) string {
	return strings.NewReplacer("\\", "\\\\", "\n", " ", "\r", " ", "\t", " ").Replace(s)
}
func cleanName(n string) string {
	for _, ext := range []string{".tar.gz", ".tar.xz", ".tar.bz2", ".tar.zst", ".appimage", ".tgz", ".zip", ".tar"} {
		if strings.HasSuffix(strings.ToLower(n), ext) {
			n = n[:len(n)-len(ext)]
			break
		}
	}
	return n
}
func (m *Manager) portable(r Review, choice string) error {
	id := ID()
	dir := filepath.Join(m.Data, id)
	if e := os.Mkdir(dir, 0700); e != nil {
		return e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(dir)
		}
	}()
	var launch string
	if r.Kind == "appimage" {
		launch = filepath.Join(dir, "app.AppImage")
		if e := copyFile(r.Path, launch, 0700); e != nil {
			return e
		}
	} else {
		allowed := false
		for _, p := range r.Choices {
			if p == choice {
				allowed = true
			}
		}
		if !allowed {
			return errors.New("Choose a valid launcher")
		}
		payload := filepath.Join(dir, "files")
		if e := os.Rename(r.Work, payload); e != nil {
			return e
		}
		launch = filepath.Join(payload, choice)
		if e := os.Chmod(launch, 0700); e != nil {
			return e
		}
	}
	name := cleanName(r.Name)
	source := "Portable"
	if r.Kind == "appimage" {
		source = "AppImage"
	}
	a := App{ID: "managed:" + id, Name: name, Source: source, Package: id, Scope: "user", Removable: true, Detail: "Managed by Ease"}
	a.Icon = portableIcon(dir, source)
	if a.Icon == "" {
		a.Icon = "application-x-executable"
	}
	b, _ := json.Marshal(a)
	if e := os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0600); e != nil {
		return e
	}
	dd := filepath.Join(dataHome(), "applications")
	if e := os.MkdirAll(dd, 0755); e != nil {
		return e
	}
	desktop := "[Desktop Entry]\nType=Application\nName=" + desktopText(name) + "\nExec=" + quoteExec(launch) + "\nPath=" + desktopText(filepath.Dir(launch)) + "\nIcon=" + desktopText(a.Icon) + "\nTerminal=false\nCategories=Utility;\n"
	if e := os.WriteFile(filepath.Join(dd, "ease-managed-"+id+".desktop"), []byte(desktop), 0644); e != nil {
		return e
	}
	ok = true
	return nil
}
func (m *Manager) Install(id, choice string) (Job, error) {
	r, ok := m.Review(id)
	if !ok || !r.Allowed {
		return Job{}, errors.New("Review a compatible file first")
	}
	return m.start(func(log func(string)) error {
		defer func() {
			m.mu.Lock()
			delete(m.reviews, id)
			m.mu.Unlock()
			if r.Work != "" {
				os.RemoveAll(r.Work)
			}
			if r.Owned {
				os.RemoveAll(filepath.Dir(r.Path))
			}
		}()
		switch r.Kind {
		case "deb":
			return privileged(log, "apt-get", "-y", "--no-remove", "install", r.Path)
		case "rpm":
			if m.System.Family == "suse" {
				return privileged(log, "zypper", "--non-interactive", "install", r.Path)
			}
			return privileged(log, "dnf", "-y", "install", r.Path)
		case "arch":
			return privileged(log, "pacman", "-U", "--noconfirm", "--", r.Path)
		case "flatpak":
			return run(log, "", "flatpak", "install", "--user", "--noninteractive", "--", r.Path)
		case "appimage", "archive":
			log("Preparing portable application files…\n")
			e := m.portable(r, choice)
			if e == nil {
				log("Application registered in your applications menu.\n")
			}
			return e
		case "aur":
			dir := filepath.Dir(filepath.Join(r.Work, r.Choices[0]))
			if e := run(log, dir, "makepkg", "--noconfirm"); e != nil {
				return e
			}
			es, e := os.ReadDir(dir)
			if e != nil {
				return e
			}
			args := []string{"-U", "--noconfirm", "--"}
			for _, v := range es {
				if v.Type().IsRegular() && Kind(v.Name()) == "arch" {
					args = append(args, filepath.Join(dir, v.Name()))
				}
			}
			if len(args) == 3 {
				return errors.New("Build did not produce packages in the recipe directory; check PKGDEST.")
			}
			return privileged(log, "pacman", args...)
		}
		return errors.New("Unsupported installer")
	})
}

var packageRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+@:/-]*$`)
var idRE = regexp.MustCompile(`^[a-f0-9]{32}$`)

func (m *Manager) Remove(id string) (Job, error) {
	m.mu.Lock()
	a, ok := m.apps[id]
	m.mu.Unlock()
	if !ok || !a.Removable || !packageRE.MatchString(a.Package) {
		return Job{}, errors.New("This app cannot be removed here")
	}
	return m.start(func(log func(string)) error {
		switch a.Source {
		case "AppImage", "Portable":
			if !idRE.MatchString(a.Package) {
				return errors.New("Invalid managed app")
			}
			p := filepath.Join(dataHome(), "applications", "ease-managed-"+a.Package+".desktop")
			if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
				return e
			}
			return os.RemoveAll(filepath.Join(m.Data, a.Package))
		case "Flatpak":
			if a.Scope != "user" && a.Scope != "system" {
				return errors.New("Invalid scope")
			}
			return run(log, "", "flatpak", "uninstall", "--"+a.Scope, "--noninteractive", "--", a.Package)
		case "Snap":
			return privileged(log, "snap", "remove", a.Package)
		case "DEB": // apt protects essential packages; refuse removal if it would also remove another package.
			sim := output("apt-get", "-s", "remove", a.Package)
			if sim == "" {
				return errors.New("Could not preview the removal.")
			}
			count := 0
			for _, line := range strings.Split(sim, "\n") {
				if strings.HasPrefix(line, "Remv ") {
					count++
				}
			}
			if count != 1 {
				return errors.New("Removal would affect additional packages. Use your distribution's software manager to review it.")
			}
			return privileged(log, "apt-get", "-y", "remove", a.Package)
		case "RPM":
			return privileged(log, "rpm", "-e", "--", a.Package)
		case "Arch":
			return privileged(log, "pacman", "-R", "--noconfirm", "--", a.Package)
		}
		return errors.New("Unknown source")
	})
}
func LocalPath(arg string) string {
	if strings.HasPrefix(arg, "file:") {
		u, e := url.Parse(arg)
		if e != nil || u.Host != "" && u.Host != "localhost" {
			return ""
		}
		return u.Path
	}
	return arg
}
