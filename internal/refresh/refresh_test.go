package refresh

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
)

func TestStartTriggerStop(t *testing.T) {
	dir := t.TempDir()
	var calls atomic.Int32
	srv, err := Start(dir, func() error {
		calls.Add(1)
		return nil
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer srv.Stop()

	if _, err := os.Stat(filepath.Join(dir, AddrFile)); err != nil {
		t.Fatalf("addr file missing: %v", err)
	}
	info, err := os.Stat(filepath.Join(dir, TokenFile))
	if err != nil {
		t.Fatalf("token file missing: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("token file mode = %v, want 0600", info.Mode().Perm())
	}

	target, err := ReadTarget(dir)
	if err != nil || target.Address != srv.Address() {
		t.Fatalf("ReadTarget = %+v, %v", target, err)
	}
	if err := Trigger(dir); err != nil {
		t.Fatalf("Trigger: %v", err)
	}
	if calls.Load() != 1 {
		t.Errorf("reload calls = %d, want 1", calls.Load())
	}

	// Wrong token → 401, no reload.
	req, _ := http.NewRequest(http.MethodPost, "http://"+srv.Address()+Path, nil)
	req.Header.Set(Header, "wrong-token")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("unauthorized request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("wrong token status = %d, want 401", resp.StatusCode)
	}
	if calls.Load() != 1 {
		t.Errorf("reload called on unauthorized request: %d", calls.Load())
	}

	// GET is rejected.
	resp, err = http.Get("http://" + srv.Address() + Path)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET status = %d, want 405", resp.StatusCode)
	}

	// Stop removes files and Trigger reports not running.
	srv.Stop()
	if _, err := os.Stat(filepath.Join(dir, AddrFile)); !os.IsNotExist(err) {
		t.Errorf("addr file not removed after Stop")
	}
	if err := Trigger(dir); err != ErrNotRunning {
		t.Errorf("Trigger after Stop = %v, want ErrNotRunning", err)
	}
}

func TestTriggerWithoutFiles(t *testing.T) {
	if err := Trigger(t.TempDir()); err != ErrNotRunning {
		t.Errorf("Trigger(empty dir) = %v, want ErrNotRunning", err)
	}
}

func TestTriggerStaleFiles(t *testing.T) {
	dir := t.TempDir()
	// Publish an address where nothing is listening.
	if err := os.WriteFile(filepath.Join(dir, AddrFile), []byte("127.0.0.1:1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, TokenFile), []byte("deadbeef"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Trigger(dir); err != ErrNotRunning {
		t.Errorf("Trigger(stale) = %v, want ErrNotRunning", err)
	}
}
