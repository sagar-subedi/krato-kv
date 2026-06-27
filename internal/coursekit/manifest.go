// Package coursekit holds the shared logic used by both the tester and the progress dashboard:
// loading the course manifest, reading/writing learner progress, and the test harness that boots
// and drives a learner's node over HTTP.
package coursekit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Stage is one unit of the course.
type Stage struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Extension  string `json:"extension"` // "" for base-track stages
	Difficulty string `json:"difficulty"`
}

// Extension groups advanced stages.
type Extension struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// Manifest is the parsed manifest.json.
type Manifest struct {
	Slug       string      `json:"slug"`
	Name       string      `json:"name"`
	Stages     []Stage     `json:"stages"`
	Extensions []Extension `json:"extensions"`
}

// CourseDir returns the absolute path to the course/ directory containing this tooling.
// It walks up from the current working directory looking for manifest.json.
func CourseDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := wd; ; {
		if _, err := os.Stat(filepath.Join(dir, "manifest.json")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("manifest.json not found walking up from %s", wd)
		}
		dir = parent
	}
}

// LoadManifest reads manifest.json from the course directory.
func LoadManifest() (*Manifest, error) {
	dir, err := CourseDir()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("manifest.json is not valid JSON: %w", err)
	}
	return &m, nil
}

// StageIndex returns the position of slug in the ordered stage list, or -1.
func (m *Manifest) StageIndex(slug string) int {
	for i, s := range m.Stages {
		if s.Slug == slug {
			return i
		}
	}
	return -1
}

// NextStage returns the slug after the given one, or "" if it is the last.
func (m *Manifest) NextStage(slug string) string {
	i := m.StageIndex(slug)
	if i < 0 || i+1 >= len(m.Stages) {
		return ""
	}
	return m.Stages[i+1].Slug
}

// ExtensionName resolves an extension slug to its display name.
func (m *Manifest) ExtensionName(slug string) string {
	for _, e := range m.Extensions {
		if e.Slug == slug {
			return e.Name
		}
	}
	return slug
}
