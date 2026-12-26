package boot_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/mark4653/boxdwel/internal/boot"
)

func TestOfflineReuse(t *testing.T) {
	const iso = "verified builder"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			fmt.Fprintf(w, `{"arch":"amd64","sha256":"%x"}`, sha256.Sum256([]byte(iso)))
		case "/builder.iso":
			fmt.Fprint(w, iso)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	store := boot.Store{Dir: t.TempDir(), Source: server.URL, Client: server.Client()}
	path, err := store.Acquire(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	server.Close()
	got, err := store.Acquire(context.Background(), false)
	if err != nil || got != path {
		t.Fatal("offline reuse failed", err)
	}
	if b, err := os.ReadFile(got); err != nil || string(b) != iso {
		t.Fatal("incorrect ISO", err)
	}
}

func TestRefresh(t *testing.T) {
	var state atomic.Value
	state.Store("initial")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := state.Load().(string)
		if r.URL.Path == "/manifest.json" {
			if action == "check-failed" {
				http.Error(w, "offline", 503)
				return
			}
			arch, body := "amd64", "new"
			if action == "initial" || action == "same" {
				body = "initial"
			}
			if action == "wrong-arch" {
				arch = "arm64"
			}
			fmt.Fprintf(w, `{"arch":"%s","sha256":"%x"}`, arch, sha256.Sum256([]byte(body)))
			return
		}
		switch action {
		case "download-failed", "same":
			http.Error(w, "download failed", 503)
		case "bad-hash":
			fmt.Fprint(w, "corrupt")
		case "initial":
			fmt.Fprint(w, "initial")
		default:
			fmt.Fprint(w, "new")
		}
	}))
	defer server.Close()
	ctx := context.Background()
	store := boot.Store{Dir: t.TempDir(), Source: server.URL, Client: server.Client()}
	old, err := store.Acquire(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"check-failed", "download-failed", "bad-hash", "wrong-arch"} {
		state.Store(action)
		if _, err := store.Acquire(ctx, true); err == nil {
			t.Fatalf("ignored %s", action)
		}
		path, err := store.Acquire(ctx, false)
		if err != nil || path != old {
			t.Fatalf("lost working cache after %s: %v", action, err)
		}
	}
	state.Store("same")
	if path, err := store.Acquire(ctx, true); err != nil || path != old {
		t.Errorf("downloaded an unchanged builder: %v", err)
	}
	state.Store("updated")
	next, err := store.Acquire(ctx, true)
	if err != nil || next == old {
		t.Fatal("new builder was not activated", err)
	}
	if path, err := store.Acquire(ctx, false); err != nil || path != next {
		t.Fatal("new builder not cached", err)
	}
	if err := os.WriteFile(next, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Acquire(ctx, false); err == nil {
		t.Fatal("trusted corrupt cache")
	}
}

func TestBundle(t *testing.T) {
	dir := t.TempDir()
	iso := []byte("local ISO")
	meta := fmt.Sprintf(`{"arch":"amd64","sha256":"%x"}`, sha256.Sum256(iso))
	for name, data := range map[string][]byte{"builder.iso": iso, "manifest.json": []byte(meta)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := boot.Store{Dir: t.TempDir(), Bundle: dir}
	path, err := s.Acquire(context.Background(), false)
	if err != nil || filepath.Dir(path) == dir {
		t.Fatal("not cached", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if restored, err := s.Acquire(context.Background(), false); err != nil || restored != path {
		t.Fatal("could not restore missing ISO from bundle", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != string(iso) {
		t.Fatal("incorrect restored ISO", err)
	}
	s.Source = "http://invalid.example"
	if _, err := s.Acquire(context.Background(), false); err == nil {
		t.Fatal("accepted insecure source")
	}
}
