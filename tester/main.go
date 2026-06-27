// Command tester is the Krato course test runner. It builds and drives a learner's node(s) as a
// black box (over HTTP) and reports a structured pass/fail result per stage.
//
// Usage:
//
//	go run . --stage b1-boot-server          # run one stage (writes progress.json)
//	go run . --stage b1-boot-server --json    # emit machine-readable JSON to stdout
//	go run . --all                            # run every IMPLEMENTED stage tester
//	go run . --lint-definition ../course-definition.yaml
//
// The attempt under test is $KRATO_ATTEMPT (defaults to the repo root, the golden solution).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"krato-course/internal/coursekit"
)

func main() {
	var (
		stage    = flag.String("stage", "", "stage slug to test")
		jsonOut  = flag.Bool("json", true, "emit JSON result to stdout")
		all      = flag.Bool("all", false, "run every implemented stage tester (verification)")
		lintDef  = flag.String("lint-definition", "", "validate manifest/definition consistency and exit")
		noRecord = flag.Bool("no-record", false, "do not write progress.json")
	)
	flag.Parse()

	if *lintDef != "" {
		if err := lintDefinition(*lintDef); err != nil {
			fmt.Fprintln(os.Stderr, "lint failed:", err)
			os.Exit(1)
		}
		fmt.Println("manifest OK")
		return
	}

	m, err := coursekit.LoadManifest()
	if err != nil {
		fatal(err)
	}
	attempt, err := coursekit.AttemptDir()
	if err != nil {
		fatal(err)
	}

	if *all {
		runAll(m, attempt)
		return
	}

	if *stage == "" {
		fmt.Fprintln(os.Stderr, "usage: tester --stage <slug> | --all | --lint-definition <file>")
		os.Exit(2)
	}
	if m.StageIndex(*stage) < 0 {
		fatal(fmt.Errorf("unknown stage %q", *stage))
	}

	res := runStage(*stage, attempt)

	if !*noRecord && !res.Skipped {
		if prog, err := coursekit.LoadProgress(); err == nil {
			next := prog.Record(m, *stage, res.Passed, summarize(res))
			_ = prog.Save()
			if res.Passed && next != "" {
				res.Logs += fmt.Sprintf("\n\n✓ Unlocked next stage: %s", next)
			}
		}
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	} else {
		printHuman(res)
	}
	if !res.Passed && !res.Skipped {
		os.Exit(1)
	}
}

// runStage dispatches to an implemented tester, or returns a skipped result pointing at the spec.
func runStage(slug, attempt string) coursekit.Result {
	if fn, ok := registry[slug]; ok {
		return fn(attempt)
	}
	return coursekit.SkippedResult(slug, fmt.Sprintf(
		"No automated tester implemented for %q yet. Its machine-checkable contract is fully "+
			"specified in course/stages/%s/tests.md — implement it by adding a case to "+
			"course/tester/cases_*.go following the existing examples.", slug, slug))
}

func runAll(m *coursekit.Manifest, attempt string) {
	pass, fail, skip := 0, 0, 0
	for _, s := range m.Stages {
		res := runStage(s.Slug, attempt)
		switch {
		case res.Skipped:
			skip++
			fmt.Printf("• %-26s SKIP (no tester yet)\n", s.Slug)
		case res.Passed:
			pass++
			fmt.Printf("✓ %-26s PASS\n", s.Slug)
		default:
			fail++
			fmt.Printf("✗ %-26s FAIL\n", s.Slug)
			for _, a := range res.Assertions {
				if !a.Passed {
					fmt.Printf("    - %s: %s\n", a.Name, a.Detail)
				}
			}
		}
	}
	fmt.Printf("\n%d passed, %d failed, %d not-yet-implemented\n", pass, fail, skip)
	if fail > 0 {
		os.Exit(1)
	}
}

func summarize(r coursekit.Result) string {
	out := ""
	for _, a := range r.Assertions {
		mark := "✓"
		if !a.Passed {
			mark = "✗"
		}
		out += fmt.Sprintf("%s %s\n", mark, a.Name)
		if !a.Passed && a.Detail != "" {
			out += "    " + a.Detail + "\n"
		}
	}
	if r.Logs != "" {
		out += "\n" + r.Logs
	}
	return out
}

func printHuman(r coursekit.Result) {
	if r.Skipped {
		fmt.Printf("SKIP %s\n%s\n", r.Stage, r.Logs)
		return
	}
	status := "PASS"
	if !r.Passed {
		status = "FAIL"
	}
	fmt.Printf("[%s] %s\n", status, r.Stage)
	for _, a := range r.Assertions {
		mark := "✓"
		if !a.Passed {
			mark = "✗"
		}
		fmt.Printf("  %s %s\n", mark, a.Name)
		if !a.Passed && a.Detail != "" {
			fmt.Printf("      %s\n", a.Detail)
		}
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
