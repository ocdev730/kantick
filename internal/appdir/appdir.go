// Package appdir resolves the directory where the application keeps its data
// (database and attachments).
//
// Precedence:
//  1. TASK_TODO_DATA_DIR, when set (absolute or relative to the working dir).
//  2. <user config dir>/KanTick, plus a suffix for non-production profiles
//     (the test build uses KanTick-test so both can run side by side).
package appdir

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// BaseName is the directory name used by the production build.
	BaseName = "KanTick"
	// EnvOverride lets a single run point at any directory.
	EnvOverride = "TASK_TODO_DATA_DIR"
)

// suffix is appended to BaseName for non-production profiles (e.g. "-test").
var suffix string

// SetSuffix changes the directory suffix used for non-production builds.
func SetSuffix(s string) {
	suffix = s
}

// Dir returns the directory that holds the app data.
func Dir() (string, error) {
	if dir := os.Getenv(EnvOverride); dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return "", fmt.Errorf("data dir %q: %w", dir, err)
		}
		return abs, nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("user config dir: %w", err)
	}
	return filepath.Join(configDir, BaseName+suffix), nil
}

// DisplayPath shortens abs relative to the user's home directory when it lives
// inside it, so the settings view can show `AppData/Roaming/KanTick/app.db`
// instead of an absolute path with the user name in it. Paths outside the home
// (or when the home cannot be resolved) are returned unchanged.
func DisplayPath(abs string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return abs
	}
	rel, err := filepath.Rel(home, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return abs
	}
	return rel
}
