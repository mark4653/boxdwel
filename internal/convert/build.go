package convert

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mark4653/boxdwel/internal/vbox"
	builder "github.com/mark4653/boxdwel/prototype/builder-iso"
)

const productKey = "VBoxInternal/Devices/pcbios/0/Config/DmiSystemProduct"

var errRegistered = errors.New("could not release the temporary VM or media, retained files")

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

func (c Config) stage(work, id, iso string) error {
	input := filepath.Join(work, "input")
	if err := os.Mkdir(input, 0700); err != nil {
		return err
	}
	if err := copyFile(iso, filepath.Join(work, "builder.iso")); err != nil {
		return err
	}
	if err := copyFile(c.Rootfs, filepath.Join(input, "rootfs.tar.gz")); err != nil {
		return err
	}
	for name, data := range map[string]string{"user.pub": c.publicKey, "user": c.User, "hostname": c.Hostname, "token": id} {
		if err := os.WriteFile(filepath.Join(input, name), []byte(data), 0600); err != nil {
			return err
		}
	}
	mediaID, err := vbox.UUID()
	if err != nil {
		return err
	}
	if strings.ContainsAny(input, "\"\r\n") {
		return errors.New("unsupported VISO path")
	}
	recipe := fmt.Sprintf("--iprt-iso-maker-file-marker-ms=%s\n--rock\n\"/boxdwel=%s\"\n", mediaID, filepath.ToSlash(input))
	return os.WriteFile(filepath.Join(work, "input.viso"), []byte(recipe), 0600)
}

func (c Config) Build(ctx context.Context, m vbox.Manager, iso string, serial io.Writer) (err error) {
	id, err := vbox.UUID()
	if err != nil {
		return err
	}
	parent, err := filepath.Abs(filepath.Dir(c.Output))
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp(parent, ".boxdwel-")
	if err != nil {
		return err
	}
	defer func() {
		if errors.Is(err, errRegistered) {
			err = fmt.Errorf("%w in %s", err, work)
			return
		}
		if cleanupErr := os.RemoveAll(work); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}()
	if err = c.stage(work, id, iso); err != nil {
		return err
	}
	if err = c.export(ctx, m, work, id, serial); err != nil {
		return err
	}
	if err = checkOVA(filepath.Join(work, "target.ova")); err != nil {
		return fmt.Errorf("verify export: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// A same-volume hard link publishes atomically without replacing a racing output.
	return os.Link(filepath.Join(work, "target.ova"), c.Output)
}

func (c Config) export(ctx context.Context, m vbox.Manager, work, id string, serial io.Writer) (err error) {
	name := "boxdwel-" + id
	logfile := filepath.Join(work, "serial.log")
	disk := filepath.Join(work, name, "disk.vdi")
	if err := ctx.Err(); err != nil {
		return err
	}
	// Let registration finish even on Ctrl+C, so we know whether to unregister.
	register, done := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	_, err = m(register, "createvm", "--name", name, "--ostype", "Linux_64", "--platform-architecture", "x86", "--uuid", id, "--basefolder", work, "--register")
	done()
	if err != nil {
		// VirtualBox may have registered the machine before the command failed.
		if _, statErr := os.Lstat(filepath.Join(work, name)); errors.Is(statErr, os.ErrNotExist) && !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		info, lookupErr := m(clean, "showvminfo", id, "--machinereadable")
		if lookupErr != nil || !strings.EqualFold(vbox.Field(info, "UUID"), id) || !vbox.MatchesConfig(info, work, name) {
			return errors.Join(err, lookupErr, errRegistered)
		}
		if cleanupErr := m.Remove(clean, id, false); cleanupErr != nil {
			return errors.Join(err, cleanupErr, errRegistered)
		}
		return err
	}
	mayRun := false
	defer func() {
		clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		if cleanupErr := m.Remove(clean, id, mayRun); cleanupErr != nil {
			err = errors.Join(err, cleanupErr, errRegistered)
			return
		}
		// A disk created just before a failed attachment outlives the VM.
		if _, e := os.Lstat(disk); e == nil {
			if _, e = m(clean, "closemedium", "disk", disk); e != nil {
				err = errors.Join(err, e, errRegistered)
			}
		} else if !errors.Is(e, os.ErrNotExist) {
			err = errors.Join(err, e, errRegistered)
		}
		// Unregistering a VM leaves its DVDs in VirtualBox's media registry.
		for _, name := range []string{"input.viso", "builder.iso"} {
			if _, e := m(clean, "closemedium", "dvd", filepath.Join(work, name)); e != nil {
				err = errors.Join(err, e, errRegistered)
			}
		}
	}()
	attach := func(port, device, kind, path string) []string {
		return []string{"storageattach", id, "--storagectl", "IDE", "--port", port, "--device", device, "--type", kind, "--medium", path}
	}
	if err = m.Commands(ctx,
		[]string{"modifyvm", id, "--memory", "1024", "--ioapic", "on", "--boot1", "dvd", "--boot2", "none", "--boot3", "none", "--boot4", "none", "--nic1", "none", "--uart1", "0x3F8", "4", "--uart-mode1", "file", logfile},
		[]string{"setextradata", id, productKey, name},
		[]string{"storagectl", id, "--name", "IDE", "--add", "ide", "--controller", "PIIX4"},
		[]string{"createmedium", "disk", "--filename", disk, "--size", "8192", "--format", "VDI"},
		attach("0", "0", "hdd", disk),
		attach("1", "0", "dvddrive", filepath.Join(work, "builder.iso")),
		attach("1", "1", "dvddrive", filepath.Join(work, "input.viso")),
	); err != nil {
		return err
	}
	mayRun = true
	_, err = m(ctx, "startvm", id, "--type", "headless")
	if err == nil {
		err = m.WaitOff(ctx, id)
	}
	mayRun = err != nil
	data, readErr := os.ReadFile(logfile)
	if _, writeErr := serial.Write(data); writeErr != nil {
		return writeErr
	}
	if err = builder.Result(data, errors.Join(err, readErr)); err != nil {
		return err
	}

	rule := "ssh,tcp,127.0.0.1," + strconv.Itoa(c.SSHPort) + ",,22"
	return m.Commands(ctx,
		attach("1", "1", "dvddrive", "none"),
		attach("1", "0", "dvddrive", "none"),
		[]string{"setextradata", id, productKey},
		[]string{"modifyvm", id, "--uart-mode1", "disconnected", "--uart1", "off", "--boot1", "disk", "--memory", "2048", "--nic1", "nat", "--nic-type1", "82540EM", "--nat-pf1", rule},
		[]string{"export", id, "--output", filepath.Join(work, "target.ova"), "--ovf20", "--options", "manifest", "--vsys", "0", "--vmname", c.Hostname},
	)
}
