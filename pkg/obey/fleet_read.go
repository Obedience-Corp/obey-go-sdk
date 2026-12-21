package obey

import (
	"context"
	"encoding/json"
	"errors"
)

// fleetRead runs a capability-gated, read-only JSON command whose CLI contract
// takes only --json. The document header must name protocol and version 1; any
// other header is protocol_error. Capabilities are checked before the command.
func (c *Client) fleetRead(ctx context.Context, key, name, operation string, args []string) ([]byte, error) {
	if err := c.checkOpen(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, unaryTimeout)
	defer cancel()
	if err := c.requireProtocol(ctx, key, name, 1); err != nil {
		var typed *Error
		if errors.As(err, &typed) && typed.Code == "unsupported_protocol" && typed.Operation == key {
			copy := *typed
			copy.Operation = operation
			return nil, &copy
		}
		return nil, err
	}
	data, out, err := c.finiteDocument(ctx, append(append([]string(nil), args...), "--json"), nil, operation)
	if err != nil {
		return nil, err
	}
	var header struct {
		Schema  string `json:"schema"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		if out.ExitCode != 0 {
			return nil, &Error{Code: "command_error", Operation: operation, ExitCode: ptrCopy(&out.ExitCode), StderrTail: out.StderrTail, Cause: out.Err}
		}
		return nil, discoveryDecodeError(operation, data, err)
	}
	if header.Schema == "obey.machine.error" {
		return nil, validateDiscoveryInvocation(data, name, operation, out)
	}
	if header.Schema != name || header.Version != 1 {
		return nil, discoveryDecodeError(operation, data, errors.New("unexpected schema or version"))
	}
	if out.ExitCode != 0 {
		return nil, &Error{Code: "command_error", Operation: operation, ExitCode: ptrCopy(&out.ExitCode), StderrTail: out.StderrTail, Cause: out.Err}
	}
	return data, nil
}

func rawCopy(data []byte) json.RawMessage { return append(json.RawMessage(nil), data...) }
