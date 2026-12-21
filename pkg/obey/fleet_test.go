package obey

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMinContextArgv(t *testing.T) {
	run := strings.Join(runArgs(RunOptions{SessionOptions: SessionOptions{Provider: "p", Model: "m", MinContext: 8192}}), " ")
	if !strings.Contains(run, "--min-context 8192") {
		t.Fatal(run)
	}
	for _, args := range [][]string{runArgs(RunOptions{SessionOptions: SessionOptions{Provider: "p", Model: "m"}}), appendMinContext(nil, 0), appendMinContext(nil, -1)} {
		if strings.Contains(strings.Join(args, " "), "--min-context") {
			t.Fatal(args)
		}
	}
	if mergeSession(SessionOptions{MinContext: 1}, SessionOptions{MinContext: 2}).MinContext != 2 || mergeSession(SessionOptions{MinContext: 1}, SessionOptions{}).MinContext != 1 {
		t.Fatal("merge")
	}
	c := &Client{config: clientConfig{defaults: SessionOptions{Provider: "p", Model: "m"}}}
	if _, err := c.prepareRun(&RunOptions{SessionOptions: SessionOptions{MinContext: -1}}); err == nil {
		t.Fatal("negative accepted")
	}
}

func TestUsageRollupArgs(t *testing.T) {
	args, err := usageRollupArgs(UsageRollupRequest{})
	if err != nil || strings.Join(args, " ") != "usage rollup" {
		t.Fatal(args, err)
	}
	args, err = usageRollupArgs(UsageRollupRequest{Since: "7d", By: []string{"agent", "member"}, Camp: "c", Fleet: true})
	if err != nil || strings.Join(args, " ") != "usage rollup --since 7d --by agent,member --campaign c --fleet" {
		t.Fatal(args, err)
	}
	if _, err := usageRollupArgs(UsageRollupRequest{By: []string{"model,provider"}}); err == nil {
		t.Fatal("accepted unknown column")
	}
}

func TestCapabilityDecoderAcceptsUnknownKeys(t *testing.T) {
	caps, err := decodeCapabilities([]byte(`{"schema":"obey.doctor","version":3,"status":"unknown","capabilities":{"future_key":{"protocol":"obey.future","versions":[9]},"pools_status":{"protocol":"obey.pools.status","versions":[1]}}}`))
	if err != nil || !supports(caps, "pools_status", "obey.pools.status", 1) || supports(caps, "pools_status", "obey.pools.status", 2) || caps.Protocols["future_key"].Versions[0] != 9 {
		t.Fatal(caps, err)
	}
}

func TestPoolMemberOmitsAbsentFields(t *testing.T) {
	var m PoolMember
	if err := json.Unmarshal([]byte(`{"id":"laptop","unknown_field":1}`), &m); err != nil || m.ID != "laptop" || m.Slots != 0 {
		t.Fatal(m, err)
	}
}
