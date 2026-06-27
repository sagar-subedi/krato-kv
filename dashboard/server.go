// Command dashboard serves the Krato course progress UI: a React app that shows every stage's
// lock/pass/fail status, renders the current stage's instructions, runs its tests on demand, and
// auto-unlocks the next stage on a pass.
//
// The UI is a Vite/React app under web/. Build it once (npm install && npm run build) and this
// server serves the static bundle from web/dist; `make -C course dashboard` does both for you.
//
//	cd course/dashboard && go run .          # http://localhost:7777 (expects web/dist built)
//	DASHBOARD_PORT=8888 go run .
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"krato-course/internal/coursekit"
)

// runTimeout bounds a single tester invocation so the UI can never hang indefinitely on a stuck
// node or a slow compile.
const runTimeout = 3 * time.Minute

func main() {
	port := envOr("DASHBOARD_PORT", "7777")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/state", handleState)
	mux.HandleFunc("/api/stage/", handleStage) // /api/stage/{slug}
	mux.HandleFunc("/api/run/", handleRun)     // POST /api/run/{slug}
	mux.HandleFunc("/", handleStatic)          // React SPA (web/dist)

	addr := ":" + port
	log.Printf("Krato course dashboard → http://localhost:%s", port)
	log.Printf("testing attempt: %s", attemptDirOrDefault())
	if !distExists() {
		log.Printf("WARNING: web/dist not found — build the UI with `npm install && npm run build` "+
			"in %s (or run `make -C course dashboard`).", webDir())
	}
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// --- static SPA serving ----------------------------------------------------

func webDir() string {
	dir, _ := coursekit.CourseDir()
	return filepath.Join(dir, "dashboard", "web")
}
func distDir() string  { return filepath.Join(webDir(), "dist") }
func distExists() bool { _, err := os.Stat(filepath.Join(distDir(), "index.html")); return err == nil }

// handleStatic serves the built React bundle with SPA fallback: real files are served directly,
// any other path returns index.html so client-side routing works.
func handleStatic(w http.ResponseWriter, r *http.Request) {
	if !distExists() {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8">
<body style="font-family:sans-serif;background:#09090b;color:#fafafa;padding:40px">
<h2>Dashboard UI not built</h2>
<p>Build it once:</p>
<pre style="background:#18181b;padding:12px;border-radius:8px">cd %s
npm install && npm run build</pre>
<p>or just run <code>make -C course dashboard</code>, then reload.</p>`, webDir())
		return
	}
	clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	if clean == "." || clean == "" {
		http.ServeFile(w, r, filepath.Join(distDir(), "index.html"))
		return
	}
	target := filepath.Join(distDir(), clean)
	// Prevent path traversal escaping dist.
	if !strings.HasPrefix(target, distDir()) {
		http.NotFound(w, r)
		return
	}
	if fi, err := os.Stat(target); err == nil && !fi.IsDir() {
		http.ServeFile(w, r, target)
		return
	}
	http.ServeFile(w, r, filepath.Join(distDir(), "index.html"))
}

// --- JSON API --------------------------------------------------------------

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

	stages := make([]stageView, 0, len(m.Stages))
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

	ctx, cancel := context.WithTimeout(r.Context(), runTimeout)
	defer cancel()

	// Shell out to the tester; it writes progress.json and prints the JSON Result on stdout.
	cmd := exec.CommandContext(ctx, "go", "run", ".", "--stage", slug, "--json")
	cmd.Dir = filepath.Join(dir, "tester")
	cmd.Env = append(os.Environ(), "KRATO_ATTEMPT="+attemptDirOrDefault())
	out, runErr := cmd.Output()

	if ctx.Err() == context.DeadlineExceeded {
		writeJSON(w, coursekit.Result{Stage: slug, Passed: false,
			Assertions: []coursekit.Assertion{{Name: "timeout", Passed: false,
				Detail: fmt.Sprintf("tester exceeded %s and was aborted", runTimeout)}}})
		return
	}

	// The tester exits non-zero on a failing stage; that's expected — parse stdout anyway.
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
