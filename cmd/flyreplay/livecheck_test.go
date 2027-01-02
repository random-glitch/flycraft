package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

func validLiveCheckRecording(t *testing.T, count int) *record.Recording {
	t.Helper()
	groups := make([][]uint32, flyclient.MaxGroups)
	for index := range groups {
		groups[index] = []uint32{}
	}
	readout := []uint32{900001, 900002, 900003}
	recording := &record.Recording{Header: record.Header{
		Format: record.FormatName, Version: record.Version, Seed: 42,
		Brain: "software", StepsPerTick: 20, InputGroups: flyclient.MaxGroups,
		ReadoutCells: len(readout), Groups: groups, Readout: readout,
	}}
	for index := 0; index < count; index++ {
		strengths := make([]float64, flyclient.MaxGroups)
		strengths[1] = float64(index+1) * 0.25
		input := flyclient.Tick{
			Strengths: strengths, Steps: 20,
			Learn: index%2 == 0, Forget: index == 1, NewLife: index == 0,
		}
		request, err := flyclient.NewRequest(input)
		if err != nil {
			t.Fatal(err)
		}
		response := flyclient.Response{
			Type: "tick", OK: true, Tick: uint64(index + 1), StepsDone: 20,
			CellIDs: append([]uint32(nil), readout...),
			Counts:  []uint32{uint32(index + 11), uint32(index + 12), uint32(index + 13)},
		}
		responseJSON, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}
		extras := map[string]any{
			"position": []any{1.0 + float64(index), 2.0, 3.0},
			"health":   20.0,
			"hunger":   10.0,
			"food":     10.0,
			"keys": map[string]any{
				"forward": 0.25,
				"left":    -0.5,
				"yaw":     1.5,
				"pitch":   -0.25,
				"jump":    true,
				"sprint":  false,
			},
			"pre_tick": map[string]any{
				"position": []any{0.0, 1.0, 2.0},
				"health":   20.0,
				"hunger":   10.0,
				"food":     10.0,
				"yaw":      1.0,
			},
		}
		recording.Ticks = append(recording.Ticks, record.Tick{
			Input: input, Request: request, Response: responseJSON, Extras: extras,
		})
	}
	return recording
}

func writeLiveCheckRecording(t *testing.T, path string, recording *record.Recording) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	compressed := gzip.NewWriter(file)
	encoder := json.NewEncoder(compressed)
	if err := encoder.Encode(recording.Header); err != nil {
		t.Fatal(err)
	}
	hasTickLoss := false
	for _, tick := range recording.Ticks {
		if tick.Lost != 0 {
			hasTickLoss = true
		}
		if err := encoder.Encode(tick); err != nil {
			t.Fatal(err)
		}
	}
	if recording.Lost != 0 && !hasTickLoss {
		if err := encoder.Encode(map[string]uint64{"lost_ticks": recording.Lost}); err != nil {
			t.Fatal(err)
		}
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func cutLiveCheckFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 8 {
		t.Fatal("recording is too short to cut")
	}
	cutPath := filepath.Join(t.TempDir(), "cut.jsonl.gz")
	if err := os.WriteFile(cutPath, raw[:len(raw)-8], 0o600); err != nil {
		t.Fatal(err)
	}
	return cutPath
}

func runLiveCheck(t *testing.T, path string, options ...string) (int, string, string) {
	t.Helper()
	args := append([]string{"livecheck", path}, options...)
	var output, errorOutput bytes.Buffer
	code := run(args, &output, &errorOutput)
	return code, output.String(), errorOutput.String()
}

func changeLiveCheckResponse(t *testing.T, tick *record.Tick, change func(*flyclient.Response)) {
	t.Helper()
	var response flyclient.Response
	if err := json.Unmarshal(tick.Response, &response); err != nil {
		t.Fatal(err)
	}
	change(&response)
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	tick.Response = raw
}

func liveCheckObject(t *testing.T, object map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := object[key]
	if !ok {
		t.Fatalf("missing object %q", key)
	}
	child, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%q has type %T", key, value)
	}
	return child
}

