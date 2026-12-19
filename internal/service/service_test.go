package service

import (
	"testing"

	"task-todo/internal/db"
)

func setupService(t *testing.T) *Service {
	t.Helper()
	d, err := db.New(":memory:")
	if err != nil {
		t.Fatalf("db.New: %v", err)
	}
	if err := d.Migrate(); err != nil {
		_ = d.Close()
		t.Fatalf("Migrate: %v", err)
	}
	if err := d.EnsureDefaults("es"); err != nil {
		_ = d.Close()
		t.Fatalf("EnsureDefaults: %v", err)
	}
	svc, err := New(d)
	if err != nil {
		_ = d.Close()
		t.Fatalf("service.New: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func TestUpdateSettingRefreshesCache(t *testing.T) {
	svc := setupService(t)

	if err := svc.UpdateSetting("theme", "dark"); err != nil {
		t.Fatalf("UpdateSetting: %v", err)
	}
	svc.mu.RLock()
	got := svc.settings["theme"]
	svc.mu.RUnlock()
	if got != "dark" {
		t.Errorf("cached theme = %q, want 'dark'", got)
	}
}

func TestGetSettingsReturnsCopy(t *testing.T) {
	svc := setupService(t)

	settings, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	settings["theme"] = "light"

	svc.mu.RLock()
	got := svc.settings["theme"]
	svc.mu.RUnlock()
	if got != "system" {
		t.Errorf("cache mutated through returned map: theme = %q, want 'system'", got)
	}
}
