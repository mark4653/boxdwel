package convert

import (
	"archive/tar"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Check the two SHA256 entries written by VBoxManage export --ovf20 --options manifest.
func checkOVA(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size()%512 != 0 {
		return errors.New("truncated OVA")
	}
	tr := tar.NewReader(f)
	var want, got []string
	seen := map[string]bool{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		ext := filepath.Ext(h.Name)
		if h.Typeflag != tar.TypeReg || h.Size == 0 || h.Name != filepath.Base(h.Name) || seen[ext] {
			return fmt.Errorf("invalid OVA member %q", h.Name)
		}
		seen[ext] = true
		switch ext {
		case ".ovf", ".vmdk":
			hash := sha256.New()
			if _, err := io.Copy(hash, tr); err != nil {
				return err
			}
			want = append(want, fmt.Sprintf("SHA256 (%s) = %x", h.Name, hash.Sum(nil)))
		case ".mf":
			if h.Size > 4096 {
				return errors.New("oversized OVA manifest")
			}
			b, err := io.ReadAll(tr)
			if err != nil {
				return err
			}
			got = strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n")
		default:
			return fmt.Errorf("unexpected OVA member %q", h.Name)
		}
	}
	slices.Sort(want)
	slices.Sort(got)
	if len(want) != 2 || !slices.Equal(want, got) {
		return errors.New("incomplete OVA or SHA256 mismatch")
	}
	return nil
}
