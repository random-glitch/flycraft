package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

func syntheticRecording(t *testing.T, extras []map[string]any) *record.Recording {
	t.Helper()
	header := record.Header{
		Format: record.FormatName, Version: record.Version,
		StartTime: time.Unix(1700000000, 0).UTC(), Brain: "software", StepsPerTick: 500,
		InputGroups: 2, ReadoutCells: 2,
		Groups: [][]uint32{{0, 1}, {2}}, Readout: []uint32{0, 1},
	}
	result := &record.Recording{Header: header}
	for i := 0; i < 3; i++ {
		response := flyclient.Response{
			Type: "tick", OK: true, Tick: uint64(i + 1),
			Counts:  []uint32{uint32(i + 1), uint32(10 + i)},
			CellIDs: []uint32{0, 1}, TickSpikes: uint64(20 + i),
			StepsDone: 500, Learn: i == 1, Forget: i == 2, NewLife: i == 0,
		}
		raw, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}
		var tickExtras map[string]any
		if i < len(extras) {
			tickExtras = extras[i]
		}
		result.Ticks = append(result.Ticks, record.Tick{
			Input: flyclient.Tick{
				Strengths: []float64{float64(100 + i), float64(200 + i)},
				Steps:     500, Learn: i == 1, Forget: i == 2, NewLife: i == 0,
			},
			Response: raw, Extras: tickExtras,
		})
	}
	return result
}

func writeRecordingFile(t *testing.T, recording *record.Recording, footer bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "life.jsonl.gz")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	compressed := gzip.NewWriter(file)
	encoder := json.NewEncoder(compressed)
	if err := encoder.Encode(recording.Header); err != nil {
		t.Fatal(err)
	}
	for _, tick := range recording.Ticks {
		if err := encoder.Encode(tick); err != nil {
			t.Fatal(err)
		}
	}
	if footer {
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
	return path
}

func getData(t *testing.T, handler http.Handler) (pageData, []byte) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/data", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET /data status = %d: %s", response.Code, response.Body.String())
	}
	var data pageData
	if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	return data, response.Body.Bytes()
}

func TestViewDefaultsAndOnlyDrawnNumbers(t *testing.T) {
	recording := syntheticRecording(t, nil)
	view, err := makeView(recording, nil, 138639)
	if err != nil {
		t.Fatal(err)
	}
	if view.data.Inputs[0].Name != "input 1" || view.data.Inputs[1].Name != "input 2" {
		t.Fatalf("default input names = %+v", view.data.Inputs)
	}
	if view.data.Readout[0].Name != "cell 1" || view.data.Readout[1].Name != "cell 2" {
		t.Fatalf("default readout names = %+v", view.data.Readout)
	}
	if view.data.Readout[0].Kind != "other" || view.data.Readout[0].Side != "" {
		t.Fatalf("default readout metadata = %+v", view.data.Readout[0])
	}
	data, raw := getData(t, newHandler(view))
	if bytes.Contains(raw, []byte(`"response"`)) || bytes.Contains(raw, []byte(`"request"`)) {
		t.Fatalf("payload contains raw protocol data: %s", raw)
	}
	for i, tick := range data.Ticks {
		var response flyclient.Response
		if err := json.Unmarshal(recording.Ticks[i].Response, &response); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(tick.Counts, response.Counts) || tick.TickSpikes != response.TickSpikes || tick.StepsDone != response.StepsDone {
			t.Fatalf("tick %d payload = %+v, response = %+v", i, tick, response)
		}
		if !reflect.DeepEqual(tick.Inputs, recording.Ticks[i].Input.Strengths) {
			t.Fatalf("tick %d inputs = %v, want %v", i, tick.Inputs, recording.Ticks[i].Input.Strengths)
		}
	}
	if bytes.Contains(raw, []byte(`"extras"`)) {
		t.Fatalf("recording without extras gained extras: %s", raw)
	}
}

