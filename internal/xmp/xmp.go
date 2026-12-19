// Package xmp writes sidecar provenance for dumped camera files.
package xmp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Meta is the provenance written next to a dumped still.
type Meta struct {
	OriginalPath string
	OriginalName string
	Size         uint64
	ContentID    uint32
	FileID       uint16
	SyncedAt     time.Time
}

// PathFor returns the sidecar path for a media file (file.ext.xmp).
func PathFor(mediaPath string) string {
	return mediaPath + ".xmp"
}

// Write creates or replaces the XMP sidecar for mediaPath.
func Write(mediaPath string, m Meta) error {
	if m.SyncedAt.IsZero() {
		m.SyncedAt = time.Now().UTC()
	}
	if m.OriginalName == "" {
		m.OriginalName = filepath.Base(m.OriginalPath)
	}
	body := format(m)
	dest := PathFor(mediaPath)
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".sony-xmp-*")
	if err != nil {
		return fmt.Errorf("create xmp temp: %w", err)
	}
	tmpName := tmp.Name()
	_, writeErr := tmp.WriteString(body)
	closeErr := tmp.Close()
	if writeErr != nil {
		os.Remove(tmpName)
		return writeErr
	}
	if closeErr != nil {
		os.Remove(tmpName)
		return closeErr
	}
	if err := os.Rename(tmpName, dest); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

func format(m Meta) string {
	esc := func(s string) string {
		s = strings.ReplaceAll(s, "&", "&amp;")
		s = strings.ReplaceAll(s, "<", "&lt;")
		s = strings.ReplaceAll(s, ">", "&gt;")
		s = strings.ReplaceAll(s, `"`, "&quot;")
		return s
	}
	return fmt.Sprintf(`<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about=""
    xmlns:xmp="http://ns.adobe.com/xap/1.0/"
    xmlns:photoshop="http://ns.adobe.com/photoshop/1.0/"
    xmlns:sonyWifiTools="https://github.com/musukvl/sony-wifi-tools/ns/1.0/">
   <xmp:PreservedFileName>%s</xmp:PreservedFileName>
   <photoshop:SidecarForExtension>%s</photoshop:SidecarForExtension>
   <sonyWifiTools:OriginalPath>%s</sonyWifiTools:OriginalPath>
   <sonyWifiTools:OriginalFileName>%s</sonyWifiTools:OriginalFileName>
   <sonyWifiTools:CameraSize>%d</sonyWifiTools:CameraSize>
   <sonyWifiTools:ContentID>%d</sonyWifiTools:ContentID>
   <sonyWifiTools:FileID>%d</sonyWifiTools:FileID>
   <sonyWifiTools:SyncedAt>%s</sonyWifiTools:SyncedAt>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>
`,
		esc(m.OriginalName),
		esc(strings.TrimPrefix(filepath.Ext(m.OriginalName), ".")),
		esc(m.OriginalPath),
		esc(m.OriginalName),
		m.Size,
		m.ContentID,
		m.FileID,
		m.SyncedAt.UTC().Format(time.RFC3339),
	)
}
