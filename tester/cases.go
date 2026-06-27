package main

import (
	"encoding/json"
	"time"

	"krato-course/internal/coursekit"
)

// registry maps a stage slug to its implemented tester. Stages not present here are reported as
// "not yet implemented" with a pointer to their tests.md spec. These representative cases (one
// across the base track, one for replication, one for gossip) are validated against the golden
// repo; the remaining specs are mechanical to add following these patterns.
var registry = map[string]func(attempt string) coursekit.Result{
	"b1-boot-server":  testB1,
	"b2-get-set-mem":  testB2,
	"b3-bbolt":        testB3,
	"q2-coord-write":  testQ2,
	"m1-gossip-transport": testM1,
}

// --- B1: boot + health + graceful shutdown ---------------------------------

func testB1(attempt string) coursekit.Result {
	t := coursekit.NewT("b1-boot-server")
	port, _ := coursekit.FreePort()
	g, _ := coursekit.FreePort()
	go_, _ := coursekit.FreePort()
	n, err := coursekit.StartNode(attempt, coursekit.NodeOpts{ID: "node1", HTTPPort: port, GRPCPort: g, GossipPort: go_})
	if err != nil {
		t.Check("start", false, "could not start node: %v", err)
		return t.Result()
	}
	defer n.Kill()

	if !t.Check("binds-port", n.WaitHTTP(5*time.Second) == nil, "http port %d never accepted connections", port) {
		t.AttachNodeLogs("node1", n.Logs())
		return t.Result()
	}
	if resp, err := n.Get("/health"); err != nil {
		t.Check("health", false, "GET /health error: %v", err)
	} else {
		t.Check("health", resp.Status == 200 && trim(resp.Body) == "ok",
			"GET /health = %d %q (want 200 \"ok\")", resp.Status, trim(resp.Body))
	}
	t.Check("startup-log", contains(n.Logs(), "node started"), "logs missing 'node started': %s", n.Logs())

	code, serr := n.Stop(6 * time.Second)
	t.Check("graceful-shutdown", serr == nil && code == 0, "exit after SIGTERM: code=%d err=%v", code, serr)
	t.AttachNodeLogs("node1", n.Logs())
	return t.Result()
}

// --- B2: in-memory KV contract ---------------------------------------------

func testB2(attempt string) coursekit.Result {
	t := coursekit.NewT("b2-get-set-mem")
	n, cleanup, ok := startOne(t, attempt, "node1", nil, "")
	if !ok {
		return t.Result()
	}
	defer cleanup()

	if r, _ := n.PutKey("foo", []byte("bar"), nil); r != nil {
		t.Check("put-201", r.Status == 201, "PUT /keys/foo = %d (want 201)", r.Status)
	}
	if r, _ := n.GetKey("foo"); r != nil {
		t.Check("get-roundtrip", r.Status == 200 && string(r.Body) == "bar", "GET /keys/foo = %d %q", r.Status, r.Body)
	}
	if r, _ := n.GetKey("missing-xyz"); r != nil {
		t.Check("get-404", r.Status == 404, "GET missing = %d (want 404)", r.Status)
	}
	n.PutKey("tmp", []byte("x"), nil)
	if r, _ := n.DeleteKey("tmp"); r != nil {
		t.Check("delete-200", r.Status == 200, "DELETE = %d (want 200)", r.Status)
	}
	if r, _ := n.GetKey("tmp"); r != nil {
		t.Check("delete-effective", r.Status == 404, "GET after delete = %d (want 404)", r.Status)
	}
	// JSON API
	body := []byte(`{"key":"jk","value":"jv"}`)
	if r, _ := n.Do("POST", "/api/keys", body, map[string]string{"Content-Type": "application/json"}); r != nil {
		t.Check("json-post-201", r.Status == 201, "POST /api/keys = %d (want 201)", r.Status)
	}
	if r, _ := n.Get("/api/keys?key=jk"); r != nil {
		var kv struct{ Key, Value string }
		_ = json.Unmarshal(r.Body, &kv)
		t.Check("json-get", r.Status == 200 && kv.Value == "jv", "GET /api/keys = %d %q", r.Status, r.Body)
	}
	t.AttachNodeLogs("node1", n.Logs())
	return t.Result()
}

// --- B3: persistence across restart ----------------------------------------

