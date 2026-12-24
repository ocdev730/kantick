// Package refresh implements the local control channel the CLI uses to ask a
// running KanTick window to reload its data (e.g. after CLI database writes).
//
// The GUI process listens on an ephemeral 127.0.0.1 port and publishes the
// address plus a random token inside the app data directory. The CLI reads
// those files and sends an authenticated POST /refresh request. Nothing is
// exposed beyond loopback.
package refresh

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// AddrFile and TokenFile live in the app data directory (per profile).
	AddrFile  = "refresh.addr"
	TokenFile = "refresh.token"
	// Header carries the shared token on POST /refresh.
	Header = "X-Kantick-Token"
	// Path is the only HTTP route served by the control channel.
	Path = "/refresh"
)

var (
	// ErrNotRunning means no running app control channel answered.
	ErrNotRunning = errors.New("KanTick app is not running")
	// ErrUnauthorized means the running app rejected the token.
	ErrUnauthorized = errors.New("refresh token rejected")
)

// Server is a running control channel inside the GUI process.
type Server struct {
	httpServer *http.Server
	listener   net.Listener
	addr       string
	dir        string
	token      string
}

// Start listens on 127.0.0.1:0 and writes refresh.addr / refresh.token into
// dir. reload is invoked on every authenticated POST /refresh request.
func Start(dir string, reload func() error) (*Server, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	s := &Server{listener: ln, addr: ln.Addr().String(), dir: dir, token: token}

	mux := http.NewServeMux()
	mux.HandleFunc(Path, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		got := r.Header.Get(Header)
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if err := reload(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "refreshed": true})
	})
	s.httpServer = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      2 * time.Second,
	}

	if err := os.WriteFile(filepath.Join(dir, TokenFile), []byte(token), 0o600); err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("write token: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, AddrFile), []byte(s.addr), 0o644); err != nil {
		_ = os.Remove(filepath.Join(dir, TokenFile))
		_ = ln.Close()
		return nil, fmt.Errorf("write address: %w", err)
	}

	go func() {
		_ = s.httpServer.Serve(ln)
	}()
	return s, nil
}

// Address returns the 127.0.0.1:port the server listens on.
func (s *Server) Address() string { return s.addr }

// Stop shuts down the server and removes the published address/token files.
func (s *Server) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = s.httpServer.Shutdown(ctx)
	_ = os.Remove(filepath.Join(s.dir, AddrFile))
	_ = os.Remove(filepath.Join(s.dir, TokenFile))
}

// Target holds the published address/token of a running app.
type Target struct {
	Address string
	Token   string
}

// ReadTarget reads the published control channel files from dir.
func ReadTarget(dir string) (Target, error) {
	addrBytes, err := os.ReadFile(filepath.Join(dir, AddrFile))
	if err != nil {
		if os.IsNotExist(err) {
			return Target{}, ErrNotRunning
		}
		return Target{}, fmt.Errorf("read address: %w", err)
	}
	tokenBytes, err := os.ReadFile(filepath.Join(dir, TokenFile))
	if err != nil {
		if os.IsNotExist(err) {
			return Target{}, ErrNotRunning
		}
		return Target{}, fmt.Errorf("read token: %w", err)
	}
	addr := strings.TrimSpace(string(addrBytes))
	token := strings.TrimSpace(string(tokenBytes))
	if addr == "" || token == "" {
		return Target{}, ErrNotRunning
	}
	return Target{Address: addr, Token: token}, nil
}

// Trigger asks the running app in dir to reload its data.
func Trigger(dir string) error {
	target, err := ReadTarget(dir)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequest(http.MethodPost, "http://"+target.Address+Path, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set(Header, target.Token)
	resp, err := client.Do(req)
	if err != nil {
		// Connection refused / timeout: the published files are stale.
		return ErrNotRunning
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return ErrUnauthorized
	default:
		return fmt.Errorf("refresh failed: %s", resp.Status)
	}
}