func TestLiveCheckAcceptsThreeTicksAndExpectedCount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "valid.jsonl.gz")
	writeLiveCheckRecording(t, path, validLiveCheckRecording(t, 3))
	for _, options := range [][]string{nil, {"-ticks", "3"}, {"-ticks=3"}, {"--ticks", "3"}} {
		code, output, errorOutput := runLiveCheck(t, path, options...)
		if code != 0 {
			t.Fatalf("options %v: code=%d stdout=%s stderr=%s", options, code, output, errorOutput)
		}
		if output != "live recording ticks: 3\nmismatches: 0\n" {
			t.Fatalf("options %v: output=%q", options, output)
		}
	}
	code, output, errorOutput := runLiveCheck(t, path, "-ticks", "4")
	if code != 1 {
		t.Fatalf("wrong expected count: code=%d stdout=%s stderr=%s", code, output, errorOutput)
	}
	for _, want := range []string{"tick_count", "expected tick count", "live recording ticks: 3", "mismatches: 1"} {
		if !strings.Contains(output, want) {
			t.Errorf("wrong expected count output missing %q:\n%s", want, output)
		}
	}
}

func TestLiveCheckAcceptsSoftwareAndCardBrainKinds(t *testing.T) {
	for _, kind := range []string{"software", "card"} {
		t.Run(kind, func(t *testing.T) {
			recording := validLiveCheckRecording(t, 1)
			recording.Header.Brain = kind
			path := filepath.Join(t.TempDir(), "brain-kind.jsonl.gz")
			writeLiveCheckRecording(t, path, recording)
			code, output, errorOutput := runLiveCheck(t, path)
			if code != 0 || output != "live recording ticks: 1\nmismatches: 0\n" {
				t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
			}
		})
	}
}

func TestLiveCheckRejectsRecordingAndHeaderProblems(t *testing.T) {
	tests := []struct {
		name           string
		mutate         func(*record.Recording)
		cut            bool
		options        []string
		want           string
		wantMismatches int
	}{
		{name: "cut", cut: true, want: "cut", wantMismatches: 1},
		{name: "wrong_expected_tick_count", options: []string{"-ticks", "4"}, want: "tick_count", wantMismatches: 1},
		{name: "lost_tick", mutate: func(recording *record.Recording) {
			recording.Lost = 1
			recording.Ticks[0].Lost = 1
		}, want: "lost_ticks", wantMismatches: 1},
		{name: "lost_footer", mutate: func(recording *record.Recording) {
			recording.Lost = 1
		}, want: "lost_ticks", wantMismatches: 1},
		{name: "empty", mutate: func(recording *record.Recording) {
			recording.Ticks = nil
		}, want: "empty recording", wantMismatches: 1},
		{name: "wrong_input_group_count", mutate: func(recording *record.Recording) {
			recording.Header.InputGroups = flyclient.MaxGroups - 1
		}, want: "input_groups", wantMismatches: 1},
		{name: "wrong_actual_group_count", mutate: func(recording *record.Recording) {
			recording.Header.Groups = recording.Header.Groups[:flyclient.MaxGroups-1]
		}, want: "input_groups", wantMismatches: 1},
		{name: "nonempty_group_zero", mutate: func(recording *record.Recording) {
			recording.Header.Groups[0] = []uint32{900001}
		}, want: "groups[0]", wantMismatches: 1},
		{name: "zero_header_steps", mutate: func(recording *record.Recording) {
			recording.Header.StepsPerTick = 0
		}, want: "steps_per_tick", wantMismatches: 4},
		{name: "negative_header_steps", mutate: func(recording *record.Recording) {
			recording.Header.StepsPerTick = -1
		}, want: "steps_per_tick", wantMismatches: 4},
		{name: "readout_count_mismatch", mutate: func(recording *record.Recording) {
			recording.Header.ReadoutCells++
		}, want: "readout_cells", wantMismatches: 1},
		{name: "empty_brain_kind", mutate: func(recording *record.Recording) {
			recording.Header.Brain = ""
		}, want: "header: brain:", wantMismatches: 1},
		{name: "live_brain_kind", mutate: func(recording *record.Recording) {
			recording.Header.Brain = "live"
		}, want: "header: brain:", wantMismatches: 1},
		{name: "unknown_brain_kind", mutate: func(recording *record.Recording) {
			recording.Header.Brain = "unknown"
		}, want: "header: brain:", wantMismatches: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recording := validLiveCheckRecording(t, 3)
			if test.mutate != nil {
				test.mutate(recording)
			}
			path := filepath.Join(t.TempDir(), "recording.jsonl.gz")
			writeLiveCheckRecording(t, path, recording)
			if test.cut {
				path = cutLiveCheckFile(t, path)
			}
			code, output, errorOutput := runLiveCheck(t, path, test.options...)
			if code != 1 {
				t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
			}
			if !strings.Contains(output, test.want) || !strings.Contains(output, fmt.Sprintf("mismatches: %d\n", test.wantMismatches)) {
				t.Fatalf("output missing %q or count %d:\n%s", test.want, test.wantMismatches, output)
			}
		})
	}
}

