package manager

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Find a bundled icon by its standard .DirIcon or the archive's own desktop
// metadata. Do not execute a downloaded application to obtain an icon.
func portableIcon(dir, source string) string {
	if source == "AppImage" {
		return appImageIcon(dir)
	}
	if source != "Portable" {
		return ""
	}
	root := filepath.Join(dir, "files")
	var found string
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() == ".DirIcon" && insideIcon(root, p) {
			found = p
			return filepath.SkipAll
		}
		if strings.HasSuffix(d.Name(), ".desktop") && insideIcon(root, p) {
			v := desktopFields(p)
			raw := v["Icon"]
			if raw == "" {
				return nil
			}
			for _, name := range []string{raw, raw + ".png", raw + ".svg", raw + ".xpm"} {
				if filepath.IsAbs(name) {
					continue
				}
				candidate := filepath.Join(filepath.Dir(p), name)
				if insideIcon(root, candidate) {
					found = candidate
					return filepath.SkipAll
				}
			}
		}
		return nil
	})
	return found
}
func insideIcon(root, p string) bool {
	real, e := filepath.EvalSymlinks(p)
	if e != nil {
		return false
	}
	rel, e := filepath.Rel(root, real)
	if e != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return false
	}
	st, e := os.Stat(real)
	return e == nil && st.Mode().IsRegular() && st.Size() > 0 && st.Size() <= 4<<20
}

// AppImage type 2 contains a SquashFS after its ELF runtime. Validate the
// exact filesystem magic at the section-table end; never run the runtime.
func appImageOffset(f *os.File) (uint64, bool) {
	var h [64]byte
	if _, e := io.ReadFull(f, h[:]); e != nil {
		return 0, false
	}
	if !bytes.Equal(h[:4], []byte{0x7f, 'E', 'L', 'F'}) || !bytes.Equal(h[8:11], []byte{'A', 'I', 2}) {
		return 0, false
	}
	var order binary.ByteOrder = binary.LittleEndian
	if h[5] == 2 {
		order = binary.BigEndian
	} else if h[5] != 1 {
		return 0, false
	}
	var start, size, count uint64
	switch h[4] {
	case 1:
		start = uint64(order.Uint32(h[32:36]))
		size = uint64(order.Uint16(h[46:48]))
		count = uint64(order.Uint16(h[48:50]))
	case 2:
		start = order.Uint64(h[40:48])
		size = uint64(order.Uint16(h[58:60]))
		count = uint64(order.Uint16(h[60:62]))
	default:
		return 0, false
	}
	st, e := f.Stat()
	if e != nil || start == 0 || size == 0 || count == 0 || start > uint64(st.Size()) || size*count > uint64(st.Size())-start {
		return 0, false
	}
	off := start + size*count
	var magic [4]byte
	if _, e = f.ReadAt(magic[:], int64(off)); e != nil || string(magic[:]) != "hsqs" {
		return 0, false
	}
	return off, true
}
func appImageIcon(dir string) string {
	cached := filepath.Join(dir, "app-icon.png")
	if insideIcon(dir, cached) {
		return cached
	}
	helper := tool("unsquashfs")
	if helper == "" {
		return ""
	}
	path := filepath.Join(dir, "app.AppImage")
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	off, ok := appImageOffset(f)
	f.Close()
	if !ok {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, helper, "-cat", "-offset", fmt.Sprint(off), path, ".DirIcon")
	pipe, e := cmd.StdoutPipe()
	if e != nil || cmd.Start() != nil {
		return ""
	}
	b, e := io.ReadAll(io.LimitReader(pipe, (4<<20)+1))
	pipe.Close()
	if cmd.Wait() != nil || e != nil || len(b) > 4<<20 {
		return ""
	}
	// Only cache recognizable PNG data. Other embedded formats fall back safely.
	if !bytes.HasPrefix(b, []byte{137, 80, 78, 71, 13, 10, 26, 10}) {
		return ""
	}
	out, e := os.OpenFile(cached, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return ""
	}
	_, e = out.Write(b)
	closeErr := out.Close()
	if e != nil || closeErr != nil {
		os.Remove(cached)
		return ""
	}
	return cached
}
