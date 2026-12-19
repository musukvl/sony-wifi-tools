// Package camera connects to a Sony body over PTP/IP via alpha2go.
package camera

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/knallli/alpha2go/ptpip"
)

// Conn is an open camera session.
type Conn struct {
	Client *ptpip.Client
	ssh    *ptpip.SSHDialer
}

// DialOptions configures how to reach the camera.
type DialOptions struct {
	Host        string
	User        string
	Password    string
	Fingerprint string
	Plain       bool
}

// Dial opens PTP/IP, a session, and completes the Sony handshake.
func Dial(ctx context.Context, opt DialOptions) (*Conn, error) {
	if opt.Host == "" {
		return nil, fmt.Errorf("camera host is required")
	}
	opts := ptpip.Options{DialTimeout: 5 * time.Second, IOTimeout: 15 * time.Second}
	var ssh *ptpip.SSHDialer
	if opt.Plain {
		if opt.User != "" || opt.Fingerprint != "" {
			return nil, fmt.Errorf("-plain cannot be combined with authentication options")
		}
	} else {
		if opt.User == "" || opt.Fingerprint == "" || opt.Password == "" {
			return nil, fmt.Errorf("provide camera user, fingerprint and password in config; see README.md")
		}
		ssh = ptpip.NewSSHDialer(ptpip.SSHConfig{
			User: opt.User, Password: opt.Password, Fingerprint: opt.Fingerprint,
		})
		opts.DialContext = ssh.DialContext
	}
	c, err := ptpip.Dial(ctx, net.JoinHostPort(opt.Host, "15740"), opts)
	if err != nil {
		if ssh != nil {
			ssh.Close()
		}
		return nil, fmt.Errorf("connect to camera %s: %w (check Wi-Fi, PC Remote, and Access Authentication settings)", opt.Host, err)
	}
	if err := c.OpenSession(ctx, 1); err != nil {
		c.Close()
		if ssh != nil {
			ssh.Close()
		}
		return nil, fmt.Errorf("open camera session: %w", err)
	}
	if _, err := c.SonyHandshake(ctx); err != nil {
		c.Close()
		if ssh != nil {
			ssh.Close()
		}
		return nil, fmt.Errorf("Sony handshake: %w", err)
	}
	return &Conn{Client: c, ssh: ssh}, nil
}

// Close ends the session and SSH tunnel.
func (c *Conn) Close() error {
	var err error
	if c.Client != nil {
		err = c.Client.Close()
	}
	if c.ssh != nil {
		c.ssh.Close()
	}
	return err
}

// ListAllContents returns the media catalogue for a card slot.
func (c *Conn) ListAllContents(ctx context.Context, slot uint32) ([]ptpip.SonyContent, error) {
	return c.Client.SonyListAllContents(ctx, slot)
}

// DownloadFile writes one content file to w.
func (c *Conn) DownloadFile(ctx context.Context, slot, contentID uint32, fileID uint16, size uint64, w io.Writer) (int64, error) {
	return c.Client.SonyDownloadContentFile(ctx, slot, contentID, fileID, size, w, nil)
}

// DeleteContent removes a whole shot (all its files) from the card.
func (c *Conn) DeleteContent(ctx context.Context, slot, contentID uint32) error {
	return c.Client.SonyDeleteContent(ctx, slot, contentID)
}
