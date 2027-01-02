package flyview

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type sseReader struct {
	body   io.ReadCloser
	reader *bufio.Reader
}

func openStream(t *testing.T, ctx context.Context, url string) (*http.Response, *sseReader) {
	t.Helper()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		t.Fatalf("stream status = %d", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); got != "text/event-stream; charset=utf-8" {
		response.Body.Close()
		t.Fatalf("stream content type = %q", got)
	}
	return response, &sseReader{body: response.Body, reader: bufio.NewReader(response.Body)}
}

func (reader *sseReader) next() (string, error) {
	var lines []string
	for {
		line, err := reader.reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			return strings.Join(lines, "\n"), nil
		}
		lines = append(lines, line)
	}
}

func (reader *sseReader) read(t *testing.T) string {
	t.Helper()
	type result struct {
		text string
		err  error
	}
	resultChannel := make(chan result, 1)
	go func() {
		text, err := reader.next()
		resultChannel <- result{text: text, err: err}
	}()
	select {
	case result := <-resultChannel:
		if result.err != nil {
			t.Fatalf("read SSE: %v", result.err)
		}
		return result.text
	case <-time.After(2 * time.Second):
		_ = reader.body.Close()
		t.Fatal("timed out reading SSE")
		return ""
	}
}

func (reader *sseReader) readNamed(t *testing.T, name string) string {
	t.Helper()
	for {
		event := reader.read(t)
		if strings.HasPrefix(event, "event: "+name+"\n") {
			return event
		}
		if !strings.HasPrefix(event, ":") {
			t.Fatalf("wanted %s event, got %q", name, event)
		}
	}
}

func TestPageAndSnapshotHTTP(t *testing.T) {
	hub := newTestHub(t, nil)
	if err := hub.PublishTick(testTick(1)); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(hub)
	defer server.Close()
	response, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("page response = %d %q", response.StatusCode, response.Header.Get("Content-Type"))
	}
	page := string(body)
	for _, text := range []string{`id="game-pane"`, `id="brain-pane"`, `id="game-frame"`, `id="brain-cells"`, "FlyviewLive", "EventSource"} {
		if !strings.Contains(page, text) {
			t.Errorf("page does not contain %q", text)
		}
	}
	response, err = http.Get(server.URL + "/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("snapshot content type = %q", got)
	}
	var snapshot Snapshot
	if err := json.NewDecoder(response.Body).Decode(&snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Tick == nil || snapshot.Tick.Sequence != 1 || len(snapshot.Readout) != 2 || len(snapshot.Groups) != 2 || snapshot.Generation != 1 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
}

func TestTickAndFrameStreamsHeartbeatCancellationAndClose(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.Heartbeat = 40 * time.Millisecond
		config.WriteTimeout = 200 * time.Millisecond
	})
	server := httptest.NewServer(hub)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tickResponse, ticks := openStream(t, ctx, server.URL+"/events")
	defer tickResponse.Body.Close()
	frameResponse, frames := openStream(t, context.Background(), server.URL+"/frames")
	defer frameResponse.Body.Close()
	defer server.Close()
	defer hub.Close(nil)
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
	if event := ticks.read(t); !strings.HasPrefix(event, ": heartbeat") {
		t.Fatalf("heartbeat event = %q", event)
	}
	cancel()
	_ = tickResponse.Body.Close()
	hub.Close(nil)
	if event := frames.readNamed(t, "close"); !strings.Contains(event, `"reason"`) {
		t.Fatalf("close event = %q", event)
	}
	deadline := time.Now().Add(2 * time.Second)
	for hub.Metrics().ActiveClients != 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := hub.Metrics().ActiveClients; got != 0 {
		t.Fatalf("active clients after close = %d", got)
	}
}