func TestLiveCheckRejectsTickProblems(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *record.Tick)
		want   string
	}{
		{name: "short_strengths", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Input.Strengths = tick.Input.Strengths[:flyclient.MaxGroups-1]
		}, want: "input.strengths"},
		{name: "long_strengths", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Input.Strengths = append(tick.Input.Strengths, 0)
		}, want: "input.strengths"},
		{name: "negative_strength", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Input.Strengths[1] = -0.5
		}, want: "input.strengths[1]"},
		{name: "nonzero_group_zero", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Input.Strengths[0] = 0.5
		}, want: "input.strengths[0]"},
		{name: "zero_input_steps", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Input.Steps = 0
		}, want: "input.steps"},
		{name: "negative_input_steps", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Input.Steps = -1
		}, want: "input.steps"},
		{name: "wrong_input_steps", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Input.Steps = 21
		}, want: "input.steps"},
		{name: "stored_request_mismatch", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Request.Inputs[1]++
		}, want: "request"},
		{name: "unsuccessful_response", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.OK = false })
		}, want: "response.ok"},
		{name: "error_response", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.Error = "synthetic failure" })
		}, want: "response.error"},
		{name: "error_type_response", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.Type = "error" })
		}, want: "response.type"},
		{name: "zero_steps_done", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.StepsDone = 0 })
		}, want: "response.steps_done"},
		{name: "short_steps_done", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.StepsDone = 19 })
		}, want: "response.steps_done"},
		{name: "wrong_steps_done", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.StepsDone = 21 })
		}, want: "response.steps_done"},
		{name: "missing_cell_ids", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.CellIDs = nil })
		}, want: "response.cell_ids"},
		{name: "reordered_cell_ids", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) {
				response.CellIDs[0], response.CellIDs[1] = response.CellIDs[1], response.CellIDs[0]
			})
		}, want: "response.cell_ids"},
		{name: "different_cell_ids", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.CellIDs[0]++ })
		}, want: "response.cell_ids"},
		{name: "short_counts", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.Counts = response.Counts[:2] })
		}, want: "response.counts"},
		{name: "long_counts", mutate: func(t *testing.T, tick *record.Tick) {
			changeLiveCheckResponse(t, tick, func(response *flyclient.Response) { response.Counts = append(response.Counts, 99) })
		}, want: "response.counts"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recording := validLiveCheckRecording(t, 1)
			test.mutate(t, &recording.Ticks[0])
			path := filepath.Join(t.TempDir(), "tick.jsonl.gz")
			writeLiveCheckRecording(t, path, recording)
			code, output, errorOutput := runLiveCheck(t, path)
			if code != 1 {
				t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
			}
			for _, want := range []string{"tick 1:", test.want, "mismatches: 1\n"} {
				if !strings.Contains(output, want) {
					t.Errorf("output missing %q:\n%s", want, output)
				}
			}
		})
	}
}

