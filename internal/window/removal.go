//go:build linux && cgo

package window

/*
#include "native.h"
*/
import "C"
import (
	"ease.local/appmanager/internal/manager"
	"fmt"
	"strings"
	"time"
)

// ShowRemoval is the focused native flow used by the desktop context menu.
func ShowRemoval(m *manager.Manager, path string) error {
	if n := C.init_native(); n != 0 {
		return fmt.Errorf("GTK desktop unavailable (code %d)", int(n))
	}
	if e := initBrand(); e != nil {
		return e
	}
	i := &installer{m: m}
	i.win = C.installerwin()
	defer C.destroy(i.win)
	str("Ease Uninstaller", func(p *C.char) { C.settitle(i.win, p) })
	root := C.box(1, 0)
	class(root, "ease-installer-root")
	C.add(i.win, root)
	header := C.box(0, 8)
	class(header, "ease-installer-header")
	pack(header, brandLogo(24), false)
	pack(header, label("Ease Uninstaller", "ease-installer-brand"), false)
	i.header = label("", "ease-fact-label")
	end(header, i.header)
	pack(root, header, false)
	i.body = C.box(1, 12)
	C.margin(i.body, 16)
	pack(root, i.body, false)
	i.reset("checking", "Check application", "Finding application", "Checking which package owns this launcher.", "")
	i.progress = C.progressbar()
	class(i.progress, "ease-installer-progress")
	pack(i.body, i.progress, false)
	i.actions("", 0, "", 0)
	C.windowshow(i.win)
	type lookup struct {
		app manager.App
		err error
	}
	ch := make(chan lookup, 1)
	go func() { a, e := m.ResolveDesktop(path); ch <- lookup{a, e} }()
	var a manager.App
	for {
		C.tick()
		if C.closing() != 0 {
			if i.state == "installing" {
				dialog(i.win, "Removal in progress", "Keep this window open until the operation finishes.")
			} else {
				return nil
			}
		}
		for {
			id := int(C.event())
			if id == 0 {
				break
			}
			if i.state == "installing" {
				continue
			}
			switch id {
			case 10:
				return nil
			case 7:
				if i.state != "review" {
					continue
				}
				j, e := m.Remove(a.ID)
				if e != nil {
					dialog(i.win, "Could not start removal", e.Error())
					continue
				}
				i.job = j
				i.reset("installing", "Remove (2/3)", "Removing application", a.Name, "")
				p := i.panel()
				i.progress = C.progressbar()
				class(i.progress, "ease-installer-progress")
				pack(p, i.progress, false)
				paragraph(p, "Approve the administrator prompt if it appears. Keep this window open.", "ease-installer-secondary")
				i.details = detailPanel(i.body, "Technical details", "Waiting for the package manager…")
				i.actions("", 0, "", 0)
			}
		}
		select {
		case r := <-ch:
			if r.err != nil {
				i.reset("blocked", "Not available", "Cannot remove this application", r.err.Error(), "dialog-warning-symbolic")
				i.actions("", 0, "Close", 10)
			} else {
				a = r.app
				i.reset("review", "Review (1/3)", "Remove "+a.Name+"?", "", "")
				p := i.panel()
				row := C.box(0, 12)
				C.homogeneous(row)
				fact(row, "Source", a.Source)
				ver := a.Version
				if ver == "" {
					ver = "Not available"
				}
				fact(row, "Version", ver)
				fact(row, "Scope", a.Scope)
				pack(p, row, false)
				paragraph(p, "The application will be uninstalled. Personal files are normally kept. Other launchers belonging to the same package may also disappear.", "ease-installer-secondary")
				if a.Scope == "system" {
					paragraph(i.body, "Administrator approval may be required.", "ease-installer-secondary")
				}
				detailPanel(i.body, "Technical details", "Package: "+a.Package+"\nLauncher: "+path)
				row = C.box(0, 8)
				class(row, "ease-installer-actions")
				b := button("Remove", 7)
				class(b, "destructive-action")
				class(b, "ease-installer-primary")
				end(row, b)
				cancel := button("Cancel", 10)
				class(cancel, "ease-installer-secondary-button")
				end(row, cancel)
				pack(i.body, row, false)
				i.fit()
			}
		default:
		}
		if i.state == "installing" {
			if j, ok := m.Job(i.job.ID); ok {
				if j.State == "running" {
					if j.Log != i.lastLog {
						i.lastLog = j.Log
						updateLog(i.details, j.Log)
					}
				} else {
					if j.State == "done" {
						i.reset("done", "Complete (3/3)", "Application removed", a.Name, "object-select-symbolic")
					} else {
						i.reset("failed", "Removal stopped", "Could not remove application", a.Name, "dialog-error-symbolic")
						p := i.panel()
						paragraph(p, "The package manager did not complete removal. Check the technical details for the reported error.", "")
					}
					detailPanel(i.body, "Technical details", strings.TrimSpace(j.Message+"\n\n"+j.Log))
					i.actions("", 0, "Done", 10)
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
