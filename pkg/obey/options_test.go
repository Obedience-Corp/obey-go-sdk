package obey

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPrepareRunValidationAndCopy(t *testing.T) {
	c := &Client{config: clientConfig{camp: "default-camp", defaults: SessionOptions{Provider: "p", Model: "m", Config: json.RawMessage(`{"x":1}`)}}}
	negative := -time.Second
	for _, opts := range []*RunOptions{{Timeout: &negative}, {SessionOptions: SessionOptions{Config: json.RawMessage(`[]`)}}, {SessionOptions: SessionOptions{Config: json.RawMessage(`null`)}}} {
		if _, err := c.prepareRun(opts); err == nil {
			t.Fatal("invalid options accepted")
		}
	}
	opts := &RunOptions{SessionOptions: SessionOptions{Camp: "explicit"}, Files: []string{"original"}}
	got, err := c.prepareRun(opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.Files[0] = "changed"
	opts.Camp = "changed"
	if got.Camp != "explicit" || got.Provider != "p" || got.Files[0] != "original" || got.Timeout != nil {
		t.Fatal(got)
	}
}

func TestRunArgsPassTimerOwner(t *testing.T) {
	args := strings.Join(runArgs(RunOptions{SessionOptions: SessionOptions{Provider: "p", Model: "m", TimerOwner: "nora:main"}}), " ")
	if !strings.Contains(args, "--timer-owner nora:main") {
		t.Fatalf("args=%s", args)
	}
	if strings.Contains(strings.Join(runArgs(RunOptions{SessionOptions: SessionOptions{Provider: "p", Model: "m"}}), " "), "--timer-owner") {
		t.Fatal("empty owner passed")
	}
	prompts := strings.Join(runArgs(RunOptions{SessionOptions: SessionOptions{Provider: "p", Model: "m", TimerOwner: "nora:main", TimerPromptsToClient: true}}), " ")
	if !strings.Contains(prompts, "--timer-prompts-to-client") || strings.Contains(args, "--timer-prompts-to-client") {
		t.Fatalf("prompts args=%s owner-only args=%s", prompts, args)
	}
	if !mergeSession(SessionOptions{}, SessionOptions{TimerPromptsToClient: true}).TimerPromptsToClient {
		t.Fatal("merge dropped TimerPromptsToClient")
	}
}
