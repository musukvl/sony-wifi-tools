package naming

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExpandYearDigit(t *testing.T) {
	cases := map[int]int{
		6: 2026, 7: 2027, 8: 2028, 9: 2029,
		0: 2030, 1: 2031, 5: 2035,
	}
	for d, want := range cases {
		if got := ExpandYearDigit(d); got != want {
			t.Fatalf("digit %d: got %d want %d", d, got, want)
		}
	}
}

func TestParseSonyFolder(t *testing.T) {
	n, date, ok := ParseSonyFolder("10061216")
	if !ok || n != 100 {
		t.Fatalf("got n=%d ok=%v", n, ok)
	}
	if date.Format("2006-01-02") != "2026-12-16" {
		t.Fatalf("got date %s", date.Format("2006-01-02"))
	}
}

func TestLocalDirPrefix(t *testing.T) {
	created := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	got := LocalDirPrefix(100, created)
	if got != "2026-12-16-100" {
		t.Fatalf("got %q", got)
	}
}

func TestMatchLocalDir(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "2026-12-16-100-wedding"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "2026-12-16-100"), 0755); err != nil {
		t.Fatal(err)
	}
	// Sorted: "2026-12-16-100" before "2026-12-16-100-wedding"
	got, err := MatchLocalDir(root, "2026-12-16-100")
	if err != nil {
		t.Fatal(err)
	}
	if got != "2026-12-16-100" {
		t.Fatalf("got %q", got)
	}
}

func TestMatchLocalDirSuffixOnly(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "2026-12-16-100-trip"), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := MatchLocalDir(root, "2026-12-16-100")
	if err != nil {
		t.Fatal(err)
	}
	if got != "2026-12-16-100-trip" {
		t.Fatalf("got %q", got)
	}
}

func TestIsStillImage(t *testing.T) {
	if !IsStillImage(`A:/DCIM/10061216/DSC01309.ARW`) {
		t.Fatal("expected ARW still")
	}
	if IsStillImage(`A:/PRIVATE/M4ROOT/CLIP/C0001.MP4`) {
		t.Fatal("expected MP4 skipped")
	}
}
