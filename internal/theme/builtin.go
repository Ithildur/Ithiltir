package theme

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
)

const builtinRoot = "builtin"

//go:embed builtin/*/*
var builtinFS embed.FS

func builtinManifest(id string) (Manifest, error) {
	raw, err := builtinFS.ReadFile(path.Join(builtinRoot, id, "theme.json"))
	if err != nil {
		return Manifest{}, fmt.Errorf("read builtin manifest: %w", err)
	}
	return ParseManifest(raw)
}

func BuiltinCSS(id string) ([]byte, error) {
	tokens, err := builtinFS.ReadFile(path.Join(builtinRoot, id, "tokens.css"))
	if err != nil {
		return nil, fmt.Errorf("read builtin tokens: %w", err)
	}
	recipes, err := builtinFS.ReadFile(path.Join(builtinRoot, id, "recipes.css"))
	if err != nil {
		return nil, fmt.Errorf("read builtin recipes: %w", err)
	}
	styles, err := parseStyles(id, tokens, recipes, nil)
	if err != nil {
		return nil, err
	}
	return styles.render(), nil
}

func builtinPreview(id string) ([]byte, error) {
	raw, err := builtinFS.ReadFile(path.Join(builtinRoot, id, "preview.png"))
	if err != nil {
		return nil, fmt.Errorf("read builtin preview: %w", err)
	}
	return raw, nil
}

func ListBuiltin() ([]Listing, error) {
	entries, err := builtinFS.ReadDir(builtinRoot)
	if err != nil {
		return nil, fmt.Errorf("read builtin theme dir: %w", err)
	}
	items := make([]Listing, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifest, err := builtinManifest(entry.Name())
		if err != nil {
			return nil, err
		}
		if manifest.ID != DefaultID {
			items = append(items, Listing{Manifest: manifest, HasPreview: builtinFile(manifest.ID, "preview.png")})
		}
	}
	return items, nil
}

func builtinFile(id, name string) bool {
	info, err := fs.Stat(builtinFS, path.Join(builtinRoot, id, name))
	return err == nil && info.Mode().IsRegular()
}

func IsBuiltin(id string) bool {
	return builtinFile(id, "theme.json")
}
