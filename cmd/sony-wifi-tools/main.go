// Command sony-wifi-tools lists, downloads, and removes photos from a Sony camera over Wi-Fi.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/knallli/alpha2go/ptpip"

	"github.com/musukvl/sony-wifi-tools/internal/camera"
	"github.com/musukvl/sony-wifi-tools/internal/config"
	"github.com/musukvl/sony-wifi-tools/internal/dump"
	"github.com/musukvl/sony-wifi-tools/internal/naming"
)

// Set at build time with -ldflags '-X main.version=...'.
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: sony-wifi-tools <list|download|remove|config|set|check-connection|version> [flags]\n\nSee sony-wifi-tools help")
	}
	switch args[0] {
	case "list":
		return cmdList(args[1:])
	case "remove":
		return cmdRemove(args[1:])
	case "download":
		return cmdDownload(args[1:])
	case "version", "--version", "-version":
		if len(args) != 1 {
			return fmt.Errorf("version takes no arguments")
		}
		v := version
		if v == "dev" {
			if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
				v = info.Main.Version
			}
		}
		fmt.Println(v)
		return nil
	case "config":
		return cmdConfig(args[1:])
	case "set":
		return cmdConfigSet(args[1:])
	case "check-connection":
		return cmdCheckConnection(args[1:])
	case "-h", "-help", "--help", "help":
		fmt.Println(`sony-wifi-tools — list, download, and remove stills from a Sony camera over Wi-Fi

Usage:
  sony-wifi-tools list [flags]
  sony-wifi-tools download <dest> [flags]
  sony-wifi-tools remove <camera-path|filename> [--dry-run] [flags]
  sony-wifi-tools remove --all [--dry-run] [flags]
    Removal deletes whole shots, including RAW+JPEG pairs.
  sony-wifi-tools version | --version
  sony-wifi-tools config init
  sony-wifi-tools config set KEY=VALUE
  sony-wifi-tools set KEY=VALUE
  sony-wifi-tools check-connection [flags]

Config (dotenv), highest priority first among files:
  --config / SONY_WIFI_TOOLS_CONFIG
  ~/.config/sony-wifi-tools/config
  ./.env

Keys: SONY_CAMERA_HOST, SONY_CAMERA_USER, SONY_CAMERA_PASSWORD, SONY_CAMERA_FINGERPRINT

chmod 600 ~/.config/sony-wifi-tools/config`)
		return nil
	default:
		return fmt.Errorf("unknown command %q (see sony-wifi-tools help)", args[0])
	}
}

func cmdConfig(args []string) error {
	if len(args) == 1 && args[0] == "init" {
		path, err := config.Init()
		if err != nil {
			return err
		}
		fmt.Printf("Created %s\n", path)
		return nil
	}
	if len(args) > 0 && args[0] == "set" {
		return cmdConfigSet(args[1:])
	}
	return fmt.Errorf("usage: sony-wifi-tools config init | config set KEY=VALUE")
}

func cmdConfigSet(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: sony-wifi-tools config set KEY=VALUE")
	}
	key, value, ok := strings.Cut(args[0], "=")
	if !ok {
		return fmt.Errorf("expected KEY=VALUE")
	}
	if err := config.Set(key, value); err != nil {
		return err
	}
	fmt.Printf("Updated %s in home config.\n", key)
	return nil
}

func cmdCheckConnection(args []string) error {
	s := newShared("check-connection")
	if err := s.fs.Parse(args); err != nil {
		return err
	}
	if s.fs.NArg() != 0 {
		return fmt.Errorf("check-connection takes no positional arguments")
	}
	c, _, err := s.dial()
	if err != nil {
		return err
	}
	defer c.Close()
	fmt.Println("Camera connection and Sony handshake succeeded.")
	return nil
}

type shared struct {
	fs          *flag.FlagSet
	host        string
	user        string
	fingerprint string
	plain       bool
	slot        uint
	configPath  string
}

