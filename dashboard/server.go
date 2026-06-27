// Command dashboard serves the Krato course progress UI: a local web app that shows every stage's
// lock/pass/fail status, renders the current stage's instructions, runs its tests on demand, and
// auto-unlocks the next stage on a pass. It is stdlib-only and embeds its single-page UI, so it
// runs with just `go run .` — no Node build step.
//
//	cd course/dashboard && go run .          # http://localhost:7777
//	DASHBOARD_PORT=8888 go run .
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"krato-course/internal/coursekit"
)

//go:embed web/index.html
var indexHTML []byte

func main() {
	port := envOr("DASHBOARD_PORT", "7777")

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/state", handleState)
	mux.HandleFunc("/api/stage/", handleStage) // /api/stage/{slug}
	mux.HandleFunc("/api/run/", handleRun)     // POST /api/run/{slug}

	addr := ":" + port
	log.Printf("Krato course dashboard → http://localhost:%s", port)
	log.Printf("testing attempt: %s", attemptDirOrDefault())
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

// stageView is one row in the dashboard's stage list.
type stageView struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Extension  string `json:"extension"`
	ExtName    string `json:"ext_name"`
	Difficulty string `json:"difficulty"`
	Status     string `json:"status"`
}

func handleState(w http.ResponseWriter, r *http.Request) {
	m, err := coursekit.LoadManifest()
	if err != nil {
		httpErr(w, err)
		return
	}
	prog, _ := coursekit.LoadProgress()

	var stages []stageView
	passed := 0
	for _, s := range m.Stages {
		st := prog.EffectiveStatus(m, s.Slug)
		if st == coursekit.StatusPassed {
			passed++
		}
		stages = append(stages, stageView{
			Slug: s.Slug, Name: s.Name, Extension: s.Extension,
			ExtName: m.ExtensionName(s.Extension), Difficulty: s.Difficulty, Status: st,
		})
	}
	writeJSON(w, map[string]any{
		"course":  m.Name,
		"stages":  stages,
		"total":   len(m.Stages),
		"passed":  passed,
		"current": prog.CurrentStage(m),
		"attempt": attemptDirOrDefault(),
	})
}

func handleStage(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/api/stage/")
	m, err := coursekit.LoadManifest()
	if err != nil || m.StageIndex(slug) < 0 {
		http.Error(w, "unknown stage", http.StatusNotFound)
		return
	}
	dir, _ := coursekit.CourseDir()
	desc, _ := os.ReadFile(filepath.Join(dir, "stages", slug, "description.md"))
	tests, _ := os.ReadFile(filepath.Join(dir, "stages", slug, "tests.md"))
	prog, _ := coursekit.LoadProgress()
	sp := prog.Stages[slug]

	writeJSON(w, map[string]any{
		"slug":        slug,
		"status":      prog.EffectiveStatus(m, slug),
		"description": string(desc),
		"tests":       string(tests),
		"last_output": sp.Output,
		"updated_at":  sp.UpdatedAt,
	})
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	slug := strings.TrimPrefix(r.URL.Path, "/api/run/")
	dir, err := coursekit.CourseDir()
	if err != nil {
		httpErr(w, err)
		return
	}

	// Shell out to the tester; it writes progress.json and prints the JSON Result on stdout.
	cmd := exec.Command("go", "run", ".", "--stage", slug, "--json")
	cmd.Dir = filepath.Join(dir, "tester")
	cmd.Env = append(os.Environ(), "KRATO_ATTEMPT="+attemptDirOrDefault())
	out, runErr := cmd.Output()

	// The tester exits non-zero on a failing stage; that's expected, parse stdout anyway.
	var res coursekit.Result
	if jsonErr := json.Unmarshal(out, &res); jsonErr != nil {
		stderr := ""
		if ee, ok := runErr.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}
		httpErr(w, fmt.Errorf("tester did not return JSON (%v): %s", runErr, stderr))
		return
	}
	writeJSON(w, res)
}

// --- helpers ---------------------------------------------------------------

func attemptDirOrDefault() string {
	d, err := coursekit.AttemptDir()
	if err != nil {
		return "(unknown)"
	}
	return d
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
