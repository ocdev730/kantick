package db

import (
	"database/sql"
	"errors"
	"fmt"
)

// GetSettings returns all settings as a key-value map.
func (d *DB) GetSettings() (map[string]string, error) {
	rows, err := d.conn.Query("SELECT key, value FROM settings")
	if err != nil {
		return nil, fmt.Errorf("query settings: %w", err)
	}
	defer rows.Close()

	settings := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("scan setting: %w", err)
		}
		settings[key] = value
	}
	return settings, rows.Err()
}

// GetSetting returns a single setting value by key, falling back to defaultVal if not found.
func (d *DB) GetSetting(key, defaultVal string) (string, error) {
	var value string
	err := d.conn.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaultVal, nil
		}
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return value, nil
}

// UpdateSetting sets a setting value, inserting if it doesn't exist.
func (d *DB) UpdateSetting(key, value string) error {
	if err := validateSetting(key, value); err != nil {
		return err
	}
	_, err := d.conn.Exec(
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
		key, value,
	)
	if err != nil {
		return fmt.Errorf("update setting %q: %w", key, err)
	}
	return nil
}
