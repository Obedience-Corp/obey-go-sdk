package obey

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

const (
	machinesListProtocol   = "obey.machines.list"
	machinesStatusProtocol = "obey.machines.status"
)

// MachineList is the set of paired machines. Pairing credentials and
// fingerprints are not typed fields; they remain only in Raw.
type MachineList struct {
	Machines []Machine
	Raw      json.RawMessage
}

// Machine is one paired machine. Absent times are the zero time.
type Machine struct {
	MachineID   string    `json:"machine_id"`
	DaemonID    string    `json:"daemon_id"`
	DisplayName string    `json:"display_name"`
	Transport   string    `json:"transport"`
	Address     string    `json:"address"`
	PairedAt    time.Time `json:"paired_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// MachineStatusReport is the reachability and node report of paired machines.
type MachineStatusReport struct {
	Note     string
	Machines []MachineStatus
	Raw      json.RawMessage
}

// MachineStatus is one machine's observed state. Report is the machine's own
// node report, uninterpreted.
type MachineStatus struct {
	MachineID  string          `json:"machine_id"`
	Reachable  bool            `json:"reachable"`
	Error      string          `json:"error"`
	ObservedAt *time.Time      `json:"observed_at"`
	Stale      bool            `json:"stale"`
	Report     json.RawMessage `json:"report"`
}

// Machines lists paired machines with `obey machines list`. Needs Obey 0.15.0
// or later (machines_list v1).
func (c *Client) Machines(ctx context.Context) (*MachineList, error) {
	data, err := c.fleetRead(ctx, "machines_list", machinesListProtocol, "machines", []string{"machines", "list"})
	if err != nil {
		return nil, err
	}
	var wire struct {
		Machines []Machine `json:"machines"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, discoveryDecodeError("machines", data, err)
	}
	return &MachineList{Machines: wire.Machines, Raw: rawCopy(data)}, nil
}

// MachineStatus reads paired machine status with `obey machines status`. An
// empty machineID reads every machine. Needs Obey 0.15.0 or later
// (machines_status v1).
func (c *Client) MachineStatus(ctx context.Context, machineID string) (*MachineStatusReport, error) {
	if err := c.checkOpen(); err != nil {
		return nil, err
	}
	machineID = strings.TrimSpace(machineID)
	args := []string{"machines", "status"}
	if machineID != "" {
		args = append(args, machineID)
	}
	data, err := c.fleetRead(ctx, "machines_status", machinesStatusProtocol, "machine_status", args)
	if err != nil {
		return nil, err
	}
	var wire struct {
		Note     string          `json:"note"`
		Machines []MachineStatus `json:"machines"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, discoveryDecodeError("machine_status", data, err)
	}
	for i := range wire.Machines {
		wire.Machines[i].Report = rawCopy(wire.Machines[i].Report)
		if len(wire.Machines[i].Report) == 0 {
			wire.Machines[i].Report = nil
		}
	}
	return &MachineStatusReport{Note: wire.Note, Machines: wire.Machines, Raw: rawCopy(data)}, nil
}
