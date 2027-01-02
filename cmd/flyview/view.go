package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
	"github.com/random-glitch/flycraft/record"
)

type namesFile struct {
	Inputs  []string          `json:"inputs"`
	Readout []readoutNameFile `json:"readout"`
}

type readoutNameFile struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Side string `json:"side"`
}

type inputInfo struct {
	Name string `json:"name"`
}

type readoutInfo struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Side string `json:"side"`
}

type recordingInfo struct {
	Brain        string    `json:"brain"`
	StartTime    time.Time `json:"start_time"`
	StepsPerTick int       `json:"steps_per_tick"`
	Neurons      int       `json:"neurons"`
	Lost         uint64    `json:"lost"`
	Cut          bool      `json:"cut"`
}

type tickInfo struct {
	Tick       uint64         `json:"tick"`
	Counts     []uint32       `json:"counts"`
	TickSpikes uint64         `json:"tick_spikes"`
	StepsDone  uint32         `json:"steps_done"`
	Inputs     []float64      `json:"inputs"`
	Learn      bool           `json:"learn"`
	Forget     bool           `json:"forget"`
	NewLife    bool           `json:"new_life"`
	Lost       uint64         `json:"lost,omitempty"`
	Extras     map[string]any `json:"extras,omitempty"`
}

type viewResponse struct {
	Tick       uint64   `json:"tick"`
	Counts     []uint32 `json:"counts"`
	TickSpikes uint64   `json:"tick_spikes"`
	StepsDone  uint32   `json:"steps_done"`
	Learn      bool     `json:"learn"`
	Forget     bool     `json:"forget"`
	NewLife    bool     `json:"new_life"`
}

type pageData struct {
	Recording recordingInfo `json:"recording"`
	Inputs    []inputInfo   `json:"inputs"`
	Readout   []readoutInfo `json:"readout"`
	Ticks     []tickInfo    `json:"ticks"`
}

type view struct {
	data pageData
	json []byte
	page []byte
}

func loadView(path, namesPath string, neurons int) (*view, error) {
	recording, err := record.Read(path)
	if err != nil {
		return nil, err
	}
	if recording.Header.Format == "" {
		return nil, fmt.Errorf("recording has no complete header")
	}
	var names *namesFile
	if namesPath != "" {
		raw, err := os.ReadFile(namesPath)
		if err != nil {
			return nil, fmt.Errorf("read names file: %w", err)
		}
		var decoded namesFile
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return nil, fmt.Errorf("read names file: %w", err)
		}
		names = &decoded
	}
	return makeView(recording, names, neurons)
}

func makeView(recording *record.Recording, names *namesFile, neurons int) (*view, error) {
	if recording == nil {
		return nil, fmt.Errorf("recording is nil")
	}
	if recording.Header.Format == "" {
		return nil, fmt.Errorf("recording has no complete header")
	}
	if neurons <= 0 {
		return nil, fmt.Errorf("neuron count must be positive")
	}
	header := recording.Header
	if len(header.Readout) > flyclient.MaxReadout {
		return nil, fmt.Errorf("recording has %d readout cells, maximum is %d", len(header.Readout), flyclient.MaxReadout)
	}
	if names != nil {
		if len(names.Inputs) != len(header.Groups) {
			return nil, fmt.Errorf("names inputs length %d, recording groups length %d", len(names.Inputs), len(header.Groups))
		}
		if len(names.Readout) != len(header.Readout) {
			return nil, fmt.Errorf("names readout length %d, recording readout length %d", len(names.Readout), len(header.Readout))
		}
	}
	lost := recording.Lost
	for _, tick := range recording.Ticks {
		if tick.Lost > lost {
			lost = tick.Lost
		}
	}
	data := pageData{
		Recording: recordingInfo{
			Brain: header.Brain, StartTime: header.StartTime, StepsPerTick: header.StepsPerTick,
			Neurons: neurons, Lost: lost, Cut: recording.Cut,
		},
		Inputs:  make([]inputInfo, len(header.Groups)),
		Readout: make([]readoutInfo, len(header.Readout)),
		Ticks:   make([]tickInfo, len(recording.Ticks)),
	}
	for index := range header.Groups {
		name := fmt.Sprintf("input %d", index+1)
		if names != nil && names.Inputs[index] != "" {
			name = names.Inputs[index]
		}
		data.Inputs[index] = inputInfo{Name: name}
	}
	validKinds := map[string]bool{"escape": true, "turn": true, "walk": true, "feed": true, "memory": true, "other": true}
	for index, id := range header.Readout {
		name := fmt.Sprintf("cell %d", index+1)
		kind, side := "other", ""
		if names != nil {
			entry := names.Readout[index]
			if entry.Name != "" {
				name = entry.Name
			}
			if entry.Kind != "" {
				kind = entry.Kind
			}
			side = entry.Side
		}
		if !validKinds[kind] {
			return nil, fmt.Errorf("names readout %d has invalid kind %q", index+1, kind)
		}
		if side != "" && side != "left" && side != "right" {
			return nil, fmt.Errorf("names readout %d has invalid side %q", index+1, side)
		}
		data.Readout[index] = readoutInfo{ID: id, Name: name, Kind: kind, Side: side}
	}
	for index, tick := range recording.Ticks {
		if len(tick.Response) == 0 {
			return nil, fmt.Errorf("tick %d has no response", index+1)
		}
		var response viewResponse
		if err := json.Unmarshal(tick.Response, &response); err != nil {
			return nil, fmt.Errorf("decode tick %d response: %w", index+1, err)
		}
		number := response.Tick
		if number == 0 {
			number = uint64(index + 1)
		}
		var counts []uint32
		if response.Counts != nil {
			counts = append([]uint32{}, response.Counts...)
		}
		var inputs []float64
		if tick.Input.Strengths != nil {
			inputs = append([]float64{}, tick.Input.Strengths...)
		}
		var extras map[string]any
		if len(tick.Extras) != 0 {
			extras = tick.Extras
		}
		data.Ticks[index] = tickInfo{
			Tick: number, Counts: counts, TickSpikes: response.TickSpikes, StepsDone: response.StepsDone,
			Inputs: inputs, Learn: response.Learn || tick.Input.Learn,
			Forget: response.Forget || tick.Input.Forget, NewLife: response.NewLife || tick.Input.NewLife,
			Lost: tick.Lost, Extras: extras,
		}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encode view: %w", err)
	}
	page, err := renderPage(raw, data)
	if err != nil {
		return nil, err
	}
	return &view{data: data, json: raw, page: page}, nil
}

