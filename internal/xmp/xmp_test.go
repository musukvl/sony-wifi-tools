package xmp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	media := filepath.Join(dir, "DSC01309.ARW")
	if err := os.WriteFile(media, []byte("raw"), 0600); err != nil {
		t.Fatal(err)
	}
	err := Write(media, Meta{
		OriginalPath: `A:/DCIM/10061216/DSC01309.ARW`,
		OriginalName: "DSC01309.ARW",
		Size:         3,
		ContentID:    0x20001,
		FileID:       1,
		SyncedAt:     time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(PathFor(media))
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	for _, want := range []string{
		"DSC01309.ARW",
		`A:/DCIM/10061216/DSC01309.ARW`,
		"<sonyWifiTools:CameraSize>3</sonyWifiTools:CameraSize>",
		"<sonyWifiTools:ContentID>131073</sonyWifiTools:ContentID>",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
}
