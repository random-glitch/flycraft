package flyview

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGrowthHTTPReplaySnapshotAndExistingStreams(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.ReplayLimit = 2
		config.ClientQueue = 8
		config.Heartbeat = time.Hour
	})
	server := httptest.NewServer(hub)
	defer server.Close()
	defer hub.Close(nil)
	tickResponse, ticks := openStream(t, context.Background(), server.URL+"/events")
	defer tickResponse.Body.Close()
	frameResponse, frames := openStream(t, context.Background(), server.URL+"/frames")
	defer frameResponse.Body.Close()
	if err := hub.PublishTick(testTick(1)); err != nil {
		t.Fatal(err)
	}
	if err := hub.PublishFrame(testFrame(1)); err != nil {
		t.Fatal(err)
	}
	if event := ticks.readNamed(t, "tick"); !strings.Contains(event, `"sequence":1`) {
		t.Fatalf("tick event = %q", event)
	}
	if event := frames.readNamed(t, "frame"); !strings.Contains(event, `"sequence":1`) {
		t.Fatalf("frame event = %q", event)
	}
	for sequence := uint64(1); sequence <= 3; sequence++ {
		if err := hub.PublishGrowthAudit(testGrowthEvent(sequence)); err != nil {
			t.Fatal(err)
		}
	}
	growthResponse, growth := openStream(t, context.Background(), server.URL+"/growth")
	defer growthResponse.Body.Close()
	first := growth.readNamed(t, "growth")
	second := growth.readNamed(t, "growth")
	if !strings.Contains(first, `"sequence":2`) || !strings.Contains(second, `"sequence":3`) {
		t.Fatalf("growth replay events = %q then %q", first, second)
	}
	response, err := http.Get(server.URL + "/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var snapshot Snapshot
	if err := json.NewDecoder(response.Body).Decode(&snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.GrowthGeneration != 1 || snapshot.Growth == nil || snapshot.Growth.Sequence != 3 || len(snapshot.ReplayGrowth) != 2 || snapshot.Metrics.PublishedGrowth != 3 || snapshot.Metrics.DroppedOldestGrowth != 1 {
		t.Fatalf("growth snapshot = %+v", snapshot)
	}
	request := httptest.NewRequest(http.MethodPost, "/growth", nil)
	recorder := httptest.NewRecorder()
	hub.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /growth status = %d", recorder.Code)
	}
}

func TestGrowthStreamHeartbeatCancellationAndCloseDrain(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.Heartbeat = 40 * time.Millisecond
		config.WriteTimeout = 200 * time.Millisecond
	})
	server := httptest.NewServer(hub)
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	response, events := openStream(t, ctx, server.URL+"/growth")
	if event := events.read(t); !strings.HasPrefix(event, ": heartbeat") {
		response.Body.Close()
		t.Fatalf("growth heartbeat = %q", event)
	}
	closeResponse, closeEvents := openStream(t, context.Background(), server.URL+"/growth")
	defer closeResponse.Body.Close()
	cancel()
	_ = response.Body.Close()
	if err := hub.PublishGrowthAudit(testGrowthEvent(1)); err != nil {
		t.Fatal(err)
	}
	if event := closeEvents.readNamed(t, "growth"); !strings.Contains(event, `"sequence":1`) {
		t.Fatalf("growth event before close = %q", event)
	}
	hub.Close(errors.New("made-up growth close"))
	if event := closeEvents.readNamed(t, "close"); !strings.Contains(event, "made-up growth close") {
		t.Fatalf("growth close event = %q", event)
	}
	deadline := time.Now().Add(2 * time.Second)
	for hub.Metrics().ActiveClients != 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := hub.Metrics().ActiveClients; got != 0 {
		t.Fatalf("growth active clients after close = %d", got)
	}
}

func TestGrowthSlowClientDisconnectDoesNotBlockProducer(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.ReplayLimit = 4
		config.ClientQueue = 1
		config.Heartbeat = time.Hour
		config.WriteTimeout = 30 * time.Millisecond
	})
	writer := newBlockingStreamWriter()
	defer writer.releaseOnce.Do(func() { close(writer.release) })
	request := httptest.NewRequest(http.MethodGet, "/growth", nil)
	done := make(chan struct{})
	go func() {
		hub.ServeHTTP(writer, request)
		close(done)
	}()
	if err := hub.PublishGrowthAudit(testGrowthEvent(1)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-writer.started:
	case <-time.After(2 * time.Second):
		t.Fatal("growth stream writer did not start")
	}
	published := make(chan error, 1)
	go func() {
		for sequence := uint64(2); sequence <= 12; sequence++ {
			if err := hub.PublishGrowthAudit(testGrowthEvent(sequence)); err != nil {
				published <- err
				return
			}
		}
		published <- nil
	}()
	select {
	case err := <-published:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("growth producer blocked behind slow client")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("slow growth handler did not exit")
	}
	if got := hub.Metrics(); got.SlowConsumers == 0 || got.ActiveClients != 0 {
		t.Fatalf("slow growth-client metrics = %+v", got)
	}
}

type growthFlushErrorWriter struct {
	*blockingFlushWriter
}

func (writer *growthFlushErrorWriter) FlushError() error {
	writer.mu.Lock()
	wrote := writer.wrote
	writer.mu.Unlock()
	if !wrote {
		return nil
	}
	writer.startOnce.Do(func() { close(writer.started) })
	writer.flushDeadline <- writer.currentDeadline()
	<-writer.release
	return errors.New("made-up flush deadline")
}

func TestGrowthWriteDeadlineCoversFlush(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.Heartbeat = time.Hour
		config.WriteTimeout = 30 * time.Millisecond
	})
	baseWriter := newBlockingFlushWriter()
	writer := &growthFlushErrorWriter{blockingFlushWriter: baseWriter}
	defer baseWriter.releaseOnce.Do(func() { close(baseWriter.release) })
	request := httptest.NewRequest(http.MethodGet, "/growth", nil)
	done := make(chan struct{})
	go func() {
		hub.ServeHTTP(writer, request)
		close(done)
	}()
	select {
	case deadline := <-writer.headerDeadline:
		if deadline.IsZero() {
			t.Fatal("growth header deadline was zero")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("growth header did not start")
	}
	if err := hub.PublishGrowthAudit(testGrowthEvent(1)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-writer.started:
	case <-time.After(2 * time.Second):
		t.Fatal("growth flush did not start")
	}
	select {
	case deadline := <-writer.flushDeadline:
		if deadline.IsZero() {
			t.Fatal("growth flush deadline was zero")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("growth flush did not observe a deadline")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("growth handler did not exit after write-plus-flush deadline")
	}
	if got := hub.Metrics().ActiveClients; got != 0 {
		t.Fatalf("growth active clients after deadline = %d", got)
	}
}
