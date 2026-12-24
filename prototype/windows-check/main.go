// Command boxdwel-check performs one isolated import and SSH check on the host.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/mark4653/boxdwel/internal/boot"
	"github.com/mark4653/boxdwel/internal/convert"
	"github.com/mark4653/boxdwel/internal/vbox"
	builder "github.com/mark4653/boxdwel/prototype/builder-iso"
)

const rootfs = "ubuntu-base-24.04.5-base-amd64.tar.gz"
const baseHash = "e77b6f10c2590cef872b33ee9f635a0e3fd1f57fb074c0e52b5c7f56147a0c86"

var revision, cliHash, isoHash string

func verifyFile(path, want string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	h := sha256.New()
	if _, err := io.Copy(h, in); err != nil {
		return err
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != want {
		return fmt.Errorf("%s: SHA256 mismatch", filepath.Base(path))
	}
	return nil
}

func (c *check) cli() string {
	name := "boxdwel"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(c.dir, name)
}

func (c *check) preflight(ctx context.Context, r *report, second *int) error {
	var err error
	c.m, err = vbox.Find()
	if err != nil {
		return err
	}
	version, err := c.m(ctx, "--version")
	if err != nil {
		return err
	}
	r.VirtualBox = strings.TrimSpace(version)
	for file, hash := range map[string]string{c.cli(): cliHash, filepath.Join(c.dir, rootfs): baseHash, filepath.Join(c.dir, "boot", "builder.iso"): isoHash} {
		if err := verifyFile(file, hash); err != nil {
			return err
		}
	}
	if _, err := exec.LookPath("ssh"); err != nil {
		return err
	}
	first, err := net.Listen("tcp4", "127.0.0.1:2222")
	if err != nil {
		return fmt.Errorf("port 2222 unavailable: %w", err)
	}
	defer first.Close()
	other, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	*second = other.Addr().(*net.TCPAddr).Port
	other.Close()
	root, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	c.work, err = os.MkdirTemp(root, "boxdwel-check-")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(c.work, "empty.conf"), nil, 0600); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "boxdwel-test", "-f", "key")
	cmd.Dir = c.work
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("generate temporary key: %w %s", err, out)
	}
	return nil
}

func (c *check) args(out string) []string {
	return []string{"--rootfs", filepath.Join(c.dir, rootfs), "--public-key", filepath.Join(c.work, "key.pub"), "--output", filepath.Join(c.work, out)}
}

func (c *check) missing(ctx context.Context, dir string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	cfg, err := convert.Parse(c.args("missing.ova"))
	if err != nil {
		return err
	}
	store := boot.Store{Dir: filepath.Join(c.work, "cache"), Bundle: filepath.Join(c.dir, "boot")}
	if _, err := os.Stat(filepath.Join(store.Bundle, "manifest.json")); err != nil {
		return err
	}
	iso, err := store.Acquire(ctx, false)
	if err != nil {
		return err
	}
	if err := verifyFile(iso, isoHash); err != nil {
		return err
	}
	// Omit only the staged public key, immediately before VirtualBox opens the VISO.
	missingKey := func(ctx context.Context, args ...string) (string, error) {
		i := slices.Index(args, "--medium")
		if args[0] == "storageattach" && i >= 0 && filepath.Base(args[i+1]) == "input.viso" {
			work := filepath.Dir(args[i+1])
			if filepath.Dir(work) != c.work {
				return "", errors.New("unexpected VISO location")
			}
			if err := os.Rename(filepath.Join(work, "input", "user.pub"), filepath.Join(work, "omitted.pub")); err != nil {
				return "", err
			}
		}
		return c.m(ctx, args...)
	}
	var serial bytes.Buffer
	err = cfg.Build(ctx, missingKey, iso, &serial)
	if logErr := logFile(filepath.Join(dir, "missing.log"), serial.String()); logErr != nil {
		return errors.Join(err, logErr)
	}
	if !errors.Is(err, builder.ErrMissingInput) {
		return fmt.Errorf("expected MISSING_INPUT, got %v", err)
	}
	if _, statErr := os.Stat(cfg.Output); !errors.Is(statErr, os.ErrNotExist) {
		return errors.New("unexpected OVA after missing input")
	}
	return nil
}

func (c *check) convert(ctx context.Context, dir string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// The CLI owns its timeout and must be able to unregister its VM on cancellation.
	cmd := exec.Command(c.cli(), append([]string{"convert"}, c.args("test.ova")...)...)
	cmd.Dir = c.work
	cmd.Env = append(os.Environ(), "BOXDWEL_CACHE_DIR="+filepath.Join(c.work, "cache"))
	out, err := cmd.CombinedOutput()
	return errors.Join(err, logFile(filepath.Join(dir, "convert.log"), string(out)))
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := check{dir: filepath.Dir(exe)}
	dir, err := os.MkdirTemp(c.dir, "results-")
	if err != nil {
		return err
	}
	fmt.Println("Results", dir)
	r := report{Run: filepath.Base(dir), Revision: revision, Platform: runtime.GOOS + "/" + runtime.GOARCH, Steps: map[string]string{}}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	var a, b identity
	var second int
	return r.execute(dir, []step{
		{"preflight", func() error { return c.preflight(ctx, &r, &second) }},
		{"missing-input", func() error { return c.missing(ctx, dir) }},
		{"convert", func() error { return c.convert(ctx, dir) }},
		{"import-1", func() error { return c.importVM(ctx, 1, 2222) }},
		{"ssh-1", func() error { return c.login(ctx, 1, 2222, &a) }},
		{"import-2", func() error { return c.importVM(ctx, 2, second) }},
		{"ssh-2", func() error { return c.login(ctx, 2, second, &b) }},
		{"identities", func() error { return distinct(a, b) }},
		{"cleanup", func() error {
			if c.work == "" {
				return nil
			}
			var logErr error
			for _, name := range []string{"guest1.log", "guest2.log"} {
				b, e := os.ReadFile(filepath.Join(c.work, name))
				if e == nil {
					logErr = errors.Join(logErr, logFile(filepath.Join(dir, name), string(b)))
				} else if !os.IsNotExist(e) {
					logErr = errors.Join(logErr, e)
				}
			}
			if err := c.clean(); err != nil {
				fmt.Println("Retained", c.work)
				return errors.Join(logErr, err)
			}
			return logErr
		}},
	})
}
