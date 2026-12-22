package main

import (
	"ease.local/appmanager/internal/manager"
	"ease.local/appmanager/internal/window"
	"fmt"
	"os"
	"runtime"
)

func main() {
	runtime.LockOSThread()
	if os.Geteuid() == 0 {
		fmt.Fprintln(os.Stderr, "Run Ease as your regular user, not root.")
		os.Exit(1)
	}
	m, e := manager.New()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	defer m.Close()
	if len(os.Args) > 1 && os.Args[1] == "--remove-desktop" {
		if len(os.Args) != 3 {
			fmt.Fprintln(os.Stderr, "Usage: ease --remove-desktop /path/to/app.desktop")
			os.Exit(2)
		}
		if e = window.ShowRemoval(m, manager.LocalPath(os.Args[2])); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		return
	}
	var paths []string
	for _, arg := range os.Args[1:] {
		if arg == "--" {
			continue
		}
		if p := manager.LocalPath(arg); p != "" {
			paths = append(paths, p)
		}
	}
	if e = window.Show(m, paths); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
