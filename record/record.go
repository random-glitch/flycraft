package record

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/random-glitch/flycraft/flyclient"
)

const (
	FormatName   = "flycraft-record"
	Version      = 1
	queueSize    = 1024
	syncInterval = 250 * time.Millisecond
)

var ErrQueueFull = errors.New("record: recording queue full; tick lost")
var ErrClosed = errors.New("record: writer is closed")

type Header struct {
	Format       string     `json:"format"`
	Version      int        `json:"version"`
	StartTime    time.Time  `json:"start_time"`
	Seed         uint32     `json:"seed"`
	Brain        string     `json:"brain"`
	StepsPerTick int        `json:"steps_per_tick"`
	InputGroups  int        `json:"input_groups"`
	ReadoutCells int        `json:"readout_cells"`
	Groups       [][]uint32 `json:"groups"`
	Readout      []uint32   `json:"readout"`
	Notes        string     `json:"notes,omitempty"`
}

type Tick struct {
	Input    flyclient.Tick    `json:"input"`
	Request  flyclient.Request `json:"request"`
	Response json.RawMessage   `json:"response"`
	Extras   map[string]any    `json:"extras,omitempty"`
	Lost     uint64            `json:"lost_ticks,omitempty"`
}

type lossFooter struct {
	Lost uint64 `json:"lost_ticks"`
}

type Recording struct {
	Header Header
	Ticks  []Tick
	Cut    bool
	Lost   uint64
}

type queuedLine struct {
	data     []byte
	enqueued time.Time
}

type Writer struct {
	file       *os.File
	compressed *gzip.Writer
	header     Header
	done       chan struct{}
	closeDone  chan struct{}
	stopSync   chan struct{}
	syncDone   chan struct{}

	writeMu     sync.Mutex
	stateMu     sync.Mutex
	queueMu     sync.Mutex
	queueCond   *sync.Cond
	queue       []queuedLine
	queueClosed bool
	closed      bool
	writeErr    error
	closeErr    error
	closeOnce   sync.Once
	lost        atomic.Uint64
}

func Create(path string, header Header) (*Writer, error) {
	if header.Format == "" {
		header.Format = FormatName
	}
	if header.Version == 0 {
		header.Version = Version
	}
	if header.StartTime.IsZero() {
		header.StartTime = time.Now().UTC()
	}
	if header.StepsPerTick == 0 {
		header.StepsPerTick = 500
	}
	if header.InputGroups == 0 {
		header.InputGroups = len(header.Groups)
	}
	if header.ReadoutCells == 0 {
		header.ReadoutCells = len(header.Readout)
	}
	if header.Format != FormatName || header.Version != Version {
		return nil, fmt.Errorf("unsupported recording format %q version %d", header.Format, header.Version)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	compressed := gzip.NewWriter(file)
	headerLine, err := json.Marshal(header)
	if err == nil {
		headerLine = append(headerLine, '\n')
		_, err = compressed.Write(headerLine)
	}
	if err == nil {
		err = compressed.Flush()
	}
	if err == nil {
		err = file.Sync()
	}
	if err != nil {
		_ = compressed.Close()
		_ = file.Close()
		return nil, err
	}
	writer := &Writer{
		file: file, compressed: compressed, header: header,
		done: make(chan struct{}), closeDone: make(chan struct{}),
		stopSync: make(chan struct{}), syncDone: make(chan struct{}),
	}
	writer.queueCond = sync.NewCond(&writer.queueMu)
	go writer.run()
	go writer.syncLoop()
	return writer, nil
}

func NewTick(input flyclient.Tick, response flyclient.Response, extras map[string]any) (Tick, error) {
	var request flyclient.Request
	if response.SentRequest != nil {
		request = *response.SentRequest
		request.Inputs = append([]uint32(nil), request.Inputs...)
		input.Steps = request.Steps
	} else {
		if input.Steps == 0 {
			if response.StepsDone == 0 {
				return Tick{}, fmt.Errorf("cannot determine effective steps for a zero-step input")
			}
			input.Steps = int(response.StepsDone)
		}
		var err error
		request, err = flyclient.NewRequest(input)
		if err != nil {
			return Tick{}, err
		}
	}
	raw, err := response.Encoded()
	if err != nil {
		return Tick{}, err
	}
	return Tick{
		Input: input, Request: request, Response: append(json.RawMessage(nil), raw...),
		Extras: extras,
	}, nil
}

func (w *Writer) WriteTick(input flyclient.Tick, response flyclient.Response, extras map[string]any) error {
	if input.Steps == 0 && response.SentRequest == nil && w.header.StepsPerTick != 0 {
		input.Steps = w.header.StepsPerTick
	}
	tick, err := NewTick(input, response, extras)
	if err != nil {
		return err
	}
	return w.Write(tick)
}

func (w *Writer) Write(tick Tick) error {
	w.writeMu.Lock()
	defer w.writeMu.Unlock()
	if w.closed {
		w.lost.Add(1)
		return ErrClosed
	}
	if err := w.getError(); err != nil {
		w.lost.Add(1)
		return err
	}
	tick.Lost = w.lost.Load()
	line, err := json.Marshal(tick)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	w.queueMu.Lock()
	if len(w.queue) >= queueSize {
		w.queueMu.Unlock()
		lost := w.lost.Add(1)
		return fmt.Errorf("%w: %d ticks lost", ErrQueueFull, lost)
	}
	w.queue = append(w.queue, queuedLine{data: line, enqueued: time.Now()})
	w.queueCond.Signal()
	w.queueMu.Unlock()
	return nil
}

func (w *Writer) Lost() uint64 {
	return w.lost.Load()
}

func (w *Writer) getError() error {
	w.stateMu.Lock()
	defer w.stateMu.Unlock()
	return w.writeErr
}

func (w *Writer) setError(err error) {
	w.stateMu.Lock()
	if w.writeErr == nil {
		w.writeErr = err
	}
	w.stateMu.Unlock()
}

func (w *Writer) run() {
	defer close(w.done)
	for {
		w.queueMu.Lock()
		for len(w.queue) == 0 && !w.queueClosed {
			w.queueCond.Wait()
		}
		if len(w.queue) == 0 && w.queueClosed {
			w.queueMu.Unlock()
			return
		}
		line := w.queue[0]
		w.queue[0] = queuedLine{}
		w.queue = w.queue[1:]
		if len(w.queue) == 0 {
			w.queue = nil
		}
		w.queueMu.Unlock()
		if err := w.getError(); err != nil {
			w.lost.Add(1)
			continue
		}
		if _, err := w.compressed.Write(line.data); err != nil {
			w.setError(err)
			w.lost.Add(1)
			continue
		}
		if err := w.compressed.Flush(); err != nil {
			w.setError(err)
			w.lost.Add(1)
		}
	}
}

func (w *Writer) syncLoop() {
	defer close(w.syncDone)
	ticker := time.NewTicker(syncInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if err := w.file.Sync(); err != nil {
				w.setError(err)
			}
		case <-w.stopSync:
			return
		}
	}
}

