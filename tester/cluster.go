package main

import (
	"encoding/json"
	"fmt"
	"time"

	"krato-course/internal/coursekit"
)

// cluster is a set of mutually-seeded nodes for multi-node stage tests.
type cluster struct {
	nodes []*coursekit.Node
}

// startCluster boots n nodes. node1 is the seed; the rest are seeded to node1's gossip address.
// (Seeds are gossip addresses, matching the golden repo; see tester/README.md on conventions.)
func startCluster(t *coursekit.T, attempt string, n int) *cluster {
	type ports struct{ http, grpc, gossip int }
	ps := make([]ports, n)
	for i := range ps {
		ps[i].http, _ = coursekit.FreePort()
		ps[i].grpc, _ = coursekit.FreePort()
		ps[i].gossip, _ = coursekit.FreePort()
	}
	seedAddr := fmt.Sprintf("127.0.0.1:%d", ps[0].gossip)

	c := &cluster{}
	for i := 0; i < n; i++ {
		var seeds []string
		if i != 0 {
			seeds = []string{seedAddr}
		}
		node, err := coursekit.StartNode(attempt, coursekit.NodeOpts{
			ID:         fmt.Sprintf("node%d", i+1),
			HTTPPort:   ps[i].http,
			GRPCPort:   ps[i].grpc,
			GossipPort: ps[i].gossip,
			Seeds:      seeds,
			ExtraEnv:   map[string]string{"KRATO_RF": "3"},
		})
		if err != nil {
			t.Check("start-cluster", false, "node%d failed to start: %v", i+1, err)
			c.killAll()
			return nil
		}
		c.nodes = append(c.nodes, node)
	}
	for i, node := range c.nodes {
		if node.WaitHTTP(6*time.Second) != nil {
			t.Check("start-cluster", false, "node%d never bound http; logs:\n%s", i+1, node.Logs())
			c.killAll()
			return nil
		}
	}
	return c
}

func (c *cluster) killAll() {
	for _, n := range c.nodes {
		n.Kill()
	}
}

// waitMembers waits until node1 reports at least `want` members via /api/nodes.
func (c *cluster) waitMembers(want int, timeout time.Duration) bool {
	return waitUntil(timeout, func() bool { return c.memberCount(0) >= want })
}

// memberCount reads /api/nodes on node index i and returns len(nodes).
func (c *cluster) memberCount(i int) int {
	resp, err := c.nodes[i].Get("/api/nodes")
	if err != nil || resp.Status != 200 {
		return 0
	}
	var payload struct {
		Nodes []struct {
			ID string `json:"ID"`
		} `json:"nodes"`
	}
	if json.Unmarshal(resp.Body, &payload) != nil {
		return 0
	}
	return len(payload.Nodes)
}

// keyHolders returns how many nodes list `key` in /api/cluster/keys (read from node1).
func (c *cluster) keyHolders(key string) int {
	resp, err := c.nodes[0].Get("/api/cluster/keys")
	if err != nil || resp.Status != 200 {
		return 0
	}
	var perNode map[string][]string
	if json.Unmarshal(resp.Body, &perNode) != nil {
		return 0
	}
	count := 0
	for _, keys := range perNode {
		for _, k := range keys {
			if k == key {
				count++
				break
			}
		}
	}
	return count
}

// gossipMembers returns the member IDs known to node index i via /api/debug/gossip.
func (c *cluster) gossipMembers(i int) string {
	resp, err := c.nodes[i].Get("/api/debug/gossip")
	if err != nil || resp.Status != 200 {
		return ""
	}
	return string(resp.Body) // we only substring-match member ids; full decode not required
}
