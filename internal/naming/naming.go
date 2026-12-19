// Package naming maps Sony card folders to local dump directories.
package naming

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ExpandYearDigit maps Sony's single year digit to a full year.
// Digits 6–9 → 2026–2029; digits 0–5 → 2030–2035.
func ExpandYearDigit(digit int) int {
	if digit < 0 || digit > 9 {
		return 0
	}
	if digit >= 6 {
		return 2020 + digit
	}
	return 2030 + digit
}

// LocalDirPrefix returns YYYY-MM-DD-<folder> for a shot, e.g. "2026-12-16-100".
// Prefer created (camera local/UTC wall date) and dirNumber from the content list.
func LocalDirPrefix(dirNumber uint32, created time.Time) string {
	if created.IsZero() {
		return fmt.Sprintf("unknown-%03d", dirNumber)
	}
	return fmt.Sprintf("%s-%03d", created.Format("2006-01-02"), dirNumber)
}

// ParseSonyFolder parses a Sony Date Form folder name such as "10061216"
// into dir number and a date (year via ExpandYearDigit).
func ParseSonyFolder(name string) (dirNumber uint32, date time.Time, ok bool) {
	name = strings.TrimSpace(name)
	if len(name) < 8 {
		return 0, time.Time{}, false
	}
	// NNN + Y + MMDD (e.g. 100 + 6 + 1216)
	dirPart := name[:len(name)-5]
	rest := name[len(name)-5:]
	n, err := strconv.ParseUint(dirPart, 10, 32)
	if err != nil {
		return 0, time.Time{}, false
	}
	for _, r := range rest {
		if !unicode.IsDigit(r) {
			return 0, time.Time{}, false
		}
	}
	yDigit, _ := strconv.Atoi(rest[:1])
	month, _ := strconv.Atoi(rest[1:3])
	day, _ := strconv.Atoi(rest[3:5])
	year := ExpandYearDigit(yDigit)
	if year == 0 || month < 1 || month > 12 || day < 1 || day > 31 {
		return 0, time.Time{}, false
	}
	date = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return uint32(n), date, true
}

// FolderFromCameraPath returns the DCIM folder segment, e.g. "10061216".
func FolderFromCameraPath(cameraPath string) string {
	cameraPath = strings.ReplaceAll(cameraPath, `\`, "/")
	return path.Base(path.Dir(cameraPath))
}

// DirNumberFromPath tries to parse the folder number from a camera path.
func DirNumberFromPath(cameraPath string) (uint32, bool) {
	n, _, ok := ParseSonyFolder(FolderFromCameraPath(cameraPath))
	return n, ok
}

// IsStillImage reports whether the camera path is a still we dump.
func IsStillImage(cameraPath string) bool {
	switch strings.ToLower(path.Ext(cameraPath)) {
	case ".arw", ".jpg", ".jpeg", ".hif", ".heif", ".heic", ".tif", ".tiff", ".png", ".dng":
		return true
	default:
		return false
	}
}

// OriginalFileName returns the basename of a camera path.
func OriginalFileName(cameraPath string) string {
	cameraPath = strings.ReplaceAll(cameraPath, `\`, "/")
	return path.Base(cameraPath)
}

// MatchLocalDir finds the first directory under root whose name equals prefix
// or starts with prefix + "-". Entries are considered in sorted order.
// If none match, it returns prefix (caller should create it).
func MatchLocalDir(root, prefix string) (string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return prefix, nil
		}
		return "", err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		if name == prefix || strings.HasPrefix(name, prefix+"-") {
			return name, nil
		}
	}
	return prefix, nil
}

// ResolveDestDir returns the absolute local directory for a shot under root.
func ResolveDestDir(root, prefix string) (string, error) {
	name, err := MatchLocalDir(root, prefix)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, name), nil
}
