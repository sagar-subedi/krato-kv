package coursekit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Stage statuses surfaced to the dashboard.
const (
	StatusLocked    = "locked"    // a prior stage has not passed yet
	StatusAvailable = "available" // unlocked, not yet passed
	StatusPassed    = "passed"
	StatusFailed    = "failed" // attempted and failed (still the current stage)
)

// StageProgress is the persisted record for one stage.
type StageProgress struct {
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
	Output    string    `json:"output,omitempty"` // last test run's captured detail
}

// Progress is the whole progress file.
type Progress struct {
	Stages map[string]StageProgress `json:"stages"`
}

// progressPath returns <course>/.krato-course/progress.json.
func progressPath() (string, error) {
	dir, err := CourseDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ".krato-course", "progress.json"), nil
}

// LoadProgress reads the progress file, returning an empty (not error) Progress if absent.
func LoadProgress() (*Progress, error) {
	p := &Progress{Stages: map[string]StageProgress{}}
	path, err := progressPath()
	if err != nil {
		return p, err
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	_ = json.Unmarshal(b, p) // tolerate a partially-written file; default to empty
	if p.Stages == nil {
		p.Stages = map[string]StageProgress{}
	}
	return p, nil
}

// Save writes the progress file atomically.
func (p *Progress) Save() error {
	path, err := progressPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Record applies a test result for a stage and, on a pass, unlocks the next stage. It returns the
// next stage slug that became available (or "").
func (p *Progress) Record(m *Manifest, slug string, passed bool, output string) string {
	now := time.Now()
	if passed {
		p.Stages[slug] = StageProgress{Status: StatusPassed, UpdatedAt: now, Output: output}
		next := m.NextStage(slug)
		if next != "" {
			if cur, ok := p.Stages[next]; !ok || cur.Status == StatusLocked {
				p.Stages[next] = StageProgress{Status: StatusAvailable, UpdatedAt: now}
			}
		}
		return next
	}
	p.Stages[slug] = StageProgress{Status: StatusFailed, UpdatedAt: now, Output: output}
	return ""
}

// EffectiveStatus computes the status to display for a stage, deriving lock state from order:
// a stage is locked until every earlier stage has passed; the first non-passed stage is available.
func (p *Progress) EffectiveStatus(m *Manifest, slug string) string {
	if sp, ok := p.Stages[slug]; ok && (sp.Status == StatusPassed || sp.Status == StatusFailed) {
		return sp.Status
	}
	idx := m.StageIndex(slug)
	for i := 0; i < idx; i++ {
		prev := p.Stages[m.Stages[i].Slug]
		if prev.Status != StatusPassed {
			return StatusLocked
		}
	}
	return StatusAvailable
}

// CurrentStage returns the first stage that is not yet passed (the learner's current objective).
func (p *Progress) CurrentStage(m *Manifest) string {
	for _, s := range m.Stages {
		if p.Stages[s.Slug].Status != StatusPassed {
			return s.Slug
		}
	}
	return "" // all done
}
