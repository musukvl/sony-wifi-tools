// Package dump copies stills from the camera into dated local folders.
package dump

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/knallli/alpha2go/ptpip"

	"github.com/musukvl/sony-wifi-tools/internal/camera"
	"github.com/musukvl/sony-wifi-tools/internal/naming"
	"github.com/musukvl/sony-wifi-tools/internal/verify"
	"github.com/musukvl/sony-wifi-tools/internal/xmp"
)

// Result summarises a dump run.
type Result struct {
	Downloaded int
	Skipped    int
	Deleted    int
	DeleteSkip int
}

// Options controls dump behaviour.
type Options struct {
	Dest   string
	Slot   uint32
	Remove bool
}

// contentDate picks the wall-clock date for folder naming.
func contentDate(c ptpip.SonyContent) time.Time {
	if !c.CreatedLocal.IsZero() {
		return c.CreatedLocal
	}
	return c.CreatedUTC
}

// dirNumber returns the Sony directory number for a content.
func dirNumber(c ptpip.SonyContent) uint32 {
	if c.DirNumber != 0 {
		return c.DirNumber
	}
	for _, f := range c.Files {
		if n, ok := naming.DirNumberFromPath(f.Path); ok {
			return n
		}
	}
	return 0
}

// PrefixFor returns the local directory prefix for a content.
func PrefixFor(c ptpip.SonyContent) string {
	return naming.LocalDirPrefix(dirNumber(c), contentDate(c))
}

// Run dumps stills from contents into dest.
func Run(ctx context.Context, conn *camera.Conn, contents []ptpip.SonyContent, opt Options) (Result, error) {
	var res Result
	if err := os.MkdirAll(opt.Dest, 0755); err != nil {
		return res, fmt.Errorf("create destination: %w", err)
	}

	for _, content := range contents {
		stills := stillFiles(content)
		if len(stills) == 0 {
			continue
		}
		prefix := PrefixFor(content)
		destDir, err := naming.ResolveDestDir(opt.Dest, prefix)
		if err != nil {
			return res, err
		}
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return res, fmt.Errorf("create %s: %w", destDir, err)
		}

		allOK := true
		for _, f := range stills {
			status, err := ensureFile(ctx, conn, opt.Slot, content, f, destDir)
			if err != nil {
				return res, err
			}
			switch status {
			case fileDownloaded:
				res.Downloaded++
			case fileSkipped:
				res.Skipped++
			case fileFailed:
				allOK = false
			}
			ok, err := verify.LocalSizeOK(filepath.Join(destDir, naming.OriginalFileName(f.Path)), f.Size)
			if err != nil {
				return res, err
			}
			if !ok {
				allOK = false
			}
		}

		if !opt.Remove {
			continue
		}
		if !allOK {
			fmt.Printf("Not deleting content %d: not all stills verified locally\n", content.ID)
			res.DeleteSkip++
			continue
		}
		fmt.Printf("Deleting content %d from camera (%d stills verified)\n", content.ID, len(stills))
		if err := conn.DeleteContent(ctx, opt.Slot, content.ID); err != nil {
			return res, fmt.Errorf("delete content %d: %w", content.ID, err)
		}
		res.Deleted++
	}
	return res, nil
}

type fileStatus int

const (
	fileDownloaded fileStatus = iota
	fileSkipped
	fileFailed
)

func stillFiles(c ptpip.SonyContent) []ptpip.SonyContentFile {
	var out []ptpip.SonyContentFile
	for _, f := range c.Files {
		if naming.IsStillImage(f.Path) {
			out = append(out, f)
		}
	}
	return out
}

func ensureFile(ctx context.Context, conn *camera.Conn, slot uint32, content ptpip.SonyContent, f ptpip.SonyContentFile, destDir string) (fileStatus, error) {
	name := naming.OriginalFileName(f.Path)
	dest := filepath.Join(destDir, name)

	ok, err := verify.LocalSizeOK(dest, f.Size)
	if err != nil {
		return fileFailed, fmt.Errorf("check %s: %w", dest, err)
	}
	if ok {
		if err := writeXMP(dest, content, f); err != nil {
			return fileFailed, err
		}
		fmt.Printf("Skipping existing %s\n", dest)
		return fileSkipped, nil
	}
	if _, err := os.Lstat(dest); err == nil {
		fmt.Printf("Replacing size-mismatched %s\n", dest)
	} else if !os.IsNotExist(err) {
		return fileFailed, fmt.Errorf("check %s: %w", dest, err)
	}

	tmp, err := os.CreateTemp(destDir, ".sony-dump-*")
	if err != nil {
		return fileFailed, fmt.Errorf("create temporary file: %w", err)
	}
	tmpName := tmp.Name()
	fmt.Printf("Downloading %s (%d bytes) -> %s\n", f.Path, f.Size, dest)
	n, downloadErr := conn.DownloadFile(ctx, slot, content.ID, f.ID, f.Size, tmp)
	if syncErr := tmp.Sync(); downloadErr == nil {
		downloadErr = syncErr
	}
	closeErr := tmp.Close()
	if downloadErr == nil && uint64(n) != f.Size {
		downloadErr = fmt.Errorf("received %d of %d bytes", n, f.Size)
	}
	if downloadErr == nil {
		downloadErr = closeErr
	}
	if downloadErr == nil {
		downloadErr = verify.Finalize(tmpName, dest, f.Size)
	}
	if downloadErr != nil {
		os.Remove(tmpName)
		return fileFailed, fmt.Errorf("download %s: %w", f.Path, downloadErr)
	}
	if err := writeXMP(dest, content, f); err != nil {
		return fileFailed, err
	}
	return fileDownloaded, nil
}

func writeXMP(dest string, content ptpip.SonyContent, f ptpip.SonyContentFile) error {
	return xmp.Write(dest, xmp.Meta{
		OriginalPath: f.Path,
		OriginalName: naming.OriginalFileName(f.Path),
		Size:         f.Size,
		ContentID:    content.ID,
		FileID:       f.ID,
		SyncedAt:     time.Now().UTC(),
	})
}