func TestMalformedTickAndGapAreVisibleOnHTTPStream(t *testing.T) {
	hub := newTestHub(t, func(config *Config) { config.Heartbeat = time.Hour })
	server := httptest.NewServer(hub)
	defer server.Close()
	defer hub.Close(nil)
	response, events := openStream(t, context.Background(), server.URL+"/events")
	defer response.Body.Close()
	bad := testTick(1)
	bad.Counts = bad.Counts[:1]
	if err := hub.PublishTick(bad); err == nil {
		t.Fatal("malformed tick was accepted")
	}
	if event := events.readNamed(t, "error"); !strings.Contains(event, "readout ID/count") && !strings.Contains(event, "counts") {
		t.Fatalf("malformed error event = %q", event)
	}
	if err := hub.PublishTick(testTick(1)); err != nil {
		t.Fatal(err)
	}
	events.readNamed(t, "tick")
	if err := hub.PublishTick(testTick(3)); err != nil {
		t.Fatal(err)
	}
	if event := events.readNamed(t, "gap"); !strings.Contains(event, `"missing":1`) {
		t.Fatalf("gap event = %q", event)
	}
	events.readNamed(t, "tick")
	if got := hub.Metrics(); got.MalformedTicks != 1 || got.SequenceGaps != 1 {
		t.Fatalf("metrics = %+v", got)
	}
}

func TestReplayIsSentToNewSubscriber(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.ReplayLimit = 2
		config.ClientQueue = 4
		config.Heartbeat = time.Hour
	})
	for sequence := uint64(1); sequence <= 3; sequence++ {
		if err := hub.PublishTick(testTick(sequence)); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(hub)
	defer server.Close()
	defer hub.Close(nil)
	response, events := openStream(t, context.Background(), server.URL+"/events")
	defer response.Body.Close()
	first := events.readNamed(t, "tick")
	second := events.readNamed(t, "tick")
	if !strings.Contains(first, `"sequence":2`) || !strings.Contains(second, `"sequence":3`) {
		t.Fatalf("replay events = %q then %q", first, second)
	}
}

type blockingStreamWriter struct {
	header      http.Header
	started     chan struct{}
	release     chan struct{}
	startOnce   sync.Once
	releaseOnce sync.Once
}

func newBlockingStreamWriter() *blockingStreamWriter {
	return &blockingStreamWriter{header: make(http.Header), started: make(chan struct{}), release: make(chan struct{})}
}

func (writer *blockingStreamWriter) Header() http.Header {
	return writer.header
}

func (writer *blockingStreamWriter) Write(data []byte) (int, error) {
	writer.startOnce.Do(func() { close(writer.started) })
	<-writer.release
	return len(data), nil
}

func (writer *blockingStreamWriter) WriteHeader(int) {}

func (writer *blockingStreamWriter) Flush() {}

func (writer *blockingStreamWriter) SetWriteDeadline(deadline time.Time) error {
	if !deadline.IsZero() {
		delay := time.Until(deadline)
		if delay < 0 {
			delay = 0
		}
		time.AfterFunc(delay, func() { writer.releaseOnce.Do(func() { close(writer.release) }) })
	}
	return nil
}

type blockingFlushWriter struct {
	header         http.Header
	mu             sync.Mutex
	wrote          bool
	deadline       time.Time
	timer          *time.Timer
	started        chan struct{}
	release        chan struct{}
	cleared        chan struct{}
	flushDeadline  chan time.Time
	headerDeadline chan time.Time
	startOnce      sync.Once
	releaseOnce    sync.Once
	clearOnce      sync.Once
}

func newBlockingFlushWriter() *blockingFlushWriter {
	return &blockingFlushWriter{
		header: make(http.Header), started: make(chan struct{}), release: make(chan struct{}),
		cleared: make(chan struct{}), flushDeadline: make(chan time.Time, 1), headerDeadline: make(chan time.Time, 1),
	}
}

func (writer *blockingFlushWriter) Header() http.Header {
	return writer.header
}

func (writer *blockingFlushWriter) Write(data []byte) (int, error) {
	writer.mu.Lock()
	writer.wrote = true
	writer.mu.Unlock()
	return len(data), nil
}

func (writer *blockingFlushWriter) WriteHeader(int) {
	writer.mu.Lock()
	deadline := writer.deadline
	writer.mu.Unlock()
	writer.headerDeadline <- deadline
}

