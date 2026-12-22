//go:build linux && cgo

package window

/*
#include "native.h"
*/
import "C"

import (
	"ease.local/appmanager/internal/manager"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// The installer has its own native window and state machine. It never loads
// installed-app discovery or displays the manager's navigation.
type installer struct {
	m                                            *manager.Manager
	win, body, header, choice, progress, details widget
	paths                                        []string
	path, name, lastLog                          string
	review                                       manager.Review
	job                                          manager.Job
	reviewch                                     chan result
	state                                        string
	lastPulse                                    time.Time
}

func detailPanel(parent widget, title, contents string) widget {
	var exp widget
	str(title, func(p *C.char) { exp = C.expander(p) })
	class(exp, "ease-installer-details")
	sc := C.scroll()
	C.size(sc, -1, 128)
	view := logview(contents)
	C.add(sc, view)
	C.add(exp, sc)
	pack(parent, exp, false)
	return view
}
func updateLog(w widget, s string) {
	if w != nil {
		str(s, func(p *C.char) { C.logupdate(w, p) })
	}
}
func displaySize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	if n < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB", float64(n)/(1024*1024*1024))
}
func formatName(k string) string {
	switch k {
	case "deb":
		return "Debian package"
	case "rpm":
		return "RPM package"
	case "arch":
		return "Arch package"
	case "appimage":
		return "AppImage"
	case "archive":
		return "Portable archive"
	case "aur", "pkgbuild":
		return "AUR build recipe"
	case "flatpak":
		return "Flatpak"
	default:
		return "Application file"
	}
}
func needsAdmin(k string) bool  { return k == "rpm" || k == "deb" || k == "arch" || k == "aur" }
func (i *installer) busy() bool { return i.state == "checking" || i.state == "installing" }

