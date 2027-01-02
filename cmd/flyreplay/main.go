package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: flyreplay info FILE | flyreplay check FILE -addr HOST:PORT | flyreplay pace FILE -addr HOST:PORT [-rate TICKS_PER_SECOND]")
		return 2
	}
	switch args[0] {
	case "info":
		if len(args) != 2 {
			fmt.Fprintln(stderr, "usage: flyreplay info FILE")
			return 2
		}
		if err := printInfo(args[1], stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	case "check":
		path, address, err := parseCheckArgs(args[1:])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		code, err := check(path, address, stdout)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return code
	case "pace":
		path, address, rate, err := parsePaceArgs(args[1:])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		code, err := pace(path, address, rate, stdout)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return code
	case "livecheck":
		path, expectedTicks, err := parseLiveCheckArgs(args[1:])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		code, err := liveCheck(path, expectedTicks, stdout)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return code
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		return 2
	}
}

func printInfo(path string, output io.Writer) error {
	recording, err := record.Read(path)
	if err != nil {
		return err
	}
	var totalSteps, totalSpikes, lateTicks, learningSteps, newLives uint64
	var slowest float64
	for _, tick := range recording.Ticks {
		response, err := responseFromTick(tick)
		if err != nil {
			return err
		}
		steps := uint64(response.StepsDone)
		if steps == 0 {
			steps = uint64(recording.Header.StepsPerTick)
		}
		totalSteps += steps
		totalSpikes += response.TickSpikes
		if response.Late {
			lateTicks++
		}
		if response.DurationMS > slowest {
			slowest = response.DurationMS
		}
		if tick.Input.Learn || response.Learn {
			learningSteps++
		}
		if tick.Input.NewLife || response.NewLife {
			newLives++
		}
	}
	covered := time.Duration(totalSteps) * time.Second / flyclient.StepsPerSecond
	fmt.Fprintf(output, "ticks: %d\n", len(recording.Ticks))
	fmt.Fprintf(output, "time covered: %s\n", covered)
	fmt.Fprintf(output, "late ticks: %d\n", lateTicks)
	fmt.Fprintf(output, "slowest tick: %.3fms\n", slowest)
	fmt.Fprintf(output, "total spikes: %d\n", totalSpikes)
	fmt.Fprintf(output, "learning steps: %d\n", learningSteps)
	fmt.Fprintf(output, "new lives: %d\n", newLives)
	fmt.Fprintf(output, "cut: %t\n", recording.Cut)
	fmt.Fprintf(output, "lost ticks: %d\n", recording.Lost)
	return nil
}

func responseFromTick(tick record.Tick) (flyclient.Response, error) {
	if len(tick.Response) == 0 {
		return flyclient.Response{}, fmt.Errorf("tick has no response")
	}
	var response flyclient.Response
	if err := json.Unmarshal(tick.Response, &response); err != nil {
		return flyclient.Response{}, fmt.Errorf("decode tick response: %w", err)
	}
	return response, nil
}

func parseCheckArgs(args []string) (string, string, error) {
	var path, address string
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "-addr" || argument == "--addr":
			if index+1 >= len(args) {
				return "", "", fmt.Errorf("%s needs a value", argument)
			}
			index++
			address = args[index]
		case strings.HasPrefix(argument, "-addr="):
			address = strings.TrimPrefix(argument, "-addr=")
		case strings.HasPrefix(argument, "--addr="):
			address = strings.TrimPrefix(argument, "--addr=")
		case strings.HasPrefix(argument, "-"):
			return "", "", fmt.Errorf("unknown check option %q", argument)
		case path == "":
			path = argument
		default:
			return "", "", fmt.Errorf("unexpected argument %q", argument)
		}
	}
	if path == "" || address == "" {
		return "", "", fmt.Errorf("usage: flyreplay check FILE -addr HOST:PORT")
	}
	return path, address, nil
}

func check(path, address string, output io.Writer) (int, error) {
	recording, err := record.Read(path)
	if err != nil {
		return 2, err
	}
	if recording.Lost != 0 {
		fmt.Fprintf(output, "recording has %d lost ticks; replay is incomplete\n", recording.Lost)
		return 1, nil
	}
	if recording.Header.Format == "" {
		return 2, fmt.Errorf("recording has no complete header")
	}
	client, err := flyclient.Connect(context.Background(), address, flyclient.Config{
		Seed: recording.Header.Seed, Groups: recording.Header.Groups,
		Readout: recording.Header.Readout, Steps: recording.Header.StepsPerTick,
		Timeout: 30 * time.Second,
	})
	if err != nil {
		return 2, err
	}
	defer client.Close()
	mismatches := 0
	for index, tick := range recording.Ticks {
		expectedRequest, requestErr := flyclient.NewRequest(tick.Input)
		requestMismatch := requestErr != nil || !reflect.DeepEqual(expectedRequest, tick.Request)
		actual, err := client.TickRequest(context.Background(), tick.Request)
		if err != nil {
			return 2, fmt.Errorf("replay tick %d: %w", index+1, err)
		}
		actualRaw, err := actual.Encoded()
		if err != nil {
			return 2, err
		}
		equal, err := equalResponse(tick.Response, actualRaw)
		if err != nil {
			return 2, fmt.Errorf("compare tick %d: %w", index+1, err)
		}
		if requestMismatch || !equal {
			mismatches++
			if mismatches == 1 {
				tickNumber := uint64(index + 1)
				if response, responseErr := responseFromTick(tick); responseErr == nil && response.Tick != 0 {
					tickNumber = response.Tick
				}
				if err := printFirstMismatch(output, tick, actualRaw, tickNumber, requestMismatch, equal); err != nil {
					return 2, err
				}
			}
		}
	}
	fmt.Fprintf(output, "mismatches: %d\n", mismatches)
	if mismatches != 0 {
		return 1, nil
	}
	return 0, nil
}

func equalResponse(recorded, actual json.RawMessage) (bool, error) {
	left, err := comparableJSON(recorded)
	if err != nil {
		return false, err
	}
	right, err := comparableJSON(actual)
	if err != nil {
		return false, err
	}
	return reflect.DeepEqual(left, right), nil
}

func comparableJSON(raw json.RawMessage) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("multiple JSON values")
		}
		return nil, err
	}
	return withoutTiming(value), nil
}

func withoutTiming(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, child := range typed {
			if key == "duration_ms" || key == "late" || key == "late_ticks" {
				continue
			}
			result[key] = withoutTiming(child)
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for index, child := range typed {
			result[index] = withoutTiming(child)
		}
		return result
	default:
		return value
	}
}

func printFirstMismatch(output io.Writer, tick record.Tick, actual json.RawMessage, tickNumber uint64, requestMismatch, responseEqual bool) error {
	fmt.Fprintf(output, "first mismatch at tick %d\n", tickNumber)
	if requestMismatch {
		fmt.Fprintln(output, "recorded input and wire request disagree")
	}
	if !responseEqual {
		fmt.Fprintln(output, "recorded and actual responses differ")
	}
	recordedJSON, err := json.MarshalIndent(tick, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(output, "recorded tick:")
	if _, err := output.Write(recordedJSON); err != nil {
		return err
	}
	fmt.Fprintln(output)
	var actualJSON bytes.Buffer
	if err := json.Indent(&actualJSON, actual, "", "  "); err != nil {
		return err
	}
	fmt.Fprintln(output, "actual response:")
	_, err = output.Write(actualJSON.Bytes())
	if err == nil {
		_, err = fmt.Fprintln(output)
	}
	return err
}
