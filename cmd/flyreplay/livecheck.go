package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

type liveIssue struct {
	field  string
	detail string
}

func liveIssuef(field, format string, args ...any) liveIssue {
	return liveIssue{field: field, detail: fmt.Sprintf(format, args...)}
}

func parseLiveCheckArgs(args []string) (string, int, error) {
	var path string
	expectedTicks := 0
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "-ticks" || argument == "--ticks":
			if index+1 >= len(args) {
				return "", 0, fmt.Errorf("%s needs a value", argument)
			}
			index++
			parsed, err := parseLiveTickCount(args[index])
			if err != nil {
				return "", 0, err
			}
			expectedTicks = parsed
		case strings.HasPrefix(argument, "-ticks="):
			parsed, err := parseLiveTickCount(strings.TrimPrefix(argument, "-ticks="))
			if err != nil {
				return "", 0, err
			}
			expectedTicks = parsed
		case strings.HasPrefix(argument, "--ticks="):
			parsed, err := parseLiveTickCount(strings.TrimPrefix(argument, "--ticks="))
			if err != nil {
				return "", 0, err
			}
			expectedTicks = parsed
		case strings.HasPrefix(argument, "-"):
			return "", 0, fmt.Errorf("unknown livecheck option %q", argument)
		case path == "":
			path = argument
		default:
			return "", 0, fmt.Errorf("unexpected argument %q", argument)
		}
	}
	if path == "" {
		return "", 0, fmt.Errorf("usage: flyreplay livecheck FILE [-ticks N]")
	}
	return path, expectedTicks, nil
}

func parseLiveTickCount(value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid ticks %q: %w", value, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("ticks must be positive, got %d", parsed)
	}
	return parsed, nil
}

func liveCheck(path string, expectedTicks int, output io.Writer) (int, error) {
	if expectedTicks < 0 {
		return 2, fmt.Errorf("ticks must be positive")
	}
	recording, err := record.Read(path)
	if err != nil {
		return 2, err
	}
	if recording == nil {
		return 2, fmt.Errorf("recording has no complete header")
	}
	return checkLiveRecording(recording, expectedTicks, output), nil
}

func checkLiveRecording(recording *record.Recording, expectedTicks int, output io.Writer) int {
	if recording == nil {
		fmt.Fprintln(output, "recording: header: missing recording")
		fmt.Fprintln(output, "live recording ticks: 0")
		fmt.Fprintln(output, "mismatches: 1")
		return 1
	}

	mismatches := 0
	tickHasLoss := false
	for _, tick := range recording.Ticks {
		if tick.Lost != 0 {
			tickHasLoss = true
			break
		}
	}

	var recordingIssues []liveIssue
	if recording.Cut {
		recordingIssues = append(recordingIssues, liveIssuef("cut", "recording is cut"))
	}
	if recording.Lost != 0 && !tickHasLoss {
		recordingIssues = append(recordingIssues, liveIssuef("lost_ticks", "recording has %d lost ticks", recording.Lost))
	}
	if len(recording.Ticks) == 0 {
		recordingIssues = append(recordingIssues, liveIssuef("ticks", "empty recording"))
	}
	if expectedTicks > 0 && len(recording.Ticks) != expectedTicks {
		recordingIssues = append(recordingIssues, liveIssuef("tick_count", "got %d ticks, want %d (expected tick count mismatch)", len(recording.Ticks), expectedTicks))
	}

	var headerIssues []liveIssue
	if recording.Header.Format == "" {
		headerIssues = append(headerIssues, liveIssuef("format", "missing complete header"))
	} else {
		headerIssues = validateLiveHeader(recording.Header)
	}

	for _, issue := range headerIssues {
		fmt.Fprintf(output, "header: %s: %s\n", issue.field, issue.detail)
	}
	mismatches += len(headerIssues)
	for _, issue := range recordingIssues {
		fmt.Fprintf(output, "recording: %s: %s\n", issue.field, issue.detail)
	}
	mismatches += len(recordingIssues)

	for index, tick := range recording.Ticks {
		issues := validateLiveTick(tick, recording.Header)
		if len(issues) == 0 {
			continue
		}
		mismatches++
		for _, issue := range issues {
			fmt.Fprintf(output, "tick %d: %s: %s\n", index+1, issue.field, issue.detail)
		}
	}

	fmt.Fprintf(output, "live recording ticks: %d\n", len(recording.Ticks))
	fmt.Fprintf(output, "mismatches: %d\n", mismatches)
	if mismatches != 0 {
		return 1
	}
	return 0
}

