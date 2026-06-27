package coursekit

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// AttemptDir returns the learner's working copy. Defaults to the repo root (the finished "golden"
// solution) so the test specs can be validated, overridable via KRATO_ATTEMPT.
func AttemptDir() (string, error) {
	if v := os.Getenv("KRATO_ATTEMPT"); v != "" {
		return filepath.Abs(v)
	}
	dir, err := CourseDir()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Dir(dir)) // parent of course/ == repo root
}

// FreePort asks the OS for an unused TCP port. There is a small TOCTOU window between closing the
// listener and the node binding it; acceptable for local testing.
func FreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// Node is a running learner node process under test.
type Node struct {
	ID         string
	HTTPPort   int
	GRPCPort   int
	GossipPort int

	cmd    *exec.Cmd
	out    *syncBuf
	cancel context.CancelFunc
}

type syncBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}
func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

// NodeOpts configures a node launch.
type NodeOpts struct {
	ID         string
	HTTPPort   int
	GRPCPort   int
	GossipPort int
	Seeds      []string          // gossip seed addresses (host:port)
	DataDir    string            // for --db / --wal; a temp dir if empty
	ExtraArgs  []string          // stage-specific flags
	ExtraEnv   map[string]string // stage-specific env (merged over os.Environ)
}

// StartNode builds and launches the attempt via your_program.sh with the given options.
func StartNode(attemptDir string, o NodeOpts) (*Node, error) {
	if o.DataDir == "" {
		d, err := os.MkdirTemp("", "krato-"+o.ID+"-")
		if err != nil {
			return nil, err
		}
		o.DataDir = d
	}

	// Core configuration is passed via KRATO_* env vars rather than flags. This works for both an
	// early-stage node that only reads KRATO_HTTP and the full Viper-based node (AutomaticEnv), and
	// — unlike flags — it never crashes a node whose flag set doesn't yet define every option.
	// Stage-specific flags introduced by a given stage go through ExtraArgs.
	launcher, err := resolveLauncher(attemptDir)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	argv := append(append([]string{}, launcher[1:]...), o.ExtraArgs...)
	cmd := exec.CommandContext(ctx, launcher[0], argv...)
	cmd.Dir = attemptDir
	cmd.Env = append(os.Environ(),
		"KRATO_ID="+o.ID,
		"KRATO_HTTP="+itoa(o.HTTPPort),
		"KRATO_GRPC="+itoa(o.GRPCPort),
		"KRATO_GOSSIP="+itoa(o.GossipPort),
		"KRATO_DB="+filepath.Join(o.DataDir, "krato.db"),
		"KRATO_WAL="+filepath.Join(o.DataDir, "krato.wal"),
	)
	if len(o.Seeds) > 0 {
		cmd.Env = append(cmd.Env, "KRATO_SEEDS="+strings.Join(o.Seeds, ","))
	}
	for k, v := range o.ExtraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out := &syncBuf{}
	cmd.Stdout = out
	cmd.Stderr = out

	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start node %s: %w", o.ID, err)
	}
	return &Node{
		ID: o.ID, HTTPPort: o.HTTPPort, GRPCPort: o.GRPCPort, GossipPort: o.GossipPort,
		cmd: cmd, out: out, cancel: cancel,
	}, nil
}

// resolveLauncher returns the argv prefix used to launch the attempt's node:
//   - if your_program.sh exists, use it (the CodeCrafters contract; via `bash` on Windows). The
//     script `exec`s the built binary, so OS signals reach the node directly.
//   - otherwise compile `./cmd/node` to a temp binary and run that. This lets the tester drive a
//     plain Go repo (the finished Krato, used as the golden solution) that ships no script, while
//     still delivering signals to the node process (unlike `go run`, which doesn't forward them).
func resolveLauncher(dir string) ([]string, error) {
	script := filepath.Join(dir, "your_program.sh")
	if _, err := os.Stat(script); err == nil {
		if runtime.GOOS == "windows" {
			return []string{"bash", script}, nil
		}
		return []string{script}, nil
	}
	bin := filepath.Join(os.TempDir(), "krato-node-golden")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, "./cmd/node")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("no your_program.sh and `go build ./cmd/node` failed in %s: %v\n%s", dir, err, out)
	}
	return []string{bin}, nil
}

// Logs returns everything the process has written so far.
func (n *Node) Logs() string { return n.out.String() }

// WaitHTTP blocks until the node's HTTP port accepts connections or the timeout elapses.
func (n *Node) WaitHTTP(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	addr := fmt.Sprintf("127.0.0.1:%d", n.HTTPPort)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			c.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("node %s http port %d not ready within %s", n.ID, n.HTTPPort, timeout)
}

// Stop sends a graceful interrupt and waits up to timeout for exit; returns the exit code.
func (n *Node) Stop(timeout time.Duration) (int, error) {
	if n.cmd.Process == nil {
		return 0, nil
	}
	// Best-effort graceful signal (SIGTERM where supported; Interrupt elsewhere).
	_ = n.cmd.Process.Signal(os.Interrupt)
	done := make(chan error, 1)
	go func() { done <- n.cmd.Wait() }()
	select {
	case err := <-done:
		return exitCode(err), nil
	case <-time.After(timeout):
		n.Kill()
		return -1, fmt.Errorf("node %s did not exit within %s", n.ID, timeout)
	}
}

// Kill terminates the process immediately (simulates a crash).
func (n *Node) Kill() {
	if n.cancel != nil {
		n.cancel()
	}
	if n.cmd.Process != nil {
		_ = n.cmd.Process.Kill()
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	return -1
}

// --- HTTP client helpers ---------------------------------------------------

var httpClient = &http.Client{Timeout: 5 * time.Second}

// HTTPResp is a simplified HTTP response.
type HTTPResp struct {
	Status int
	Body   []byte
	Header http.Header
}

func (n *Node) baseURL() string { return fmt.Sprintf("http://127.0.0.1:%d", n.HTTPPort) }

// Do issues an HTTP request to this node and reads the full body.
func (n *Node) Do(method, path string, body []byte, headers map[string]string) (*HTTPResp, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, n.baseURL()+path, r)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return &HTTPResp{Status: resp.StatusCode, Body: b, Header: resp.Header}, nil
}

func (n *Node) Get(path string) (*HTTPResp, error)  { return n.Do(http.MethodGet, path, nil, nil) }
func (n *Node) PutKey(key string, val []byte, headers map[string]string) (*HTTPResp, error) {
	return n.Do(http.MethodPut, "/keys/"+key, val, headers)
}
func (n *Node) GetKey(key string) (*HTTPResp, error) { return n.Get("/keys/" + key) }
func (n *Node) DeleteKey(key string) (*HTTPResp, error) {
	return n.Do(http.MethodDelete, "/keys/"+key, nil, nil)
}

func itoa(i int) string { return fmt.Sprintf("%d", i) }
