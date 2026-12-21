//go:build process_tests

package obey

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fleetAllCaps = `{"session_run":{"protocol":"obey.session.run","versions":[1]},"session_create":{"protocol":"obey.session.create","versions":[1]},"unknown_future_key":{"protocol":"obey.future","versions":[7]},` +
	`"session_min_context":{"protocol":"obey.session.min_context","versions":[1]},"pools_status":{"protocol":"obey.pools.status","versions":[1]},` +
	`"machines_list":{"protocol":"obey.machines.list","versions":[1]},"machines_status":{"protocol":"obey.machines.status","versions":[1]},"usage_rollup":{"protocol":"obey.usage.rollup","versions":[1]}}`

const fleetBaseCaps = `{"session_run":{"protocol":"obey.session.run","versions":[1]},"session_create":{"protocol":"obey.session.create","versions":[1]}}`

func init() {
	if os.Getenv("OBEY_SDK_FLEET_FAKE") != "1" {
		return
	}
	if os.Getenv("OBEY_SDK_TEST_CONTAINER") != "1" {
		os.Exit(99)
	}
	args := os.Args[1:]
	if len(args) > 1 && args[0] == "--socket" {
		args = args[2:]
	}
	old, _ := os.ReadFile(os.Getenv("SDK_FLEET_LEDGER"))
	entry, _ := json.Marshal(args)
	if err := os.WriteFile(os.Getenv("SDK_FLEET_LEDGER"), append(old, append(entry, '\n')...), 0600); err != nil {
		os.Exit(98)
	}
	if args[0] == "doctor" {
		os.Stdout.WriteString(`{"schema":"obey.doctor","version":3,"status":"unknown","checks":[],"capabilities":` + os.Getenv("SDK_FLEET_CAPS") + "}\n")
		os.Exit(0)
	}
	os.Stdout.WriteString(os.Getenv("SDK_FLEET_OUT") + "\n")
	os.Exit(0)
}

func fleetClient(t *testing.T, caps, out string, options ...ClientOption) (*Client, func() [][]string) {
	t.Helper()
	publicGuard(t)
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ledger := filepath.Join(t.TempDir(), "calls.jsonl")
	options = append(options, WithEnvironment(map[string]string{"OBEY_SDK_FLEET_FAKE": "1", "SDK_FLEET_LEDGER": ledger, "SDK_FLEET_CAPS": caps, "SDK_FLEET_OUT": out}))
	client, err := NewClient(binary, options...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client, func() [][]string {
		data, _ := os.ReadFile(ledger)
		var calls [][]string
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			var args []string
			if line != "" && json.Unmarshal([]byte(line), &args) == nil {
				calls = append(calls, args)
			}
		}
		return calls
	}
}

// commands returns every non-doctor invocation.
func fleetCommands(calls [][]string) [][]string {
	var out [][]string
	for _, call := range calls {
		if call[0] != "doctor" {
			out = append(out, call)
		}
	}
	return out
}

func wantCode(t *testing.T, err error, code string) *Error {
	t.Helper()
	var typed *Error
	if !errors.As(err, &typed) || typed.Code != code {
		t.Fatalf("got %v, want %s", err, code)
	}
	return typed
}

const poolsDoc = `{"schema":"obey.pools.status","version":1,"future":"ignored","pools":[{"pool":"team-pool","floor_tokens_per_sec":12.5,"total_slots":4,"in_flight":1,"queued":0,` +
	`"members":[{"id":"laptop","node":"laptop","runtime":"ollama","model":"example-model:latest","endpoint":"http://127.0.0.1:11434","transport":"direct","context":32768,"enabled":true,"slots":2,"slots_source":"runtime","health":"up","in_flight":1,"bound_sessions":1,"available_slots":1,"loaded_context":32768,"live_tps":40.2,"live_ttft_ms":350,"live_samples":12},{"id":"studio"}],"warnings":["slow"]}]}`

