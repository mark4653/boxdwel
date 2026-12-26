// Package vbox runs VBoxManage without a shell.
package vbox

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Manager func(context.Context, ...string) (string, error)

func Find() (Manager, error) {
	path, err := exec.LookPath("VBoxManage")
	if err != nil && runtime.GOOS == "windows" {
		path, err = exec.LookPath(filepath.Join(os.Getenv("ProgramFiles"), "Oracle", "VirtualBox", "VBoxManage.exe"))
	}
	if err != nil {
		return nil, fmt.Errorf("VBoxManage not found: %w", err)
	}
	return func(ctx context.Context, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, path, args...)
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err != nil {
			return "", fmt.Errorf("VBoxManage %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
		}
		return string(out), nil
	}, nil
}

func UUID() (string, error) {
	var v [16]byte
	if _, err := rand.Read(v[:]); err != nil {
		return "", err
	}
	v[6] = v[6]&0x0f | 0x40
	v[8] = v[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", v[:4], v[4:6], v[6:8], v[8:10], v[10:]), nil
}

func Field(info, key string) string {
	for _, line := range strings.Split(info, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), key+"="); ok {
			return strings.Trim(value, "\"")
		}
	}
	return ""
}

func MatchesConfig(info, base, name string) bool {
	got := filepath.Clean(Field(info, "CfgFile"))
	want := filepath.Join(base, name, name+".vbox")
	if runtime.GOOS == "windows" {
		got, want = strings.ToLower(got), strings.ToLower(want)
	}
	return Field(info, "name") == name && got == want
}

func (m Manager) WaitOff(ctx context.Context, id string) error {
	for {
		info, err := m(ctx, "showvminfo", id, "--machinereadable")
		if err != nil {
			return err
		}
		switch state := Field(info, "VMState"); state {
		case "poweroff":
			return nil
		case "starting", "running", "stopping":
		default:
			return fmt.Errorf("unexpected VM state %q", state)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// Remove only accepts IDs of machines created by this run.
func (m Manager) Remove(ctx context.Context, id string, mayRun bool) error {
	if mayRun {
		info, err := m(ctx, "showvminfo", id, "--machinereadable")
		if err != nil {
			return err
		}
		switch Field(info, "VMState") {
		case "running", "paused", "stuck", "starting":
			if _, err = m(ctx, "controlvm", id, "poweroff"); err != nil {
				return err
			}
		case "stopping":
			if err := m.WaitOff(ctx, id); err != nil {
				return err
			}
		}
	}
	if _, err := m(ctx, "unregistervm", id, "--delete"); err != nil {
		return fmt.Errorf("cleanup of temporary VM %s: %w", id, err)
	}
	return nil
}

func (m Manager) Commands(ctx context.Context, commands ...[]string) error {
	for _, args := range commands {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := m(ctx, args...); err != nil {
			return err
		}
	}
	return nil
}
