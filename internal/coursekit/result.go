package coursekit

import (
	"fmt"
	"strings"
)

// Assertion is one checked property within a stage tester.
type Assertion struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail,omitempty"`
}

// Result is the structured output of running one stage's tester. It is the contract consumed by
// both the CLI (`--json`) and the dashboard's run endpoint.
type Result struct {
	Stage      string      `json:"stage"`
	Passed     bool        `json:"passed"`
	Skipped    bool        `json:"skipped,omitempty"`
	Assertions []Assertion `json:"assertions"`
	Logs       string      `json:"logs,omitempty"`
}

// T accumulates assertions for a stage tester, in the spirit of testing.T but serializable.
type T struct {
	stage      string
	assertions []Assertion
	logs       []string
}

func NewT(stage string) *T { return &T{stage: stage} }

// Check records an assertion. Returns ok so callers can short-circuit dependent checks.
func (t *T) Check(name string, ok bool, detailFmt string, args ...any) bool {
	a := Assertion{Name: name, Passed: ok}
	if !ok {
		a.Detail = fmt.Sprintf(detailFmt, args...)
	}
	t.assertions = append(t.assertions, a)
	return ok
}

// Logf appends a free-text line to the result's debug logs.
func (t *T) Logf(format string, args ...any) {
	t.logs = append(t.logs, fmt.Sprintf(format, args...))
}

// AttachNodeLogs appends a node's captured output to the result logs for debugging.
func (t *T) AttachNodeLogs(name string, logs string) {
	if strings.TrimSpace(logs) == "" {
		return
	}
	t.logs = append(t.logs, fmt.Sprintf("--- %s logs ---\n%s", name, logs))
}

// Result finalizes the accumulated assertions.
func (t *T) Result() Result {
	passed := len(t.assertions) > 0
	for _, a := range t.assertions {
		if !a.Passed {
			passed = false
		}
	}
	return Result{
		Stage:      t.stage,
		Passed:     passed,
		Assertions: t.assertions,
		Logs:       strings.Join(t.logs, "\n"),
	}
}

// SkippedResult builds a result that is neither pass nor fail.
func SkippedResult(stage, reason string) Result {
	return Result{Stage: stage, Skipped: true, Logs: reason,
		Assertions: []Assertion{{Name: "skipped", Passed: false, Detail: reason}}}
}
