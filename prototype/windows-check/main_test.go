package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	builder "github.com/mark4653/boxdwel/prototype/builder-iso"
)

func TestCleanupPreservesPendingVMInLiteralPath(t *testing.T) {
	for _, pending := range []string{".boxdwel-test/serial.log", "imports/guest/guest.vbox"} {
		work := filepath.Join(t.TempDir(), "cache[1]")
		path := filepath.Join(work, pending)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
		c := check{work: work}
		err := c.clean()
		if data, readErr := os.ReadFile(path); err == nil || readErr != nil || string(data) != "keep" {
			t.Errorf("expected to retain %s: cleanup %v, read %v", pending, err, readErr)
		}
	}
}

func TestImportRejectsUnexpectedSettings(t *testing.T) {
	const info = "name=\"test\"\r\nUUID=\"0b693c2b-e55b-416e-b92c-66a063cfa9bd\"\r\nboot1=\"disk\"\r\nnic1=\"nat\"\r\nForwarding(0)=\"ssh,tcp,127.0.0.1,2222,,22\"\r\n"
	if err := verifyForwarding(info, 2222); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{strings.Replace(info, "127.0.0.1", "", 1), strings.Replace(info, "2222", "2223", 1), strings.Replace(info, "nat", "bridged", 1)} {
		if err := verifyForwarding(bad, 2222); err == nil {
			t.Fatal("accepted wrong NAT rules")
		}
	}
}

func TestRegistrationOutsideWorkIsPreserved(t *testing.T) {
	var commands []string
	probe := check{work: t.TempDir(), m: func(ctx context.Context, args ...string) (string, error) {
		commands = append(commands, args[0])
		switch args[0] {
		case "import":
			return "", errors.New("import failed")
		case "showvminfo":
			return "CfgFile=\"/unrelated/other.vbox\"\nUUID=\"0b693c2b-e55b-416e-b92c-66a063cfa9bd\"\n", nil
		default:
			t.Fatalf("unexpected operation: %v", args)
			return "", nil
		}
	}}
	if err := probe.importVM(context.Background(), 1, 2222); err == nil {
		t.Fatal("accepted failed import")
	}
	if len(probe.ids) != 0 {
		t.Fatalf("claimed unrelated VM after %v", commands)
	}
}

func TestFailureRecordsSkippedStepsAndCleanup(t *testing.T) {
	r := report{Run: "sample", Steps: map[string]string{}}
	dir := t.TempDir()
	var cleaned bool
	err := r.execute(dir, []step{
		{"preflight", func() error { return errors.New("version unavailable") }},
		{"convert", func() error { t.Fatal("ran after failure"); return nil }},
		{"cleanup", func() error { cleaned = true; return nil }},
	})
	if err == nil || !cleaned || r.Steps["preflight"] != "fail" || r.Steps["convert"] != "not-run" || r.Steps["cleanup"] != "pass" {
		t.Fatalf("unexpected report %#v %v", r, err)
	}
}

func TestMissingRunLogCannotPass(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "run.log"), 0700); err != nil {
		t.Fatal(err)
	}
	r := report{Steps: map[string]string{}}
	err := r.execute(dir, []step{{"cleanup", func() error { return nil }}})
	if err == nil || r.Steps["cleanup"] != "fail" {
		t.Fatalf("missing log reported as success: %#v %v", r, err)
	}
}

func TestGuestLogRequiredAfterSuccessfulSSH(t *testing.T) {
	work, dir := t.TempDir(), t.TempDir()
	r := report{Steps: map[string]string{"ssh-1": "pass", "ssh-2": "not-run"}}
	if err := r.saveGuestLogs(work, dir); err == nil {
		t.Error("accepted missing serial log")
	}
	for _, content := range []string{"", "TARGET READY"} {
		if err := os.WriteFile(filepath.Join(work, "guest1.log"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if err := r.saveGuestLogs(work, dir); (err == nil) != (content != "") {
			t.Errorf("unexpected result with %q: %v", content, err)
		}
	}
}

func TestMissingInputMustNotMaskCleanupFailure(t *testing.T) {
	output := filepath.Join(t.TempDir(), "missing.ova")
	if err := verifyMissing(output, builder.ErrMissingInput); err != nil {
		t.Fatal(err)
	}
	if verifyMissing(output, errors.Join(builder.ErrMissingInput, errors.New("unregister failed"))) == nil {
		t.Fatal("ignored cleanup failure")
	}
}

func TestInstanceSeparation(t *testing.T) {
	a := identity{"first", "key-one"}
	if distinct(a, identity{"second", "key-two"}) != nil {
		t.Fatal("unique instances rejected")
	}
	for _, b := range []identity{{"first", "key-two"}, {"second", "key-one"}, {}} {
		if distinct(a, b) == nil {
			t.Fatal("accepted duplicated or missing identity")
		}
	}
}

func TestRejectsBadBundle(t *testing.T) {
	if err := verifyFile("main_test.go", "bad"); err == nil {
		t.Fatal("accepted modified test bundle")
	}
}
