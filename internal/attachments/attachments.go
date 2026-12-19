// Package attachments stores and serves task description images.
//
// Files are content-addressed (SHA-256) under the app data directory and are
// referenced from stored HTML as /attachments/<hash>.<ext>. The HTML itself
// stays small and the database never holds image bytes.
package attachments

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"task-todo/internal/appdir"
	"task-todo/internal/apperr"
)

// MaxBytes is the largest decoded image accepted by Save.
const MaxBytes = 25 << 20 // 25 MiB

// URLPrefix is the public path prefix served by Handler.
const URLPrefix = "/attachments/"

// ErrTooLarge is returned when the decoded image exceeds MaxBytes.
var ErrTooLarge = apperr.New(apperr.CodeImageTooLarge, "image too large")

// ErrEmptyImage is returned when Save receives an empty payload.
var ErrEmptyImage = apperr.New(apperr.CodeImageEmpty, "empty image")

var (
	namePattern = regexp.MustCompile(`^[a-f0-9]{64}\.(?:png|jpg|gif|webp)$`)
	refPattern  = regexp.MustCompile(`/attachments/([a-f0-9]{64}\.(?:png|jpg|gif|webp))`)
)

// Dir returns the attachments directory inside the app data dir.
func Dir() (string, error) {
	dataDir, err := appdir.Dir()
	if err != nil {
		return "", fmt.Errorf("data dir: %w", err)
	}
	return filepath.Join(dataDir, "attachments"), nil
}

// SniffMime returns the normalized image MIME type for data, or "" if the
// payload is not one of the supported formats (PNG, JPEG, GIF, WebP).
func SniffMime(data []byte) string {
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image/webp"
	}
	detected := http.DetectContentType(data)
	switch detected {
	case "image/png", "image/jpeg", "image/gif":
		return detected
	default:
		return ""
	}
}

// Save validates and stores an image, returning its public URL such as
// /attachments/<hash>.webp.
func Save(data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrEmptyImage
	}
	if len(data) > MaxBytes {
		return "", ErrTooLarge
	}
	mime := SniffMime(data)
	ext, ok := extensionFor(mime)
	if !ok {
		return "", apperr.New(apperr.CodeImageTypeUnsupported, "unsupported image type %q", mime)
	}

	dir, err := Dir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create attachments dir: %w", err)
	}

	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:]) + ext
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := writeAtomic(dir, path, data); err != nil {
			return "", fmt.Errorf("write attachment: %w", err)
		}
	} else if err != nil {
		return "", fmt.Errorf("stat attachment: %w", err)
	}
	return URLPrefix + name, nil
}

// Handler serves stored attachments for GET/HEAD requests.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !strings.HasPrefix(r.URL.Path, URLPrefix) {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, URLPrefix)
		if !namePattern.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		dir, err := Dir()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if contentType, ok := contentTypeFor(filepath.Ext(name)); ok {
			w.Header().Set("Content-Type", contentType)
		}
		http.ServeContent(w, r, name, info.ModTime(), f)
	})
}

// ReferencedNames extracts attachment file names referenced in rich text.
func ReferencedNames(htmls []string) map[string]bool {
	referenced := make(map[string]bool)
	for _, html := range htmls {
		for _, match := range refPattern.FindAllStringSubmatch(html, -1) {
			if len(match) > 1 {
				referenced[match[1]] = true
			}
		}
	}
	return referenced
}

// Cleanup removes stored attachments that are not present in referenced.
func Cleanup(referenced map[string]bool) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read attachments dir: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !referenced[entry.Name()] {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
	return nil
}

// writeAtomic writes data to a temporary file and renames it into place so a
// crash mid-write never leaves a truncated file at the content-addressed path.
func writeAtomic(dir, path string, data []byte) error {
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func contentTypeFor(ext string) (string, bool) {
	switch strings.ToLower(ext) {
	case ".png":
		return "image/png", true
	case ".jpg", ".jpeg":
		return "image/jpeg", true
	case ".gif":
		return "image/gif", true
	case ".webp":
		return "image/webp", true
	default:
		return "", false
	}
}

func extensionFor(mime string) (string, bool) {
	switch mime {
	case "image/png":
		return ".png", true
	case "image/jpeg":
		return ".jpg", true
	case "image/gif":
		return ".gif", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}
