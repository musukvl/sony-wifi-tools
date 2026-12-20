package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/knallli/alpha2go/ptpip"
	"github.com/musukvl/sony-wifi-tools/internal/naming"
)

func cmdRemove(args []string) error {
	s := newShared("remove")
	all := s.fs.Bool("all", false, "remove all still shots on the selected slot")
	dry := s.fs.Bool("dry-run", false, "list the files that would be removed")
	const usage = "usage: sony-wifi-tools remove (<camera-path|filename> | --all) [--dry-run] [flags]"
	s.fs.Usage = func() {
		fmt.Fprintln(s.fs.Output(), usage+"\nDeletes whole shots, including RAW+JPEG pairs, without checking local copies.")
		s.fs.PrintDefaults()
	}
	if err := s.fs.Parse(reorderArgs(args, map[string]bool{
		"host": true, "user": true, "fingerprint": true, "slot": true, "config": true,
	})); err != nil {
		return err
	}
	target := s.fs.Arg(0)
	if (*all && s.fs.NArg() != 0) || (!*all && (s.fs.NArg() != 1 || strings.TrimSpace(target) == "")) {
		return fmt.Errorf(usage)
	}
	conn, slot, err := s.dial()
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx := context.Background()
	contents, err := conn.ListAllContents(ctx, slot)
	if err != nil {
		return fmt.Errorf("list card slot %d: %w", slot, err)
	}
	return removeShots(ctx, conn, slot, contents, target, *all, *dry)
}

type shotDeleter interface {
	DeleteContent(context.Context, uint32, uint32) error
}

func removeShots(ctx context.Context, conn shotDeleter, slot uint32, contents []ptpip.SonyContent, target string, all, dry bool) error {
	// Resolve the entire selection before issuing any destructive request.
	var shots []ptpip.SonyContent
	target = strings.ReplaceAll(target, `\`, "/")
	for _, c := range contents {
		matches, mixed := false, false
		for _, f := range c.Files {
			if !naming.IsStillImage(f.Path) {
				mixed = true
				continue
			}
			if all || strings.ReplaceAll(f.Path, `\`, "/") == target || naming.OriginalFileName(f.Path) == target {
				matches = true
			}
		}
		if !matches {
			continue
		}
		if mixed {
			return fmt.Errorf("shot %d includes non-image files; refusing to remove it", c.ID)
		}
		shots = append(shots, c)
	}
	if !all {
		if len(shots) == 0 {
			return fmt.Errorf("no still image matches %q on slot %d", target, slot)
		}
		if len(shots) > 1 {
			return fmt.Errorf("ambiguous image %q; use the full camera path from swt list", target)
		}
	}
	for i, c := range shots {
		for _, f := range c.Files {
			if dry {
				fmt.Printf("Would remove %s\n", f.Path)
			} else {
				fmt.Printf("Removing %s\n", f.Path)
			}
		}
		if !dry {
			if err := conn.DeleteContent(ctx, slot, c.ID); err != nil {
				return fmt.Errorf("remove shot %d on slot %d after %d successful deletions: %w", c.ID, slot, i, err)
			}
		}
	}
	if dry {
		fmt.Printf("Would remove %d shots from slot %d.\n", len(shots), slot)
	} else {
		fmt.Printf("Removed %d shots from slot %d.\n", len(shots), slot)
	}
	return nil
}
