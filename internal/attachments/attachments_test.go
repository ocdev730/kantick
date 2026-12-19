package attachments

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"task-todo/internal/appdir"
)

func isolateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(appdir.EnvOverride, dir)
	return filepath.Join(dir, "attachments")
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestSaveDeduplicatesAndReturnsURL(t *testing.T) {
	attachmentsDir := isolateDir(t)
	data := pngBytes(t)

	url1, err := Save(data)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !strings.HasPrefix(url1, "/attachments/") || !strings.HasSuffix(url1, ".png") {
		t.Fatalf("unexpected URL %q", url1)
	}
	name := strings.TrimPrefix(url1, "/attachments/")
	if len(name) != 68 { // 64 hex chars + ".png"
		t.Errorf("unexpected file name %q", name)
	}
	if _, err := os.Stat(filepath.Join(attachmentsDir, name)); err != nil {
		t.Fatalf("saved file missing: %v", err)
	}

	url2, err := Save(data)
	if err != nil {
		t.Fatalf("second Save: %v", err)
	}
	if url2 != url1 {
		t.Errorf("dedupe failed: %q != %q", url2, url1)
	}
	entries, _ := os.ReadDir(attachmentsDir)
	if len(entries) != 1 {
		t.Errorf("expected 1 stored file, got %d", len(entries))
	}
}

func TestSaveRejectsNonImagesAndOversized(t *testing.T) {
	isolateDir(t)

	if _, err := Save([]byte("not an image")); err == nil {
		t.Error("expected non-image to be rejected")
	}
	if _, err := Save(nil); err == nil {
		t.Error("expected empty payload to be rejected")
	}
	big := make([]byte, MaxBytes+1)
	big[0] = 0x89 // still larger than the limit
	if _, err := Save(big); !errors.Is(err, ErrTooLarge) {
		t.Errorf("expected ErrTooLarge, got %v", err)
	}
	if _, err := Save(nil); !errors.Is(err, ErrEmptyImage) {
		t.Errorf("expected ErrEmptyImage, got %v", err)
	}
}

func TestHandlerServesStoredAttachmentAndRejectsTraversal(t *testing.T) {
	isolateDir(t)
	url, err := Save(pngBytes(t))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	h := Handler()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", url, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}
	if !bytes.Equal(rec.Body.Bytes(), pngBytes(t)) {
		t.Error("served body does not match stored image")
	}

	for _, path := range []string{
		"/attachments/../app.db",
		"/attachments/not-a-hash.png",
		"/attachments/" + strings.Repeat("a", 64) + ".png",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, rec.Code)
		}
	}
}

func TestHandlerServesWebPWithCorrectContentType(t *testing.T) {
	isolateDir(t)
	// Minimal RIFF/WEBP header is enough for SniffMime and the file handler.
	webp := []byte{'R', 'I', 'F', 'F', 4, 0, 0, 0, 'W', 'E', 'B', 'P', 0, 0, 0, 0}
	url, err := Save(webp)
	if err != nil {
		t.Fatalf("Save webp: %v", err)
	}
	if !strings.HasSuffix(url, ".webp") {
		t.Fatalf("unexpected URL %q", url)
	}
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET webp = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/webp" {
		t.Errorf("Content-Type = %q, want image/webp", ct)
	}
}

func TestReferencedNamesAndCleanup(t *testing.T) {
	attachmentsDir := isolateDir(t)
	url1, err := Save(pngBytes(t))
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	// A second, different image so it gets its own hash.
	img := image.NewRGBA(image.Rect(0, 0, 3, 3))
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	url2, err := Save(buf.Bytes())
	if err != nil {
		t.Fatalf("Save 2: %v", err)
	}
	name1 := strings.TrimPrefix(url1, "/attachments/")
	name2 := strings.TrimPrefix(url2, "/attachments/")

	refs := ReferencedNames([]string{
		`<p>hola <img src="` + url1 + `"></p>`,
		`<p><img src="https://example.com/remote.png"></p>`,
	})
	if !refs[name1] || refs[name2] {
		t.Fatalf("ReferencedNames = %v, want only %s", refs, name1)
	}

	if err := Cleanup(refs); err != nil {
		t.Fatalf("Cleanup: %v", err)
	}
	if _, err := os.Stat(filepath.Join(attachmentsDir, name1)); err != nil {
		t.Errorf("referenced attachment was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(attachmentsDir, name2)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("orphan attachment still exists (err=%v)", err)
	}
}