func newShared(name string) *shared {
	s := &shared{fs: flag.NewFlagSet(name, flag.ContinueOnError)}
	s.fs.StringVar(&s.host, "host", "", "camera IP address")
	s.fs.StringVar(&s.user, "user", "", "camera Access Authentication user")
	s.fs.StringVar(&s.fingerprint, "fingerprint", "", "camera SSH fingerprint (SHA256:...)")
	s.fs.BoolVar(&s.plain, "plain", false, "use unencrypted PTP/IP when Access Authentication is off")
	s.fs.UintVar(&s.slot, "slot", 1, "camera card slot number")
	s.fs.StringVar(&s.configPath, "config", "", "path to dotenv config file")
	return s
}

func (s *shared) dial() (*camera.Conn, uint32, error) {
	if s.slot == 0 || s.slot > 0xffffffff {
		return nil, 0, fmt.Errorf("invalid -slot")
	}
	cfg, err := config.Load(s.configPath)
	if err != nil {
		return nil, 0, err
	}
	host, user, fingerprint, password := cfg.Host, cfg.User, cfg.Fingerprint, cfg.Password
	if s.host != "" {
		host = s.host
	}
	if s.user != "" {
		user = s.user
	}
	if s.fingerprint != "" {
		fingerprint = s.fingerprint
	}
	if host == "" {
		host = "192.168.50.219"
	}
	conn, err := camera.Dial(context.Background(), camera.DialOptions{
		Host: host, User: user, Password: password, Fingerprint: fingerprint, Plain: s.plain,
	})
	if err != nil {
		return nil, 0, err
	}
	return conn, uint32(s.slot), nil
}

// reorderArgs moves flags before positionals so `download DEST -slot 2` works with
// the standard library flag parser (which stops at the first non-flag).
func reorderArgs(args []string, valueFlags map[string]bool) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			flags = append(flags, "--")
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			} else if valueFlags[name] && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func cmdList(args []string) error {
	s := newShared("list")
	if err := s.fs.Parse(reorderArgs(args, map[string]bool{
		"host": true, "user": true, "fingerprint": true, "slot": true, "config": true,
	})); err != nil {
		return err
	}
	if s.fs.NArg() != 0 {
		return fmt.Errorf("list takes no positional arguments")
	}
	conn, slot, err := s.dial()
	if err != nil {
		return err
	}
	defer conn.Close()
	contents, err := conn.ListAllContents(context.Background(), slot)
	if err != nil {
		return fmt.Errorf("list card slot %d: %w", slot, err)
	}
	return printList(contents)
}

func printList(contents []ptpip.SonyContent) error {
	type row struct {
		path, local string
		size        uint64
		created     time.Time
	}
	var rows []row
	for _, content := range contents {
		prefix := dump.PrefixFor(content)
		for _, f := range content.Files {
			if !naming.IsStillImage(f.Path) {
				continue
			}
			created := content.CreatedUTC
			if !content.CreatedLocal.IsZero() {
				created = content.CreatedLocal
			}
			rows = append(rows, row{f.Path, prefix + "/" + naming.OriginalFileName(f.Path), f.Size, created})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].path < rows[j].path })
	if len(rows) == 0 {
		fmt.Println("No stills reported by the camera.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "CAMERA PATH\tSIZE\tCREATED\tLOCAL")
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\n", r.path, r.size, r.created.Format(time.RFC3339), r.local)
	}
	return w.Flush()
}

func cmdDownload(args []string) error {
	s := newShared("download")
	if err := s.fs.Parse(reorderArgs(args, map[string]bool{
		"host": true, "user": true, "fingerprint": true, "slot": true, "config": true,
	})); err != nil {
		return err
	}
	if s.fs.NArg() != 1 {
		return fmt.Errorf("usage: sony-wifi-tools download <dest> [flags]")
	}
	dest := s.fs.Arg(0)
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
	res, err := dump.Run(ctx, conn, contents, dump.Options{Dest: dest, Slot: slot})
	if err != nil {
		return err
	}
	fmt.Printf("Downloaded %d; skipped %d.\n", res.Downloaded, res.Skipped)
	return nil
}
