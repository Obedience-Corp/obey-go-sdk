package obey

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const usageRollupProtocol = "obey.usage.rollup"

// UsageRollupRequest selects a usage window and grouping. Empty fields use
// Obey's defaults (last 24 hours, grouped by model and provider).
type UsageRollupRequest struct {
	// Since and Until are a duration ago (24h, 7d) or an RFC 3339 time.
	Since, Until string
	// By groups rows: model, provider, machine, member, agent.
	By []string
	// Camp restricts the rollup to one camp (name or UUID).
	Camp string
	// Fleet adds the usage paired machines report, labeled by machine.
	Fleet bool
}

// UsageRollup is tokens and cost summed over recorded attempts.
type UsageRollup struct {
	Since       time.Time
	Until       time.Time
	Rows        []UsageRow
	Unavailable []UsageUnavailable
	Raw         json.RawMessage
}

// UsageRow is one group. Columns not requested in By are empty.
type UsageRow struct {
	Model                   string `json:"model"`
	Provider                string `json:"provider"`
	Machine                 string `json:"machine"`
	Member                  string `json:"member"`
	Agent                   string `json:"agent"`
	Attempts                int64  `json:"attempts"`
	TokensInput             int64  `json:"tokens_input"`
	TokensOutput            int64  `json:"tokens_output"`
	CachedTokens            int64  `json:"cached_tokens"`
	CostUSDTicks            int64  `json:"cost_usd_ticks"`
	CostPartialAttempts     int64  `json:"cost_partial_attempts"`
	UsageIncompleteAttempts int64  `json:"usage_incomplete_attempts"`
}

// UsageUnavailable names a paired machine whose usage could not be read.
type UsageUnavailable struct {
	Machine string `json:"machine"`
	Reason  string `json:"reason"`
}

func usageRollupArgs(request UsageRollupRequest) ([]string, error) {
	args := []string{"usage", "rollup"}
	if request.Since != "" {
		args = append(args, "--since", request.Since)
	}
	if request.Until != "" {
		args = append(args, "--until", request.Until)
	}
	if len(request.By) > 0 {
		for _, by := range request.By {
			switch by {
			case "model", "provider", "machine", "member", "agent":
			default:
				return nil, errors.New("unknown usage rollup column " + `"` + by + `"`)
			}
		}
		args = append(args, "--by", strings.Join(request.By, ","))
	}
	if request.Camp != "" {
		args = append(args, "--campaign", request.Camp)
	}
	if request.Fleet {
		args = append(args, "--fleet")
	}
	return args, nil
}

// UsageRollup reads a usage rollup with `obey usage rollup`. Needs Obey 0.15.0
// or later (usage_rollup v1).
func (c *Client) UsageRollup(ctx context.Context, request UsageRollupRequest) (*UsageRollup, error) {
	if err := c.checkOpen(); err != nil {
		return nil, err
	}
	args, err := usageRollupArgs(request)
	if err != nil {
		return nil, &Error{Code: "invalid_options", Operation: "usage_rollup", Cause: err}
	}
	data, err := c.fleetRead(ctx, "usage_rollup", usageRollupProtocol, "usage_rollup", args)
	if err != nil {
		return nil, err
	}
	var wire struct {
		Since       time.Time          `json:"since"`
		Until       time.Time          `json:"until"`
		Rows        []UsageRow         `json:"rows"`
		Unavailable []UsageUnavailable `json:"unavailable"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, discoveryDecodeError("usage_rollup", data, err)
	}
	return &UsageRollup{Since: wire.Since, Until: wire.Until, Rows: wire.Rows, Unavailable: wire.Unavailable, Raw: rawCopy(data)}, nil
}
