package convert

import (
	"archive/tar"
	"compress/gzip"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Config struct {
	Rootfs, Output, User, Hostname string
	SSHPort                        int
	Refresh                        bool
	BootSource                     string
	publicKey                      string
}

func Parse(args []string) (Config, error) {
	var c Config
	f := flag.NewFlagSet("boxdwel convert", flag.ContinueOnError)
	f.StringVar(&c.Rootfs, "rootfs", "", "input rootfs.tar.gz")
	f.StringVar(&c.publicKey, "public-key", "", "OpenSSH Ed25519 public key file")
	f.StringVar(&c.Output, "output", "", "new .ova file")
	f.StringVar(&c.User, "user", "developer", "guest account")
	f.StringVar(&c.Hostname, "hostname", "", "guest hostname (default from rootfs filename)")
	f.IntVar(&c.SSHPort, "ssh-port", 2222, "SSH host port on 127.0.0.1")
	f.BoolVar(&c.Refresh, "refresh", false, "check the online builder manifest even if cached")
	f.StringVar(&c.BootSource, "boot-source", "", "trusted HTTPS directory for manifest.json and builder.iso")
	if err := f.Parse(args); err != nil {
		return c, err
	}
	if c.Hostname == "" {
		name := strings.TrimSuffix(strings.ToLower(filepath.Base(c.Rootfs)), ".tar.gz")
		name = regexp.MustCompile("[^a-z0-9]+").ReplaceAllString(name, "-")
		c.Hostname = strings.Trim(name[:min(63, len(name))], "-")
		if c.Hostname == "" {
			c.Hostname = "boxdwel"
		}
	}
	if f.NArg() != 0 || c.Rootfs == "" || c.Output == "" || c.publicKey == "" {
		return c, errors.New("usage: boxdwel convert --rootfs FILE.tar.gz --public-key KEY.pub --output FILE.ova")
	}
	if !regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`).MatchString(c.User) || c.User == "root" ||
		!regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`).MatchString(c.Hostname) ||
		c.SSHPort < 1 || c.SSHPort > 65535 {
		return c, errors.New("invalid guest user, hostname or SSH port")
	}
	if !strings.EqualFold(filepath.Ext(c.Output), ".ova") || !strings.HasSuffix(strings.ToLower(c.Rootfs), ".tar.gz") {
		return c, errors.New("expected .tar.gz input and .ova output")
	}
	if _, err := os.Lstat(c.Output); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return c, err
		}
		return c, fmt.Errorf("refusing to replace %s", c.Output)
	}
	if info, err := os.Stat(filepath.Dir(c.Output)); err != nil || !info.IsDir() {
		return c, errors.New("output directory does not exist")
	}
	for _, path := range []string{c.Rootfs, c.publicKey} {
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			return c, fmt.Errorf("expected a regular file: %s", path)
		}
	}
	in, err := os.Open(c.Rootfs)
	if err != nil {
		return c, err
	}
	defer in.Close()
	gz, err := gzip.NewReader(in)
	if err != nil {
		return c, fmt.Errorf("rootfs: %w", err)
	}
	defer gz.Close()
	// Only inspect the first header here. Extraction stays inside the builder.
	if _, err := tar.NewReader(io.LimitReader(gz, 2<<20)).Next(); err != nil {
		return c, fmt.Errorf("invalid rootfs archive: %w", err)
	}
	key, err := os.Open(c.publicKey)
	if err != nil {
		return c, err
	}
	defer key.Close()
	b, err := io.ReadAll(io.LimitReader(key, 8193))
	if err != nil {
		return c, err
	}
	line := strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
	fields := strings.Fields(line)
	if len(b) > 8192 || strings.ContainsAny(line, "\r\n") || len(fields) < 2 || fields[0] != "ssh-ed25519" {
		return c, errors.New("expected one OpenSSH Ed25519 public key")
	}
	const header = "\x00\x00\x00\x0bssh-ed25519\x00\x00\x00\x20"
	raw, err := base64.StdEncoding.Strict().DecodeString(fields[1])
	if err != nil || len(raw) != len(header)+32 || !strings.HasPrefix(string(raw), header) {
		return c, errors.New("invalid Ed25519 public key")
	}
	c.publicKey = "ssh-ed25519 " + fields[1] + "\n"
	return c, nil
}
