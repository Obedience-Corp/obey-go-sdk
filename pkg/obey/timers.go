package obey

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/Obedience-Corp/obey-go-sdk/internal/protocol"
)

// Timers lists the pending timers the session's model set, soonest first.
// Sessions created with the same SessionOptions.TimerOwner share them. Needs
// an Obey that reports the session_timers protocol.
func (s *Session) Timers(ctx context.Context) ([]Timer, error) {
	data, err := s.timerRead(ctx, "session.timers", []string{"session", "timers", "id:" + s.ref.SessionID})
	if err != nil {
		return nil, err
	}
	var doc struct {
		Timers []json.RawMessage `json:"timers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, scopeError(&Error{Code: "protocol_error", Operation: "session.timers", Cause: err}, TurnRef{SessionRef: s.ref})
	}
	out := make([]Timer, 0, len(doc.Timers))
	for _, raw := range doc.Timers {
		t, err := decodeTimer(raw)
		if err != nil {
			return nil, scopeError(&Error{Code: "protocol_error", Operation: "session.timers", Cause: err}, TurnRef{SessionRef: s.ref})
		}
		out = append(out, t)
	}
	return out, nil
}

// CancelTimer cancels the pending timer numbered timerID and returns it. An
// unknown number is an error with code not_found.
func (s *Session) CancelTimer(ctx context.Context, timerID string) (*Timer, error) {
	ref := TurnRef{SessionRef: s.ref}
	timerID = strings.TrimSpace(timerID)
	if timerID == "" || strings.ContainsAny(timerID, "\x00\n") {
		return nil, scopeError(&Error{Code: "invalid_input", Operation: "session.cancel_timer", Cause: errors.New("timer ID is required")}, ref)
	}
	data, err := s.timerRead(ctx, "session.cancel_timer", []string{"session", "cancel-timer", "id:" + s.ref.SessionID, timerID})
	if err != nil {
		return nil, err
	}
	var doc struct {
		Timer json.RawMessage `json:"timer"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, scopeError(&Error{Code: "protocol_error", Operation: "session.cancel_timer", Cause: err}, ref)
	}
	t, err := decodeTimer(doc.Timer)
	if err != nil {
		return nil, scopeError(&Error{Code: "protocol_error", Operation: "session.cancel_timer", Cause: err}, ref)
	}
	return &t, nil
}

func (s *Session) timerRead(ctx context.Context, operation string, args []string) ([]byte, error) {
	if err := s.client.checkOpen(); err != nil {
		return nil, err
	}
	ref := TurnRef{SessionRef: s.ref}
	if err := validateSessionRef(s.ref); err != nil {
		return nil, scopeError(&Error{Code: "invalid_input", Operation: operation, Cause: err}, ref)
	}
	if err := s.client.requireProtocol(ctx, "session_timers", "obey.session.timers", 1); err != nil {
		return nil, scopeError(err, ref)
	}
	return s.client.readJSON(ctx, args, operation, ref)
}

// wireTimer is localv1.SessionTimer in protojson: int64 fields may be strings.
type wireTimer struct {
	ID          string           `json:"timer_id"`
	Label       string           `json:"label"`
	DueAt       string           `json:"due_at"`
	LengthMS    protocol.Integer `json:"length_ms"`
	HasPrompt   bool             `json:"has_prompt"`
	EveryMS     protocol.Integer `json:"every_ms"`
	RepeatsLeft int              `json:"repeats_left"`
}

func decodeTimer(raw json.RawMessage) (Timer, error) {
	var w wireTimer
	if err := payloadObject(raw, &w); err != nil {
		return Timer{}, err
	}
	if w.ID == "" {
		return Timer{}, payloadError("timer lacks its ID")
	}
	due, err := time.Parse(time.RFC3339Nano, w.DueAt)
	if err != nil {
		return Timer{}, payloadError("timer due time is not RFC 3339")
	}
	return Timer{TimerID: w.ID, Label: w.Label, DueAt: due, Length: time.Duration(w.LengthMS) * time.Millisecond, HasPrompt: w.HasPrompt,
		Every: time.Duration(w.EveryMS) * time.Millisecond, RepeatsLeft: w.RepeatsLeft, Raw: append(json.RawMessage(nil), raw...)}, nil
}

func timerFiredProjection(raw json.RawMessage) (TimerFired, error) {
	var w struct {
		ID          string           `json:"timer_id"`
		Label       string           `json:"label"`
		DueAt       string           `json:"due_at"`
		LateMS      protocol.Integer `json:"late_ms"`
		RepeatsLeft int              `json:"repeats_left"`
		Prompt      string           `json:"prompt"`
	}
	if err := payloadObject(raw, &w); err != nil {
		return TimerFired{}, err
	}
	if w.ID == "" {
		return TimerFired{}, payloadError("timer_fired lacks its timer ID")
	}
	due, err := time.Parse(time.RFC3339Nano, w.DueAt)
	if err != nil {
		return TimerFired{}, payloadError("timer_fired due time is not RFC 3339")
	}
	return TimerFired{TimerID: w.ID, Label: w.Label, DueAt: due, Late: time.Duration(w.LateMS) * time.Millisecond, RepeatsLeft: w.RepeatsLeft, Prompt: w.Prompt}, nil
}
