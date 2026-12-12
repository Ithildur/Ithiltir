package theme

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var packZipFixedTime = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

// PackDir validates a theme source directory and produces a zip archive that can be uploaded.
func PackDir(sourceDir string) (Manifest, []byte, error) {
	sourceDir = strings.TrimSpace(sourceDir)
	if sourceDir == "" {
		return Manifest{}, nil, errors.New("theme source dir is required")
	}

	info, err := os.Stat(sourceDir)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("stat theme source dir: %w", err)
	}
	if !info.IsDir() {
		return Manifest{}, nil, fmt.Errorf("theme source path is not a directory: %s", sourceDir)
	}

	names := slices.Clone(allowedFiles)
	dir := filepath.Join(sourceDir, "assets")
	if info, err := os.Lstat(dir); err == nil {
		if !info.IsDir() {
			return Manifest{}, nil, errors.New("assets must be a directory")
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return Manifest{}, nil, err
		}
		for _, entry := range entries {
			if !assetName.MatchString(entry.Name()) {
				return Manifest{}, nil, fmt.Errorf("unsupported asset %q", entry.Name())
			}
			names = append(names, "assets/"+entry.Name())
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Manifest{}, nil, err
	}
	files := make(map[string][]byte)
	remaining := ExtractedMaxBytes
	for _, name := range names {
		path := filepath.Join(sourceDir, name)
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return Manifest{}, nil, err
		}
		if !info.Mode().IsRegular() {
			return Manifest{}, nil, fmt.Errorf("%s must be a regular file", name)
		}
		if len(files) >= maxZipEntries {
			return Manifest{}, nil, errors.New("theme package contains too many entries")
		}
		limit := min(remaining, zipEntryLimit)
		if strings.HasPrefix(name, "assets/") {
			limit = min(limit, assetLimit)
		}
		f, err := os.Open(path)
		if err != nil {
			return Manifest{}, nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(f, limit+1))
		f.Close()
		if err != nil {
			return Manifest{}, nil, err
		}
		if int64(len(raw)) > limit {
			return Manifest{}, nil, fmt.Errorf("theme size limit exceeded at %s", name)
		}
		remaining -= int64(len(raw))
		files[name] = raw
	}
	manifest, _, err := validatePackage(files)
	if err != nil {
		return Manifest{}, nil, err
	}
	archive, err := buildThemeArchive(files)
	if err != nil {
		return Manifest{}, nil, err
	}
	return manifest, archive, nil
}

func buildThemeArchive(files map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		raw := files[name]
		header := &zip.FileHeader{
			Name:     name,
			Method:   zip.Deflate,
			Modified: packZipFixedTime,
		}
		header.SetMode(0o644)

		w, err := zw.CreateHeader(header)
		if err != nil {
			return nil, fmt.Errorf("create zip entry %s: %w", name, err)
		}
		if _, err := w.Write(raw); err != nil {
			return nil, fmt.Errorf("write zip entry %s: %w", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("close zip writer: %w", err)
	}
	if int64(buf.Len()) > ArchiveMaxBytes {
		return nil, errors.New("theme package exceeds archive size limit")
	}
	return buf.Bytes(), nil
}
