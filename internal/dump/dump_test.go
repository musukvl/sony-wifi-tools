package dump

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/knallli/alpha2go/ptpip"

	"github.com/musukvl/sony-wifi-tools/internal/xmp"
)

func TestEnsureSidecarKeepsExistingFile(t *testing.T) {
	dir := t.TempDir()
	media := filepath.Join(dir, "DSC01309.ARW")
	if err := os.WriteFile(media, []byte("raw"), 0600); err != nil {
		t.Fatal(err)
	}
	sidecar := xmp.PathFor(media)
	original := []byte("keep-existing-sidecar")
	if err := os.WriteFile(sidecar, original, 0600); err != nil {
		t.Fatal(err)
	}

	err := ensureSidecar(media, ptpip.SonyContent{ID: 1}, ptpip.SonyContentFile{
		Path: "A:/DCIM/10061216/DSC01309.ARW",
		ID:   1,
		Size: 3,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(sidecar)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("sidecar was rewritten: %s", got)
	}
}

func TestEnsureSidecarWritesMissingFile(t *testing.T) {
	dir := t.TempDir()
	media := filepath.Join(dir, "DSC01309.ARW")
	if err := os.WriteFile(media, []byte("raw"), 0600); err != nil {
		t.Fatal(err)
	}

	err := ensureSidecar(media, ptpip.SonyContent{ID: 1}, ptpip.SonyContentFile{
		Path: "A:/DCIM/10061216/DSC01309.ARW",
		ID:   1,
		Size: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(xmp.PathFor(media)); err != nil {
		t.Fatal(err)
	}
}