func renderPage(data []byte, metadata pageData) ([]byte, error) {
	var warnings strings.Builder
	if metadata.Recording.Cut {
		warnings.WriteString("<p>Recording is cut; the end of the life is missing.</p>")
	}
	if metadata.Recording.Lost > 0 {
		fmt.Fprintf(&warnings, "<p>%d lost ticks; the recording is incomplete.</p>", metadata.Recording.Lost)
	}
	source := "unknown brain source"
	switch metadata.Recording.Brain {
	case "card":
		source = "FPGA card"
	case "software":
		source = "software brain"
	}
	summary := fmt.Sprintf("Recording · %s · %d recorded ticks", source, len(metadata.Ticks))
	startText := "start time not recorded"
	if !metadata.Recording.StartTime.IsZero() {
		startText = metadata.Recording.StartTime.UTC().Format(time.RFC3339)
	}
	status := fmt.Sprintf("Started %s · %d neuron brain", startText, metadata.Recording.Neurons)
	coverage := fmt.Sprintf("Showing %d of %d neurons individually; %d not drawn.", len(metadata.Readout), metadata.Recording.Neurons, max(0, metadata.Recording.Neurons-len(metadata.Readout)))
	tickLabel, timeLabel := "No ticks", ""
	if len(metadata.Ticks) > 0 {
		tickLabel = fmt.Sprintf("tick %d · recorded 1/%d", metadata.Ticks[0].Tick, len(metadata.Ticks))
		timeLabel = "brain time 0.0 ms · 0.1 ms per step"
	}
	safe := make([]byte, 0, len(data))
	for _, b := range data {
		switch b {
		case '<':
			safe = append(safe, []byte(`\u003c`)...)
		case '>':
			safe = append(safe, []byte(`\u003e`)...)
		case '&':
			safe = append(safe, []byte(`\u0026`)...)
		default:
			safe = append(safe, b)
		}
	}
	placeholders := []string{
		"%%FLYVIEW_CSS%%", "%%FLYVIEW_LOGIC_JS%%", "%%FLYVIEW_PAGE_JS%%",
		"%%FLYVIEW_DATA%%", "%%FLYVIEW_WARNINGS%%", "%%FLYVIEW_SUMMARY%%",
		"%%FLYVIEW_STATUS%%", "%%FLYVIEW_COVERAGE%%", "%%FLYVIEW_TICK%%", "%%FLYVIEW_TIME%%",
	}
	for _, placeholder := range placeholders {
		if !strings.Contains(pageHTML, placeholder) {
			return nil, fmt.Errorf("page template is missing %s", placeholder)
		}
	}
	replaced := strings.NewReplacer(
		"%%FLYVIEW_CSS%%", pageCSS,
		"%%FLYVIEW_LOGIC_JS%%", logicJS,
		"%%FLYVIEW_PAGE_JS%%", pageJS,
		"%%FLYVIEW_DATA%%", string(safe),
		"%%FLYVIEW_WARNINGS%%", warnings.String(),
		"%%FLYVIEW_SUMMARY%%", html.EscapeString(summary),
		"%%FLYVIEW_STATUS%%", html.EscapeString(status),
		"%%FLYVIEW_COVERAGE%%", html.EscapeString(coverage),
		"%%FLYVIEW_TICK%%", html.EscapeString(tickLabel),
		"%%FLYVIEW_TIME%%", html.EscapeString(timeLabel),
	).Replace(pageHTML)
	return []byte(replaced), nil
}

type viewHandler struct {
	page []byte
	data []byte
}

func newHandler(view *view) http.Handler {
	return &viewHandler{page: view.page, data: view.json}
}

func (h *viewHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body []byte
	contentType := "text/plain; charset=utf-8"
	switch request.URL.Path {
	case "/", "/index.html":
		body = h.page
		contentType = "text/html; charset=utf-8"
	case "/data", "/data.json":
		body = h.data
		contentType = "application/json; charset=utf-8"
	default:
		http.NotFound(writer, request)
		return
	}
	writer.Header().Set("Content-Type", contentType)
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'none'; font-src 'none'")
	writer.Header().Set("Content-Length", strconv.Itoa(len(body)))
	writer.WriteHeader(http.StatusOK)
	if request.Method != http.MethodHead {
		_, _ = writer.Write(body)
	}
}
