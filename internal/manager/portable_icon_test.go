package manager

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestAppImageOffset(t *testing.T) {
	b := make([]byte, 132)
	copy(b, []byte{0x7f, 'E', 'L', 'F', 2, 1})
	copy(b[8:], []byte{'A', 'I', 2})
	binary.LittleEndian.PutUint64(b[40:], 64)
	binary.LittleEndian.PutUint16(b[58:], 64)
	binary.LittleEndian.PutUint16(b[60:], 1)
	copy(b[128:], []byte("hsqs"))
	p := filepath.Join(t.TempDir(), "app.AppImage")
	os.WriteFile(p, b, 0600)
	f, _ := os.Open(p)
	defer f.Close()
	if off, ok := appImageOffset(f); !ok || off != 128 {
		t.Fatal(off, ok)
	}
	b[128] = 0
	os.WriteFile(p, b, 0600)
	f.Seek(0, 0)
	if _, ok := appImageOffset(f); ok {
		t.Fatal("invalid magic accepted")
	}
}
