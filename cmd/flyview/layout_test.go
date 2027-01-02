package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

type layoutBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *layoutBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *layoutBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

type layoutFirefoxProcess struct {
	command *exec.Cmd
	done    chan error
	output  *layoutBuffer
	stopped bool
}

func (p *layoutFirefoxProcess) stop() {
	if p.stopped {
		return
	}
	p.stopped = true
	if p.command.Process != nil {
		_ = p.command.Process.Kill()
	}
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
	}
}

func startLayoutFirefox(t *testing.T, binary string) (*layoutFirefoxProcess, int) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	output := &layoutBuffer{}
	command := exec.Command(binary, "--headless", "--no-remote", "--profile", t.TempDir(), "--remote-debugging-port", strconv.Itoa(port), "about:blank")
	command.Stdout = output
	command.Stderr = output
	if err := command.Start(); err != nil {
		t.Fatalf("start Firefox: %v", err)
	}
	process := &layoutFirefoxProcess{command: command, done: make(chan error, 1), output: output}
	go func() { process.done <- command.Wait() }()
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	deadline := time.Now().Add(15 * time.Second)
	for {
		connection, dialErr := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if dialErr == nil {
			_ = connection.Close()
			return process, port
		}
		select {
		case waitErr := <-process.done:
			process.stopped = true
			t.Fatalf("Firefox exited before layout check: %v\n%s", waitErr, output.String())
		default:
		}
		if time.Now().After(deadline) {
			process.stop()
			t.Fatalf("timed out waiting for Firefox\n%s", output.String())
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func cellLayoutFixture(t *testing.T) (*record.Recording, *namesFile) {
	t.Helper()
	const cellCount = 64
	ids := make([]uint32, cellCount)
	counts := make([]uint32, cellCount)
	readout := make([]readoutNameFile, cellCount)
	kinds := []string{"escape", "turn", "walk", "feed"}
	for index := 0; index < cellCount; index++ {
		ids[index] = uint32(900000 + index)
		counts[index] = uint32((index * 37) % 1000)
		kind := "memory"
		if index < len(kinds)*3 {
			kind = kinds[index%len(kinds)]
		} else if index >= 60 {
			kind = "other"
		}
		name := fmt.Sprintf("fixture %s label %02d", kind, index+1)
		if kind == "memory" {
			name = fmt.Sprintf("memory approximate association with a deliberately long fixture label %02d", index+1)
		}
		if index == 12 {
			name = "memory" + strings.Repeat("x", 96) + "fixture"
		}
		readout[index] = readoutNameFile{Name: name, Kind: kind}
	}
	counts[0] = 0
	counts[1] = 7
	counts[2] = 12345
	counts[3] = 9
	counts[4] = 123456
	header := record.Header{
		Format: record.FormatName, Version: record.Version,
		StartTime: time.Unix(1700000000, 0).UTC(), Brain: "software", StepsPerTick: 500,
		InputGroups: 2, ReadoutCells: cellCount,
		Groups: [][]uint32{{900100}, {900101}}, Readout: ids,
	}
	response := flyclient.Response{
		Type: "tick", OK: true, Tick: 1, Counts: counts, CellIDs: ids,
		TickSpikes: 12345, StepsDone: 500,
	}
	extras := []map[string]any{
		{
			"health": 100.0, "hunger": 20.0, "food": 20.0,
			"keys":     map[string]any{"forward": true, "jump": false},
			"position": []float64{1, 2, 3},
			"pre_tick": map[string]any{
				"position": map[string]any{"x": 4.0, "y": 5.0, "z": 6.0},
				"health":   98.0, "hunger": 17.0, "food": 17.0, "yaw": 90.0,
				"fixture nested": "<b>made-up pre-tick text</b>",
			},
			"fixture note": "made-up",
		},
		{
			"health": 90.0, "hunger": 19.0, "food": 19.0,
			"keys": []string{"forward"}, "position": []float64{7, 8, 9},
			"pre_tick": map[string]any{
				"position": []float64{10, 11, 12}, "food": 12.0,
				"health": "wrong <i>health</i>", "yaw": "wrong <i>yaw</i>",
				"unknown": "<script>not markup</script>",
			},
		},
		{
			"health": 80.0, "hunger": 18.0, "food": 18.0,
			"keys": map[string]any{"jump": true}, "position": []float64{13, 14, 15},
			"fixture note": "no pre-tick",
		},
		{
			"health": 70.0, "hunger": 17.0, "food": 17.0,
			"keys": map[string]any{"sprint": true}, "position": []float64{16, 17, 18},
			"pre_tick": "wrong <b>pre_tick</b>",
		},
	}
	ticks := make([]record.Tick, 0, len(extras))
	for index, tickExtras := range extras {
		response.Tick = uint64(index + 1)
		raw, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}
		ticks = append(ticks, record.Tick{
			Input: flyclient.Tick{Strengths: []float64{0, 25}, Steps: 500}, Response: raw, Extras: tickExtras,
		})
	}
	recording := &record.Recording{Header: header, Ticks: ticks}
	names := &namesFile{
		Inputs:  []string{"fixture input A", "fixture input B"},
		Readout: readout,
	}
	return recording, names
}

func layoutScreenshotDirectory(t *testing.T) string {
	t.Helper()
	directory := os.Getenv("FLYVIEW_LAYOUT_SCREENSHOTS")
	if directory == "" {
		return ""
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(root, absolute)
	if err != nil {
		t.Fatal(err)
	}
	if relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator))) {
		t.Fatal("FLYVIEW_LAYOUT_SCREENSHOTS must name a directory outside the repository")
	}
	return absolute
}

func TestCellLayout(t *testing.T) {
	firefox, err := exec.LookPath("firefox")
	if err != nil {
		t.Skip("Firefox is not available; browser geometry was not checked")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node.js is not available; browser geometry was not checked")
	}
	recording, names := cellLayoutFixture(t)
	recordingPath := writeRecordingFile(t, recording, false)
	namesPath := filepath.Join(t.TempDir(), "names.json")
	rawNames, err := json.Marshal(names)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(namesPath, rawNames, 0o600); err != nil {
		t.Fatal(err)
	}
	view, err := loadView(recordingPath, namesPath, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.data.Readout) != 64 {
		t.Fatalf("fixture has %d readout cells, want 64", len(view.data.Readout))
	}
	memoryCells := 0
	for _, entry := range view.data.Readout {
		if entry.Kind == "memory" {
			memoryCells++
		}
	}
	if memoryCells != 48 {
		t.Fatalf("fixture has %d memory cells, want 48", memoryCells)
	}
	server := httptest.NewServer(newHandler(view))
	defer server.Close()
	process, port := startLayoutFirefox(t, firefox)
	defer process.stop()
	helper, err := filepath.Abs("layout_bidi.js")
	if err != nil {
		t.Fatal(err)
	}
	arguments := []string{helper, server.URL, strconv.Itoa(port)}
	if directory := layoutScreenshotDirectory(t); directory != "" {
		arguments = append(arguments, directory)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, node, arguments...)
	output, runErr := command.CombinedOutput()
	process.stop()
	if runErr != nil {
		t.Fatalf("Firefox DOM geometry: %v\n%s\nFirefox output:\n%s", runErr, output, process.output.String())
	}
	if ctx.Err() != nil {
		t.Fatalf("Firefox DOM geometry timed out: %v", ctx.Err())
	}
	t.Logf("Firefox DOM geometry passed at 1280x720, 1600x900, 1024x768 and 390x844 with 64 generated cells (48 memory), game extras, an unbroken name and a six-digit count\n%s", output)
}
