package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/mark4653/boxdwel/internal/convert"
	"github.com/mark4653/boxdwel/internal/vbox"
)

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "boxdwel:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] != "convert" {
		fmt.Fprintln(os.Stderr, "Usage: boxdwel convert --rootfs FILE.tar.gz --public-key KEY.pub --output FILE.ova [options]")
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			return nil
		}
		return errors.New("use boxdwel convert --help for options")
	}
	cfg, err := convert.Parse(args[1:])
	if err != nil {
		return err
	}
	m, err := vbox.Find()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	iso := filepath.Join(filepath.Dir(exe), "boot", "builder.iso")
	if err := cfg.Build(ctx, m, iso, os.Stderr); err != nil {
		return err
	}
	fmt.Printf("Created %s\nAfter importing and starting the VM: ssh -p %d %s@127.0.0.1\n", cfg.Output, cfg.SSHPort, cfg.User)
	return nil
}
