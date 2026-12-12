package theme

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	ArchiveMaxBytes   int64 = 20 << 20
	ExtractedMaxBytes int64 = 50 << 20

	zipEntryLimit       int64 = 20 << 20
	maxZipEntries             = 32
	maxPreviewDimension       = 4096
	maxReadmeBytes            = 256 << 10
)

var allowedFiles = []string{
	"theme.json",
	"tokens.css",
	"recipes.css",
	"preview.png",
	"README.md",
}

type Installed struct {
	Manifest       Manifest
	HasPreview     bool
	CleanupWarning error
}

var (
	ErrInvalidPackage = errors.New("invalid theme package")
	ErrThemeStorage   = errors.New("theme storage unavailable")
)

type InstallError struct {
	kind error
	err  error
}

func (e *InstallError) Error() string        { return e.err.Error() }
func (e *InstallError) Unwrap() error        { return e.err }
func (e *InstallError) Is(target error) bool { return target == e.kind }

func (s *Store) InstallZip(archive []byte) (Installed, error) {
	root, err := s.rootDir()
	if err != nil {
		return Installed{}, &InstallError{ErrThemeStorage, err}
	}
	files, err := readZip(archive)
	if err != nil {
		return Installed{}, &InstallError{ErrInvalidPackage, err}
	}

	manifest, assets, err := validatePackage(files)
	if err != nil {
		return Installed{}, &InstallError{ErrInvalidPackage, err}
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Join(root, manifest.ID)
	tmpDir, err := os.MkdirTemp(root, manifest.ID+".tmp-*")
	if err != nil {
		return Installed{}, &InstallError{ErrThemeStorage, fmt.Errorf("create theme temp dir: %w", err)}
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	if len(assets) > 0 {
		if err := os.Mkdir(filepath.Join(tmpDir, "assets"), 0755); err != nil {
			return Installed{}, &InstallError{ErrThemeStorage, err}
		}
	}
	for name, raw := range files {
		if base, ok := strings.CutPrefix(name, "assets/"); ok {
			name = "assets/" + assets[base]
		}
		if err := os.WriteFile(filepath.Join(tmpDir, name), raw, 0o644); err != nil {
			return Installed{}, &InstallError{ErrThemeStorage, fmt.Errorf("write %s: %w", name, err)}
		}
	}

	cleanupWarning, err := replaceThemeDir(root, manifest.ID, tmpDir, dir)
	if err != nil {
		return Installed{}, &InstallError{ErrThemeStorage, fmt.Errorf("install theme: %w", err)}
	}
	cleanup = false

	return Installed{
		Manifest:       manifest,
		HasPreview:     len(files["preview.png"]) > 0,
		CleanupWarning: cleanupWarning,
	}, nil
}

func validatePackage(files map[string][]byte) (Manifest, map[string]string, error) {
	if len(files["theme.json"]) == 0 {
		return Manifest{}, nil, errors.New("theme.json is required")
	}
	m, err := ParseManifest(files["theme.json"])
	if err != nil {
		return Manifest{}, nil, err
	}
	if IsReservedID(m.ID) {
		return Manifest{}, nil, fmt.Errorf("%s is a reserved theme id", m.ID)
	}
	if len(files["tokens.css"]) == 0 {
		return Manifest{}, nil, errors.New("tokens.css is required")
	}
	assets := make(map[string]string)
	for name, raw := range files {
		if base, ok := strings.CutPrefix(name, "assets/"); ok {
			if err := validateAsset(base, raw); err != nil {
				return Manifest{}, nil, fmt.Errorf("%s: %w", name, err)
			}
			assets[base] = fmt.Sprintf("%x.%s", sha256.Sum256(raw), base)
		}
	}
	if _, err := parseStyles(m.ID, files["tokens.css"], files["recipes.css"], assets); err != nil {
		return Manifest{}, nil, err
	}
	if preview, ok := files["preview.png"]; ok {
		if err := validatePreview(preview); err != nil {
			return Manifest{}, nil, err
		}
	}
	if readme, ok := files["README.md"]; ok {
		if err := validateReadme(readme); err != nil {
			return Manifest{}, nil, err
		}
	}
	return m, assets, nil
}

func replaceThemeDir(root, id, nextDir, targetDir string) (cleanupWarning, err error) {
	info, err := os.Stat(targetDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, os.Rename(nextDir, targetDir)
		}
		return nil, fmt.Errorf("stat current theme: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("current theme path is not a directory: %s", targetDir)
	}

	backupDir, err := reserveBackupDir(root, id)
	if err != nil {
		return nil, err
	}
	if err := os.Rename(targetDir, backupDir); err != nil {
		return nil, fmt.Errorf("backup current theme: %w", err)
	}

	if err := os.Rename(nextDir, targetDir); err != nil {
		_ = os.RemoveAll(targetDir)
		if rollbackErr := os.Rename(backupDir, targetDir); rollbackErr != nil {
			return nil, errors.Join(
				fmt.Errorf("install new theme: %w", err),
				fmt.Errorf("restore previous theme: %w", rollbackErr),
			)
		}
		return nil, err
	}

	if err := os.RemoveAll(backupDir); err != nil {
		return fmt.Errorf("remove previous theme backup %q: %w", backupDir, err), nil
	}
	return nil, nil
}

func reserveBackupDir(root, id string) (string, error) {
	backupDir, err := os.MkdirTemp(root, id+".bak-*")
	if err != nil {
		return "", fmt.Errorf("create theme backup dir: %w", err)
	}
	if err := os.Remove(backupDir); err != nil {
		return "", fmt.Errorf("reserve theme backup dir: %w", err)
	}
	return backupDir, nil
}

func readZip(archive []byte) (map[string][]byte, error) {
	if int64(len(archive)) > ArchiveMaxBytes {
		return nil, errors.New("theme package exceeds archive size limit")
	}
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("read theme archive: %w", err)
	}
	if len(reader.File) > maxZipEntries {
		return nil, fmt.Errorf("theme package contains too many entries")
	}

	files := make(map[string][]byte, len(reader.File))
	var totalRead int64
	for _, file := range reader.File {
		name := file.Name
		if name == "assets/" && file.Mode().IsDir() {
			continue
		}
		if !file.Mode().IsRegular() {
			return nil, fmt.Errorf("unsupported entry in theme package: %s", name)
		}
		if !slices.Contains(allowedFiles, name) {
			base, ok := strings.CutPrefix(name, "assets/")
			if !ok || !assetName.MatchString(base) {
				return nil, fmt.Errorf("unsupported file in theme package: %s", name)
			}
			if file.UncompressedSize64 > assetLimit {
				return nil, fmt.Errorf("image exceeds 5 MiB: %s", name)
			}
		}
		if _, exists := files[name]; exists {
			return nil, fmt.Errorf("duplicate file in theme package: %s", name)
		}
		if file.UncompressedSize64 > uint64(zipEntryLimit) {
			return nil, fmt.Errorf("file too large in theme package: %s", file.Name)
		}
		if file.UncompressedSize64 > 0 && totalRead+int64(file.UncompressedSize64) > ExtractedMaxBytes {
			return nil, errors.New("theme package exceeds extracted size limit")
		}

		rc, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("open archived file %s: %w", file.Name, err)
		}
		readLimit := zipEntryLimit
		left := ExtractedMaxBytes - totalRead
		if left < readLimit {
			readLimit = left
		}
		if readLimit <= 0 {
			_ = rc.Close()
			return nil, errors.New("theme package exceeds extracted size limit")
		}
		raw, readErr := io.ReadAll(io.LimitReader(rc, readLimit+1))
		closeErr := rc.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read archived file %s: %w", file.Name, readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close archived file %s: %w", file.Name, closeErr)
		}
		if int64(len(raw)) > readLimit {
			if readLimit < zipEntryLimit {
				return nil, errors.New("theme package exceeds extracted size limit")
			}
			return nil, fmt.Errorf("file too large in theme package: %s", file.Name)
		}

		totalRead += int64(len(raw))
		files[name] = raw
	}
	return files, nil
}

func validatePreview(raw []byte) error {
	if len(raw) == 0 {
		return errors.New("preview.png is empty")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("decode preview.png: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPreviewDimension || cfg.Height > maxPreviewDimension {
		return fmt.Errorf("preview.png dimensions must be between 1 and %d pixels", maxPreviewDimension)
	}
	if _, err := png.Decode(bytes.NewReader(raw)); err != nil {
		return fmt.Errorf("decode complete preview.png: %w", err)
	}
	return nil
}

func validateReadme(raw []byte) error {
	if len(raw) > maxReadmeBytes {
		return fmt.Errorf("README.md exceeds 256 KiB")
	}
	if !utf8.Valid(raw) {
		return errors.New("README.md must be valid UTF-8")
	}
	return nil
}
