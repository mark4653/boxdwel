package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/mark4653/boxdwel/internal/vbox"
)

type check struct {
	dir, work string
	m         vbox.Manager
	ids       []string
}

func verifyForwarding(info string, port int) error {
	rule := fmt.Sprintf("ssh,tcp,127.0.0.1,%d,,22", port)
	if vbox.Field(info, "nic1") != "nat" || vbox.Field(info, "Forwarding(0)") != rule || vbox.Field(info, "Forwarding(1)") != "" {
		return fmt.Errorf("expected %s, got %q", rule, vbox.Field(info, "Forwarding(0)"))
	}
	return nil
}

func (c *check) importVM(ctx context.Context, n, port int) error {
	tag, err := vbox.UUID()
	if err != nil {
		return err
	}
	name := "boxdwel-test-" + tag
	base := filepath.Join(c.work, "imports")
	// Complete registration before reacting to Ctrl+C so a partial import can be identified.
	register, done := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Minute)
	defer done()
	_, impErr := c.m(register, "import", filepath.Join(c.work, "test.ova"), "--options", "importtovdi", "--vsys", "0", "--vmname", name, "--basefolder", base)
	info, err := c.m(register, "showvminfo", name, "--machinereadable")
	if err != nil {
		return errors.Join(impErr, err)
	}
	id := vbox.Field(info, "UUID")
	cfg := filepath.Clean(vbox.Field(info, "CfgFile"))
	want := filepath.Join(base, name, name+".vbox")
	if runtime.GOOS == "windows" {
		cfg, want = strings.ToLower(cfg), strings.ToLower(want)
	}
	if cfg != want || vbox.Field(info, "name") != name || !regexp.MustCompile(`^[0-9a-fA-F-]{36}$`).MatchString(id) {
		return errors.Join(impErr, errors.New("refusing to manage a VM outside the test folder"))
	}
	c.ids = append(c.ids, id)
	if impErr != nil {
		return impErr
	}
	if err := verifyForwarding(info, 2222); err != nil {
		return err
	}
	if vbox.Field(info, "boot1") != "disk" || strings.Contains(info, ".viso\"") || strings.Contains(info, ".iso\"") {
		return errors.New("imported VM is not disk-only")
	}
	if n == 2 {
		if err := c.m.Commands(ctx,
			[]string{"modifyvm", id, "--nat-pf1", "delete", "ssh"},
			[]string{"modifyvm", id, "--nat-pf1", fmt.Sprintf("ssh,tcp,127.0.0.1,%d,,22", port)},
		); err != nil {
			return err
		}
		info, err = c.m(ctx, "showvminfo", id, "--machinereadable")
		if err != nil {
			return err
		}
		if err := verifyForwarding(info, port); err != nil {
			return err
		}
	}
	_, err = c.m(ctx, "modifyvm", id, "--uart1", "0x3f8", "4", "--uart-mode1", "file", filepath.Join(c.work, fmt.Sprintf("guest%d.log", n)))
	return err
}

func (c *check) clean() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var err error
	for _, id := range c.ids {
		err = errors.Join(err, c.m.Remove(ctx, id, true))
	}
	if c.work == "" {
		return err
	}
	for _, file := range []string{"key", "key.pub"} {
		if e := os.Remove(filepath.Join(c.work, file)); e != nil && !os.IsNotExist(e) {
			err = errors.Join(err, e)
		}
	}
	if err != nil {
		return err
	}
	// Never remove files of a VM whose registration might still be live.
	err = filepath.WalkDir(c.work, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(entry.Name(), ".boxdwel-") || strings.EqualFold(filepath.Ext(entry.Name()), ".vbox") {
			return fmt.Errorf("retained workspace after incomplete VM cleanup: %s", path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return os.RemoveAll(c.work)
}
