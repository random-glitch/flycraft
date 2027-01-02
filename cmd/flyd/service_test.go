package main

import (
	"encoding/json"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/random-glitch/flycraft/brain"
	"github.com/random-glitch/flycraft/card"
)

type fakeEngine struct {
	mu                                               sync.Mutex
	n                                                int
	counts                                           []uint16
	stats                                            rawStats
	delta                                            uint16
	deltaSpikes                                      uint64
	deltaGSat, deltaVSat                             uint32
	runs, resets                                     int
	groupsCalls, learnCalls, clearCalls, forgetCalls int
	groups                                           [][]uint32
	rates                                            [card.Groups]uint32
	runHook                                          func()
	runErr                                           error
	readErr                                          error
}

func newFakeEngine(n int) *fakeEngine {
	return &fakeEngine{
		n: n, counts: make([]uint16, n), delta: 3,
		deltaSpikes: 3, deltaGSat: 3, deltaVSat: 2,
		stats: rawStats{Hash: 0xabc},
	}
}

func (f *fakeEngine) N() int { return f.n }

func (f *fakeEngine) SetInputGroups(groups [][]uint32) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.groupsCalls++
	f.groups = cloneGroups(groups)
	return nil
}

func (f *fakeEngine) SetRates(rates [card.Groups]uint32) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rates = rates
	return nil
}

func (f *fakeEngine) Run(seed uint32, steps int, reset bool, rates [card.Groups]uint32) (runResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.runErr != nil {
		return runResult{}, f.runErr
	}
	f.rates = rates
	if f.runHook != nil {
		f.runHook()
	}
	if reset {
		f.counts = make([]uint16, f.n)
		f.stats = rawStats{}
		f.resets++
	}
	for i := range f.counts {
		f.counts[i] += f.delta
	}
	f.stats.Spikes += f.deltaSpikes
	f.stats.GSat += f.deltaGSat
	f.stats.VSat += f.deltaVSat
	f.runs++
	f.stats.Hash = 0x1000 + uint64(f.runs)
	return runResult{StepsDone: uint32(steps), Stats: f.stats}, nil
}

func (f *fakeEngine) ReadCounts(ids []uint32) ([]uint16, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.readErr != nil {
		return nil, f.readErr
	}
	out := make([]uint16, len(ids))
	for i, id := range ids {
		out[i] = f.counts[id]
	}
	return out, nil
}

func (f *fakeEngine) Stats() rawStats {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stats
}

func (f *fakeEngine) Learn(brain.LearnParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.learnCalls++
	return nil
}

func (f *fakeEngine) Forget() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forgetCalls++
	return nil
}

func (f *fakeEngine) ClearCounts() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clearCalls++
	for i := range f.counts {
		f.counts[i] = 0
	}
	return nil
}

func (f *fakeEngine) Close() error { return nil }

func testGroups(n int) [][]uint32 {
	groups := make([][]uint32, card.Groups)
	groups[0] = []uint32{0}
	for i := 1; i < n; i++ {
		groups[1] = append(groups[1], uint32(i))
	}
	return groups
}

func TestTickDeltaHandlesCounterWrapAndLearning(t *testing.T) {
	f := newFakeEngine(4)
	f.counts[0] = 65535
	f.stats.Spikes = ^uint64(0) - 1
	f.stats.GSat = ^uint32(0) - 1
	f.stats.VSat = 10
	s := newService(f, 4971, 655, 500, time.Second)
	if err := s.configure(7, testGroups(4), []uint32{0, 1}); err != nil {
		t.Fatal(err)
	}
	resp, err := s.runTick([card.Groups]uint32{}, true, false, false, 500)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Counts[0] != 3 || resp.Counts[1] != 3 {
		t.Fatalf("wrapped counts = %v, want 3 and 3", resp.Counts)
	}
	if resp.TickSpikes != 3 || resp.Spikes != 1 {
		t.Fatalf("spike delta/cumulative = %d/%d, want 3/1", resp.TickSpikes, resp.Spikes)
	}
	if resp.TickGSat != 3 || resp.GSat != 1 || resp.TickVSat != 2 || resp.VSat != 12 {
		t.Fatalf("saturation deltas are wrong: %+v", resp)
	}
	if resp.Step != 500 || f.learnCalls != 1 || f.clearCalls != 1 {
		t.Fatalf("step/learn/clear = %d/%d/%d", resp.Step, f.learnCalls, f.clearCalls)
	}
	resp, err = s.runTick([card.Groups]uint32{}, false, false, false, 500)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Step != 1000 || resp.Counts[0] != 3 || resp.Spikes != 4 {
		t.Fatalf("second tick = %+v", resp)
	}
}

func TestLateTicksAreCountedNotSkipped(t *testing.T) {
	f := newFakeEngine(4)
	s := newService(f, 4971, 655, 500, time.Nanosecond)
	if err := s.configure(1, testGroups(4), []uint32{0}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		resp, err := s.runTick([card.Groups]uint32{}, false, false, i == 1, 500)
		if err != nil {
			t.Fatal(err)
		}
		if !resp.Late || resp.LateTicks != uint64(i) || resp.Tick != uint64(i) {
			t.Fatalf("late response %d = %+v", i, resp)
		}
	}
	if f.runs != 2 {
		t.Fatalf("runs = %d, want 2", f.runs)
	}
}

type testClient struct {
	conn net.Conn
	dec  *json.Decoder
	enc  *json.Encoder
}

func dialTestClient(t *testing.T, address string) *testClient {
	t.Helper()
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	return &testClient{conn: conn, dec: json.NewDecoder(conn), enc: json.NewEncoder(conn)}
}

