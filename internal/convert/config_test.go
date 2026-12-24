package convert_test

import (
	"archive/tar"
	"compress/gzip"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/mark4653/boxdwel/internal/convert"
)

func inputs(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	archive := filepath.Join(dir, "Ubuntu Base 24.04.tar.gz")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "etc/passwd", Mode: 0644}); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{tw.Close(), gz.Close(), f.Close()} {
		if err != nil {
			t.Fatal(err)
		}
	}
	key := filepath.Join(dir, "user.pub")
	blob := "\x00\x00\x00\x0bssh-ed25519\x00\x00\x00 " + "12345678901234567890123456789012"
	pub := "ssh-ed25519 " + base64.StdEncoding.EncodeToString([]byte(blob)) + " ignored-comment\r\n"
	if err := os.WriteFile(key, []byte(pub), 0600); err != nil {
		t.Fatal(err)
	}
	return []string{"--rootfs", archive, "--public-key", key, "--output", filepath.Join(dir, "demo.ova")}
}

func TestConvertDefaults(t *testing.T) {
	cfg, err := convert.Parse(inputs(t))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.User != "developer" || cfg.Hostname != "ubuntu-base-24-04" || cfg.SSHPort != 2222 {
		t.Fatalf("got %s %s %d", cfg.User, cfg.Hostname, cfg.SSHPort)
	}
}

func TestInvalidInput(t *testing.T) {
	args := inputs(t)
	key := args[3]
	out := args[5]
	for _, extra := range [][]string{
		{"--user", "a:0"}, {"--hostname", "-bad"}, {"--ssh-port", "65536"},
		{"--public-key", args[1]}, {"--rootfs", key}, {"--output", key}, {"extra"},
	} {
		if _, err := convert.Parse(append(args, extra...)); err == nil {
			t.Errorf("accepted %q", extra)
		}
	}
	if err := os.WriteFile(out, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := convert.Parse(args); err == nil {
		t.Fatal("accepted existing output")
	}
	if b, err := os.ReadFile(out); err != nil || string(b) != "keep" {
		t.Fatal("output changed")
	}
}

func TestRefreshOptions(t *testing.T) {
	c, err := convert.Parse(append(inputs(t), "--refresh", "--boot-source", "https://example.org/amd64"))
	if err != nil || !c.Refresh || c.BootSource != "https://example.org/amd64" {
		t.Fatal("refresh options not applied", err)
	}
}
