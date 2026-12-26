// Package boot acquires the shared amd64 builder ISO.
package boot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const release = "https://github.com/mark4653/boxdwel/releases/latest/download"
const maxISO = 256 << 20

type Store struct {
	Dir, Bundle, Source string
	Client              *http.Client
}

func (s Store) open(ctx context.Context, name string) (io.ReadCloser, error) {
	if s.Bundle != "" {
		return os.Open(filepath.Join(s.Bundle, name))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.Source+"/"+name, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if r.URL.Scheme != "https" || len(via) > 8 {
				return errors.New("invalid builder redirect")
			}
			return nil
		}}
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("fetch %s: %s", name, res.Status)
	}
	return res.Body, nil
}

func check(r io.Reader, digest string) error {
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, maxISO+1))
	if err != nil {
		return err
	}
	if n == 0 || n > maxISO || hex.EncodeToString(h.Sum(nil)) != digest {
		return errors.New("invalid builder ISO size or SHA256")
	}
	return nil
}

func (s Store) Acquire(ctx context.Context, refresh bool) (string, error) {
	if s.Source == "" {
		s.Source = release
	} else {
		s.Bundle = ""
	}
	s.Source = strings.TrimRight(s.Source, "/")
	u, err := url.Parse(s.Source)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("builder source must be an HTTPS directory URL")
	}
	dir := filepath.Join(s.Dir, fmt.Sprintf("amd64-%x", sha256.Sum256([]byte(s.Source))))
	meta, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err == nil && !refresh {
		path, err := s.fromManifest(ctx, dir, meta, true)
		// A missing ISO is a cache miss. A corrupt ISO is an error.
		if !errors.Is(err, os.ErrNotExist) {
			return path, err
		}
	}
	if refresh {
		s.Bundle = ""
	}
	in, err := s.open(ctx, "manifest.json")
	if s.Bundle != "" && errors.Is(err, os.ErrNotExist) {
		s.Bundle = ""
		in, err = s.open(ctx, "manifest.json")
	}
	if err != nil {
		return "", err
	}
	defer in.Close()
	meta, err = io.ReadAll(io.LimitReader(in, 4097))
	if err != nil {
		return "", err
	}
	return s.fromManifest(ctx, dir, meta, false)
}

func (s Store) fromManifest(ctx context.Context, dir string, meta []byte, cached bool) (string, error) {
	var m struct{ Arch, SHA256 string }
	if len(meta) > 4096 || json.Unmarshal(meta, &m) != nil || m.Arch != "amd64" || len(m.SHA256) != 64 {
		return "", errors.New("invalid amd64 builder manifest")
	}
	if _, err := hex.DecodeString(m.SHA256); err != nil {
		return "", errors.New("invalid manifest SHA256")
	}
	path := filepath.Join(dir, m.SHA256+".iso")
	f, err := os.Open(path)
	if err == nil {
		err = check(f, m.SHA256)
		f.Close()
	}
	if cached {
		if err != nil {
			return "", fmt.Errorf("cached builder: %w", err)
		}
		return path, nil
	}
	needISO := err != nil
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(dir, ".incoming-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if needISO {
		in, err := s.open(ctx, "builder.iso")
		if err != nil {
			return "", err
		}
		defer in.Close()
		file, err := os.Create(filepath.Join(tmp, "builder.iso"))
		if err != nil {
			return "", err
		}
		if err := errors.Join(check(io.TeeReader(in, file), m.SHA256), file.Close()); err != nil {
			return "", err
		}
		if err := os.Rename(file.Name(), path); err != nil {
			return "", err
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// Commit the pointer last. An interrupted download cannot replace a working ISO.
	next := filepath.Join(tmp, "manifest.json")
	if err := os.WriteFile(next, meta, 0600); err != nil {
		return "", err
	}
	if err := os.Rename(next, filepath.Join(dir, "manifest.json")); err != nil {
		return "", err
	}
	return path, nil
}
