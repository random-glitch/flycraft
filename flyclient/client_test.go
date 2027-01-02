package flyclient

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"strings"
	"testing"
	"time"
)

func TestStrengthToUnits(t *testing.T) {
	units, err := StrengthToUnits(1000)
	if err != nil {
		t.Fatal(err)
	}
	if units != 1677721 {
		t.Fatalf("units = %d, want 1677721", units)
	}
	maximum := float64(MaxInputUnits) * StepsPerSecond / (1 << 24)
	if _, err := StrengthToUnits(maximum); err != nil {
		t.Fatalf("maximum strength rejected: %v", err)
	}
	for _, value := range []float64{-1, 10000, maximum + 1, math.NaN(), math.Inf(1)} {
		if _, err := StrengthToUnits(value); err == nil {
			t.Errorf("StrengthToUnits(%v) succeeded", value)
		}
	}
}

func TestNewRequestRejectsTooManyInputs(t *testing.T) {
	if _, err := NewRequest(Tick{Strengths: make([]float64, MaxGroups+1), Steps: 1}); err == nil {
		t.Fatal("oversized input list was accepted")
	}
	request, err := NewRequest(Tick{Strengths: []float64{0, 1000}, Steps: 25, Learn: true})
	if err != nil {
		t.Fatal(err)
	}
	if request.Type != "tick" || request.Steps != 25 || !request.Learn || len(request.Inputs) != 2 || request.Inputs[1] != 1677721 {
		t.Fatalf("request = %+v", request)
	}
}

