package main

import (
	"fmt"
	"os"
	"path/filepath"

	"krato-course/internal/coursekit"
)

// lintDefinition validates the manifest and the on-disk stage tree:
//   - manifest.json parses and has unique stage slugs,
//   - every stage has stages/<slug>/description.md and tests.md,
//   - every extension referenced by a stage exists in the extensions list,
//   - the human-facing course-definition.yaml exists.
func lintDefinition(yamlPath string) error {
	m, err := coursekit.LoadManifest()
	if err != nil {
		return err
	}
	dir, err := coursekit.CourseDir()
	if err != nil {
		return err
	}

	if _, err := os.Stat(yamlPath); err != nil {
		return fmt.Errorf("course-definition.yaml not found at %s", yamlPath)
	}

	extSet := map[string]bool{"": true}
	for _, e := range m.Extensions {
		extSet[e.Slug] = true
	}

	seen := map[string]bool{}
	for _, s := range m.Stages {
		if seen[s.Slug] {
			return fmt.Errorf("duplicate stage slug %q", s.Slug)
		}
		seen[s.Slug] = true

		if !extSet[s.Extension] {
			return fmt.Errorf("stage %q references unknown extension %q", s.Slug, s.Extension)
		}
		for _, f := range []string{"description.md", "tests.md"} {
			p := filepath.Join(dir, "stages", s.Slug, f)
			if _, err := os.Stat(p); err != nil {
				return fmt.Errorf("stage %q missing %s", s.Slug, f)
			}
		}
	}

	// Warn (not fail) about stage dirs with no manifest entry.
	entries, _ := os.ReadDir(filepath.Join(dir, "stages"))
	for _, e := range entries {
		if e.IsDir() && !seen[e.Name()] {
			fmt.Fprintf(os.Stderr, "warning: stages/%s has no manifest entry\n", e.Name())
		}
	}

	fmt.Printf("%d stages, %d extensions validated\n", len(m.Stages), len(m.Extensions))
	return nil
}