func (writer *blockingFlushWriter) Flush() {
	writer.mu.Lock()
	wrote := writer.wrote
	deadline := writer.deadline
	writer.mu.Unlock()
	if !wrote {
		return
	}
	writer.flushDeadline <- deadline
	writer.startOnce.Do(func() { close(writer.started) })
	<-writer.release
}

func (writer *blockingFlushWriter) SetWriteDeadline(deadline time.Time) error {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.timer != nil {
		writer.timer.Stop()
		writer.timer = nil
	}
	if deadline.IsZero() {
		writer.deadline = time.Time{}
		writer.clearOnce.Do(func() { close(writer.cleared) })
		return nil
	}
	writer.deadline = deadline
	writer.timer = time.AfterFunc(time.Until(deadline), func() {
		writer.releaseOnce.Do(func() { close(writer.release) })
	})
	return nil
}

func (writer *blockingFlushWriter) currentDeadline() time.Time {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	return writer.deadline
}

func TestWriteDeadlineCoversFlushAndIsCleared(t *testing.T) {
	writer := newBlockingFlushWriter()
	defer func() { writer.releaseOnce.Do(func() { close(writer.release) }) }()
	done := make(chan error, 1)
	go func() {
		done <- writeStreamData(writer, 30*time.Millisecond, []byte("event: tick\n\n"))
	}()
	select {
	case <-writer.started:
	case <-time.After(2 * time.Second):
		t.Fatal("flush did not start")
	}
	select {
	case deadline := <-writer.flushDeadline:
		if deadline.IsZero() {
			t.Fatal("write deadline was cleared before flush")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("flush did not observe a deadline")
	}
	select {
	case <-writer.cleared:
	case <-time.After(2 * time.Second):
		t.Fatal("write deadline was not cleared after flush")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !writer.currentDeadline().IsZero() {
		t.Fatal("writer retained a write deadline")
	}
}

func TestWriteHeaderDeadlineIsScopedAndCleared(t *testing.T) {
	writer := newBlockingFlushWriter()
	done := make(chan error, 1)
	go func() { done <- writeStreamHeader(writer, 30*time.Millisecond) }()
	select {
	case deadline := <-writer.headerDeadline:
		if deadline.IsZero() {
			t.Fatal("write deadline was not active during WriteHeader")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WriteHeader did not run")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case <-writer.cleared:
	case <-time.After(2 * time.Second):
		t.Fatal("write deadline was not cleared after WriteHeader and flush")
	}
}

func TestSlowClientDisconnectDoesNotBlockProducer(t *testing.T) {
	hub := newTestHub(t, func(config *Config) {
		config.ReplayLimit = 4
		config.ClientQueue = 1
		config.Heartbeat = time.Hour
		config.WriteTimeout = 30 * time.Millisecond
	})
	writer := newBlockingStreamWriter()
	request := httptest.NewRequest(http.MethodGet, "/events", nil)
	done := make(chan struct{})
	go func() {
		hub.ServeHTTP(writer, request)
		close(done)
	}()
	if err := hub.PublishTick(testTick(1)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-writer.started:
	case <-time.After(2 * time.Second):
		t.Fatal("stream writer did not start")
	}
	published := make(chan error, 1)
	go func() {
		for sequence := uint64(2); sequence <= 12; sequence++ {
			if err := hub.PublishTick(testTick(sequence)); err != nil {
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
		t.Fatal("producer blocked behind slow client")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("slow client handler did not exit")
	}
	if got := hub.Metrics(); got.SlowConsumers == 0 || got.ActiveClients != 0 {
		t.Fatalf("slow-client metrics = %+v", got)
	}
}

func TestReadOnlyRoutes(t *testing.T) {
	hub := newTestHub(t, nil)
	for _, path := range []string{"/", "/snapshot", "/metrics", "/events", "/frames"} {
		request := httptest.NewRequest(http.MethodPost, path, nil)
		response := httptest.NewRecorder()
		hub.ServeHTTP(response, request)
		if response.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s status = %d", path, response.Code)
		}
	}
}
