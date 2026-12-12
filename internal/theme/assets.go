package theme

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "golang.org/x/image/webp"
)

const assetLimit = 5 << 20

var assetName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,95}\.(png|jpg|jpeg|webp)$`)
var assetHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

func validateAsset(name string, raw []byte) error {
	if len(raw) > assetLimit {
		return errors.New("image exceeds 5 MiB")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("invalid image: %w", err)
	}
	ext := filepath.Ext(name)
	if ext != "."+format && !(format == "jpeg" && ext == ".jpg") {
		return errors.New("image content does not match extension")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return errors.New("image dimensions must be between 1 and 4096 pixels")
	}
	_, _, err = image.Decode(bytes.NewReader(raw))
	return err
}

// The installed file name carries its digest so resolving a skin never reads image data.
func installedAssets(dir string) (map[string]string, error) {
	path := filepath.Join(dir, "assets")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("invalid assets directory")
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	assets := make(map[string]string, len(entries))
	for _, entry := range entries {
		digest, name, _ := strings.Cut(entry.Name(), ".")
		if !entry.Type().IsRegular() || !assetHash.MatchString(digest) || !assetName.MatchString(name) || assets[name] != "" {
			return nil, fmt.Errorf("invalid installed asset %q", entry.Name())
		}
		assets[name] = entry.Name()
	}
	return assets, nil
}

func (s *Store) Asset(key string) ([]byte, string, error) {
	id, file, _ := strings.Cut(key, ".")
	digest, name, _ := strings.Cut(file, ".")
	if !themeIDPattern.MatchString(id) || !assetHash.MatchString(digest) || !assetName.MatchString(name) {
		return nil, "", os.ErrNotExist
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, "", err
	}
	defer root.Close()
	path := filepath.Join(id, "assets", file)
	info, err := root.Lstat(path)
	if err != nil {
		return nil, "", err
	}
	if !info.Mode().IsRegular() || info.Size() > assetLimit {
		return nil, "", os.ErrNotExist
	}
	f, err := root.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, assetLimit+1))
	if err != nil {
		return nil, "", err
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		return nil, "", os.ErrNotExist
	}
	ext := filepath.Ext(name)[1:]
	if ext == "jpg" {
		ext = "jpeg"
	}
	return raw, "image/" + ext, nil
}