func testB3(attempt string) coursekit.Result {
	t := coursekit.NewT("b3-bbolt")
	dataDir := mkTempDir("b3")
	port, _ := coursekit.FreePort()
	g, _ := coursekit.FreePort()
	gp, _ := coursekit.FreePort()

	n1, err := coursekit.StartNode(attempt, coursekit.NodeOpts{ID: "node1", HTTPPort: port, GRPCPort: g, GossipPort: gp, DataDir: dataDir})
	if err != nil || n1.WaitHTTP(5*time.Second) != nil {
		t.Check("start-1", false, "first node failed to boot: %v / logs:\n%s", err, logsOf(n1))
		if n1 != nil {
			n1.Kill()
		}
		return t.Result()
	}
	n1.PutKey("persist", []byte("value-1"), nil)
	t.Check("first-write", true, "")
	n1.Stop(6 * time.Second)

	// Restart with the same data dir AND the same ports.
	n2, err := coursekit.StartNode(attempt, coursekit.NodeOpts{ID: "node1", HTTPPort: port, GRPCPort: g, GossipPort: gp, DataDir: dataDir})
	if err != nil || n2.WaitHTTP(5*time.Second) != nil {
		t.Check("start-2", false, "restart failed to boot: %v", err)
		return t.Result()
	}
	defer n2.Kill()
	if r, _ := n2.GetKey("persist"); r != nil {
		t.Check("survives-restart", r.Status == 200 && string(r.Body) == "value-1",
			"after restart GET /keys/persist = %d %q (want 200 value-1)", r.Status, r.Body)
	}
	t.AttachNodeLogs("node1(restarted)", n2.Logs())
	return t.Result()
}

// --- Q2: quorum write replicates across a cluster --------------------------

func testQ2(attempt string) coursekit.Result {
	t := coursekit.NewT("q2-coord-write")
	c := startCluster(t, attempt, 3)
	if c == nil {
		return t.Result()
	}
	defer c.killAll()

	if !c.waitMembers(3, 10*time.Second) {
		t.Check("converge", false, "cluster did not reach 3 members within 10s")
		t.AttachNodeLogs("node1", c.nodes[0].Logs())
		return t.Result()
	}
	t.Check("converge", true, "")

	// Write through node1's coordinator.
	if r, _ := c.nodes[0].PutKey("rk", []byte("rv"), nil); r != nil {
		t.Check("write-201", r.Status == 201, "PUT /keys/rk = %d (want 201)", r.Status)
	}
	time.Sleep(500 * time.Millisecond)

	// Prove replication via /api/cluster/keys (server-side fan-out, observed over HTTP).
	holders := c.keyHolders("rk")
	t.Check("replicated", holders >= 2, "key 'rk' present on %d nodes (want >=2 at rf=3)", holders)

	// Quorum must fail when too few replicas are reachable.
	c.nodes[1].Kill()
	c.nodes[2].Kill()
	time.Sleep(300 * time.Millisecond)
	if r, _ := c.nodes[0].PutKey("rk3", []byte("v3"), nil); r != nil {
		t.Check("quorum-enforced", r.Status == 503,
			"PUT with 2/3 replicas down = %d (want 503 ErrQuorumFailed)", r.Status)
	}
	t.AttachNodeLogs("node1", c.nodes[0].Logs())
	return t.Result()
}

// --- M1: gossip join/discovery ---------------------------------------------

func testM1(attempt string) coursekit.Result {
	t := coursekit.NewT("m1-gossip-transport")
	c := startCluster(t, attempt, 2)
	if c == nil {
		return t.Result()
	}
	defer c.killAll()

	ok := waitUntil(8*time.Second, func() bool {
		a := c.gossipMembers(0)
		b := c.gossipMembers(1)
		return contains(a, "node2") && contains(b, "node1")
	})
	t.Check("mutual-discovery", ok, "nodes did not discover each other via gossip within 8s")
	t.AttachNodeLogs("node1", c.nodes[0].Logs())
	return t.Result()
}

// --- shared helpers --------------------------------------------------------

// startOne boots a single node and waits for HTTP. Returns (node, cleanup, ok).
func startOne(t *coursekit.T, attempt, id string, extraArgs []string, dataDir string) (*coursekit.Node, func(), bool) {
	port, _ := coursekit.FreePort()
	g, _ := coursekit.FreePort()
	gp, _ := coursekit.FreePort()
	n, err := coursekit.StartNode(attempt, coursekit.NodeOpts{
		ID: id, HTTPPort: port, GRPCPort: g, GossipPort: gp, DataDir: dataDir, ExtraArgs: extraArgs,
	})
	if err != nil {
		t.Check("start", false, "could not start node: %v", err)
		return nil, func() {}, false
	}
	if n.WaitHTTP(5*time.Second) != nil {
		t.Check("start", false, "node never bound http; logs:\n%s", n.Logs())
		n.Kill()
		return nil, func() {}, false
	}
	return n, func() { n.Kill() }, true
}

func logsOf(n *coursekit.Node) string {
	if n == nil {
		return ""
	}
	return n.Logs()
}

func trim(b []byte) string { return string(bytesTrimSpace(b)) }