func TestLiveCheckRejectsExtrasProblems(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *record.Tick)
		want   string
	}{
		{name: "missing_extras", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Extras = nil
		}, want: "extras"},
		{name: "post_position_missing", mutate: func(_ *testing.T, tick *record.Tick) {
			delete(tick.Extras, "position")
		}, want: "extras.position"},
		{name: "post_position_wrong_type", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Extras["position"] = "bad"
		}, want: "extras.position"},
		{name: "post_position_wrong_length", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Extras["position"] = []any{1.0, 2.0}
		}, want: "extras.position"},
		{name: "post_health_missing", mutate: func(_ *testing.T, tick *record.Tick) {
			delete(tick.Extras, "health")
		}, want: "extras.health"},
		{name: "post_health_wrong_type", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Extras["health"] = "20"
		}, want: "extras.health"},
		{name: "post_hunger_missing", mutate: func(_ *testing.T, tick *record.Tick) {
			delete(tick.Extras, "hunger")
		}, want: "extras.hunger"},
		{name: "post_hunger_wrong_type", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Extras["hunger"] = "10"
		}, want: "extras.hunger"},
		{name: "keys_missing", mutate: func(_ *testing.T, tick *record.Tick) {
			delete(tick.Extras, "keys")
		}, want: "extras.keys"},
		{name: "keys_wrong_type", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Extras["keys"] = "bad"
		}, want: "extras.keys"},
		{name: "forward_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "keys"), "forward")
		}, want: "extras.keys.forward"},
		{name: "forward_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["forward"] = "1"
		}, want: "extras.keys.forward"},
		{name: "forward_below_range", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["forward"] = -1.01
		}, want: "extras.keys.forward"},
		{name: "forward_above_range", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["forward"] = 1.01
		}, want: "extras.keys.forward"},
		{name: "left_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "keys"), "left")
		}, want: "extras.keys.left"},
		{name: "left_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["left"] = "0"
		}, want: "extras.keys.left"},
		{name: "left_below_range", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["left"] = -1.01
		}, want: "extras.keys.left"},
		{name: "left_above_range", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["left"] = 1.01
		}, want: "extras.keys.left"},
		{name: "key_yaw_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "keys"), "yaw")
		}, want: "extras.keys.yaw"},
		{name: "key_yaw_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["yaw"] = "1"
		}, want: "extras.keys.yaw"},
		{name: "key_pitch_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "keys"), "pitch")
		}, want: "extras.keys.pitch"},
		{name: "key_pitch_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["pitch"] = "0"
		}, want: "extras.keys.pitch"},
		{name: "jump_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "keys"), "jump")
		}, want: "extras.keys.jump"},
		{name: "jump_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["jump"] = 1
		}, want: "extras.keys.jump"},
		{name: "sprint_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "keys"), "sprint")
		}, want: "extras.keys.sprint"},
		{name: "sprint_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "keys")["sprint"] = "true"
		}, want: "extras.keys.sprint"},
		{name: "pre_tick_missing", mutate: func(_ *testing.T, tick *record.Tick) {
			delete(tick.Extras, "pre_tick")
		}, want: "extras.pre_tick"},
		{name: "pre_tick_wrong_type", mutate: func(_ *testing.T, tick *record.Tick) {
			tick.Extras["pre_tick"] = "bad"
		}, want: "extras.pre_tick"},
		{name: "pre_position_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "pre_tick"), "position")
		}, want: "extras.pre_tick.position"},
		{name: "pre_position_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "pre_tick")["position"] = "bad"
		}, want: "extras.pre_tick.position"},
		{name: "pre_position_wrong_length", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "pre_tick")["position"] = []any{1.0, 2.0}
		}, want: "extras.pre_tick.position"},
		{name: "pre_health_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "pre_tick"), "health")
		}, want: "extras.pre_tick.health"},
		{name: "pre_health_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "pre_tick")["health"] = "20"
		}, want: "extras.pre_tick.health"},
		{name: "pre_hunger_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "pre_tick"), "hunger")
		}, want: "extras.pre_tick.hunger"},
		{name: "pre_hunger_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "pre_tick")["hunger"] = "10"
		}, want: "extras.pre_tick.hunger"},
		{name: "pre_yaw_missing", mutate: func(t *testing.T, tick *record.Tick) {
			delete(liveCheckObject(t, tick.Extras, "pre_tick"), "yaw")
		}, want: "extras.pre_tick.yaw"},
		{name: "pre_yaw_wrong_type", mutate: func(t *testing.T, tick *record.Tick) {
			liveCheckObject(t, tick.Extras, "pre_tick")["yaw"] = "1"
		}, want: "extras.pre_tick.yaw"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recording := validLiveCheckRecording(t, 1)
			test.mutate(t, &recording.Ticks[0])
			path := filepath.Join(t.TempDir(), "extras.jsonl.gz")
			writeLiveCheckRecording(t, path, recording)
			code, output, errorOutput := runLiveCheck(t, path)
			if code != 1 {
				t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
			}
			for _, want := range []string{"tick 1:", test.want, "mismatches: 1\n"} {
				if !strings.Contains(output, want) {
					t.Errorf("output missing %q:\n%s", want, output)
				}
			}
		})
	}
}

func TestLiveCheckRejectsNonFiniteFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*record.Tick)
		want   string
	}{
		{name: "input_nan", mutate: func(tick *record.Tick) {
			tick.Input.Strengths[1] = math.NaN()
		}, want: "input.strengths[1]"},
		{name: "input_infinite", mutate: func(tick *record.Tick) {
			tick.Input.Strengths[1] = math.Inf(1)
		}, want: "input.strengths[1]"},
		{name: "post_position_nan", mutate: func(tick *record.Tick) {
			tick.Extras["position"].([]any)[1] = math.NaN()
		}, want: "extras.position"},
		{name: "post_health_infinite", mutate: func(tick *record.Tick) {
			tick.Extras["health"] = math.Inf(1)
		}, want: "extras.health"},
		{name: "post_hunger_nan", mutate: func(tick *record.Tick) {
			tick.Extras["hunger"] = math.NaN()
		}, want: "extras.hunger"},
		{name: "pre_position_infinite", mutate: func(tick *record.Tick) {
			tick.Extras["pre_tick"].(map[string]any)["position"].([]any)[2] = math.Inf(1)
		}, want: "extras.pre_tick.position"},
		{name: "pre_health_nan", mutate: func(tick *record.Tick) {
			tick.Extras["pre_tick"].(map[string]any)["health"] = math.NaN()
		}, want: "extras.pre_tick.health"},
		{name: "pre_hunger_infinite", mutate: func(tick *record.Tick) {
			tick.Extras["pre_tick"].(map[string]any)["hunger"] = math.Inf(1)
		}, want: "extras.pre_tick.hunger"},
		{name: "pre_yaw_nan", mutate: func(tick *record.Tick) {
			tick.Extras["pre_tick"].(map[string]any)["yaw"] = math.NaN()
		}, want: "extras.pre_tick.yaw"},
		{name: "forward_nan", mutate: func(tick *record.Tick) {
			tick.Extras["keys"].(map[string]any)["forward"] = math.NaN()
		}, want: "extras.keys.forward"},
		{name: "left_infinite", mutate: func(tick *record.Tick) {
			tick.Extras["keys"].(map[string]any)["left"] = math.Inf(1)
		}, want: "extras.keys.left"},
		{name: "key_yaw_nan", mutate: func(tick *record.Tick) {
			tick.Extras["keys"].(map[string]any)["yaw"] = math.NaN()
		}, want: "extras.keys.yaw"},
		{name: "pitch_infinite", mutate: func(tick *record.Tick) {
			tick.Extras["keys"].(map[string]any)["pitch"] = math.Inf(1)
		}, want: "extras.keys.pitch"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recording := validLiveCheckRecording(t, 1)
			test.mutate(&recording.Ticks[0])
			var output bytes.Buffer
			if code := checkLiveRecording(recording, 0, &output); code != 1 {
				t.Fatalf("code=%d output=%s", code, output.String())
			}
			if !strings.Contains(output.String(), test.want) || !strings.Contains(output.String(), "mismatches: 1\n") {
				t.Fatalf("output missing %q:\n%s", test.want, output.String())
			}
		})
	}
}

