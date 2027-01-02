package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

type runningFlyd struct {
	command *exec.Cmd
	address string
	done    chan error
}

func TestRealFlydRecordAndReplay(t *testing.T) {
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
	bundle := filepath.Join(root, "brain", "testdata", "small")
	process := startFlyd(t, binary, bundle)
	address := process.address

	groups := make([][]uint32, flyclient.MaxGroups)
	groups[0] = make([]uint32, 601)
	for i := range groups[0] {
		groups[0][i] = uint32(i)
	}
	readout := make([]uint32, 64)
	for i := range readout {
		readout[i] = uint32(i)
	}
	config := flyclient.Config{Seed: 42, Groups: groups, Readout: readout, Steps: 20, Timeout: 5 * time.Second}
	client, err := flyclient.Connect(context.Background(), address, config)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "life.jsonl.gz")
	header := record.Header{
		Seed: 42, Brain: "software", StepsPerTick: 20,
		InputGroups: len(groups), ReadoutCells: len(readout),
		Groups: groups, Readout: readout, Notes: "integration life",
	}
	writer, err := record.Create(path, header)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		strengths := make([]float64, flyclient.MaxGroups)
		strengths[0] = float64(500 + i%5*100)
		input := flyclient.Tick{
			Strengths: strengths, Steps: 0,
			Learn: i%6 == 0, Forget: i == 100, NewLife: i == 0,
		}
		response, err := client.Tick(context.Background(), input)
		if err != nil {
			t.Fatalf("tick %d: %v", i+1, err)
		}
		if err := writer.WriteTick(input, response, map[string]any{"health": 100 - i}); err != nil {
			t.Fatalf("record tick %d: %v", i+1, err)
		}
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	stopFlyd(t, process)

	var info bytes.Buffer
	if code := run([]string{"info", path}, &info, &bytes.Buffer{}); code != 0 {
		t.Fatalf("info exit code = %d: %s", code, info.String())
	}
	for _, text := range []string{"ticks: 200", "learning steps:", "new lives: 1", "cut: false"} {
		if !strings.Contains(info.String(), text) {
			t.Errorf("info output missing %q:\n%s", text, info.String())
		}
	}

	process = startFlyd(t, binary, bundle)
	var checked bytes.Buffer
	if code := run([]string{"check", path, "-addr", process.address}, &checked, &bytes.Buffer{}); code != 0 {
		t.Fatalf("check exit code = %d:\n%s", code, checked.String())
	}
	if !strings.Contains(checked.String(), "mismatches: 0") {
		t.Fatalf("check output = %s", checked.String())
	}
	stopFlyd(t, process)

	recording, err := record.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	mutated := recording.Ticks[37]
	var responseFields map[string]any
	if err := json.Unmarshal(mutated.Response, &responseFields); err != nil {
		t.Fatal(err)
	}
	responseFields["spikes"] = float64(responseFields["spikes"].(float64)) + 1
	mutated.Response, err = json.Marshal(responseFields)
	if err != nil {
		t.Fatal(err)
	}
	recording.Ticks[37] = mutated
	mutatedPath := filepath.Join(t.TempDir(), "mutated.jsonl.gz")
	mutatedWriter, err := record.Create(mutatedPath, recording.Header)
	if err != nil {
		t.Fatal(err)
	}
	for _, tick := range recording.Ticks {
		if err := mutatedWriter.Write(tick); err != nil {
			t.Fatal(err)
		}
	}
	if err := mutatedWriter.Close(); err != nil {
		t.Fatal(err)
	}
	process = startFlyd(t, binary, bundle)
	defer stopFlyd(t, process)
	var mismatch bytes.Buffer
	if code := run([]string{"check", mutatedPath, "-addr", process.address}, &mismatch, &bytes.Buffer{}); code == 0 {
		t.Fatalf("mutated recording passed:\n%s", mismatch.String())
	}
	if !strings.Contains(mismatch.String(), "first mismatch at tick 38") || !strings.Contains(mismatch.String(), "mismatches: 1") {
		t.Fatalf("mismatch output = %s", mismatch.String())
	}
}

func TestCheckRejectsLossyRecordingUpFront(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loss.jsonl.gz")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	compressed := gzip.NewWriter(file)
	encoder := json.NewEncoder(compressed)
	header := record.Header{
		Format: record.FormatName, Version: record.Version, Seed: 1,
		Brain: "software", StepsPerTick: 1, Groups: [][]uint32{{0}}, Readout: []uint32{0},
	}
	if err := encoder.Encode(header); err != nil {
		t.Fatal(err)
	}
	response, err := json.Marshal(flyclient.Response{Type: "tick", OK: true, Tick: 1, StepsDone: 1})
	if err != nil {
		t.Fatal(err)
	}
	tick := record.Tick{
		Input:    flyclient.Tick{Strengths: []float64{0}, Steps: 1},
		Request:  flyclient.Request{Type: "tick", Inputs: []uint32{0}, Steps: 1},
		Response: response, Lost: 1,
	}
	if err := encoder.Encode(tick); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	var output, errorOutput bytes.Buffer
	if code := run([]string{"check", path, "-addr", "unused"}, &output, &errorOutput); code == 0 {
		t.Fatal("lossy recording passed check")
	}
	if !strings.Contains(output.String(), "lost") {
		t.Fatalf("check did not report loss up front: stdout=%q stderr=%q", output.String(), errorOutput.String())
	}
}

func startFlyd(t *testing.T, binary, bundle string) *runningFlyd {
	t.Helper()
	command := exec.Command(binary, "-brain", "sim", "-bundle", bundle, "-listen", "127.0.0.1:0", "-steps", "20", "-tick-budget", "1h")
	stderr, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	process := &runningFlyd{command: command, done: make(chan error, 1)}
	go func() { process.done <- command.Wait() }()
	lines := make(chan string, 32)
	go func() {
		buffer := make([]byte, 0, 4096)
		for {
			chunk := make([]byte, 1024)
			n, err := stderr.Read(chunk)
			if n > 0 {
				buffer = append(buffer, chunk[:n]...)
				for {
					index := strings.IndexByte(string(buffer), '\n')
					if index < 0 {
						break
					}
					lines <- string(buffer[:index])
					buffer = buffer[index+1:]
				}
			}
			if err != nil {
				close(lines)
				return
			}
		}
	}()
	addressPattern := regexp.MustCompile(`flyd listening on ([^ ]+)`)
	deadline := time.After(10 * time.Second)
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("flyd exited before listening: %v", <-process.done)
			}
			if match := addressPattern.FindStringSubmatch(line); len(match) == 2 {
				process.address = match[1]
				return process
			}
		case err := <-process.done:
			t.Fatalf("flyd exited before listening: %v", err)
		case <-deadline:
			_ = command.Process.Kill()
			t.Fatal("timed out waiting for flyd")
		}
	}
}

func stopFlyd(t *testing.T, process *runningFlyd) {
	t.Helper()
	if process == nil || process.command == nil || process.command.Process == nil {
		return
	}
	_ = process.command.Process.Signal(os.Interrupt)
	select {
	case <-process.done:
	case <-time.After(3 * time.Second):
		_ = process.command.Process.Kill()
		<-process.done
		t.Fatal("flyd did not stop")
	}
}
