// Package service holds the application use cases between the Wails bindings
// (app.go) and the SQLite data access layer (internal/db). Bindings stay thin
// and every custom orchestration rule lives here.
package service

import (
	"fmt"
	"sync"

	"task-todo/internal/db"
)

// Service is the intermediate layer between the Wails bindings and the DB.
type Service struct {
	db *db.DB

	mu       sync.RWMutex
	settings map[string]string
}

// New wraps the database and loads the settings cache.
func New(database *db.DB) (*Service, error) {
	settings, err := database.GetSettings()
	if err != nil {
		return nil, fmt.Errorf("load settings: %w", err)
	}
	return &Service{db: database, settings: settings}, nil
}

// Close releases the underlying database connection.
func (s *Service) Close() error {
	return s.db.Close()
}