func TestLiveCheckRejectsUndecodableResponseWithoutPanic(t *testing.T) {
	for _, response := range []json.RawMessage{nil, json.RawMessage("{"), json.RawMessage("null")} {
		recording := validLiveCheckRecording(t, 1)
		recording.Ticks[0].Response = response
		var output bytes.Buffer
		if code := checkLiveRecording(recording, 0, &output); code != 1 {
			t.Fatalf("response %q: code=%d output=%s", response, code, output.String())
		}
		if !strings.Contains(output.String(), "response") || !strings.Contains(output.String(), "mismatches: 1\n") {
			t.Fatalf("response %q: output=%s", response, output.String())
		}
	}
}

func TestLiveCheckCountsOneFailurePerTickAndPerLevel(t *testing.T) {
	t.Run("several_defects_one_tick", func(t *testing.T) {
		recording := validLiveCheckRecording(t, 1)
		recording.Ticks[0].Input.Strengths[1] = -1
		recording.Ticks[0].Request.Steps = 99
		changeLiveCheckResponse(t, &recording.Ticks[0], func(response *flyclient.Response) { response.OK = false })
		path := filepath.Join(t.TempDir(), "several.jsonl.gz")
		writeLiveCheckRecording(t, path, recording)
		code, output, errorOutput := runLiveCheck(t, path)
		if code != 1 || !strings.Contains(output, "tick 1:") || !strings.Contains(output, "mismatches: 1\n") {
			t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
		}
	})
	t.Run("multiple_failed_ticks", func(t *testing.T) {
		recording := validLiveCheckRecording(t, 3)
		recording.Ticks[0].Input.Strengths[1] = -1
		recording.Ticks[2].Extras["health"] = "bad"
		path := filepath.Join(t.TempDir(), "multiple.jsonl.gz")
		writeLiveCheckRecording(t, path, recording)
		code, output, errorOutput := runLiveCheck(t, path)
		if code != 1 || !strings.Contains(output, "tick 1:") || !strings.Contains(output, "tick 3:") || !strings.Contains(output, "mismatches: 2\n") {
			t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
		}
	})
	t.Run("header_and_recording_levels", func(t *testing.T) {
		recording := validLiveCheckRecording(t, 1)
		recording.Header.InputGroups = flyclient.MaxGroups - 1
		recording.Header.Groups = recording.Header.Groups[:flyclient.MaxGroups-1]
		recording.Header.ReadoutCells++
		recording.Lost = 1
		path := filepath.Join(t.TempDir(), "levels.jsonl.gz")
		writeLiveCheckRecording(t, path, recording)
		code, output, errorOutput := runLiveCheck(t, cutLiveCheckFile(t, path), "-ticks", "2")
		if code != 1 {
			t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
		}
		for _, want := range []string{"input_groups", "readout_cells", "cut", "lost_ticks", "tick_count", "mismatches: 5\n"} {
			if !strings.Contains(output, want) {
				t.Errorf("output missing %q:\n%s", want, output)
			}
		}
	})
}

func TestLiveCheckAcceptsKeyRangeBoundaries(t *testing.T) {
	recording := validLiveCheckRecording(t, 1)
	keys := liveCheckObject(t, recording.Ticks[0].Extras, "keys")
	keys["forward"] = -1.0
	keys["left"] = 1.0
	path := filepath.Join(t.TempDir(), "boundaries.jsonl.gz")
	writeLiveCheckRecording(t, path, recording)
	code, output, errorOutput := runLiveCheck(t, path)
	if code != 0 || output != "live recording ticks: 1\nmismatches: 0\n" {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, output, errorOutput)
	}
}

func TestLiveCheckRejectsBadArguments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "valid.jsonl.gz")
	writeLiveCheckRecording(t, path, validLiveCheckRecording(t, 1))
	tests := [][]string{
		{"livecheck"},
		{"livecheck", path, "-ticks"},
		{"livecheck", path, "-ticks", "0"},
		{"livecheck", path, "-ticks", "-2"},
		{"livecheck", path, "-ticks", "nope"},
		{"livecheck", path, "-ticks", "1", "extra"},
		{"livecheck", path, "-addr", "unused"},
	}
	for _, args := range tests {
		var output, errorOutput bytes.Buffer
		if code := run(args, &output, &errorOutput); code != 2 {
			t.Errorf("args %v: code=%d stdout=%s stderr=%s", args, code, output.String(), errorOutput.String())
		}
	}
}
