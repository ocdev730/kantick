package appdir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDir_DefaultsToConfigDir(t *testing.T) {
	t.Setenv(EnvOverride, "")

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir: %v", err)
	}
	if want := filepath.Join(configDir, BaseName); dir != want {
		t.Errorf("Dir() = %q, want %q", dir, want)
	}
}

func TestDir_Suffix(t *testing.T) {
	t.Setenv(EnvOverride, "")
	prev := suffix
	SetSuffix("-test")
	t.Cleanup(func() { SetSuffix(prev) })

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	if want := BaseName + "-test"; filepath.Base(dir) != want {
		t.Errorf("Dir() base = %q, want %q", filepath.Base(dir), want)
	}
}

func TestDir_EnvOverrideWins(t *testing.T) {
	target := filepath.Join(t.TempDir(), "custom")
	t.Setenv(EnvOverride, target)

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	if dir != target {
		t.Errorf("Dir() = %q, want %q", dir, target)
	}
}

func TestDisplayPath_InsideHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home dir")
	}

	got := DisplayPath(filepath.Join(home, "AppData", "Roaming", BaseName, "app.db"))
	want := filepath.Join("AppData", "Roaming", BaseName, "app.db")
	if got != want {
		t.Errorf("DisplayPath inside home = %q, want %q", got, want)
	}
}

func TestDisplayPath_OutsideHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home dir")
	}

	other := filepath.Join(filepath.Dir(home), "elsewhere", "app.db")
	if got := DisplayPath(other); got != other {
		t.Errorf("DisplayPath outside home = %q, want %q", got, other)
	}
}