func validateLiveHeader(header record.Header) []liveIssue {
	var issues []liveIssue
	if header.Brain != "software" && header.Brain != "card" {
		issues = append(issues, liveIssuef("brain", "got %q, want %q or %q", header.Brain, "software", "card"))
	}
	if header.InputGroups != flyclient.MaxGroups || len(header.Groups) != flyclient.MaxGroups {
		issues = append(issues, liveIssuef("input_groups", "got input_groups=%d and groups=%d, want %d", header.InputGroups, len(header.Groups), flyclient.MaxGroups))
	}
	if len(header.Groups) > 0 && len(header.Groups[0]) != 0 {
		issues = append(issues, liveIssuef("groups[0]", "group 0 must have an empty cell list"))
	}
	if header.StepsPerTick <= 0 {
		issues = append(issues, liveIssuef("steps_per_tick", "got %d, want a positive value", header.StepsPerTick))
	}
	if header.ReadoutCells != len(header.Readout) {
		issues = append(issues, liveIssuef("readout_cells", "got count %d for %d readout cells", header.ReadoutCells, len(header.Readout)))
	}
	return issues
}

func validateLiveTick(tick record.Tick, header record.Header) []liveIssue {
	var issues []liveIssue
	if tick.Lost != 0 {
		issues = append(issues, liveIssuef("lost_ticks", "recorded tick has %d preceding lost ticks", tick.Lost))
	}
	strengths := tick.Input.Strengths
	if len(strengths) != flyclient.MaxGroups {
		issues = append(issues, liveIssuef("input.strengths", "got %d groups, want %d", len(strengths), flyclient.MaxGroups))
	}
	for index, strength := range strengths {
		if !finiteLiveNumber(strength) || strength < 0 {
			issues = append(issues, liveIssuef(fmt.Sprintf("input.strengths[%d]", index), "got %v, want a finite nonnegative number", strength))
		}
	}
	if len(strengths) > 0 && strengths[0] != 0 {
		issues = append(issues, liveIssuef("input.strengths[0]", "group 0 strength must be zero, got %v", strengths[0]))
	}
	if tick.Input.Steps <= 0 || tick.Input.Steps != header.StepsPerTick {
		issues = append(issues, liveIssuef("input.steps", "got %d, want positive header steps %d", tick.Input.Steps, header.StepsPerTick))
	}

	expectedRequest, requestErr := flyclient.NewRequest(tick.Input)
	if requestErr != nil {
		issues = append(issues, liveIssuef("request", "cannot derive request from input: %v", requestErr))
	} else if !reflect.DeepEqual(expectedRequest, tick.Request) {
		issues = append(issues, liveIssuef("request", "stored request does not equal flyclient.NewRequest(input)"))
	}

	if len(tick.Response) == 0 {
		issues = append(issues, liveIssuef("response", "missing response"))
	} else {
		var response flyclient.Response
		if err := json.Unmarshal(tick.Response, &response); err != nil {
			issues = append(issues, liveIssuef("response", "decode failed: %v", err))
		} else {
			if response.Type == "error" {
				issues = append(issues, liveIssuef("response.type", "response has error type"))
			}
			if !response.OK {
				issues = append(issues, liveIssuef("response.ok", "response is unsuccessful"))
			}
			if response.Error != "" {
				issues = append(issues, liveIssuef("response.error", "%s", response.Error))
			}
			if tick.Input.Steps < 0 || uint64(tick.Input.Steps) != uint64(response.StepsDone) {
				issues = append(issues, liveIssuef("response.steps_done", "got %d, want input steps %d", response.StepsDone, tick.Input.Steps))
			}
			if !equalLiveCellIDs(response.CellIDs, header.Readout) {
				issues = append(issues, liveIssuef("response.cell_ids", "response cell IDs do not equal header readout order"))
			}
			if len(response.Counts) != len(response.CellIDs) {
				issues = append(issues, liveIssuef("response.counts", "got %d counts for %d cell IDs", len(response.Counts), len(response.CellIDs)))
			}
		}
	}

	issues = append(issues, validateLiveExtras(tick.Extras)...)
	return issues
}

