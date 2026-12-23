//go:build integration

package builder

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBoot(t *testing.T) {
	for _, tc := range []struct {
		name string
		want error
	}{
		{"valid", nil},
		{"missing", ErrMissingInput},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			input := filepath.Join(root, "boxdwel")
			if err := os.Mkdir(input, 0755); err != nil {
				t.Fatal(err)
			}
			if tc.want == nil {
				if err := os.WriteFile(filepath.Join(input, "message"), []byte("hello boxdwel\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			iso := filepath.Join(t.TempDir(), "input.iso")
			create := exec.Command("xorriso", "-as", "mkisofs", "-quiet", "-R", "-o", iso, root)
			if out, err := create.CombinedOutput(); err != nil {
				t.Fatalf("input ISO: %v\n%s", err, out)
			}

			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			vm := exec.CommandContext(ctx, "qemu-system-x86_64",
				"-accel", "tcg", "-m", "256M", "-nic", "none", "-no-reboot",
				"-display", "none", "-monitor", "none", "-serial", "stdio", "-boot", "d",
				"-drive", "file=builder.iso,format=raw,media=cdrom,index=2,readonly=on",
				"-drive", "file="+iso+",format=raw,media=cdrom,index=3,readonly=on")
			vm.Stderr = os.Stderr
			serial, err := vm.Output()
			t.Logf("serial:\n%s", serial)
			if ctx.Err() != nil {
				err = ctx.Err()
			}
			if got := Result(serial, err); !errors.Is(got, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, got)
			}
		})
	}
}
