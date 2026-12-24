package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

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