func equalLiveCellIDs(left, right []uint32) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func validateLiveExtras(extras map[string]any) []liveIssue {
	if extras == nil {
		return []liveIssue{liveIssuef("extras", "missing extras")}
	}
	var issues []liveIssue
	validateLivePositionField(extras, "position", "extras.position", &issues)
	validateLiveNumberField(extras, "health", "extras.health", &issues)
	validateLiveNumberField(extras, "hunger", "extras.hunger", &issues)

	keysValue, ok := extras["keys"]
	if !ok {
		issues = append(issues, liveIssuef("extras.keys", "missing keys"))
	} else if keys, ok := liveObject(keysValue); !ok {
		issues = append(issues, liveIssuef("extras.keys", "keys must be an object"))
	} else {
		validateLiveKeyNumber(keys, "forward", &issues)
		validateLiveKeyNumber(keys, "left", &issues)
		validateLiveKeyNumber(keys, "yaw", &issues)
		validateLiveKeyNumber(keys, "pitch", &issues)
		validateLiveBoolField(keys, "jump", "extras.keys.jump", &issues)
		validateLiveBoolField(keys, "sprint", "extras.keys.sprint", &issues)
	}

	preValue, ok := extras["pre_tick"]
	if !ok {
		issues = append(issues, liveIssuef("extras.pre_tick", "missing pre-tick state"))
	} else if pre, ok := liveObject(preValue); !ok {
		issues = append(issues, liveIssuef("extras.pre_tick", "pre_tick must be an object"))
	} else {
		validateLivePositionField(pre, "position", "extras.pre_tick.position", &issues)
		validateLiveNumberField(pre, "health", "extras.pre_tick.health", &issues)
		validateLiveNumberField(pre, "hunger", "extras.pre_tick.hunger", &issues)
		validateLiveNumberField(pre, "yaw", "extras.pre_tick.yaw", &issues)
	}
	return issues
}

func validateLivePositionField(object map[string]any, key, path string, issues *[]liveIssue) {
	value, ok := object[key]
	if !ok {
		*issues = append(*issues, liveIssuef(path, "missing position"))
		return
	}
	values, ok := liveNumberList(value)
	if !ok || len(values) != 3 {
		*issues = append(*issues, liveIssuef(path, "position must contain exactly three finite numbers"))
		return
	}
	for index, value := range values {
		if !finiteLiveNumber(value) {
			*issues = append(*issues, liveIssuef(fmt.Sprintf("%s[%d]", path, index), "position must contain finite numbers"))
			return
		}
	}
}

func validateLiveNumberField(object map[string]any, key, path string, issues *[]liveIssue) {
	value, ok := object[key]
	if !ok {
		*issues = append(*issues, liveIssuef(path, "missing numeric field"))
		return
	}
	if _, ok := liveFiniteNumber(value); !ok {
		*issues = append(*issues, liveIssuef(path, "must be a finite number"))
	}
}

func validateLiveKeyNumber(keys map[string]any, key string, issues *[]liveIssue) {
	path := "extras.keys." + key
	value, ok := keys[key]
	if !ok {
		*issues = append(*issues, liveIssuef(path, "missing numeric field"))
		return
	}
	number, ok := liveFiniteNumber(value)
	if !ok {
		*issues = append(*issues, liveIssuef(path, "must be a finite number"))
		return
	}
	if (key == "forward" || key == "left") && (number < -1 || number > 1) {
		*issues = append(*issues, liveIssuef(path, "must be within [-1,1], got %v", number))
	}
}

func validateLiveBoolField(object map[string]any, key, path string, issues *[]liveIssue) {
	value, ok := object[key]
	if !ok {
		*issues = append(*issues, liveIssuef(path, "missing boolean field"))
		return
	}
	if _, ok := value.(bool); !ok {
		*issues = append(*issues, liveIssuef(path, "must be boolean"))
	}
}

func liveObject(value any) (map[string]any, bool) {
	object, ok := value.(map[string]any)
	if !ok || object == nil {
		return nil, false
	}
	return object, true
}

func liveFiniteNumber(value any) (float64, bool) {
	number, ok := liveNumber(value)
	if !ok || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	return number, true
}

func finiteLiveNumber(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func liveNumber(value any) (float64, bool) {
	switch number := value.(type) {
	case float64:
		return number, true
	case float32:
		return float64(number), true
	case int:
		return float64(number), true
	case int8:
		return float64(number), true
	case int16:
		return float64(number), true
	case int32:
		return float64(number), true
	case int64:
		return float64(number), true
	case uint:
		return float64(number), true
	case uint8:
		return float64(number), true
	case uint16:
		return float64(number), true
	case uint32:
		return float64(number), true
	case uint64:
		return float64(number), true
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

func liveNumberList(value any) ([]float64, bool) {
	if value == nil {
		return nil, false
	}
	reflected := reflect.ValueOf(value)
	if reflected.Kind() != reflect.Slice && reflected.Kind() != reflect.Array {
		return nil, false
	}
	if reflected.Type().Elem().Kind() == reflect.Uint8 {
		return nil, false
	}
	values := make([]float64, reflected.Len())
	for index := 0; index < reflected.Len(); index++ {
		number, ok := liveNumber(reflected.Index(index).Interface())
		if !ok {
			return nil, false
		}
		values[index] = number
	}
	return values, true
}
