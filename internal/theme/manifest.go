package theme

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const DefaultID = "default"

const maxManifestBytes = 64 << 10

const PackageFormat = 2

var themeIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type Manifest struct {
	FormatVersion int     `json:"format_version"`
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Version       string  `json:"version"`
	Author        string  `json:"author"`
	Description   string  `json:"description"`
	Layout        *Layout `json:"layout"`
}

type Layout struct {
	Admin     AdminLayout     `json:"admin"`
	Dashboard DashboardLayout `json:"dashboard"`
}

type AdminLayout struct {
	Navigation string `json:"navigation"`
	Frame      string `json:"frame"`
}

type DashboardLayout struct {
	Summary    string     `json:"summary"`
	Density    string     `json:"density"`
	Navigation string     `json:"navigation"`
	Width      string     `json:"width"`
	Regions    []string   `json:"regions"`
	Nodes      NodeLayout `json:"nodes"`
}

type NodeLayout struct {
	View    string   `json:"view"`
	Details string   `json:"details"`
	Metrics string   `json:"metrics"`
	Regions []string `json:"regions"`
}

func IsDefault(id string) bool {
	return strings.TrimSpace(id) == DefaultID
}

func IsReservedID(id string) bool {
	return IsDefault(id) || IsBuiltin(id)
}

func ParseManifest(raw []byte) (Manifest, error) {
	if len(raw) == 0 || len(raw) > maxManifestBytes || !utf8.Valid(raw) {
		return Manifest{}, errors.New("theme manifest must be valid UTF-8 up to 64 KiB")
	}
	var m Manifest
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("decode theme manifest: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return Manifest{}, errors.New("theme manifest must contain one JSON object")
	}
	if m.FormatVersion != PackageFormat {
		return Manifest{}, fmt.Errorf("theme.json requires format_version %d", PackageFormat)
	}
	if m.Layout == nil {
		return Manifest{}, errors.New("theme.json requires layout")
	}
	m.ID = strings.TrimSpace(m.ID)
	m.Name = strings.TrimSpace(m.Name)
	m.Version = strings.TrimSpace(m.Version)
	m.Author = strings.TrimSpace(m.Author)
	m.Description = strings.TrimSpace(m.Description)
	m.Layout.normalize()

	if err := ValidateID(m.ID); err != nil {
		return Manifest{}, err
	}
	if m.Name == "" {
		return Manifest{}, errors.New("theme name is required")
	}
	if m.Version == "" {
		return Manifest{}, errors.New("theme version is required")
	}
	for _, field := range []struct {
		name  string
		value string
		limit int
	}{
		{"name", m.Name, 128},
		{"version", m.Version, 64},
		{"author", m.Author, 128},
		{"description", m.Description, 2000},
	} {
		if err := validateManifestText(field.name, field.value, field.limit); err != nil {
			return Manifest{}, err
		}
	}
	if err := m.Layout.validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func validateManifestText(name, value string, limit int) error {
	if utf8.RuneCountInString(value) > limit {
		return fmt.Errorf("theme %s exceeds %d characters", name, limit)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("theme %s contains control characters", name)
		}
	}
	return nil
}

func ValidateID(id string) error {
	id = strings.TrimSpace(id)
	if !themeIDPattern.MatchString(id) {
		return errors.New("theme id must match [a-z0-9][a-z0-9_-]{0,63}")
	}
	return nil
}

func NormalizeID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if err := ValidateID(id); err != nil {
		return "", err
	}
	return id, nil
}

func NormalizeActiveID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return DefaultID, nil
	}
	if err := ValidateID(id); err != nil {
		return "", err
	}
	return id, nil
}

func DefaultLayout() *Layout {
	var l Layout
	l.normalize()
	return &l
}

func (l *Layout) normalize() {
	l.Admin.Navigation = strings.TrimSpace(cmp.Or(l.Admin.Navigation, "sidebar"))
	l.Admin.Frame = strings.TrimSpace(cmp.Or(l.Admin.Frame, "layered"))
	s := &l.Dashboard
	s.Summary = strings.TrimSpace(cmp.Or(s.Summary, "cards"))
	s.Density = strings.TrimSpace(cmp.Or(s.Density, "comfortable"))
	s.Navigation = cmp.Or(s.Navigation, "topbar")
	s.Width = cmp.Or(s.Width, "contained")
	if s.Regions == nil {
		s.Regions = []string{"summary", "nodes"}
	}
	n := &s.Nodes
	n.View = cmp.Or(n.View, "grid")
	if n.View == "grid" {
		n.Details = cmp.Or(n.Details, "flip")
		n.Metrics = cmp.Or(n.Metrics, "ring")
	} else {
		n.Details = cmp.Or(n.Details, "expand")
		n.Metrics = cmp.Or(n.Metrics, "bar")
	}
	if n.Regions == nil {
		n.Regions = []string{"identity", "metrics", "network", "load", "uptime", "actions"}
	}
}

func (l *Layout) validate() error {
	s := &l.Dashboard
	for _, field := range []struct {
		name, value string
		choices     []string
	}{
		{"admin.navigation", l.Admin.Navigation, []string{"sidebar", "topbar"}},
		{"admin.frame", l.Admin.Frame, []string{"layered", "flat"}},
		{"dashboard.summary", s.Summary, []string{"cards", "strip", "hidden"}},
		{"dashboard.density", s.Density, []string{"comfortable", "compact"}},
		{"dashboard.navigation", s.Navigation, []string{"topbar", "floating", "sidebar"}},
		{"dashboard.width", s.Width, []string{"contained", "fluid"}},
		{"dashboard.nodes.view", s.Nodes.View, []string{"grid", "list", "table"}},
		{"dashboard.nodes.details", s.Nodes.Details, []string{"flip", "expand", "drawer", "modal", "page"}},
		{"dashboard.nodes.metrics", s.Nodes.Metrics, []string{"ring", "bar", "number", "trend"}},
	} {
		if !slices.Contains(field.choices, field.value) {
			return fmt.Errorf("layout.%s must be one of %v", field.name, field.choices)
		}
	}
	if s.Nodes.Details == "flip" && s.Nodes.View != "grid" {
		return errors.New("layout.dashboard.nodes.details flip requires grid view")
	}
	if err := validateRegions("layout.dashboard", s.Regions, "nodes", "summary", "group-filter"); err != nil {
		return err
	}
	return validateRegions("layout.dashboard.nodes", s.Nodes.Regions, "identity", "metrics", "network", "load", "uptime", "actions")
}

func validateRegions(path string, regions []string, required string, optional ...string) error {
	for i, region := range regions {
		if region != required && !slices.Contains(optional, region) {
			return fmt.Errorf("unknown %s region %q", path, region)
		}
		if slices.Contains(regions[:i], region) {
			return fmt.Errorf("duplicate %s region %q", path, region)
		}
	}
	if !slices.Contains(regions, required) {
		return fmt.Errorf("%s.regions requires %q", path, required)
	}
	return nil
}
