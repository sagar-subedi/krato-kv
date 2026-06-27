// Course tooling module (tester + progress dashboard). Intentionally dependency-free:
// it uses only the Go standard library so it runs with `go run .` without any module downloads.
// The learner's attempt is a *separate* module (see starter-templates/go); the tester builds and
// drives it as an external black box via your_program.sh.
module krato-course

go 1.25