func (c *testClient) send(t *testing.T, value any) {
	t.Helper()
	if err := c.enc.Encode(value); err != nil {
		t.Fatal(err)
	}
}

func (c *testClient) receive(t *testing.T) map[string]any {
	t.Helper()
	var msg map[string]any
	if err := c.dec.Decode(&msg); err != nil {
		t.Fatal(err)
	}
	return msg
}

func TestServerRefusesSecondClientAndReconnectsSameLife(t *testing.T) {
	f := newFakeEngine(4)
	s := newService(f, 4971, 655, 500, time.Second)
	srv := newServer(s)
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(listener) }()
	defer srv.Close()

	first := dialTestClient(t, listener.Addr().String())
	defer first.conn.Close()
	first.send(t, map[string]any{
		"type": "connect", "seed": 9, "groups": testGroups(4), "readout": []uint32{0, 1},
	})
	if msg := first.receive(t); msg["ok"] != true {
		t.Fatalf("connect response = %v", msg)
	}

	second := dialTestClient(t, listener.Addr().String())
	defer second.conn.Close()
	if msg := second.receive(t); !strings.Contains(msg["error"].(string), "another client") {
		t.Fatalf("second client response = %v", msg)
	}

	first.send(t, map[string]any{
		"type": "tick", "inputs": make([]uint32, card.Groups), "new_life": true, "steps": 2,
	})
	msg := first.receive(t)
	if msg["ok"] != true || uint32(msg["step"].(float64)) != 2 {
		t.Fatalf("first tick = %v", msg)
	}
	_ = first.conn.Close()

	deadline := time.Now().Add(time.Second)
	for {
		srv.mu.Lock()
		active := srv.active
		srv.mu.Unlock()
		if active == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("first client did not disconnect")
		}
		time.Sleep(time.Millisecond)
	}

	third := dialTestClient(t, listener.Addr().String())
	defer third.conn.Close()
	third.send(t, map[string]any{
		"type": "connect", "seed": 9, "groups": testGroups(4), "readout": []uint32{0, 1},
	})
	if msg := third.receive(t); msg["ok"] != true {
		t.Fatalf("reconnect response = %v", msg)
	}
	third.send(t, map[string]any{
		"type": "tick", "inputs": make([]uint32, card.Groups), "steps": 2,
	})
	msg = third.receive(t)
	if msg["ok"] != true || uint32(msg["step"].(float64)) != 4 {
		t.Fatalf("reconnected tick = %v", msg)
	}
	if f.resets != 1 || f.groupsCalls != 1 || f.runs != 2 {
		t.Fatalf("reconnect reset/groups/runs = %d/%d/%d", f.resets, f.groupsCalls, f.runs)
	}
}

func TestRunErrorIsNotMarkedLate(t *testing.T) {
	f := newFakeEngine(4)
	f.runErr = errors.New("run failed")
	s := newService(f, 4971, 655, 500, time.Second)
	if err := s.configure(1, testGroups(4), []uint32{0}); err != nil {
		t.Fatal(err)
	}
	resp, err := s.runTick([card.Groups]uint32{}, false, false, true, 500)
	if err == nil {
		t.Fatal("run error was not returned")
	}
	if resp.Late || resp.LateTicks != 0 {
		t.Fatalf("pre-run error was marked late: %+v", resp)
	}
}

func TestPostRunReadErrorKeepsLifeState(t *testing.T) {
	f := newFakeEngine(4)
	f.readErr = errors.New("read failed")
	s := newService(f, 4971, 655, 500, time.Second)
	if err := s.configure(1, testGroups(4), []uint32{0}); err != nil {
		t.Fatal(err)
	}
	resp, err := s.runTick([card.Groups]uint32{}, false, false, true, 2)
	if err == nil {
		t.Fatal("post-run read error was not returned")
	}
	if resp.Step != 2 || resp.Spikes != 3 {
		t.Fatalf("failed read lost completed run: %+v", resp)
	}
	f.readErr = nil
	resp, err = s.runTick([card.Groups]uint32{}, false, false, false, 2)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Step != 4 || resp.Spikes != 6 || resp.TickSpikes != 3 || resp.Counts[0] != 3 {
		t.Fatalf("next tick did not continue the completed life: %+v", resp)
	}
}

func TestTypeLessConnectDetectsWhitespaceAndObjects(t *testing.T) {
	for _, raw := range []string{`  [[0], [1]]  `, ` {"0":[0],"31":[1]} `} {
		if !looksLikeConnect(wireMessage{Inputs: json.RawMessage(raw)}) {
			t.Errorf("connect shape %s was not recognized", raw)
		}
	}
	for _, raw := range []string{` [0, 1] `, ` {"0":1,"31":2} `} {
		if looksLikeConnect(wireMessage{Inputs: json.RawMessage(raw)}) {
			t.Errorf("rate shape %s was mistaken for a connect", raw)
		}
	}
}

func TestProtocolParsesAll32GroupsAndRates(t *testing.T) {
	groups, err := parseInputGroups(json.RawMessage(`{"0":[0],"31":[1]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != card.Groups || groups[0][0] != 0 || groups[31][0] != 1 {
		t.Fatalf("groups = %v", groups)
	}
	rates, err := parseRates(json.RawMessage(`[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,16777215]`))
	if err != nil {
		t.Fatal(err)
	}
	if rates[31] != 0x00ffffff {
		t.Fatalf("group 31 rate = %d", rates[31])
	}
	if _, err := parseRates(json.RawMessage(`[16777216]`)); err == nil {
		t.Fatal("over-wide rate was accepted")
	}
}
