package theme

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ActiveStore interface {
	GetActiveThemeID(context.Context) (string, error)
	SetActiveThemeID(context.Context, string) error
}

type ActiveState string

const (
	ActiveReady   ActiveState = "ready"
	ActiveMissing ActiveState = "missing"
	ActiveBroken  ActiveState = "broken"
)

type Active struct {
	ConfiguredID string
	ResolvedID   string
	State        ActiveState
	Err          error
	Manifest     Manifest
	CSS          []byte
}

func DefaultActive() Active {
	return Active{
		ConfiguredID: DefaultID,
		ResolvedID:   DefaultID,
		State:        ActiveReady,
		CSS:          []byte{},
	}
}

func ReadActiveID(ctx context.Context, st ActiveStore) (string, error) {
	if st == nil {
		return "", errors.New("theme store is unavailable")
	}

	rawID, err := st.GetActiveThemeID(ctx)
	if err != nil {
		return "", err
	}
	id, err := NormalizeActiveID(rawID)
	if err != nil {
		return DefaultID, nil
	}
	return id, nil
}

func SaveActiveID(ctx context.Context, st ActiveStore, id string) error {
	if st == nil {
		return errors.New("theme store is unavailable")
	}

	id, err := NormalizeActiveID(id)
	if err != nil {
		return err
	}
	if err := st.SetActiveThemeID(ctx, id); err != nil {
		return err
	}
	SetRuntimeActiveID(id)
	return nil
}

func ResolveActive(ctx context.Context, st ActiveStore, themes *Store) (Active, error) {
	if st == nil {
		return DefaultActive(), errors.New("theme store is unavailable")
	}
	rawID, err := st.GetActiveThemeID(ctx)
	if err != nil {
		return DefaultActive(), err
	}
	id, err := NormalizeActiveID(rawID)
	if err != nil {
		return brokenActive(strings.TrimSpace(rawID), fmt.Errorf("invalid active theme id: %w", err)), nil
	}
	return themes.LoadActive(id)
}

func (s *Store) LoadActive(id string) (Active, error) {
	id, err := NormalizeActiveID(id)
	if err != nil {
		return DefaultActive(), err
	}
	if IsDefault(id) {
		return DefaultActive(), nil
	}

	active := Active{
		ConfiguredID: id,
		ResolvedID:   id,
		State:        ActiveReady,
	}
	if IsBuiltin(id) {
		manifest, err := builtinManifest(id)
		if err != nil {
			return brokenActive(id, fmt.Errorf("load builtin theme manifest: %w", err)), nil
		}
		css, err := BuiltinCSS(id)
		if err != nil {
			return brokenActive(id, fmt.Errorf("load builtin theme css: %w", err)), nil
		}
		active.Manifest = manifest
		active.CSS = css
		return active, nil
	}

	if s == nil {
		return DefaultActive(), ErrThemeStorage
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	dir, err := s.themeDir(id)
	if err != nil {
		return DefaultActive(), err
	}
	ok, err := dirExists(dir)
	if err != nil {
		return DefaultActive(), err
	}
	if !ok {
		return missingActive(id), nil
	}
	manifest, err := loadCustomManifest(dir, id)
	if err != nil {
		return brokenActive(id, fmt.Errorf("load custom theme manifest: %w", err)), nil
	}
	styles, err := loadCustomCSS(dir, id)
	if err != nil {
		return brokenActive(id, fmt.Errorf("load custom theme css: %w", err)), nil
	}
	active.Manifest = manifest
	active.CSS = styles.render()
	return active, nil
}

func missingActive(id string) Active {
	active := DefaultActive()
	active.ConfiguredID = id
	active.State = ActiveMissing
	return active
}

func brokenActive(id string, err error) Active {
	active := DefaultActive()
	active.ConfiguredID = id
	active.State = ActiveBroken
	active.Err = err
	return active
}

func (s *Store) LoadPreview(id string) ([]byte, error) {
	id, err := NormalizeID(id)
	if err != nil {
		return nil, err
	}
	if IsDefault(id) {
		return nil, os.ErrNotExist
	}
	if IsBuiltin(id) {
		return builtinPreview(id)
	}
	if s == nil {
		return nil, ErrThemeStorage
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	dir, err := s.themeDir(id)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, "preview.png"))
}
