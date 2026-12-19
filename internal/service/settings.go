package service

import "maps"

// GetSettings returns all settings as a key-value map (copy, race-safe) and
// refreshes the cache with external/legacy changes without failing on DB errors.
func (s *Service) GetSettings() (map[string]string, error) {
	if fresh, err := s.db.GetSettings(); err == nil {
		s.mu.Lock()
		s.settings = fresh
		s.mu.Unlock()
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make(map[string]string, len(s.settings))
	maps.Copy(cp, s.settings)
	return cp, nil
}

// UpdateSetting sets a single setting value and refreshes the cache.
func (s *Service) UpdateSetting(key, value string) error {
	if err := s.db.UpdateSetting(key, value); err != nil {
		return err
	}
	s.mu.Lock()
	s.settings[key] = value
	s.mu.Unlock()
	return nil
}