func TestNamesFileLabelsAndLengthErrors(t *testing.T) {
	recording := syntheticRecording(t, nil)
	path := writeRecordingFile(t, recording, false)
	dir := t.TempDir()
	valid := filepath.Join(dir, "names.json")
	names := `{"inputs":["smell","taste"],"readout":[{"name":"escape left","kind":"escape","side":"left"},{"name":"memory","kind":"memory"}]}`
	if err := os.WriteFile(valid, []byte(names), 0o600); err != nil {
		t.Fatal(err)
	}
	view, err := loadView(path, valid, 138639)
	if err != nil {
		t.Fatal(err)
	}
	if view.data.Inputs[0].Name != "smell" || view.data.Readout[0].Name != "escape left" || view.data.Readout[0].Kind != "escape" || view.data.Readout[0].Side != "left" {
		t.Fatalf("named view = %+v", view.data)
	}
	wrongInputs := filepath.Join(dir, "wrong-inputs.json")
	if err := os.WriteFile(wrongInputs, []byte(`{"inputs":["only one"],"readout":[{},{}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadView(path, wrongInputs, 138639); err == nil || !strings.Contains(err.Error(), "1") || !strings.Contains(err.Error(), "2") {
		t.Fatalf("wrong input length error = %v", err)
	}
	wrongReadout := filepath.Join(dir, "wrong-readout.json")
	if err := os.WriteFile(wrongReadout, []byte(`{"inputs":["one","two"],"readout":[{}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadView(path, wrongReadout, 138639); err == nil || !strings.Contains(err.Error(), "1") || !strings.Contains(err.Error(), "2") {
		t.Fatalf("wrong readout length error = %v", err)
	}
}

func TestCutAndLostRecordingsAreVisible(t *testing.T) {
	recording := syntheticRecording(t, nil)
	recording.Lost = 7
	recording.Ticks[1].Lost = 7
	path := writeRecordingFile(t, recording, true)
	view, err := loadView(path, "", 138639)
	if err != nil {
		t.Fatal(err)
	}
	if view.data.Recording.Lost != 7 || !strings.Contains(string(view.page), "7 lost ticks") {
		t.Fatalf("lost recording was not labelled: %+v", view.data.Recording)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cutPath := filepath.Join(t.TempDir(), "cut.jsonl.gz")
	if err := os.WriteFile(cutPath, raw[:len(raw)-8], 0o600); err != nil {
		t.Fatal(err)
	}
	cutView, err := loadView(cutPath, "", 138639)
	if err != nil {
		t.Fatal(err)
	}
	if !cutView.data.Recording.Cut || !strings.Contains(strings.ToLower(string(cutView.page)), "cut") {
		t.Fatalf("cut recording was not labelled: %+v", cutView.data.Recording)
	}
}

func TestStrangeExtrasAreDataNotMarkup(t *testing.T) {
	htmlText := "<script>alert('not markup')</script>"
	recording := syntheticRecording(t, []map[string]any{{
		"health": htmlText, "position": "wrong type", "unknown": htmlText,
	}})
	view, err := makeView(recording, nil, 138639)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(view.page), htmlText) {
		t.Fatalf("extra text was embedded as markup")
	}
	if !strings.Contains(string(view.page), `\u003cscript\u003e`) {
		t.Fatalf("extra text was not safely encoded")
	}
	data, _ := getData(t, newHandler(view))
	if data.Ticks[0].Extras["health"] != htmlText || data.Ticks[0].Extras["unknown"] != htmlText {
		t.Fatalf("extra text changed: %+v", data.Ticks[0].Extras)
	}
	if !strings.Contains(string(view.page), "textContent") {
		t.Fatalf("page does not use textContent for recorded values")
	}
}

func TestListenPolicy(t *testing.T) {
	for _, address := range []string{"127.0.0.1:8900", "localhost:8900", "[::1]:8900"} {
		if err := validateListen(address, false); err != nil {
			t.Errorf("loopback %q refused: %v", address, err)
		}
	}
	for _, address := range []string{"0.0.0.0:8900", ":8900", "192.0.2.10:8900", "[::]:8900"} {
		if err := validateListen(address, false); err == nil {
			t.Errorf("non-loopback %q accepted", address)
		}
		if err := validateListen(address, true); err != nil {
			t.Errorf("public %q refused with -public: %v", address, err)
		}
	}
}

func TestLargeRecordingPayloadAndPreparation(t *testing.T) {
	header := record.Header{
		Format: record.FormatName, Version: record.Version, Brain: "card",
		StartTime: time.Unix(1700000000, 0).UTC(), StepsPerTick: 500,
		InputGroups: 32, ReadoutCells: 64,
	}
	for i := 0; i < 32; i++ {
		header.Groups = append(header.Groups, []uint32{uint32(i)})
	}
	for i := 0; i < 64; i++ {
		header.Readout = append(header.Readout, uint32(i))
	}
	recording := &record.Recording{Header: header, Ticks: make([]record.Tick, 12000)}
	for i := range recording.Ticks {
		counts := make([]uint32, 64)
		strengths := make([]float64, 32)
		for j := range counts {
			counts[j] = uint32((i + j) % 17)
		}
		for j := range strengths {
			strengths[j] = float64((i + j) % 100)
		}
		response := flyclient.Response{Tick: uint64(i + 1), Counts: counts, TickSpikes: uint64(i % 1000), StepsDone: 500}
		raw, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}
		recording.Ticks[i] = record.Tick{Input: flyclient.Tick{Strengths: strengths}, Response: raw}
	}
	start := time.Now()
	view, err := makeView(recording, nil, 138639)
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	if elapsed >= 2*time.Second {
		t.Fatalf("12,000-tick view preparation took %s", elapsed)
	}
	if len(view.json) >= 5*1024*1024 || len(view.page) >= 5*1024*1024 {
		t.Fatalf("download too large: data=%d page=%d", len(view.json), len(view.page))
	}
}

type runningViewFlyd struct {
	command *exec.Cmd
	address string
	done    chan error
}

func startViewFlyd(t *testing.T, binary, bundle string) *runningViewFlyd {
	t.Helper()
	command := exec.Command(binary, "-brain", "sim", "-bundle", bundle, "-listen", "127.0.0.1:0", "-steps", "20", "-tick-budget", "1h")
	stderr, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	process := &runningViewFlyd{command: command, done: make(chan error, 1)}
	go func() { process.done <- command.Wait() }()
	lines := make(chan string)
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	pattern := regexp.MustCompile(`flyd listening on ([^ ]+)`)
	deadline := time.After(10 * time.Second)
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("flyd exited before listening: %v", <-process.done)
			}
			if match := pattern.FindStringSubmatch(line); len(match) == 2 {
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

func stopViewFlyd(t *testing.T, process *runningViewFlyd) {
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

func TestRealFlydRecordingMatchesServedNumbers(t *testing.T) {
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
	process := startViewFlyd(t, binary, bundle)
	groups := make([][]uint32, flyclient.MaxGroups)
	groups[0] = make([]uint32, 601)
	for i := range groups[0] {
		groups[0][i] = uint32(i)
	}
	readout := make([]uint32, 64)
	for i := range readout {
		readout[i] = uint32(i)
	}
	client, err := flyclient.Connect(context.Background(), process.address, flyclient.Config{
		Seed: 42, Groups: groups, Readout: readout, Steps: 20, Timeout: 5 * time.Second,
	})
	if err != nil {
		stopViewFlyd(t, process)
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "life.jsonl.gz")
	writer, err := record.Create(path, record.Header{
		Seed: 42, Brain: "software", StepsPerTick: 20,
		InputGroups: len(groups), ReadoutCells: len(readout), Groups: groups, Readout: readout,
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		strengths := make([]float64, flyclient.MaxGroups)
		strengths[0] = float64(500 + i%5*100)
		strengths[1] = float64(i % 3 * 50)
		input := flyclient.Tick{
			Strengths: strengths, Learn: i%6 == 0, Forget: i == 100, NewLife: i == 0,
		}
		response, err := client.Tick(context.Background(), input)
		if err != nil {
			t.Fatalf("tick %d: %v", i+1, err)
		}
		extras := map[string]any{
			"health": float64(100 - i), "hunger": float64(i % 20),
			"keys":     map[string]any{"forward": i%2 == 0, "jump": i%11 == 0},
			"position": []float64{float64(i), float64(64 + i%5), float64(i * 2)},
		}
		if err := writer.WriteTick(input, response, extras); err != nil {
			t.Fatalf("record tick %d: %v", i+1, err)
		}
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	stopViewFlyd(t, process)
	recording, err := record.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	view, err := loadView(path, "", 138639)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(newHandler(view))
	defer server.Close()
	response, err := http.Get(server.URL + "/data")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var served pageData
	if err := json.Unmarshal(raw, &served); err != nil {
		t.Fatal(err)
	}
	if len(served.Ticks) != 200 || len(recording.Ticks) != 200 {
		t.Fatalf("served %d ticks, recording has %d", len(served.Ticks), len(recording.Ticks))
	}
	for i, tick := range recording.Ticks {
		var expected flyclient.Response
		if err := json.Unmarshal(tick.Response, &expected); err != nil {
			t.Fatal(err)
		}
		actual := served.Ticks[i]
		if !reflect.DeepEqual(actual.Counts, expected.Counts) || actual.TickSpikes != expected.TickSpikes || actual.StepsDone != expected.StepsDone || actual.Tick != expected.Tick {
			t.Fatalf("tick %d numbers differ: served=%+v expected=%+v", i+1, actual, expected)
		}
		if !reflect.DeepEqual(actual.Inputs, tick.Input.Strengths) {
			t.Fatalf("tick %d inputs differ: served=%v expected=%v", i+1, actual.Inputs, tick.Input.Strengths)
		}
		if actual.Learn != expected.Learn || actual.Forget != expected.Forget || actual.NewLife != expected.NewLife {
			t.Fatalf("tick %d flags differ: served=%+v expected=%+v", i+1, actual, expected)
		}
	}
	if bytes.Contains(raw, []byte(`"response"`)) || bytes.Contains(raw, []byte(`"request"`)) {
		t.Fatalf("served payload contains raw protocol fields")
	}
}

func TestCommandRejectsBadArguments(t *testing.T) {
	for _, args := range [][]string{
		{}, {"one", "two"}, {"-unknown"}, {"-listen"}, {"-neurons", "0", "file"},
	} {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%q) succeeded", args)
		}
	}
	options, err := parseArgs([]string{"life.gz", "-listen", "127.0.0.1:0", "-public", "-neurons=42"})
	if err != nil {
		t.Fatal(err)
	}
	if options.path != "life.gz" || options.listen != "127.0.0.1:0" || !options.public || options.neurons != 42 {
		t.Fatalf("parsed options = %+v", options)
	}
}

func TestReadOnlyRoutes(t *testing.T) {
	view, err := makeView(syntheticRecording(t, nil), nil, 138639)
	if err != nil {
		t.Fatal(err)
	}
	handler := newHandler(view)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(method, "/", strings.NewReader("changed")))
		if response.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s / status = %d", method, response.Code)
		}
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing route status = %d", response.Code)
	}
}
