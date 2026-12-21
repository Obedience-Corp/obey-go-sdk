package obey

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

const poolsStatusProtocol = "obey.pools.status"

// PoolStatusReport is a read-only snapshot of model pools.
type PoolStatusReport struct {
	Pools []PoolStatus
	Raw   json.RawMessage
}

// PoolStatus is one pool: its slot totals and members.
type PoolStatus struct {
	Name              string       `json:"pool"`
	FloorTokensPerSec float64      `json:"floor_tokens_per_sec,omitempty"`
	TotalSlots        int          `json:"total_slots,omitempty"`
	InFlight          int          `json:"in_flight,omitempty"`
	Queued            int          `json:"queued,omitempty"`
	Members           []PoolMember `json:"members,omitempty"`
	Warnings          []string     `json:"warnings,omitempty"`
}

// PoolMember is one runtime serving a pool. Absent fields are zero values.
type PoolMember struct {
	ID               string  `json:"id,omitempty"`
	Node             string  `json:"node,omitempty"`
	Runtime          string  `json:"runtime,omitempty"`
	Model            string  `json:"model,omitempty"`
	Endpoint         string  `json:"endpoint,omitempty"`
	Transport        string  `json:"transport,omitempty"`
	Context          int     `json:"context,omitempty"`
	Enabled          bool    `json:"enabled,omitempty"`
	Slots            int     `json:"slots,omitempty"`
	SlotsSource      string  `json:"slots_source,omitempty"`
	Health           string  `json:"health,omitempty"`
	HealthReason     string  `json:"health_reason,omitempty"`
	InFlight         int     `json:"in_flight,omitempty"`
	Queued           int     `json:"queued,omitempty"`
	BoundSessions    int     `json:"bound_sessions,omitempty"`
	AvailableSlots   int     `json:"available_slots,omitempty"`
	ReservedSlots    int     `json:"reserved_slots,omitempty"`
	LoadedContext    int     `json:"loaded_context,omitempty"`
	Family           string  `json:"family,omitempty"`
	Quantization     string  `json:"quantization,omitempty"`
	ParameterSize    string  `json:"parameter_size,omitempty"`
	LiveTokensPerSec float64 `json:"live_tps,omitempty"`
	LiveTTFTMillis   int     `json:"live_ttft_ms,omitempty"`
	LiveSamples      int     `json:"live_samples,omitempty"`
}

// Pools reads pool status with `obey pools status`. An empty name reads every
// pool. Needs Obey 0.15.0 or later (pools_status v1).
func (c *Client) Pools(ctx context.Context, name string) (*PoolStatusReport, error) {
	if err := c.checkOpen(); err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	args := []string{"pools", "status"}
	if name != "" {
		args = append(args, name)
	}
	data, err := c.fleetRead(ctx, "pools_status", poolsStatusProtocol, "pools", args)
	if err != nil {
		return nil, err
	}
	var wire struct {
		Pools []PoolStatus `json:"pools"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, discoveryDecodeError("pools", data, err)
	}
	if name != "" {
		for _, pool := range wire.Pools {
			if pool.Name != name {
				return nil, &Error{Code: "scope_mismatch", Operation: "pools", RawRecord: rawCopy(data), Cause: errors.New("returned pool differs from requested pool")}
			}
		}
	}
	return &PoolStatusReport{Pools: wire.Pools, Raw: rawCopy(data)}, nil
}
