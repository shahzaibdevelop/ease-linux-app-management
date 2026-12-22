//go:build linux && cgo

package window

/*
#cgo LDFLAGS: -ldl
#include "native.h"
*/
import "C"
import (
	"ease.local/appmanager/internal/manager"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

//go:embed ease-logo.png
var brandPNG []byte

type widget = C.W

func brandLogo(pixels int) widget { return C.brand_image(C.int(pixels)) }

func initBrand() error {
	data := C.CBytes(brandPNG)
	defer C.free(data)
	if C.brand_init(data, C.size_t(len(brandPNG))) == 0 {
		return fmt.Errorf("Could not load the embedded Ease logo")
	}
	return nil
}

func str(s string, f func(*C.char)) {
	p := C.CString(strings.ToValidUTF8(s, "�"))
	defer C.free(unsafe.Pointer(p))
	f(p)
}
func label(s, style string) widget {
	var w widget
	str(s, func(p *C.char) { w = C.label(p) })
	if style != "" {
		class(w, style)
	}
	return w
}
func class(w widget, s string) { str(s, func(p *C.char) { C.css(w, p) }) }
func button(s string, id int) widget {
	var w widget
	str(s, func(p *C.char) { w = C.button(p, C.int(id)) })
	return w
}
func icon(s string) widget { var w widget; str(s, func(p *C.char) { w = C.image(p) }); return w }

// Keep real package icons ahead of generic fallbacks, including browser web apps.
func appIcon(a manager.App) widget {
	candidates := a.Icons
	if len(candidates) == 0 && a.Icon != "" {
		candidates = []string{a.Icon}
	}
	for _, name := range candidates {
		if name == "" || name == "application-x-executable" {
			continue
		}
		var w widget
		str(name, func(p *C.char) { w = C.try_image(p) })
		if w != nil {
			return w
		}
		if !filepath.IsAbs(name) {
			for _, path := range manager.LooseIconPaths(name) {
				str(path, func(p *C.char) { w = C.try_image(p) })
				if w != nil {
					return w
				}
			}
		}
	}
	return icon("application-x-executable")
}
func initIconThemes() {
	str(manager.PlasmaIconTheme(), func(p *C.char) { C.icon_plasma_theme(p) })
	for _, path := range manager.IconSearchPaths() {
		str(path, func(p *C.char) { C.icon_path(p) })
	}
}
func set(w widget, s string) { str(s, func(p *C.char) { C.text(w, p) }) }
func pack(p, w widget, expand bool) {
	var x C.int
	if expand {
		x = 1
	}
	C.pack(p, w, x, 0)
}
func end(p, w widget)                     { C.pack(p, w, 0, 1) }
func paragraph(p widget, s, style string) { w := label(s, style); C.wrap(w); pack(p, w, false) }
func comboAdd(w widget, s string)         { str(s, func(p *C.char) { C.comboadd(w, p) }) }
func logview(s string) widget             { var w widget; str(s, func(p *C.char) { w = C.textview(p) }); return w }
func dialog(w widget, title, body string) {
	str(title, func(t *C.char) { str(body, func(b *C.char) { C.message(w, t, b) }) })
}
func ask(w widget, title, body, yes string) bool {
	var ok bool
	str(title, func(t *C.char) {
		str(body, func(b *C.char) { str(yes, func(y *C.char) { ok = C.confirm(w, t, b, y) != 0 }) })
	})
	return ok
}
func enabled(w widget, v bool) {
	var b C.int
	if v {
		b = 1
	}
	C.sensitive(w, b)
}
func stage(m *manager.Manager, path string) (manager.Review, error) {
	f, e := os.Open(path)
	if e != nil {
		return manager.Review{}, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		return manager.Review{}, fmt.Errorf("Choose a regular file")
	}
	if st.Size() > 4<<30 {
		return manager.Review{}, fmt.Errorf("File is larger than 4 GiB")
	}
	dir, e := os.MkdirTemp(m.Data, ".input-")
	if e != nil {
		return manager.Review{}, e
	}
	p := filepath.Join(dir, filepath.Base(path))
	o, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		os.RemoveAll(dir)
		return manager.Review{}, e
	}
	n, e := io.Copy(o, io.LimitReader(f, (4<<30)+1))
	ce := o.Close()
	if e == nil {
		e = ce
	}
	if e != nil || n > 4<<30 {
		os.RemoveAll(dir)
		return manager.Review{}, fmt.Errorf("Could not import this file")
	}
	return m.Inspect(p, true), nil
}