func TestRefusedSecondClient(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		first, err := listener.Accept()
		if err != nil {
			return
		}
		defer first.Close()
		decoder := json.NewDecoder(first)
		encoder := json.NewEncoder(first)
		var message map[string]any
		if decoder.Decode(&message) != nil {
			return
		}
		_ = encoder.Encode(map[string]any{"type": "connected", "ok": true, "n": 16, "seed": 9, "readout": []uint32{0}})
		second, err := listener.Accept()
		if err != nil {
			return
		}
		_ = json.NewEncoder(second).Encode(map[string]any{"type": "error", "ok": false, "error": "another client is already connected"})
		_ = second.Close()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	first, err := Connect(ctx, listener.Addr().String(), Config{Seed: 9, Readout: []uint32{0}, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	_, err = Connect(ctx, listener.Addr().String(), Config{Seed: 9, Readout: []uint32{0}, Timeout: time.Second})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("second connect error = %v, want ErrRefused", err)
	}
	_ = listener.Close()
	<-serverDone
}

func TestDroppedConnectionIsUncertain(t *testing.T) {
	address, stop := oneShotServer(t, func(connection net.Conn) {
		decoder := json.NewDecoder(connection)
		encoder := json.NewEncoder(connection)
		var message map[string]any
		if decoder.Decode(&message) != nil {
			return
		}
		_ = encoder.Encode(map[string]any{"type": "connected", "ok": true, "n": 16, "seed": 9, "readout": []uint32{0}})
		if decoder.Decode(&message) != nil {
			return
		}
		_ = connection.Close()
	})
	defer stop()
	client, err := Connect(context.Background(), address, Config{Seed: 9, Readout: []uint32{0}, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_, err = client.Tick(context.Background(), Tick{Strengths: []float64{0}, Steps: 1})
	if !errors.Is(err, ErrDropped) || !errors.Is(err, ErrMayHaveRun) {
		t.Fatalf("tick error = %v, want dropped and uncertain", err)
	}
	if !strings.Contains(err.Error(), "do not resend") {
		t.Fatalf("tick error does not explain replay safety: %v", err)
	}
}

func TestServiceNeverAnswersTimesOut(t *testing.T) {
	address, stop := oneShotServer(t, func(connection net.Conn) {
		decoder := json.NewDecoder(connection)
		encoder := json.NewEncoder(connection)
		var message map[string]any
		if decoder.Decode(&message) != nil {
			return
		}
		_ = encoder.Encode(map[string]any{"type": "connected", "ok": true, "n": 16, "seed": 9, "readout": []uint32{0}})
		if decoder.Decode(&message) != nil {
			return
		}
		time.Sleep(250 * time.Millisecond)
	})
	defer stop()
	client, err := Connect(context.Background(), address, Config{Seed: 9, Readout: []uint32{0}, Timeout: 30 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_, err = client.Tick(context.Background(), Tick{Strengths: []float64{0}, Steps: 1})
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, ErrMayHaveRun) {
		t.Fatalf("tick error = %v, want timeout and uncertain", err)
	}
}

func TestRejectedTickReturnsServiceError(t *testing.T) {
	address, stop := oneShotServer(t, func(connection net.Conn) {
		decoder := json.NewDecoder(connection)
		encoder := json.NewEncoder(connection)
		var message map[string]any
		if decoder.Decode(&message) != nil {
			return
		}
		_ = encoder.Encode(map[string]any{"type": "connected", "ok": true, "n": 16, "seed": 9, "readout": []uint32{0}})
		if decoder.Decode(&message) != nil {
			return
		}
		_ = encoder.Encode(map[string]any{"type": "error", "ok": false, "error": "bad tick", "tick": 1})
	})
	defer stop()
	client, err := Connect(context.Background(), address, Config{Seed: 9, Readout: []uint32{0}, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_, err = client.Tick(context.Background(), Tick{Strengths: []float64{0}, Steps: 1})
	var serviceError *ServiceError
	if !errors.As(err, &serviceError) || !strings.Contains(serviceError.Error(), "bad tick") {
		t.Fatalf("tick error = %v, want ServiceError", err)
	}
}

func TestReconnectRetriesRefusalAndContinues(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan error, 1)
	go func() {
		first, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		decoder := json.NewDecoder(first)
		encoder := json.NewEncoder(first)
		var message map[string]any
		if err := decoder.Decode(&message); err != nil {
			done <- err
			return
		}
		if err := encoder.Encode(map[string]any{"type": "connected", "ok": true, "n": 16, "seed": 9, "readout": []uint32{0}}); err != nil {
			done <- err
			return
		}
		if err := decoder.Decode(&message); err != nil {
			done <- err
			return
		}
		if err := encoder.Encode(map[string]any{"type": "tick", "ok": true, "tick": 1, "step": 10, "steps_done": 10}); err != nil {
			done <- err
			return
		}
		var extra any
		if err := decoder.Decode(&extra); err == nil {
			done <- errors.New("first connection remained open")
			return
		}
		_ = first.Close()
		second, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		_ = json.NewEncoder(second).Encode(map[string]any{"type": "error", "ok": false, "error": "another client is already connected"})
		_ = second.Close()
		third, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer third.Close()
		decoder = json.NewDecoder(third)
		encoder = json.NewEncoder(third)
		if err := decoder.Decode(&message); err != nil {
			done <- err
			return
		}
		if err := encoder.Encode(map[string]any{"type": "connected", "ok": true, "n": 16, "seed": 9, "readout": []uint32{0}}); err != nil {
			done <- err
			return
		}
		if err := decoder.Decode(&message); err != nil {
			done <- err
			return
		}
		done <- encoder.Encode(map[string]any{"type": "tick", "ok": true, "tick": 2, "step": 20, "steps_done": 10})
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	client, err := Connect(ctx, listener.Addr().String(), Config{Seed: 9, Readout: []uint32{0}, Timeout: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.Tick(ctx, Tick{Strengths: []float64{0}, Steps: 10}); err != nil {
		t.Fatal(err)
	}
	if err := client.Reconnect(ctx); err != nil {
		t.Fatal(err)
	}
	response, err := client.Tick(ctx, Tick{Strengths: []float64{0}, Steps: 10})
	if err != nil {
		t.Fatal(err)
	}
	if response.Step != 20 {
		t.Fatalf("step after reconnect = %d, want 20", response.Step)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("reconnect server did not finish")
	}
}

func oneShotServer(t *testing.T, handler func(net.Conn)) (string, func()) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		connection, err := listener.Accept()
		if err == nil {
			handler(connection)
			_ = connection.Close()
		}
	}()
	return listener.Addr().String(), func() {
		_ = listener.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("test server did not stop")
		}
	}
}
