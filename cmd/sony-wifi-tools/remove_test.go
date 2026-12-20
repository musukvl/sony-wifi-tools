package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/knallli/alpha2go/ptpip"
)

type fakeCamera struct {
	calls  [][2]uint32
	failOn uint32
}

func (c *fakeCamera) DeleteContent(_ context.Context, slot, id uint32) error {
	c.calls = append(c.calls, [2]uint32{slot, id})
	if id == c.failOn {
		return errors.New("camera refused deletion")
	}
	return nil
}

func TestRemoveShots(t *testing.T) {
	contents := []ptpip.SonyContent{
		{ID: 1, Files: []ptpip.SonyContentFile{{Path: "A:/100/DSC.ARW"}, {Path: "A:/100/DSC.JPG"}}},
		{ID: 2, Files: []ptpip.SonyContentFile{{Path: "A:/101/DSC.ARW"}}},
		{ID: 3, Files: []ptpip.SonyContentFile{{Path: "A:/101/clip.MP4"}}},
	}
	for _, tc := range []struct {
		name, target      string
		all, dry, wantErr bool
		failOn            uint32
		want              [][2]uint32
	}{
		{name: "pair", target: "DSC.JPG", want: [][2]uint32{{2, 1}}},
		{name: "full path", target: "A:/101/DSC.ARW", want: [][2]uint32{{2, 2}}},
		{name: "ambiguous", target: "DSC.ARW", wantErr: true},
		{name: "missing", target: "missing.JPG", wantErr: true},
		{name: "video", target: "clip.MP4", wantErr: true},
		{name: "preview", all: true, dry: true},
		{name: "all stills", all: true, want: [][2]uint32{{2, 1}, {2, 2}}},
		{name: "stop on failure", all: true, failOn: 1, wantErr: true, want: [][2]uint32{{2, 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &fakeCamera{failOn: tc.failOn}
			err := removeShots(t.Context(), c, 2, contents, tc.target, tc.all, tc.dry)
			if (err != nil) != tc.wantErr || !slices.Equal(c.calls, tc.want) {
				t.Fatalf("calls=%v err=%v", c.calls, err)
			}
		})
	}
	contents[2].Files = append(contents[2].Files, ptpip.SonyContentFile{Path: "preview.JPG"})
	c := new(fakeCamera)
	if err := removeShots(t.Context(), c, 2, contents, "", true, false); err == nil || len(c.calls) > 0 {
		t.Fatalf("mixed shot: calls=%v err=%v", c.calls, err)
	}
}

func TestInvalidCommands(t *testing.T) {
	for _, args := range [][]string{{"remove"}, {"remove", ""}, {"remove", "--all", "one.JPG"}, {"remove", "one.JPG", "two.JPG"}, {"download"}, {"download", "photos", "-r"}, {"dump", "photos"}} {
		if err := run(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}