type result struct {
	review manager.Review
	err    error
}
type ui struct {
	m                                                             *manager.Manager
	win, body, installButton, status, search, filter, rows, count widget
	page                                                          string
	apps                                                          []manager.App
	visible                                                       map[int]manager.App
	nextID                                                        int

	job    manager.Job
	listch chan []manager.App

	loading bool
	query   string
	source  int

	jobLabel             widget
	progress, jobDetails widget
	lastLog              string
	lastPulse            time.Time
	installClosed        chan struct{}
}

var sources = []string{"All sources", "DEB", "RPM", "Arch", "Flatpak", "Snap", "AppImage", "Portable", "Other"}

func (u *ui) blocked() bool { return u.job.State == "running" }
func (u *ui) refresh() {
	if u.loading {
		return
	}
	u.loading = true
	go func() { u.listch <- u.m.List() }()
	if u.page == "installed" {
		u.renderRows()
	}
}
func (u *ui) layout() {
	u.win = C.win()
	root := C.box(1, 0)
	class(root, "ease-root")
	class(root, "ease-manager")
	C.add(u.win, root)
	header := C.box(0, 12)
	class(header, "ease-manager-header")
	pack(header, brandLogo(32), false)
	brand := label("Ease", "ease-manager-brand")
	C.middle(brand)
	pack(header, brand, true)
	u.installButton = button("Install app…", 6)
	class(u.installButton, "ease-manager-primary")
	C.middle(u.installButton)
	str("Choose a downloaded application file", func(p *C.char) { C.tooltip(u.installButton, p) })
	pack(header, u.installButton, false)
	pack(root, header, false)
	u.body = C.box(1, 12)
	class(u.body, "ease-manager-content")
	pack(root, u.body, true)
	footer := C.box(0, 12)
	class(footer, "ease-manager-footer")
	u.status = label("Drop an app file to install", "ease-manager-caption")
	C.ellipsize(u.status)
	pack(footer, u.status, true)
	system := label(u.m.System.Name, "ease-manager-caption")
	str(u.m.System.Name+". Recommended package: "+u.m.System.Format, func(p *C.char) { C.tooltip(system, p) })
	pack(footer, system, false)
	pack(root, footer, false)
	C.setupdrop(u.win)
	u.installed()
	C.windowshow(u.win)
}
func (u *ui) reset(page string) {
	u.page = page
	C.clear(u.body)
	u.jobLabel = nil
	u.progress = nil
	u.jobDetails = nil
	enabled(u.installButton, !u.blocked())
}
func (u *ui) heading(title, sub string) {
	paragraph(u.body, title, "ease-title")
	paragraph(u.body, sub, "ease-muted")
}
func (u *ui) installed() {
	u.reset("installed")
	set(u.status, "Drop an app file to install")
	heading := C.box(0, 12)
	pack(heading, label("Installed apps", "ease-manager-title"), false)
	u.count = label("", "ease-manager-count")
	C.middle(u.count)
	end(heading, u.count)
	pack(u.body, heading, false)
	bar := C.box(0, 8)
	class(bar, "ease-manager-toolbar")
	u.search = C.entry()
	str("Search apps…", func(p *C.char) { C.entryplaceholder(u.search, p) })
	str(u.query, func(p *C.char) { C.entryset(u.search, p) })
	C.connectsearch(u.search, 3)
	pack(bar, u.search, true)
	u.filter = C.combo()
	for _, s := range sources {
		comboAdd(u.filter, s)
	}
	C.comboset(u.filter, C.int(u.source))
	C.connectchange(u.filter, 4)
	pack(bar, u.filter, false)
	refresh := button("Refresh", 5)
	class(refresh, "ease-manager-secondary")
	pack(bar, refresh, false)
	pack(u.body, bar, false)
	sc := C.scroll()
	class(sc, "ease-manager-list")
	u.rows = C.box(1, 0)
	C.add(sc, u.rows)
	pack(u.body, sc, true)
	u.renderRows()
	C.show(u.body)
}
func (u *ui) renderRows() {
	if u.page != "installed" {
		return
	}
	C.clear(u.rows)
	u.visible = map[int]manager.App{}
	n := 0
	for _, a := range u.apps {
		if u.query != "" && !strings.Contains(strings.ToLower(a.Name+" "+a.Package+" "+a.Detail), strings.ToLower(strings.TrimSpace(u.query))) {
			continue
		}
		if u.source > 0 && u.source < len(sources) && a.Source != sources[u.source] {
			continue
		}
		n++
		row := C.box(0, 12)
		class(row, "ease-manager-row")
		pack(row, appIcon(a), false)
		info := C.box(1, 2)
		C.middle(info)
		name := label(a.Name, "ease-manager-name")
		C.ellipsize(name)
		str(a.Name, func(p *C.char) { C.tooltip(name, p) })
		pack(info, name, false)
		// Name and version stay together. Package type has its own aligned column.
		meta := a.Version
		if !a.Removable {
			if meta != "" {
				meta += " / "
			}
			meta += "Managed elsewhere"
		}
		if meta != "" {
			desc := label(meta, "ease-manager-caption")
			C.ellipsize(desc)
			str(meta, func(p *C.char) { C.tooltip(desc, p) })
			pack(info, desc, false)
		}
		pack(row, info, true)
		source := label(a.Source, "ease-manager-source")
		C.ellipsize(source)
		C.size(source, 88, -1)
		C.middle(source)
		str("Package type: "+a.Source, func(p *C.char) { C.tooltip(source, p) })
		pack(row, source, false)
		u.nextID++
		id := u.nextID + 100
		u.visible[id] = a
		b := button("Remove", id)
		class(b, "ease-manager-remove")
		C.middle(b)
		enabled(b, a.Removable && !u.blocked() && !u.loading)
		if !a.Removable {
			str("This application is managed elsewhere", func(p *C.char) { C.tooltip(b, p) })
		}
		pack(row, b, false)
		pack(u.rows, row, false)
	}
	if u.loading {
		set(u.count, "Scanning…")
		if n == 0 {
			pack(u.rows, C.spinner(), false)
		}
	} else {
		if n == len(u.apps) {
			set(u.count, fmt.Sprintf("%d apps", n))
		} else {
			set(u.count, fmt.Sprintf("%d of %d apps", n, len(u.apps)))
		}
		if n == 0 {
			empty := C.box(1, 8)
			class(empty, "ease-manager-empty")
			title, sub := "No applications found", "Try a different search or source."
			if len(u.apps) == 0 {
				title, sub = "No installed apps found", "Install an app or refresh the list."
			}
			for _, w := range []widget{label(title, "ease-section"), label(sub, "ease-manager-caption")} {
				C.center(w)
				pack(empty, w, false)
			}
			if len(u.apps) > 0 {
				b := button("Clear filters", 8)
				C.center(b)
				pack(empty, b, false)
			}
			pack(u.rows, empty, false)
		}
	}
	C.show(u.rows)
}
func (u *ui) startJob(j manager.Job, err error) {
	if err != nil {
		dialog(u.win, "Could not start", err.Error())
		return
	}
	u.job = j
	u.reset("job")
	u.heading("Removing application…", "Keep Ease open until removal finishes.")
	u.progress = C.progressbar()
	class(u.progress, "ease-installer-progress")
	pack(u.body, u.progress, false)
	u.jobLabel = label("Approve the administrator prompt if it appears.", "ease-muted")
	C.wrap(u.jobLabel)
	pack(u.body, u.jobLabel, false)
	u.jobDetails = detailPanel(u.body, "Technical details", "Waiting for activity…")
	u.lastLog = ""
	C.show(u.body)
	set(u.status, "Operation in progress")
}
func (u *ui) finish(j manager.Job) {
	u.job = j
	u.reset("done")
	title := "Application removed"
	ic := "emblem-ok-symbolic"
	if j.State == "error" {
		title = "Could not complete the operation"
		ic = "dialog-error"
	}
	u.heading(title, j.Message)
	pack(u.body, icon(ic), false)
	if j.Log != "" {
		detailPanel(u.body, "Technical details", j.Log)
	}
	b := button("Back to installed apps", 1)
	class(b, "ease-manager-primary")
	pack(u.body, b, false)
	C.show(u.body)
	set(u.status, j.Message)
	u.refresh()
}
func (u *ui) event(id int) {
	if u.blocked() {
		if id == 9 {
			p := C.droppath()
			if p != nil {
				C.release(p)
			}
		}
		return
	}
	switch id {
	case 1:
		u.installed()
	case 2:
		u.event(6)
	case 3:
		if u.page == "installed" {
			u.query = C.GoString(C.entrytext(u.search))
			u.renderRows()
		}
	case 4:
		if u.page == "installed" {
			u.source = int(C.comboindex(u.filter))
			u.renderRows()
		}
	case 5:
		u.refresh()
	case 6:
		p := C.choose(u.win)
		if p != nil {
			path := C.GoString(p)
			C.release(p)
			u.launchInstaller(path)
		}
	case 8:
		if u.page == "installed" {
			u.query = ""
			u.source = 0
			str("", func(p *C.char) { C.entryset(u.search, p) })
			C.comboset(u.filter, 0)
			u.renderRows()
		}
	case 9:
		p := C.droppath()
		if p != nil {
			path := manager.LocalPath(C.GoString(p))
			C.release(p)
			if path != "" {
				u.launchInstaller(path)
			}
		}
	default:
		if a, ok := u.visible[id]; ok && u.page == "installed" && !u.loading && a.Removable {
			if ask(u.win, "Remove "+a.Name+"?", "This will remove the application. Personal files are normally kept. System packages may require administrator approval.", "Remove") {
				j, e := u.m.Remove(a.ID)
				u.startJob(j, e)
			}
		}
	}
}
func Show(m *manager.Manager, paths []string) error {
	if n := C.init_native(); n != 0 {
		return fmt.Errorf("GTK desktop unavailable (code %d). Install GTK 3 and run inside a graphical Linux session.", int(n))
	}
	if err := initBrand(); err != nil {
		return err
	}
	initIconThemes()
	if len(paths) > 0 {
		return showInstaller(m, paths)
	}
	u := &ui{m: m, installClosed: make(chan struct{}, 1), listch: make(chan []manager.App, 1)}
	u.layout()
	u.refresh()
	for {
		C.tick()
		if C.closing() != 0 {
			if u.blocked() {
				dialog(u.win, "Operation in progress", "Please wait for the current operation to finish before closing Ease.")
			} else {
				C.destroy(u.win)
				return nil
			}
		}
		for {
			id := int(C.event())
			if id == 0 {
				break
			}
			u.event(id)
		}
		select {
		case <-u.installClosed:
			u.refresh()
		case a := <-u.listch:
			u.apps = a
			u.loading = false
			u.renderRows()
		default:
		}
		if u.job.State == "running" {
			if j, ok := m.Job(u.job.ID); ok {
				if j.State != "running" {
					u.finish(j)
				} else {
					if j.Log != u.lastLog {
						u.lastLog = j.Log
						updateLog(u.jobDetails, j.Log)
					}
					if u.progress != nil && time.Since(u.lastPulse) >= 80*time.Millisecond {
						C.pulse(u.progress)
						u.lastPulse = time.Now()
					}
				}
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (u *ui) launchInstaller(path string) {
	exe, e := os.Executable()
	if e != nil {
		dialog(u.win, "Could not open installer", e.Error())
		return
	}
	cmd := exec.Command(exe, "--", path)
	cmd.Stderr = os.Stderr
	if e = cmd.Start(); e != nil {
		dialog(u.win, "Could not open installer", e.Error())
		return
	}
	go func() {
		_ = cmd.Wait()
		select {
		case u.installClosed <- struct{}{}:
		default:
		}
	}()
}
