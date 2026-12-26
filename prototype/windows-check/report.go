package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type report struct {
	Run, Revision, Platform, VirtualBox string
	Steps                               map[string]string
	Done                                bool
}

type step struct {
	name string
	run  func() error
}

func logFile(path, text string) error {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		text = strings.ReplaceAll(text, home, "<home>")
		text = strings.ReplaceAll(text, filepath.ToSlash(home), "<home>")
	}
	return os.WriteFile(path, []byte(text), 0600)
}

func (r *report) save(dir string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "summary.json"), data, 0600)
}

func (r *report) saveGuestLogs(work, dir string) error {
	var logErr error
	for i, name := range []string{"guest1.log", "guest2.log"} {
		required := r.Steps[fmt.Sprintf("ssh-%d", i+1)] == "pass"
		b, err := os.ReadFile(filepath.Join(work, name))
		if os.IsNotExist(err) && !required {
			continue
		}
		if err == nil && required && len(b) == 0 {
			err = fmt.Errorf("empty serial log: %s", name)
		}
		if err == nil {
			err = logFile(filepath.Join(dir, name), string(b))
		}
		logErr = errors.Join(logErr, err)
	}
	return logErr
}

func (r *report) execute(dir string, steps []step) error {
	for _, s := range steps {
		r.Steps[s.name] = "not-run"
	}
	var result error
	var log strings.Builder
	for _, s := range steps {
		if result != nil && s.name != "cleanup" {
			continue
		}
		r.Steps[s.name] = "running"
		fmt.Println(s.name)
		if err := r.save(dir); err != nil && s.name != "cleanup" {
			result = err
			r.Steps[s.name] = "fail"
			continue
		}
		started := time.Now()
		err := s.run()
		r.Steps[s.name] = "pass"
		if err != nil {
			result = errors.Join(result, fmt.Errorf("%s: %w", s.name, err))
			r.Steps[s.name] = "fail"
			fmt.Fprintln(&log, err)
		}
		fmt.Fprintf(&log, "%s %s %s\n", s.name, r.Steps[s.name], time.Since(started).Round(time.Millisecond))
		if err := logFile(filepath.Join(dir, "run.log"), log.String()); err != nil {
			r.Steps[s.name] = "fail"
			result = errors.Join(result, fmt.Errorf("%s log: %w", s.name, err))
		}
	}
	r.Done = true
	return errors.Join(result, r.save(dir))
}
