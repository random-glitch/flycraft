package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

type fakePaceClock struct {
	now    time.Time
	sleeps []time.Duration
}

func (clock *fakePaceClock) Now() time.Time {
	return clock.now
}

func (clock *fakePaceClock) Sleep(duration time.Duration) {
	clock.sleeps = append(clock.sleeps, duration)
	clock.now = clock.now.Add(duration)
}

type fakePaceClient struct {
	clock     *fakePaceClock
	latencies []time.Duration
	late      map[int]bool
	requests  []flyclient.Request
	sendTimes []time.Time
}

func (client *fakePaceClient) TickRequest(_ context.Context, request flyclient.Request) (flyclient.Response, error) {
	index := len(client.requests)
	client.requests = append(client.requests, request)
	client.sendTimes = append(client.sendTimes, client.clock.now)
	latency := time.Duration(0)
	if index < len(client.latencies) {
		latency = client.latencies[index]
	}
	client.clock.now = client.clock.now.Add(latency)
	return flyclient.Response{OK: true, Late: client.late[index]}, nil
}

func (client *fakePaceClient) Close() error {
	return nil
}

func testPaceHeader() record.Header {
	return record.Header{
		Format: record.FormatName, Version: record.Version, Seed: 42,
		Brain: "software", StepsPerTick: 1, InputGroups: 1,
		Groups: [][]uint32{{}}, Readout: []uint32{},
	}
}

func makePaceTicks(count int) []record.Tick {
	ticks := make([]record.Tick, count)
	for index := range ticks {
		ticks[index].Request = flyclient.Request{
			Type: "tick", Inputs: []uint32{uint32(index + 1)}, Steps: 1,
		}
	}
	return ticks
}