func (w *Writer) Close() error {
	w.closeOnce.Do(func() {
		w.writeMu.Lock()
		w.closed = true
		w.queueMu.Lock()
		w.queueClosed = true
		w.queueCond.Broadcast()
		w.queueMu.Unlock()
		w.writeMu.Unlock()
		<-w.done
		close(w.stopSync)
		<-w.syncDone
		writeErr := w.getError()
		lost := w.lost.Load()
		if lost != 0 {
			footer, err := json.Marshal(lossFooter{Lost: lost})
			if err == nil {
				_, err = w.compressed.Write(append(footer, '\n'))
			}
			if err == nil {
				err = w.compressed.Flush()
			}
			if err != nil {
				if writeErr == nil {
					writeErr = err
				} else {
					writeErr = errors.Join(writeErr, err)
				}
			}
		}
		if err := w.compressed.Close(); writeErr == nil && err != nil {
			writeErr = err
		}
		if err := w.file.Sync(); writeErr == nil && err != nil {
			writeErr = err
		}
		if err := w.file.Close(); writeErr == nil && err != nil {
			writeErr = err
		}
		if lost != 0 {
			lossErr := fmt.Errorf("record: %d ticks lost", lost)
			if writeErr == nil {
				writeErr = lossErr
			} else {
				writeErr = errors.Join(writeErr, lossErr)
			}
		}
		w.stateMu.Lock()
		w.closeErr = writeErr
		w.stateMu.Unlock()
		close(w.closeDone)
	})
	<-w.closeDone
	w.stateMu.Lock()
	defer w.stateMu.Unlock()
	return w.closeErr
}

func parseLossFooter(line []byte) (uint64, bool, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(line, &fields); err != nil || len(fields) != 1 {
		return 0, false, nil
	}
	raw, ok := fields["lost_ticks"]
	if !ok {
		return 0, false, nil
	}
	var lost uint64
	if err := json.Unmarshal(raw, &lost); err != nil {
		return 0, true, err
	}
	return lost, true, nil
}

func Read(path string) (*Recording, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return &Recording{Cut: true}, nil
		}
		return nil, err
	}
	data, readErr := io.ReadAll(compressed)
	closeErr := compressed.Close()
	if readErr == nil {
		readErr = closeErr
	}
	cut := false
	if readErr != nil {
		if !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
			return nil, fmt.Errorf("read recording: %w", readErr)
		}
		cut = true
	}
	result := &Recording{Cut: cut}
	lines := bytes.Split(data, []byte{'\n'})
	terminated := len(data) == 0 || data[len(data)-1] == '\n'
	if terminated && len(lines) != 0 {
		lines = lines[:len(lines)-1]
	}
	footerSeen := false
	for index, line := range lines {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if footerSeen {
			return nil, fmt.Errorf("record tick %d after loss footer", index)
		}
		if index == 0 {
			if err := json.Unmarshal(line, &result.Header); err != nil {
				if cut && index == len(lines)-1 {
					result.Header = Header{}
					return result, nil
				}
				return nil, fmt.Errorf("read header: %w", err)
			}
			if result.Header.Format != FormatName || result.Header.Version != Version {
				return nil, fmt.Errorf("unsupported recording format %q version %d", result.Header.Format, result.Header.Version)
			}
			continue
		}
		if index > 0 {
			lost, footer, err := parseLossFooter(line)
			if err != nil {
				return nil, fmt.Errorf("read loss footer: %w", err)
			}
			if footer {
				result.Lost = lost
				footerSeen = true
				continue
			}
		}
		var tick Tick
		if err := json.Unmarshal(line, &tick); err != nil {
			if cut && index == len(lines)-1 && !terminated {
				break
			}
			return nil, fmt.Errorf("read tick %d: %w", index, err)
		}
		result.Ticks = append(result.Ticks, tick)
		if tick.Lost > result.Lost {
			result.Lost = tick.Lost
		}
	}
	if !terminated && !cut && len(lines) != 0 {
		return nil, fmt.Errorf("recording ends with an unterminated tick")
	}
	if result.Header.Format == "" {
		if cut {
			return result, nil
		}
		return nil, fmt.Errorf("recording has no header")
	}
	return result, nil
}