func TestProcessPoolsDecodesAndBuildsArgv(t *testing.T) {
	c, calls := fleetClient(t, fleetAllCaps, poolsDoc)
	report, err := c.Pools(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	pool := report.Pools[0]
	m := pool.Members[0]
	if pool.Name != "team-pool" || pool.FloorTokensPerSec != 12.5 || pool.TotalSlots != 4 || pool.InFlight != 1 || pool.Warnings[0] != "slow" ||
		m.ID != "laptop" || m.Context != 32768 || !m.Enabled || m.AvailableSlots != 1 || m.LiveTokensPerSec != 40.2 || m.LiveTTFTMillis != 350 || m.LiveSamples != 12 ||
		pool.Members[1].ID != "studio" || pool.Members[1].Slots != 0 {
		t.Fatalf("%+v", report)
	}
	report.Raw[0] = 'x'
	if _, err := c.Pools(t.Context(), "team-pool"); err != nil {
		t.Fatal(err)
	}
	cmds := fleetCommands(calls())
	if len(cmds) != 2 || strings.Join(cmds[0], " ") != "pools status --json" || strings.Join(cmds[1], " ") != "pools status team-pool --json" {
		t.Fatal(cmds)
	}
}

func TestProcessPoolsScopeMismatch(t *testing.T) {
	c, _ := fleetClient(t, fleetAllCaps, poolsDoc)
	_, err := c.Pools(t.Context(), "other-pool")
	wantCode(t, err, "scope_mismatch")
}

const machinesDoc = `{"schema":"obey.machines.list","version":1,"machines":[{"machine_id":"studio","daemon_id":"d-1","display_name":"Studio","transport":"direct","address":"192.0.2.10:47443","fingerprint_sha256":"ab12","credential_id":"c-1","expires_at":"2027-01-01T00:00:00Z","paired_at":"2026-12-01T00:00:00Z"}]}`
const machineStatusDoc = `{"schema":"obey.machines.status","version":1,"note":"one stale","machines":[{"machine_id":"studio","reachable":true,"error":"","code":0,"observed_at":"2026-12-21T10:00:00Z","stale":false,"report":{"node":"studio","slots":3}},{"machine_id":"laptop","reachable":false,"error":"timeout","stale":true}]}`

func TestProcessMachinesDecodeAndArgv(t *testing.T) {
	c, calls := fleetClient(t, fleetAllCaps, machinesDoc)
	list, err := c.Machines(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m := list.Machines[0]
	if m.MachineID != "studio" || m.DaemonID != "d-1" || m.DisplayName != "Studio" || m.Transport != "direct" || m.Address != "192.0.2.10:47443" || m.PairedAt.Year() != 2026 || m.ExpiresAt.Year() != 2027 {
		t.Fatalf("%+v", m)
	}
	if !strings.Contains(string(list.Raw), "fingerprint_sha256") {
		t.Fatal("raw lost fields")
	}
	c2, calls2 := fleetClient(t, fleetAllCaps, machineStatusDoc)
	status, err := c2.MachineStatus(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c2.MachineStatus(t.Context(), "studio"); err != nil {
		t.Fatal(err)
	}
	if status.Note != "one stale" || !status.Machines[0].Reachable || status.Machines[0].ObservedAt == nil || string(status.Machines[0].Report) != `{"node":"studio","slots":3}` ||
		status.Machines[1].Error != "timeout" || !status.Machines[1].Stale || status.Machines[1].ObservedAt != nil || status.Machines[1].Report != nil {
		t.Fatalf("%+v", status)
	}
	status.Machines[0].Report[0] = 'x'
	if got := fleetCommands(calls()); len(got) != 1 || strings.Join(got[0], " ") != "machines list --json" {
		t.Fatal(got)
	}
	got := fleetCommands(calls2())
	if len(got) != 2 || strings.Join(got[0], " ") != "machines status --json" || strings.Join(got[1], " ") != "machines status studio --json" {
		t.Fatal(got)
	}
}

const usageDoc = `{"schema":"obey.usage.rollup","version":1,"since":"2026-12-20T10:00:00Z","until":"2026-12-21T10:00:00Z","rows":[{"model":"example-model","provider":"team-pool","machine":"laptop","member":"laptop","agent":"","attempts":3,"tokens_input":1200,"tokens_output":300,"cached_tokens":5,"cost_usd_ticks":7,"cost_partial_attempts":1,"usage_incomplete_attempts":2}],"unavailable":[{"machine":"studio","reason":"not reachable"}]}`

func TestProcessUsageRollupDecodeAndArgv(t *testing.T) {
	c, calls := fleetClient(t, fleetAllCaps, usageDoc)
	r, err := c.UsageRollup(t.Context(), UsageRollupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	row := r.Rows[0]
	if r.Since.Day() != 20 || r.Until.Day() != 21 || row.Machine != "laptop" || row.Attempts != 3 || row.TokensInput != 1200 || row.TokensOutput != 300 || row.CachedTokens != 5 || row.CostUSDTicks != 7 || row.CostPartialAttempts != 1 || row.UsageIncompleteAttempts != 2 || r.Unavailable[0].Reason != "not reachable" {
		t.Fatalf("%+v", r)
	}
	if _, err := c.UsageRollup(t.Context(), UsageRollupRequest{Since: "7d", Until: "1h", By: []string{"machine", "model"}, Camp: "camp-a", Fleet: true}); err != nil {
		t.Fatal(err)
	}
	got := fleetCommands(calls())
	if len(got) != 2 || strings.Join(got[0], " ") != "usage rollup --json" || strings.Join(got[1], " ") != "usage rollup --since 7d --until 1h --by machine,model --campaign camp-a --fleet --json" {
		t.Fatal(got)
	}
}

func TestProcessUsageRollupInvalidByRunsNothing(t *testing.T) {
	c, calls := fleetClient(t, fleetAllCaps, usageDoc)
	_, err := c.UsageRollup(t.Context(), UsageRollupRequest{By: []string{"model", "color"}})
	wantCode(t, err, "invalid_options")
	if len(calls()) != 0 {
		t.Fatal("ran a command")
	}
}

func TestProcessFleetReadsUnsupportedRunNothing(t *testing.T) {
	c, calls := fleetClient(t, fleetBaseCaps, poolsDoc)
	ctx := t.Context()
	_, e1 := c.Pools(ctx, "")
	_, e2 := c.Machines(ctx)
	_, e3 := c.MachineStatus(ctx, "")
	_, e4 := c.UsageRollup(ctx, UsageRollupRequest{})
	for _, err := range []error{e1, e2, e3, e4} {
		wantCode(t, err, "unsupported_protocol")
	}
	if got := fleetCommands(calls()); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestProcessFleetReadsRejectWrongSchemaAndVersion(t *testing.T) {
	for name, doc := range map[string]string{
		"schema":  `{"schema":"obey.other","version":1,"pools":[]}`,
		"version": `{"schema":"obey.pools.status","version":2,"pools":[]}`,
		"junk":    `{bad`,
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := fleetClient(t, fleetAllCaps, doc)
			_, err := c.Pools(t.Context(), "")
			wantCode(t, err, "protocol_error")
		})
	}
}

func TestProcessFleetReadsMachineErrorDocument(t *testing.T) {
	doc := `{"schema":"obey.machine.error","version":1,"operation":"obey.pools.status","code":"daemon_unreachable","message":"no daemon"}`
	c, _ := fleetClient(t, fleetAllCaps, doc)
	_, err := c.Pools(t.Context(), "")
	// Exit status is 0 in this fake, so the error document is itself invalid.
	wantCode(t, err, "protocol_error")
}

func TestProcessMinContextArgvAndCapability(t *testing.T) {
	for _, withCap := range []bool{true, false} {
		caps := fleetBaseCaps
		if withCap {
			caps = fleetAllCaps
		}
		c, calls := fleetClient(t, caps, "", WithSessionDefaults(SessionOptions{Provider: "team-pool", Model: "team-pool", Camp: "camp-a"}))
		_, runErr := c.RunPrompt(t.Context(), "hi", &RunOptions{SessionOptions: SessionOptions{MinContext: 16384}})
		_, createErr := c.CreateSession(t.Context(), &SessionOptions{MinContext: 16384})
		cmds := fleetCommands(calls())
		if withCap {
			for _, want := range []string{"run ", "session create "} {
				found := false
				for _, cmd := range cmds {
					line := strings.Join(cmd, " ")
					if strings.HasPrefix(line, want) && strings.Contains(line, "--min-context 16384") {
						found = true
					}
				}
				if !found {
					t.Fatalf("%s without --min-context: %v run=%v create=%v", want, cmds, runErr, createErr)
				}
			}
			continue
		}
		wantCode(t, runErr, "unsupported_protocol")
		wantCode(t, createErr, "unsupported_protocol")
		if len(cmds) != 0 {
			t.Fatal(cmds)
		}
	}
}

func TestProcessMinContextNegativeAndUnsetRunNothing(t *testing.T) {
	c, calls := fleetClient(t, fleetAllCaps, "", WithSessionDefaults(SessionOptions{Provider: "p", Model: "m", Camp: "camp-a"}))
	_, err := c.RunPrompt(t.Context(), "hi", &RunOptions{SessionOptions: SessionOptions{MinContext: -1}})
	wantCode(t, err, "invalid_options")
	_, err = c.CreateSession(t.Context(), &SessionOptions{MinContext: -5})
	wantCode(t, err, "invalid_options")
	if len(calls()) != 0 {
		t.Fatal("ran a command")
	}
	_, _ = c.RunPrompt(t.Context(), "hi", nil)
	_, _ = c.CreateSession(t.Context(), nil)
	for _, cmd := range fleetCommands(calls()) {
		if strings.Contains(strings.Join(cmd, " "), "--min-context") {
			t.Fatal(cmd)
		}
	}
}