func writePaceRecording(t *testing.T, path string, header record.Header, ticks []record.Tick) {
	t.Helper()
	writer, err := record.Create(path, header)
	if err != nil {
		t.Fatal(err)
	}
	for _, tick := range ticks {
		if err := writer.Write(tick); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

func writeLossyPaceRecording(t *testing.T, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	compressed := gzip.NewWriter(file)
	encoder := json.NewEncoder(compressed)
	if err := encoder.Encode(testPaceHeader()); err != nil {
		t.Fatal(err)
	}
	tick := record.Tick{Request: flyclient.Request{Type: "tick", Inputs: []uint32{0}, Steps: 1}, Lost: 1}
	if err := encoder.Encode(tick); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPaceAbsoluteScheduleAndContinuation(t *testing.T) {
	start := time.Unix(100, 0)
	clock := &fakePaceClock{now: start}
	ticks := makePaceTicks(4)
	for index := range ticks {
		ticks[index].Request.Learn = index%2 == 0
		ticks[index].Request.Forget = index == 2
	}
	client := &fakePaceClient{
		clock: clock,
		latencies: []time.Duration{
			10 * time.Millisecond,
			70 * time.Millisecond,
			5 * time.Millisecond,
			0,
		},
		late: map[int]bool{1: true},
	}
	stats, err := runPace(&record.Recording{Ticks: ticks}, client, 20, clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	wantSendTimes := []time.Time{
		start,
		start.Add(50 * time.Millisecond),
		start.Add(120 * time.Millisecond),
		start.Add(150 * time.Millisecond),
	}
	if len(client.requests) != len(ticks) || len(client.sendTimes) != len(ticks) {
		t.Fatalf("requests = %d, send times = %d, ticks = %d", len(client.requests), len(client.sendTimes), len(ticks))
	}
	for index := range ticks {
		if !reflect.DeepEqual(client.requests[index], ticks[index].Request) {
			t.Errorf("request %d = %+v, want %+v", index, client.requests[index], ticks[index].Request)
		}
		if !client.sendTimes[index].Equal(wantSendTimes[index]) {
			t.Errorf("send time %d = %s, want %s", index, client.sendTimes[index], wantSendTimes[index])
		}
	}
	if !reflect.DeepEqual(clock.sleeps, []time.Duration{40 * time.Millisecond, 25 * time.Millisecond}) {
		t.Errorf("sleeps = %v", clock.sleeps)
	}
	if stats.TicksSent != 4 || stats.ScheduleOverruns != 1 || stats.ServerLate != 1 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestPaceRejectsBadInputBeforeConnect(t *testing.T) {
	directory := t.TempDir()
	validPath := filepath.Join(directory, "valid.jsonl.gz")
	writePaceRecording(t, validPath, testPaceHeader(), makePaceTicks(1))
	raw, err := os.ReadFile(validPath)
	if err != nil {
		t.Fatal(err)
	}
	cutPath := filepath.Join(directory, "cut.jsonl.gz")
	if err := os.WriteFile(cutPath, raw[:len(raw)-8], 0o600); err != nil {
		t.Fatal(err)
	}
	cutRecording, err := record.Read(cutPath)
	if err != nil || !cutRecording.Cut {
		t.Fatalf("cut fixture: recording=%+v err=%v", cutRecording, err)
	}
	lossPath := filepath.Join(directory, "loss.jsonl.gz")
	writeLossyPaceRecording(t, lossPath)

	tests := []struct {
		name string
		path string
		rate float64
	}{
		{name: "zero", path: validPath, rate: 0},
		{name: "negative", path: validPath, rate: -20},
		{name: "nan", path: validPath, rate: math.NaN()},
		{name: "positive_infinity", path: validPath, rate: math.Inf(1)},
		{name: "negative_infinity", path: validPath, rate: math.Inf(-1)},
		{name: "cut", path: cutPath, rate: 20},
		{name: "lossy", path: lossPath, rate: 20},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			connections := 0
			dependencies := paceDependencies{
				connect: func(context.Context, string, flyclient.Config) (paceClient, error) {
					connections++
					return nil, fmt.Errorf("unexpected connection")
				},
			}
			code, err := paceWithDependencies(test.path, "unused", test.rate, &bytes.Buffer{}, dependencies)
			if code != 2 || err == nil {
				t.Fatalf("code = %d, err = %v", code, err)
			}
			if connections != 0 {
				t.Fatalf("connections = %d, want 0", connections)
			}
		})
	}
}

func TestParsePaceArgsRejectsInvalidRates(t *testing.T) {
	for _, value := range []string{"0", "-1", "NaN", "Inf", "-Inf"} {
		if _, _, _, err := parsePaceArgs([]string{"life.gz", "-addr", "host:1234", "-rate", value}); err == nil {
			t.Errorf("rate %q was accepted", value)
		}
	}
	path, address, rate, err := parsePaceArgs([]string{"life.gz", "-addr", "host:1234"})
	if err != nil || path != "life.gz" || address != "host:1234" || rate != 20 {
		t.Fatalf("default parse = %q %q %v %v", path, address, rate, err)
	}
}

func TestPaceLatencyBudgetBoundary(t *testing.T) {
	tests := []struct {
		name       string
		latency    time.Duration
		wantCode   int
		wantWithin int
	}{
		{name: "exactly_50ms", latency: 50 * time.Millisecond, wantCode: 0, wantWithin: 1},
		{name: "50ms_plus_1ns", latency: 50*time.Millisecond + time.Nanosecond, wantCode: 1, wantWithin: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clock := &fakePaceClock{now: time.Unix(200, 0)}
			client := &fakePaceClient{clock: clock, latencies: []time.Duration{test.latency}}
			stats, err := runPace(&record.Recording{Ticks: makePaceTicks(1)}, client, 20, clock.Now, clock.Sleep)
			if err != nil {
				t.Fatal(err)
			}
			if stats.WithinBudget != test.wantWithin || paceExitCode(stats) != test.wantCode {
				t.Fatalf("within = %d, code = %d, stats = %+v", stats.WithinBudget, paceExitCode(stats), stats)
			}
		})
	}
}

func TestPaceNearestRankPercentiles(t *testing.T) {
	clock := &fakePaceClock{now: time.Unix(300, 0)}
	client := &fakePaceClient{clock: clock, latencies: []time.Duration{
		9 * time.Millisecond,
		1 * time.Millisecond,
		5 * time.Millisecond,
		3 * time.Millisecond,
	}}
	stats, err := runPace(&record.Recording{Ticks: makePaceTicks(4)}, client, 1000, clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Median != 3*time.Millisecond || stats.P99 != 9*time.Millisecond || stats.Worst != 9*time.Millisecond {
		t.Fatalf("median = %s, p99 = %s, worst = %s", stats.Median, stats.P99, stats.Worst)
	}
}

func TestPaceTwelveThousandAnswerBoundary(t *testing.T) {
	tests := []struct {
		name     string
		within   int
		wantCode int
		wantP99  time.Duration
	}{
		{name: "exactly_99_percent", within: 11880, wantCode: 0, wantP99: 50 * time.Millisecond},
		{name: "below_99_percent", within: 11879, wantCode: 1, wantP99: 50*time.Millisecond + time.Nanosecond},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			latencies := make([]time.Duration, 12000)
			for index := range latencies {
				if index < test.within {
					latencies[index] = 50 * time.Millisecond
				} else {
					latencies[index] = 50*time.Millisecond + time.Nanosecond
				}
			}
			clock := &fakePaceClock{now: time.Unix(400, 0)}
			client := &fakePaceClient{clock: clock, latencies: latencies}
			stats, err := runPace(&record.Recording{Ticks: makePaceTicks(12000)}, client, 20, clock.Now, clock.Sleep)
			if err != nil {
				t.Fatal(err)
			}
			if stats.TicksSent != 12000 || len(client.requests) != 12000 {
				t.Fatalf("sent = %d, requests = %d", stats.TicksSent, len(client.requests))
			}
			if stats.WithinBudget != test.within || paceExitCode(stats) != test.wantCode {
				t.Fatalf("within = %d, code = %d, want within = %d code = %d", stats.WithinBudget, paceExitCode(stats), test.within, test.wantCode)
			}
			if stats.Median != 50*time.Millisecond || stats.P99 != test.wantP99 || stats.Worst != 50*time.Millisecond+time.Nanosecond {
				t.Fatalf("median = %s, p99 = %s, worst = %s", stats.Median, stats.P99, stats.Worst)
			}
		})
	}
}

func TestRealFlydPaceSmoke(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "flyd")
	build := exec.Command("go", "build", "-o", binary, "./cmd/flyd")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build flyd: %v\n%s", err, output)
	}
	path := filepath.Join(t.TempDir(), "pace.jsonl.gz")
	ticks := makePaceTicks(5)
	for index := range ticks {
		ticks[index].Input = flyclient.Tick{Strengths: []float64{0}, Steps: 1}
		ticks[index].Request.Inputs = []uint32{0}
		response, err := json.Marshal(flyclient.Response{Type: "tick", OK: true, Tick: uint64(index + 1), StepsDone: 1})
		if err != nil {
			t.Fatal(err)
		}
		ticks[index].Response = response
	}
	writePaceRecording(t, path, testPaceHeader(), ticks)
	process := startFlyd(t, binary, filepath.Join(root, "brain", "testdata", "small"))
	defer stopFlyd(t, process)
	var output, errorOutput bytes.Buffer
	code := run([]string{"pace", path, "-addr", process.address, "-rate", "1000"}, &output, &errorOutput)
	if code != 0 {
		t.Fatalf("pace exit code = %d: stdout=%s stderr=%s", code, output.String(), errorOutput.String())
	}
	for _, want := range []string{
		"ticks sent: 5",
		"requested rate: 1000 ticks/s",
		"within budget (<= 50ms): 5/5 (100.000%)",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("pace output missing %q:\n%s", want, output.String())
		}
	}
}
