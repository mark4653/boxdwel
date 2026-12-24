package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type identity struct{ machine, key string }

func distinct(a, b identity) error {
	if a.machine == "" || b.machine == "" || a.machine == b.machine {
		return errors.New("missing or reused machine ID")
	}
	if a.key == "" || b.key == "" || a.key == b.key {
		return errors.New("missing or reused SSH host key")
	}
	return nil
}

func waitSSH(ctx context.Context, port int) error {
	addr := "127.0.0.1:" + strconv.Itoa(port)
	for {
		conn, err := net.DialTimeout("tcp4", addr, time.Second)
		if err == nil {
			conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			line, _ := bufio.NewReader(io.LimitReader(conn, 256)).ReadString('\n')
			conn.Close()
			if strings.HasPrefix(line, "SSH-") {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("SSH readiness on %s: %w", addr, ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

func (c *check) login(ctx context.Context, n, port int, got *identity) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	id := c.ids[n-1]
	if _, err := c.m(ctx, "startvm", id, "--type", "headless"); err != nil {
		return err
	}
	if err := waitSSH(ctx, port); err != nil {
		return err
	}
	hosts := "hosts" + strconv.Itoa(n)
	ssh := func(policy, command string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "ssh", "-T", "-F", "empty.conf", "-i", "key", "-p", strconv.Itoa(port),
			"-oBatchMode=yes", "-oIdentitiesOnly=yes", "-oPreferredAuthentications=publickey",
			"-oUserKnownHostsFile="+hosts, "-oGlobalKnownHostsFile=none", "-oStrictHostKeyChecking="+policy,
			"-oHostKeyAlgorithms=ssh-ed25519", "-oConnectTimeout=10", "-oLogLevel=ERROR",
			"developer@127.0.0.1", command)
		cmd.Dir = c.work
		return cmd.CombinedOutput()
	}
	out, err := ssh("accept-new", `set -eu
test "$(id -un)" = developer
test "$(sudo -n id -u)" = 0
sudo -n apt-get -qq check
cat /etc/machine-id`)
	if err != nil {
		return fmt.Errorf("SSH or sudo failed: %w: %s", err, out)
	}
	got.machine = strings.TrimSpace(string(out))
	if !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(got.machine) {
		return errors.New("invalid machine ID")
	}
	data, err := os.ReadFile(filepath.Join(c.work, hosts))
	if err != nil {
		return err
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 || fields[1] != "ssh-ed25519" {
		return errors.New("missing SSH host key")
	}
	got.key = fields[2]
	// Poweroff can close the SSH transport before it sends an exit status.
	_, shutdownErr := ssh("yes", "sudo -n /opt/boxdwel/busybox poweroff")
	if err := c.m.WaitOff(ctx, id); err != nil {
		return errors.Join(shutdownErr, err)
	}
	return nil
}
