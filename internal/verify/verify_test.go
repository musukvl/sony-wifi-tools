package verify

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFinalizeAndLocalSizeOK(t *testing.T) {
	dir := t.TempDir()
	tmp := filepath.Join(dir, "tmp")
	dest := filepath.Join(dir, "out.ARW")
	data := []byte("hello-camera")
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Finalize(tmp, dest, uint64(len(data))); err != nil {
		t.Fatal(err)
	}
	ok, err := LocalSizeOK(dest, uint64(len(data)))
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	ok, err = LocalSizeOK(dest, 1)
	if err != nil || ok {
		t.Fatalf("expected size mismatch ok=%v err=%v", ok, err)
	}
}
