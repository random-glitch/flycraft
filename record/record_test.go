package record

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
)

func testHeader() Header {
	return Header{
		Seed: 9, Brain: "software", StepsPerTick: 25,
		InputGroups: 1, ReadoutCells: 1,
		Groups: [][]uint32{{0}}, Readout: []uint32{0},
		StartTime: time.Unix(100, 0).UTC(), Notes: "test life",
	}
}

func testTick(t *testing.T, tickNumber uint64) Tick {
	t.Helper()
	response := flyclient.Response{
		Type: "tick", OK: true, Tick: tickNumber, Counts: []uint32{2},
		CellIDs: []uint32{0}, Spikes: tickNumber * 2, TickSpikes: 2,
		Hash: "0x1", Fingerprint: "0x1", Step: uint32(tickNumber * 25),
		StepsDone: 25, DurationMS: 1.5, Learn: tickNumber == 1,
	}
	response.Raw = json.RawMessage(`{"type":"tick","ok":true,"tick":1,"counts":[2],"cell_ids":[0],"spikes":2,"tick_spikes":2,"hash":"0x1","fingerprint":"0x1","step":25,"steps_done":25,"duration_ms":1.5,"late":false,"late_ticks":0,"learn":true,"forget":false,"new_life":false}`)
	if tickNumber != 1 {
		raw, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}
		response.Raw = raw
	}
	input := flyclient.Tick{Strengths: []float64{1000}, Steps: 25, Learn: tickNumber == 1}
	result, err := NewTick(input, response, map[string]any{"health": 100})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestWriteReadAndCutOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "life.jsonl.gz")
	writer, err := Create(path, testHeader())
	if err != nil {
		t.Fatal(err)
	}
	for i := uint64(1); i <= 3; i++ {
		if err := writer.Write(testTick(t, i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	recording, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if recording.Cut || len(recording.Ticks) != 3 || recording.Header.Seed != 9 {
		t.Fatalf("recording = %+v", recording)
	}
	if recording.Ticks[0].Response == nil || recording.Ticks[0].Extras["health"] == nil {
		t.Fatalf("tick did not retain response and extras: %+v", recording.Ticks[0])
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cutDir := t.TempDir()
	cutPath := filepath.Join(cutDir, "cut.jsonl.gz")
	for length := 1; length < len(raw); length++ {
		if err := os.WriteFile(cutPath, raw[:length], 0o600); err != nil {
			t.Fatal(err)
		}
		cut, err := Read(cutPath)
		if err != nil {
			t.Fatalf("cut at %d/%d should remain readable: %v", length, len(raw), err)
		}
		if !cut.Cut {
			t.Fatalf("cut at %d/%d was not marked cut", length, len(raw))
		}
	}
}

func TestWriteTickBuildsWireRequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "life.jsonl.gz")
	writer, err := Create(path, testHeader())
	if err != nil {
		t.Fatal(err)
	}
	response := flyclient.Response{Type: "tick", OK: true, Tick: 1, StepsDone: 25}
	if err := writer.WriteTick(flyclient.Tick{Strengths: []float64{1000}, Steps: 25}, response, nil); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	recording, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recording.Ticks) != 1 || recording.Ticks[0].Request.Inputs[0] != 1677721 {
		t.Fatalf("recorded tick = %+v", recording.Ticks)
	}
}

func TestQueuedTicksAreNotExpired(t *testing.T) {
	now := time.Now()
	writer := &Writer{queue: []queuedLine{{data: []byte("old\\n"), enqueued: now.Add(-time.Second)}}}
	writer.queueCond = sync.NewCond(&writer.queueMu)
	if err := writer.Write(testTick(t, 1)); err != nil {
		t.Fatal(err)
	}
	if len(writer.queue) != 2 || writer.Lost() != 0 {
		t.Fatalf("queued ticks = %d, lost = %d; old tick was expired", len(writer.queue), writer.Lost())
	}
}

func TestFinalLossCountIsRecorded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loss.jsonl.gz")
	header := testHeader()
	header.Format = FormatName
	header.Version = Version
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	compressed := gzip.NewWriter(file)
	if err := json.NewEncoder(compressed).Encode(header); err != nil {
		t.Fatal(err)
	}
	writer := &Writer{
		file: file, compressed: compressed,
		done: make(chan struct{}), closeDone: make(chan struct{}),
		stopSync: make(chan struct{}), syncDone: make(chan struct{}),
	}
	writer.queueCond = sync.NewCond(&writer.queueMu)
	close(writer.done)
	close(writer.syncDone)
	now := time.Now()
	for i := 0; i < queueSize; i++ {
		writer.queue = append(writer.queue, queuedLine{data: []byte("queued\\n"), enqueued: now})
	}
	if err := writer.Write(testTick(t, 1)); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("full queue write error = %v, want ErrQueueFull", err)
	}
	if err := writer.Close(); err == nil {
		t.Fatal("Close succeeded despite a lost tick")
	}
	recording, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if recording.Lost != 1 {
		t.Fatalf("recorded final loss = %d, want 1", recording.Lost)
	}
}

func TestCreateRefusesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.jsonl.gz")
	old := []byte("old life")
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}
	writer, err := Create(path, testHeader())
	if err == nil {
		_ = writer.Close()
		t.Fatal("Create overwrote an existing file")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(old) {
		t.Fatalf("existing file changed: %q", got)
	}
}
