package db

import (
	"path/filepath"
	"testing"
)

func setupTestDB(t *testing.T) *DB {
	t.Helper()
	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	if err := d.Migrate(); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}
	if err := d.EnsureDefaults("es"); err != nil {
		t.Fatalf("EnsureDefaults failed: %v", err)
	}
	return d
}

func TestGetSettings_Defaults(t *testing.T) {
	d := setupTestDB(t)

	settings, err := d.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}

	expected := map[string]string{
		"hours_per_day":   "8",
		"duration_format": "1h 30min",
		"theme":           "system",
	}
	for k, v := range expected {
		if got, ok := settings[k]; !ok {
			t.Errorf("missing setting %q", k)
		} else if got != v {
			t.Errorf("setting %q = %q, want %q", k, got, v)
		}
	}
}

func TestGetSetting_Existing(t *testing.T) {
	d := setupTestDB(t)

	val, err := d.GetSetting("hours_per_day", "8")
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if val != "8" {
		t.Errorf("got %q, want %q", val, "8")
	}
}

func TestGetSetting_Missing(t *testing.T) {
	d := setupTestDB(t)

	val, err := d.GetSetting("nonexistent", "default_val")
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if val != "default_val" {
		t.Errorf("got %q, want %q", val, "default_val")
	}
}

func TestUpdateSetting(t *testing.T) {
	d := setupTestDB(t)

	if err := d.UpdateSetting("hours_per_day", "10"); err != nil {
		t.Fatalf("UpdateSetting failed: %v", err)
	}

	val, err := d.GetSetting("hours_per_day", "8")
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if val != "10" {
		t.Errorf("got %q, want %q", val, "10")
	}
}

func TestUpdateSetting_New(t *testing.T) {
	d := setupTestDB(t)

	if err := d.UpdateSetting("custom_key", "custom_val"); err != nil {
		t.Fatalf("UpdateSetting new key failed: %v", err)
	}

	val, err := d.GetSetting("custom_key", "")
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if val != "custom_val" {
		t.Errorf("got %q, want %q", val, "custom_val")
	}
}

func TestLanguageSetting_PersistsAfterReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")

	d, err := New(path)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if err := d.Migrate(); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}
	if err := d.UpdateSetting("language", "pt"); err != nil {
		t.Fatalf("UpdateSetting(language) failed: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	reopened, err := New(path)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	t.Cleanup(func() { reopened.Close() })

	settings, err := reopened.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if got := settings["language"]; got != "pt" {
		t.Errorf("language after reopen = %q, want %q", got, "pt")
	}
}

func TestDateFormatSetting(t *testing.T) {
	d := setupTestDB(t)

	for _, format := range []string{"auto", "dd/MM/yyyy", "MM/dd/yyyy", "yyyy-MM-dd"} {
		if err := d.UpdateSetting("date_format", format); err != nil {
			t.Errorf("UpdateSetting(date_format, %q) failed: %v", format, err)
		}
	}
	if err := d.UpdateSetting("date_format", "DD-MM-YYYY"); err == nil {
		t.Fatal("expected error for invalid date format, got nil")
	}
}

func TestMetricsFormatSetting(t *testing.T) {
	d := setupTestDB(t)

	for _, format := range []string{"default", "1h 30min", "1:30", "1:30:45", "1.5h", "90min"} {
		if err := d.UpdateSetting("metrics_format", format); err != nil {
			t.Errorf("UpdateSetting(metrics_format, %q) failed: %v", format, err)
		}
		if got, _ := d.GetSetting("metrics_format", ""); got != format {
			t.Errorf("metrics_format = %q, want %q", got, format)
		}
	}
	if err := d.UpdateSetting("metrics_format", "bad"); err == nil {
		t.Fatal("expected error for invalid metrics format, got nil")
	}
}

func TestDurationFormatSetting(t *testing.T) {
	d := setupTestDB(t)

	for _, format := range []string{"1h 30min", "1:30", "1:30:45", "1.5h", "90min"} {
		if err := d.UpdateSetting("duration_format", format); err != nil {
			t.Errorf("UpdateSetting(duration_format, %q) failed: %v", format, err)
		}
		if got, _ := d.GetSetting("duration_format", ""); got != format {
			t.Errorf("duration_format = %q, want %q", got, format)
		}
	}
	if err := d.UpdateSetting("duration_format", "bad"); err == nil {
		t.Fatal("expected error for invalid duration format, got nil")
	}
}

func TestToastPositionSetting(t *testing.T) {
	d := setupTestDB(t)

	for _, pos := range []string{
		"bottom-right", "bottom-left", "bottom-center",
		"top-right", "top-left", "top-center",
	} {
		if err := d.UpdateSetting("toast_position", pos); err != nil {
			t.Errorf("UpdateSetting(toast_position, %q) failed: %v", pos, err)
		}
	}
	if err := d.UpdateSetting("toast_position", "middle"); err == nil {
		t.Fatal("expected error for invalid toast position, got nil")
	}
	val, err := d.GetSetting("toast_position", "bottom-right")
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if val != "top-center" {
		t.Errorf("toast_position = %q, want %q", val, "top-center")
	}
}

func TestLanguageSetting_RejectsUnknown(t *testing.T) {
	d := setupTestDB(t)

	if err := d.UpdateSetting("language", "fr"); err == nil {
		t.Fatal("expected error for unsupported language, got nil")
	}
	if _, err := d.GetSetting("language", ""); err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if val, _ := d.GetSetting("language", "sin-valor"); val != "sin-valor" {
		t.Errorf("invalid language was persisted: %q", val)
	}
}