// Each state has one headline, one supporting group, and one primary action.
func (i *installer) reset(state, step, title, desc, symbol string) {
	i.state = state
	C.clear(i.body)
	i.choice, i.progress, i.details = nil, nil, nil
	set(i.header, step)
	hero := C.box(0, 12)
	class(hero, "ease-hero")
	// The branded header identifies Ease; reserve hero icons for actual results.
	if state == "done" || state == "blocked" || state == "failed" {
		var image widget
		str(symbol, func(p *C.char) { image = C.symbol(p, 32) })
		if state == "done" {
			class(image, "ease-icon-success")
		} else {
			class(image, "ease-icon-warning")
		}
		C.middle(image)
		pack(hero, image, false)
	}
	txt := C.box(1, 4)
	paragraph(txt, title, "ease-installer-title")
	if desc != "" {
		paragraph(txt, desc, "ease-installer-secondary")
	}
	pack(hero, txt, true)
	pack(i.body, hero, false)
}
func (i *installer) panel() widget {
	p := C.box(1, 8)
	class(p, "ease-installer-card")
	pack(i.body, p, false)
	return p
}
func fact(parent widget, title, value string) {
	col := C.box(1, 4)
	paragraph(col, title, "ease-fact-label")
	paragraph(col, value, "ease-fact-value")
	pack(parent, col, true)
}
func (i *installer) actions(left string, leftID int, right string, rightID int) {
	row := C.box(0, 8)
	class(row, "ease-installer-actions")
	if right != "" {
		b := button(right, rightID)
		class(b, "suggested-action")
		class(b, "ease-installer-primary")
		end(row, b)
	}
	if left != "" {
		b := button(left, leftID)
		class(b, "ease-installer-secondary-button")
		end(row, b)
	}
	if left != "" || right != "" {
		pack(i.body, row, false)
	} else {
		C.destroy(row)
	}
	i.fit()
}
func (i *installer) fit() {
	C.show(i.body)
	C.fit_installer(i.win)
}
func (i *installer) startCheck(path string) {
	if i.review.ID != "" {
		i.m.Discard(i.review.ID)
		i.review = manager.Review{}
	}
	i.path = path
	i.name = filepath.Base(path)
	i.lastLog = ""
	i.reset("checking", "Review (1/3)", "Checking download", i.name, "package-x-generic-symbolic")
	p := i.panel()
	i.progress = C.progressbar()
	class(i.progress, "ease-installer-progress")
	pack(p, i.progress, false)
	i.actions("", 0, "", 0)
	go func() { r, e := stage(i.m, path); i.reviewch <- result{r, e} }()
}
func (i *installer) showReview(r manager.Review) {
	i.review = r
	if r.DisplayName != "" {
		i.name = r.DisplayName
	}
	if !r.Allowed {
		i.reset("blocked", "Compatibility", "Not compatible with this system", i.name, "dialog-warning-symbolic")
		p := i.panel()
		paragraph(p, "Choose a compatible download", "ease-fact-value")
		paragraph(p, r.Message, "ease-installer-secondary")
		facts := C.box(0, 12)
		C.homogeneous(facts)
		fact(facts, "Your system", i.m.System.Name)
		fact(facts, "Recommended format", i.m.System.Format)
		pack(p, facts, false)
		paragraph(i.body, "No changes have been made to your computer.", "ease-muted")
		detailPanel(i.body, "File details", i.fileDetails())
		if len(i.paths) > 0 {
			i.actions("Close", 10, "Next file", 11)
		} else {
			i.actions("", 0, "Close", 10)
		}
		return
	}
	i.reset("review", "Review (1/3)", i.name, "", "package-x-generic-symbolic")
	p := i.panel()
	facts := C.box(0, 12)
	C.homogeneous(facts)
	version := r.Version
	if version == "" {
		version = "Not provided"
	}
	fact(facts, "Version", version)
	fact(facts, "Package type", formatName(r.Kind))
	fact(facts, "File size", displaySize(r.Size))
	pack(p, facts, false)
	pack(p, C.separator(), false)
	status := C.box(0, 8)
	check := label("✓", "ease-compat-icon")
	C.top(check)
	pack(status, check, false)
	copy := C.box(1, 2)
	paragraph(copy, "Supported package format", "ease-fact-value")
	paragraph(copy, i.m.System.Name, "ease-installer-secondary")
	if r.Kind == "aur" || r.Kind == "archive" {
		paragraph(copy, r.Message, "ease-installer-secondary")
	} else if needsAdmin(r.Kind) {
		paragraph(copy, "Administrator approval is required.", "ease-installer-secondary")
	} else {
		paragraph(copy, "Installs for your account only.", "ease-installer-secondary")
	}
	pack(status, copy, true)
	pack(p, status, false)
	if r.Kind == "archive" {
		paragraph(i.body, "Choose the application to launch", "ease-name")
		i.choice = C.combo()
		for _, c := range r.Choices {
			comboAdd(i.choice, c)
		}
		if len(r.Choices) == 1 {
			C.comboset(i.choice, 0)
		} else {
			comboAdd(i.choice, "Select a launcher…")
			C.comboset(i.choice, C.int(len(r.Choices)))
		}
		pack(i.body, i.choice, false)
	}
	paragraph(i.body, "Only install software from a source you trust.", "ease-installer-secondary")
	detailPanel(i.body, "Technical details", i.fileDetails())
	i.actions("Cancel", 10, "Install", 7)
}
func (i *installer) fileDetails() string {
	r := i.review
	s := fmt.Sprintf("File: %s\nFormat: %s\nSize: %s\nSystem: %s (%s)\n\n%s", filepath.Base(i.path), formatName(r.Kind), displaySize(r.Size), i.m.System.Name, i.m.System.Arch, r.Message)
	if r.Meta != "" {
		s += "\n\n" + r.Meta
	}
	if r.Script != "" {
		s += "\n\nBuild recipe:\n" + r.Script
	}
	return s
}
func (i *installer) startInstall() {
	if i.state != "review" || !i.review.Allowed {
		return
	}
	choice := ""
	if i.choice != nil {
		n := int(C.comboindex(i.choice))
		if n < 0 || n >= len(i.review.Choices) {
			dialog(i.win, "Choose a launcher", "Select the executable that opens the application.")
			return
		}
		choice = i.review.Choices[n]
	}
	if i.review.Kind == "aur" && !ask(i.win, "Build this AUR package?", "This recipe executes code on your computer. Review the build recipe under Technical details and proceed only if you trust it.", "Build and install") {
		return
	}
	j, e := i.m.Install(i.review.ID, choice)
	if e != nil {
		dialog(i.win, "Could not start installation", e.Error())
		return
	}
	i.job = j
	i.reset("installing", "Install (2/3)", "Installing application", i.name, "package-x-generic-symbolic")
	p := i.panel()
	i.progress = C.progressbar()
	class(i.progress, "ease-installer-progress")
	pack(p, i.progress, false)
	if needsAdmin(i.review.Kind) {
		paragraph(p, "Approve the administrator prompt if it appears. Keep this window open.", "ease-installer-secondary")
	} else {
		paragraph(p, "Keep this window open until installation finishes.", "ease-installer-secondary")
	}
	i.details = detailPanel(i.body, "Technical details", "Waiting for the package manager…")
	i.actions("", 0, "", 0)
}
func (i *installer) finish(j manager.Job) {
	i.job = j
	i.review = manager.Review{}
	if j.State == "done" {
		i.reset("done", "Complete (3/3)", "Installation complete", i.name, "object-select-symbolic")
		p := i.panel()
		paragraph(p, "If the app includes a launcher, you can open it from your applications menu.", "ease-installer-secondary")
	} else {
		i.reset("failed", "Installation stopped", "Installation couldn't finish", i.name, "dialog-error-symbolic")
		p := i.panel()
		paragraph(p, "Check Technical details for the error before trying again.", "")
		paragraph(i.body, "Some changes may already have been made.", "ease-muted")
	}
	detailPanel(i.body, "Technical details", strings.TrimSpace(j.Message+"\n\n"+j.Log))
	if len(i.paths) > 0 {
		i.actions("Close", 10, "Next file", 11)
	} else {
		i.actions("", 0, "Done", 10)
	}
}
func (i *installer) next() {
	if len(i.paths) > 0 {
		p := i.paths[0]
		i.paths = i.paths[1:]
		i.startCheck(p)
	}
}
func showInstaller(m *manager.Manager, paths []string) error {
	i := &installer{m: m, paths: paths, reviewch: make(chan result, 1)}
	i.win = C.installerwin()
	root := C.box(1, 0)
	class(root, "ease-installer-root")
	C.add(i.win, root)
	header := C.box(0, 8)
	class(header, "ease-installer-header")
	pack(header, brandLogo(24), false)
	pack(header, label("Ease Installer", "ease-installer-brand"), false)
	i.header = label("", "ease-fact-label")
	end(header, i.header)
	pack(root, header, false)
	i.body = C.box(1, 12)
	C.margin(i.body, 16)
	pack(root, i.body, false)
	i.next()
	C.windowshow(i.win)
	defer C.destroy(i.win)
	for {
		C.tick()
		if C.closing() != 0 {
			if i.busy() {
				dialog(i.win, "Please keep this window open", "Ease is still working. Closing during an operation could interrupt installation.")
			} else {
				return nil
			}
		}
		for {
			id := int(C.event())
			if id == 0 {
				break
			}
			if i.busy() {
				continue
			}
			switch id {
			case 7:
				i.startInstall()
			case 10:
				return nil
			case 11:
				i.next()
			}
		}
		select {
		case r := <-i.reviewch:
			if r.err != nil {
				i.reset("blocked", "File check", "Could not open this file", i.name, "dialog-error-symbolic")
				p := i.panel()
				paragraph(p, "Try downloading the file again or check that you have permission to read it.", "")
				detailPanel(i.body, "Technical details", r.err.Error())
				if len(i.paths) > 0 {
					i.actions("Close", 10, "Next file", 11)
				} else {
					i.actions("", 0, "Close", 10)
				}
			} else {
				i.showReview(r.review)
			}
		default:
		}
		if i.state == "installing" {
			if j, ok := m.Job(i.job.ID); ok {
				if j.State != "running" {
					i.finish(j)
				} else if j.Log != i.lastLog {
					i.lastLog = j.Log
					updateLog(i.details, j.Log)
				}
			}
		}
		if i.busy() && i.progress != nil && time.Since(i.lastPulse) >= 80*time.Millisecond {
			C.pulse(i.progress)
			i.lastPulse = time.Now()
		}
		time.Sleep(25 * time.Millisecond)
	}
}
