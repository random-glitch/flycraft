package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"

	"github.com/random-glitch/flycraft/card"
)

type wireMessage struct {
	Type      string          `json:"type"`
	Seed      *uint32         `json:"seed"`
	Inputs    json.RawMessage `json:"inputs"`
	Groups    json.RawMessage `json:"groups"`
	Rates     json.RawMessage `json:"rates"`
	Strengths json.RawMessage `json:"strengths"`
	Readout   []uint32        `json:"readout"`
	Cells     []uint32        `json:"cells"`
	Learn     bool            `json:"learn"`
	LearnNow  bool            `json:"learn_now"`
	Forget    bool            `json:"forget"`
	NewLife   bool            `json:"new_life"`
	Reset     bool            `json:"reset"`
	Steps     *int            `json:"steps"`
}

func parseInputGroups(raw json.RawMessage) ([][]uint32, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var lists [][]uint32
	if err := json.Unmarshal(raw, &lists); err == nil {
		if len(lists) > card.Groups {
			return nil, fmt.Errorf("got %d input groups, want at most %d", len(lists), card.Groups)
		}
		out := make([][]uint32, card.Groups)
		copy(out, lists)
		return out, nil
	}
	var object map[string][]uint32
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, fmt.Errorf("input groups must be 32 arrays of cell ids or an object keyed by group: %w", err)
	}
	out := make([][]uint32, card.Groups)
	for key, cells := range object {
		group, err := strconv.Atoi(key)
		if err != nil || group < 0 || group >= card.Groups {
			return nil, fmt.Errorf("invalid input group %q", key)
		}
		out[group] = cells
	}
	return out, nil
}

func parseRates(raw json.RawMessage) ([card.Groups]uint32, error) {
	var rates [card.Groups]uint32
	if len(raw) == 0 || string(raw) == "null" {
		return rates, nil
	}
	var values []uint32
	if err := json.Unmarshal(raw, &values); err == nil {
		if len(values) > card.Groups {
			return rates, fmt.Errorf("got %d input strengths, want at most %d", len(values), card.Groups)
		}
		copy(rates[:], values)
	} else {
		var object map[string]uint32
		if err := json.Unmarshal(raw, &object); err != nil {
			return rates, fmt.Errorf("input strengths must be an array of 32 integers or an object keyed by group: %w", err)
		}
		for key, value := range object {
			group, err := strconv.Atoi(key)
			if err != nil || group < 0 || group >= card.Groups {
				return rates, fmt.Errorf("invalid input group %q", key)
			}
			rates[group] = value
		}
	}
	for group, value := range rates {
		if value > 0x00ffffff {
			return rates, fmt.Errorf("input %d strength %d exceeds 24 bits", group, value)
		}
	}
	return rates, nil
}

func looksLikeConnect(msg wireMessage) bool {
	if msg.Seed != nil || len(msg.Groups) != 0 || msg.Readout != nil || msg.Cells != nil {
		return true
	}
	raw := bytes.TrimSpace(msg.Inputs)
	if len(raw) == 0 {
		return false
	}
	// The type-less form is inherently ambiguous for an empty inputs value.
	// For non-empty values, the two accepted shapes have different element
	// types: groups contain arrays, while rates contain integers.
	_, groupsErr := parseInputGroups(raw)
	_, ratesErr := parseRates(raw)
	return groupsErr == nil && ratesErr != nil
}

func writeWireError(enc *json.Encoder, err error, resp ...tickResponse) error {
	msg := map[string]any{"type": "error", "ok": false, "error": err.Error()}
	if len(resp) != 0 {
		msg["tick"] = resp[0].Tick
		msg["duration_ms"] = resp[0].DurationMS
		msg["late"] = resp[0].Late
		msg["late_ticks"] = resp[0].LateTicks
		msg["steps_done"] = resp[0].StepsDone
	}
	return enc.Encode(msg)
}

func (s *service) handleConn(conn net.Conn) {
	dec := json.NewDecoder(conn)
	enc := json.NewEncoder(conn)
	connected := false
	for {
		var msg wireMessage
		if err := dec.Decode(&msg); err != nil {
			if err != io.EOF {
				// A partial final message is a disconnected client, not a
				// reason to advance the brain.
			}
			return
		}
		typ := strings.ToLower(msg.Type)
		if typ == "" {
			if !connected && looksLikeConnect(msg) {
				typ = "connect"
			} else {
				typ = "tick"
			}
		}
		switch typ {
		case "connect", "hello", "configure", "init":
			rawGroups := msg.Groups
			if len(rawGroups) == 0 {
				rawGroups = msg.Inputs
			}
			groups, err := parseInputGroups(rawGroups)
			if err != nil {
				if writeWireError(enc, err) != nil {
					return
				}
				continue
			}
			readout := msg.Readout
			if readout == nil {
				readout = msg.Cells
			}
			var seed uint32
			if msg.Seed != nil {
				seed = *msg.Seed
			}
			if err := s.configure(seed, groups, readout); err != nil {
				if writeWireError(enc, err) != nil {
					return
				}
				continue
			}
			connected = true
			if err := enc.Encode(map[string]any{
				"type": "connected", "ok": true, "n": s.engine.N(),
				"seed": seed, "readout": readout,
			}); err != nil {
				return
			}
		case "tick", "run", "step":
			if !connected {
				if writeWireError(enc, fmt.Errorf("send a connect message first")) != nil {
					return
				}
				continue
			}
			rawRates := msg.Rates
			if len(rawRates) == 0 {
				rawRates = msg.Strengths
			}
			if len(rawRates) == 0 {
				rawRates = msg.Inputs
			}
			rates, err := parseRates(rawRates)
			if err == nil {
				steps := s.defaultSteps
				if msg.Steps != nil {
					steps = *msg.Steps
				}
				var resp tickResponse
				resp, err = s.runTick(rates, msg.Learn || msg.LearnNow, msg.Forget, msg.NewLife || msg.Reset, steps)
				if err != nil {
					if writeErr := writeWireError(enc, err, resp); writeErr != nil {
						return
					}
					continue
				}
				if err := enc.Encode(resp); err != nil {
					return
				}
				continue
			}
			if writeWireError(enc, err) != nil {
				return
			}
		default:
			if writeWireError(enc, fmt.Errorf("unknown message type %q", msg.Type)) != nil {
				return
			}
		}
	}
}
