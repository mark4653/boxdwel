//go:build integration

package builder

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func run(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, out)
	}
}

func qemu(ctx context.Context, disk string, args ...string) *exec.Cmd {
	base := []string{"-accel", "tcg", "-m", "512M", "-no-reboot",
		"-display", "none", "-monitor", "none", "-serial", "stdio",
		"-drive", "file=" + disk + ",format=raw,index=0"}
	vm := exec.CommandContext(ctx, "qemu-system-x86_64", append(base, args...)...)
	vm.Stderr = os.Stderr
	return vm
}

func buildDisk(t *testing.T, rootfs, key string) (string, []byte, error) {
	t.Helper()
	dir := t.TempDir()
	input := filepath.Join(dir, "input", "boxdwel")
	if err := os.MkdirAll(input, 0755); err != nil {
		t.Fatal(err)
	}
	const token = "a3f386cb-822e-4aca-ba24-49f787d0cadc"
	for name, data := range map[string]string{"token": token, "user": "alice", "hostname": "demo-vm"} {
		if err := os.WriteFile(filepath.Join(input, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if rootfs != "" {
		run(t, "cp", rootfs, filepath.Join(input, "rootfs.tar.gz"))
	}
	if key != "" {
		run(t, "cp", key+".pub", filepath.Join(input, "user.pub"))
	}
	iso := filepath.Join(dir, "input.iso")
	run(t, "xorriso", "-as", "mkisofs", "-quiet", "-R", "-o", iso, filepath.Dir(input))
	disk := filepath.Join(dir, "target.raw")
	run(t, "truncate", "-s", "512M", disk)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	serial, err := qemu(ctx, disk, "-smbios", "type=1,product=boxdwel-"+token, "-boot", "d", "-nic", "none",
		"-drive", "file=builder.iso,format=raw,media=cdrom,index=2,readonly=on",
		"-drive", "file="+iso+",format=raw,media=cdrom,index=3,readonly=on").Output()
	t.Logf("serial:\n%s", serial)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return disk, serial, err
}

func keyPair(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "key")
	run(t, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "probe", "-f", path)
	return path
}

func TestAlpine(t *testing.T) {
	checkBoot(t, "/out/alpine.tar.gz", `grep -qx ID=alpine /etc/os-release
test "$(readlink /bin/sh)" = /bin/busybox
sudo -n apk info --installed busybox
test ! -e /etc/gshadow
`)
}

func TestMinimalRootfs(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(t.TempDir(), "minimal.tar.gz")
	// Use only the verified Alpine fixture in the isolated test container.
	run(t, "sh", "-ec", `
cd "$1"
bsdtar -xzpf /out/alpine.tar.gz
rm etc/os-release usr/lib/os-release
for file in passwd group shadow; do
    contents=$(cat "etc/$file")
    printf %s "$contents" >"etc/$file"
done
ln -s /run/machine-id etc/machine-id
echo keep >etc/resolver-template
ln -s resolver-template etc/resolv.conf
bsdtar -czf "$2" .
`, "fixture", root, archive)
	checkBoot(t, archive, `
test ! -L /etc/machine-id
sudo -n /opt/boxdwel/busybox env interface=lo ip=127.0.0.1 subnet=255.0.0.0 dns=192.0.2.1 /opt/boxdwel/dhcp renew
test "$(cat /etc/resolv.conf)" = "nameserver 192.0.2.1"
test "$(cat /etc/resolver-template)" = keep
grep -q '^alice:' /etc/group
sudo -n grep -q '^alice:' /etc/shadow
`)
}

func TestBoot(t *testing.T) {
	checkBoot(t, "/out/rootfs.tar.gz", `sudo -n apt-get -qq check
grep -qx ID=ubuntu /etc/os-release
grep -qx 'VERSION_ID="24.04"' /etc/os-release
test "$(stat -c "%u:%g %a" /usr/bin/chage)" = "0:42 2755"
test "$(readlink /bin)" = usr/bin
`)
}

func checkBoot(t *testing.T, rootfs, checks string) {
	t.Helper()
	key := keyPair(t)
	disk, serial, err := buildDisk(t, rootfs, key)
	if err := Result(serial, err); err != nil {
		t.Fatal(err)
	}

	first := workspace(t, disk, key, "accept-new", checks)
	second := workspace(t, disk, key, "yes", checks)
	if !bytes.Equal(first, second) || len(bytes.TrimSpace(first)) != 32 {
		t.Fatal("machine ID missing or changed")
	}
	t.Log("work file, host key and machine ID survived a cold boot")
}

func workspace(t *testing.T, disk, key, strict, checks string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	vm := qemu(ctx, disk, "-boot", "c", "-nic", "user,model=e1000,restrict=on,hostfwd=tcp:127.0.0.1:2222-:22")
	stdout, err := vm.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := vm.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if t.Failed() {
			cancel()
		}
		if err := vm.Wait(); err != nil && !t.Failed() {
			t.Error(err)
		}
	}()

	var id []byte
	var poweredOff bool
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		t.Log(scanner.Text())
		if strings.Contains(scanner.Text(), "reboot: Power down") {
			poweredOff = true
		}
		if scanner.Text() != "TARGET READY" {
			continue
		}
		ssh := func(identity, method, command string) ([]byte, error) {
			cmd := exec.CommandContext(ctx, "ssh", "-tt", "-F", "/dev/null", "-p", "2222", "-i", identity,
				"-oBatchMode=yes", "-oIdentitiesOnly=yes", "-oConnectTimeout=5", "-oLogLevel=ERROR",
				"-oUserKnownHostsFile="+key+".hosts", "-oStrictHostKeyChecking="+strict,
				"-oPreferredAuthentications="+method, "alice@127.0.0.1", command)
			// Keep stdin open until Wait so SSH doesn't hang up the guest PTY at startup.
			if _, err := cmd.StdinPipe(); err != nil {
				t.Fatal(err)
			}
			return cmd.CombinedOutput()
		}
		script := `set -eux
tty
test -t 0
test -t 1
test "$(id -un)" = alice
test "$(cat /proc/sys/kernel/hostname)" = demo-vm
test "$(id -u)" = 1000
test "$(sudo -n id -u)" = 0
` + checks
		if strict == "accept-new" {
			script += "echo boxdwel > ~/work"
		} else {
			script += `test "$(cat ~/work)" = boxdwel`
		}
		out, err := ssh(key, "publickey", script+"\ncat /etc/machine-id")
		if err != nil {
			t.Errorf("SSH workspace: %v\n%s", err, out)
		} else {
			out = bytes.TrimSpace(out)
			id = out[bytes.LastIndexByte(out, '\n')+1:]
			t.Log("SSH terminal: alice (1000), sudo -n id -u = 0, rootfs checks passed")
		}
		if err == nil && strict == "accept-new" {
			for method, identity := range map[string]string{"publickey": keyPair(t), "password": key} {
				out, err := ssh(identity, method, "true")
				if err == nil || !bytes.Contains(out, []byte("Permission denied (publickey)")) {
					t.Fatalf("expected %s refusal, got %v: %s", method, err, out)
				}
				t.Logf("refused %s, only publickey offered", method)
			}
		}
		if out, err := ssh(key, "publickey", "sudo -n /opt/boxdwel/busybox poweroff"); err != nil {
			t.Logf("SSH during poweroff: %v %s", err, out)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if t.Failed() {
		t.FailNow()
	}
	if id == nil {
		t.Fatal("no machine ID returned by the SSH session")
	}
	if !poweredOff {
		t.Fatal("guest did not shut down cleanly")
	}
	return id
}

func TestMissing(t *testing.T) {
	_, serial, err := buildDisk(t, "", "")
	if !errors.Is(Result(serial, err), ErrMissingInput) {
		t.Fatal("expected missing input")
	}
}

func TestTraversal(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "escape.tar.gz")
	run(t, "bsdtar", "-czf", archive, "-s", ",^init$,../outside,", "init")
	expectRejection(t, archive, keyPair(t), "INVALID_ARCHIVE")
}

func TestMultipleKeys(t *testing.T) {
	key := keyPair(t)
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key+".pub", bytes.Repeat(pub, 2), 0644); err != nil {
		t.Fatal(err)
	}
	expectRejection(t, "/out/rootfs.tar.gz", key, "INVALID_KEY")
}

func TestExistingAccount(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"etc", "opt", "home", "usr/bin", "usr/lib"} {
		if err := os.MkdirAll(filepath.Join(root, path), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"group", "shadow", "gshadow"} {
		if err := os.WriteFile(filepath.Join(root, "etc", path), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "etc/passwd"), []byte("alice:x:42:42::/:/bin/sh\n"), 0644); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "account.tar.gz")
	run(t, "bsdtar", "-czf", archive, "-C", root, ".")
	expectRejection(t, archive, keyPair(t), "ACCOUNT_EXISTS")
}

func expectRejection(t *testing.T, archive, key, reason string) {
	t.Helper()
	_, serial, err := buildDisk(t, archive, key)
	if err != nil || !bytes.Contains(serial, []byte("BOXDWEL "+reason+"\r\n")) || Result(serial, err) == nil {
		t.Fatalf("expected %s, VM error %v", reason, err)
	}
}
