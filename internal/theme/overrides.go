package theme

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
)

// Overrides are owned by the administrator and never read from a package.
type Overrides struct {
	Enabled bool   `json:"enabled"`
	CSS     string `json:"css"`
}

const overridesFile = ".overrides.json"

func (s *Store) Overrides() (Overrides, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, err := os.ReadFile(filepath.Join(s.root, overridesFile))
	if errors.Is(err, os.ErrNotExist) {
		return Overrides{}, nil
	}
	if err != nil {
		return Overrides{}, err
	}
	var overrides Overrides
	if err := json.Unmarshal(raw, &overrides); err != nil {
		return Overrides{}, err
	}
	return overrides, nil
}

func (s *Store) SaveOverrides(overrides Overrides) error {
	raw, err := json.Marshal(overrides)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.CreateTemp(s.root, ".overrides-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(raw)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(s.root, overridesFile))
}
