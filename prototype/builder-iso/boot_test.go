//go:build integration

package builder

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func run(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, out)
	}
}

func boot(t *testing.T, disk string, args ...string) ([]byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	base := []string{"-accel", "tcg", "-m", "512M", "-nic", "none", "-no-reboot",
		"-display", "none", "-monitor", "none", "-serial", "stdio",
		"-drive", "file=" + disk + ",format=raw,index=0"}
	vm := exec.CommandContext(ctx, "qemu-system-x86_64", append(base, args...)...)
	vm.Stderr = os.Stderr
	serial, err := vm.Output()
	t.Logf("serial:\n%s", serial)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return serial, err
}

func buildDisk(t *testing.T, rootfs string) (string, []byte, error) {
	t.Helper()
	dir := t.TempDir()
	input := filepath.Join(dir, "input", "boxdwel")
	if err := os.MkdirAll(input, 0755); err != nil {
		t.Fatal(err)
	}
	if rootfs != "" {
		run(t, "cp", rootfs, filepath.Join(input, "rootfs.tar.gz"))
	}
	iso := filepath.Join(dir, "input.iso")
	run(t, "xorriso", "-as", "mkisofs", "-quiet", "-R", "-o", iso, filepath.Dir(input))
	disk := filepath.Join(dir, "target.raw")
	run(t, "truncate", "-s", "512M", disk)
	serial, err := boot(t, disk, "-smbios", "type=1,product=boxdwel-m2", "-boot", "d",
		"-drive", "file=builder.iso,format=raw,media=cdrom,index=2,readonly=on",
		"-drive", "file="+iso+",format=raw,media=cdrom,index=3,readonly=on")
	return disk, serial, err
}

func TestBoot(t *testing.T) {
	disk, serial, err := buildDisk(t, "/out/rootfs.tar.gz")
	if err := Result(serial, err); err != nil {
		t.Fatal(err)
	}

	serial, err = boot(t, disk, "-boot", "c")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ID=ubuntu", "VERSION_ID=\"24.04\"", "0:42 2755 /usr/bin/chage", "usr/bin", "TARGET OK"} {
		if !bytes.Contains(serial, []byte(want+"\r\n")) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestMissing(t *testing.T) {
	_, serial, err := buildDisk(t, "")
	if !errors.Is(Result(serial, err), ErrMissingInput) {
		t.Fatal("expected missing input")
	}
}

func TestTraversal(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "escape.tar.gz")
	run(t, "bsdtar", "-czf", archive, "-s", ",^init$,../outside,", "init")
	_, serial, err := buildDisk(t, archive)
	if err != nil || !bytes.Contains(serial, []byte("BOXDWEL INVALID_ARCHIVE\r\n")) || Result(serial, err) == nil {
		t.Fatalf("expected archive rejection, VM error %v", err)
	}
}
