package convert_test

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mark4653/boxdwel/internal/convert"
	builder "github.com/mark4653/boxdwel/prototype/builder-iso"
)

func archive(t *testing.T, path string) {
	t.Helper()
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(out)
	var manifest string
	for name, body := range map[string]string{"target.ovf": "<Envelope/>", "disk.vmdk": "KDMV"} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tw, body); err != nil {
			t.Fatal(err)
		}
		manifest += fmt.Sprintf("SHA256 (%s) = %x\n", name, sha256.Sum256([]byte(body)))
	}
	if err := tw.WriteHeader(&tar.Header{Name: "target.mf", Size: int64(len(manifest))}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(tw, manifest); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(tw.Close(), out.Close()); err != nil {
		t.Fatal(err)
	}
}

func TestBuild(t *testing.T) {
	for _, scenario := range []string{
		"success", "incomplete", "corrupt", "no-signal", "missing", "aborted", "cancel",
		"registration-failed", "registration-timeout", "registration-mismatch", "registration-unknown",
		"attach-failed", "race", "cleanup-failed",
	} {
		t.Run(scenario, func(t *testing.T) { checkBuild(t, scenario) })
	}
}

func checkBuild(t *testing.T, scenario string) {
	buildCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stopped bool
	cfg, err := convert.Parse(append(inputs(t), "--ssh-port", "2208", "--user", "alice", "--hostname", "work"))
	if err != nil {
		t.Fatal(err)
	}
	iso := filepath.Join(t.TempDir(), "builder.iso")
	if err := os.WriteFile(iso, []byte("builder"), 0600); err != nil {
		t.Fatal(err)
	}
	var id, serial, work, config string
	var started, exported, removed, offline, forwarded bool
	var dvds int
	closed := make(map[string]bool)
	fake := func(ctx context.Context, args ...string) (string, error) {
		val := func(k string) string {
			i := slices.Index(args, k)
			if i < 0 || i+1 >= len(args) {
				return ""
			}
			return args[i+1]
		}
		switch args[0] {
		case "createvm":
			id, work = val("--uuid"), val("--basefolder")
			if scenario == "registration-failed" {
				return "", errors.New("registration failed")
			}
			if strings.HasPrefix(scenario, "registration-") {
				name := val("--name")
				config = filepath.Join(work, name, name+".vbox")
				if err := os.Mkdir(filepath.Dir(config), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(config, []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
				if scenario == "registration-mismatch" {
					return "", errors.New("registration interrupted")
				}
				return "", context.DeadlineExceeded
			}
		case "modifyvm":
			if val("--nic1") == "none" {
				offline = true
				serial = val("--uart-mode1")
				if serial == "file" {
					serial = args[slices.Index(args, "--uart-mode1")+2]
				}
			}
			if val("--nic1") == "nat" {
				forwarded = val("--nat-pf1") == "ssh,tcp,127.0.0.1,2208,,22"
			}
		case "createmedium":
			if scenario == "attach-failed" {
				file := val("--filename")
				if err := os.Mkdir(filepath.Dir(file), 0700); err != nil {
					t.Fatal(err)
				}
				return "", os.WriteFile(file, []byte("test disk"), 0600)
			}
		case "storageattach":
			if scenario == "attach-failed" {
				return "", errors.New("attachment failed")
			}
			if val("--type") == "dvddrive" {
				if val("--medium") == "none" {
					dvds--
				} else {
					dvds++
				}
			}
		case "startvm":
			if dvds != 2 || !offline {
				t.Fatal("missing read-only inputs or offline network")
			}
			started = true
			if scenario == "cancel" {
				cancel()
				return "", ctx.Err()
			}
			if scenario == "no-signal" {
				return "", os.WriteFile(serial, []byte("reboot: Power down"), 0600)
			}
			if scenario == "missing" {
				return "", os.WriteFile(serial, []byte("BOXDWEL MISSING_INPUT\r\n"), 0600)
			}
			return "", os.WriteFile(serial, []byte("BOXDWEL OK\r\n"), 0600)
		case "controlvm":
			if ctx.Err() != nil || id != args[1] || args[2] != "poweroff" {
				t.Fatal("unsafe poweroff")
			}
			stopped = true
		case "showvminfo":
			if config != "" {
				if args[1] != id || ctx.Err() != nil {
					t.Fatal("invalid registration lookup")
				}
				path := config
				switch scenario {
				case "registration-unknown":
					return "", errors.New("lookup failed")
				case "registration-mismatch":
					path = filepath.Join(t.TempDir(), filepath.Base(config))
				}
				return fmt.Sprintf("UUID=\"%s\"\nname=\"boxdwel-%s\"\nCfgFile=\"%s\"\n", id, id, path), nil
			}
			if scenario == "cancel" && !stopped {
				return "VMState=\"running\"", nil
			}
			if scenario == "aborted" {
				return "VMState=\"aborted\"", nil
			}
			return "VMState=\"poweroff\"\n", nil
		case "export":
			if !started || !forwarded || dvds != 0 || val("--vmname") != "work" {
				t.Fatal("incorrect final VM settings")
			}
			if scenario == "incomplete" {
				return "", os.WriteFile(val("--output"), []byte("broken"), 0600)
			}
			archive(t, val("--output"))
			if scenario == "corrupt" {
				f, err := os.OpenFile(val("--output"), os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.WriteAt([]byte{0xff}, 512); err != nil {
					t.Fatal(err)
				}
				f.Close()
			}
			if scenario == "race" {
				return "", os.WriteFile(cfg.Output, []byte("keep"), 0600)
			}
			exported = true
		case "closemedium":
			if args[1] == "disk" && args[2] == filepath.Join(work, "boxdwel-"+id, "disk.vdi") {
				closed["disk"] = true
				return "", ctx.Err()
			}
			if ctx.Err() != nil || args[1] != "dvd" || filepath.Dir(args[2]) != work {
				t.Fatalf("unsafe closemedium: %v", args)
			}
			closed[filepath.Base(args[2])] = true
		case "unregistervm":
			if id == "" || args[1] != id {
				t.Fatal("unrelated VM")
			}
			if ctx.Err() != nil {
				t.Fatal("cleanup ran with canceled context")
			}
			removed = true
			if scenario == "cleanup-failed" {
				return "", errors.New("cleanup failed")
			}
		}
		return "", ctx.Err()
	}
	err = cfg.Build(buildCtx, fake, iso, io.Discard)
	if scenario == "success" {
		if _, statErr := os.Stat(cfg.Output); err != nil || statErr != nil || !exported {
			t.Fatal("export failed", err, statErr)
		}
	} else {
		if err == nil {
			t.Fatal("build should fail")
		}
		got, statErr := os.ReadFile(cfg.Output)
		if scenario == "race" {
			if string(got) != "keep" {
				t.Fatal("racing output not preserved")
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			t.Fatal("output left behind")
		}
		if scenario == "cancel" && (!stopped || !errors.Is(err, context.Canceled)) {
			t.Fatal("cancellation lost", err)
		}
		if scenario == "missing" && err != builder.ErrMissingInput {
			t.Fatalf("expected only missing input, got %T: %v", err, err)
		}
		if (scenario == "aborted" || scenario == "no-signal") && exported {
			t.Fatal("invalid VM exported")
		}
	}
	if config != "" {
		if started || len(closed) != 0 || removed != (scenario == "registration-timeout") {
			t.Error("unsafe VM or media cleanup after interrupted registration")
		}
		if scenario == "registration-timeout" {
			if _, statErr := os.Stat(work); !errors.Is(statErr, os.ErrNotExist) || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("lost original timeout or left files after unregistering", err, statErr)
			}
		} else if data, readErr := os.ReadFile(config); string(data) != "keep" || readErr != nil || !strings.Contains(err.Error(), work) {
			t.Fatal("VM configuration not retained with a recovery path", err, readErr)
		}
		return
	}
	if scenario != "registration-failed" && scenario != "cleanup-failed" && (!closed["builder.iso"] || !closed["input.viso"]) {
		t.Error("temporary DVDs still registered")
	}
	if removed != (scenario != "registration-failed") {
		t.Fatal("wrong VM cleanup")
	}
	if scenario == "attach-failed" && !closed["disk"] {
		t.Fatal("unattached disk not closed")
	}
	if scenario == "cleanup-failed" {
		if _, err := os.Stat(work); err != nil {
			t.Fatal("registered VM files removed after cleanup failure")
		}
		return
	}
	if _, err := os.Stat(work); !errors.Is(err, os.ErrNotExist) || !strings.Contains(work, "boxdwel") {
		t.Fatal("work folder left behind")
	}
}
