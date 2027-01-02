package flyclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	MaxGroups      = 32
	MaxReadout     = 64
	StepsPerSecond = 10000
	MaxInputUnits  = 1<<24 - 1

	defaultSteps     = 500
	defaultTimeout   = 5 * time.Second
	maximumTickSteps = 65535
)

var (
	ErrRefused    = errors.New("flyd refused connection: another client is already connected")
	ErrDropped    = errors.New("flyd connection dropped")
	ErrTimeout    = errors.New("flyd request timed out")
	ErrMayHaveRun = errors.New("tick may already have run; do not resend it; reconnect and compare step numbers")
)

type Config struct {
	Seed    uint32
	Groups  [][]uint32
	Readout []uint32
	Steps   int
	Timeout time.Duration
}

type Tick struct {
	Strengths []float64 `json:"strengths"`
	Steps     int       `json:"steps"`
	Learn     bool      `json:"learn"`
	Forget    bool      `json:"forget"`
	NewLife   bool      `json:"new_life"`
}

type Request struct {
	Type    string   `json:"type"`
	Inputs  []uint32 `json:"inputs"`
	Steps   int      `json:"steps"`
	Learn   bool     `json:"learn"`
	Forget  bool     `json:"forget"`
	NewLife bool     `json:"new_life"`
}

type Response struct {
	Type        string          `json:"type"`
	OK          bool            `json:"ok"`
	Tick        uint64          `json:"tick"`
	Counts      []uint32        `json:"counts"`
	CellIDs     []uint32        `json:"cell_ids"`
	Spikes      uint64          `json:"spikes"`
	TickSpikes  uint64          `json:"tick_spikes"`
	Hash        string          `json:"hash"`
	Fingerprint string          `json:"fingerprint"`
	Step        uint32          `json:"step"`
	StepsDone   uint32          `json:"steps_done"`
	GSat        uint64          `json:"g_sat"`
	VSat        uint64          `json:"v_sat"`
	TickGSat    uint64          `json:"tick_g_sat"`
	TickVSat    uint64          `json:"tick_v_sat"`
	DurationMS  float64         `json:"duration_ms"`
	Late        bool            `json:"late"`
	LateTicks   uint64          `json:"late_ticks"`
	Learn       bool            `json:"learn"`
	Forget      bool            `json:"forget"`
	NewLife     bool            `json:"new_life"`
	Error       string          `json:"error,omitempty"`
	Raw         json.RawMessage `json:"-"`
	SentRequest *Request        `json:"-"`
}

type ServiceError struct {
	Message  string
	Response Response
}

func (e *ServiceError) Error() string {
	if e.Response.Tick != 0 {
		return fmt.Sprintf("flyd rejected tick %d: %s", e.Response.Tick, e.Message)
	}
	return "flyd rejected tick: " + e.Message
}

type Client struct {
	mu     sync.Mutex
	addr   string
	config Config
	conn   net.Conn
	dec    *json.Decoder
	enc    *json.Encoder
	closed bool
}

type connectMessage struct {
	Type    string     `json:"type"`
	Seed    uint32     `json:"seed"`
	Groups  [][]uint32 `json:"groups,omitempty"`
	Readout []uint32   `json:"readout,omitempty"`
}

type connectedMessage struct {
	Type    string   `json:"type"`
	OK      bool     `json:"ok"`
	N       int      `json:"n"`
	Seed    uint32   `json:"seed"`
	Readout []uint32 `json:"readout"`
	Error   string   `json:"error"`
}

func StrengthToUnits(strength float64) (uint32, error) {
	maximum := float64(MaxInputUnits) * StepsPerSecond / (1 << 24)
	if math.IsNaN(strength) || math.IsInf(strength, 0) || strength < 0 || strength > maximum {
		return 0, fmt.Errorf("input strength %v spikes/s is outside 0..%v", strength, maximum)
	}
	if strength == maximum {
		return MaxInputUnits, nil
	}
	units := math.Floor(strength * (1 << 24) / StepsPerSecond)
	if units < 0 || units > MaxInputUnits {
		return 0, fmt.Errorf("input strength %v spikes/s converts outside service units", strength)
	}
	return uint32(units), nil
}

func NewRequest(tick Tick) (Request, error) {
	if len(tick.Strengths) > MaxGroups {
		return Request{}, fmt.Errorf("got %d input groups, want at most %d", len(tick.Strengths), MaxGroups)
	}
	if tick.Steps < 0 {
		return Request{}, fmt.Errorf("steps must not be negative, got %d", tick.Steps)
	}
	inputs := make([]uint32, len(tick.Strengths))
	for i, strength := range tick.Strengths {
		units, err := StrengthToUnits(strength)
		if err != nil {
			return Request{}, fmt.Errorf("input %d: %w", i, err)
		}
		inputs[i] = units
	}
	return Request{
		Type: "tick", Inputs: inputs, Steps: tick.Steps,
		Learn: tick.Learn, Forget: tick.Forget, NewLife: tick.NewLife,
	}, nil
}

func (r *Response) UnmarshalJSON(data []byte) error {
	type responseAlias Response
	var decoded responseAlias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*r = Response(decoded)
	r.Raw = append(json.RawMessage(nil), data...)
	return nil
}

func (r Response) Encoded() (json.RawMessage, error) {
	if len(r.Raw) != 0 {
		return append(json.RawMessage(nil), r.Raw...), nil
	}
	return json.Marshal(r)
}

func Connect(ctx context.Context, addr string, config Config) (*Client, error) {
	config, err := normalizeConfig(config)
	if err != nil {
		return nil, err
	}
	client := &Client{addr: addr, config: config}
	client.mu.Lock()
	defer client.mu.Unlock()
	if err := client.connectLocked(ctx); err != nil {
		return nil, err
	}
	return client, nil
}

func normalizeConfig(config Config) (Config, error) {
	if len(config.Groups) > MaxGroups {
		return Config{}, fmt.Errorf("got %d input groups, want at most %d", len(config.Groups), MaxGroups)
	}
	if len(config.Readout) > MaxReadout {
		return Config{}, fmt.Errorf("got %d readout cells, want at most %d", len(config.Readout), MaxReadout)
	}
	if config.Steps == 0 {
		config.Steps = defaultSteps
	}
	if config.Steps < 0 || config.Steps > maximumTickSteps && len(config.Readout) != 0 {
		return Config{}, fmt.Errorf("invalid steps per tick %d", config.Steps)
	}
	if config.Timeout < 0 {
		return Config{}, fmt.Errorf("timeout must not be negative")
	}
	if config.Timeout == 0 {
		config.Timeout = defaultTimeout
	}
	config.Groups = cloneGroups(config.Groups)
	config.Readout = append([]uint32(nil), config.Readout...)
	return config, nil
}

func cloneGroups(groups [][]uint32) [][]uint32 {
	if groups == nil {
		return nil
	}
	result := make([][]uint32, len(groups))
	for i := range groups {
		result[i] = append([]uint32(nil), groups[i]...)
	}
	return result
}

func (c *Client) Reconnect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("flyd client is closed")
	}
	c.closeConnLocked()
	operation, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()
	var lastErr error
	for {
		err := c.connectLocked(operation)
		if err == nil {
			return nil
		}
		lastErr = err
		if !errors.Is(err, ErrRefused) {
			return err
		}
		select {
		case <-operation.Done():
			return lastErr
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	return c.closeConnLocked()
}

func (c *Client) closeConnLocked() error {
	if c.conn == nil {
		return nil
	}
	err := c.conn.Close()
	c.conn, c.dec, c.enc = nil, nil, nil
	return err
}

func (c *Client) connectLocked(ctx context.Context) error {
	operation, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()
	dialer := net.Dialer{}
	connection, err := dialer.DialContext(operation, "tcp", c.addr)
	if err != nil {
		return c.connectError(operation, err)
	}
	c.conn = connection
	c.dec = json.NewDecoder(connection)
	c.enc = json.NewEncoder(connection)
	raw, err := c.exchangeLocked(operation, connectMessage{
		Type: "connect", Seed: c.config.Seed,
		Groups: c.config.Groups, Readout: c.config.Readout,
	})
	if err != nil {
		c.closeConnLocked()
		return c.connectError(operation, err)
	}
	var header struct {
		Type  string `json:"type"`
		OK    *bool  `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		c.closeConnLocked()
		return fmt.Errorf("flyd connect returned invalid response: %w", err)
	}
	if header.Type == "error" || header.OK != nil && !*header.OK {
		c.closeConnLocked()
		if strings.Contains(strings.ToLower(header.Error), "another client") {
			return ErrRefused
		}
		return fmt.Errorf("flyd connect rejected: %s", header.Error)
	}
	var connected connectedMessage
	if err := json.Unmarshal(raw, &connected); err != nil {
		c.closeConnLocked()
		return fmt.Errorf("flyd connect returned invalid response: %w", err)
	}
	if !connected.OK {
		c.closeConnLocked()
		return fmt.Errorf("flyd connect returned an unsuccessful response")
	}
	return nil
}

func (c *Client) connectError(ctx context.Context, err error) error {
	if ctx.Err() != nil || isTimeout(err) {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	return fmt.Errorf("%w: %v", ErrDropped, err)
}

func (c *Client) Tick(ctx context.Context, tick Tick) (Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.conn == nil {
		return Response{}, fmt.Errorf("flyd client is not connected")
	}
	if tick.Steps == 0 {
		tick.Steps = c.config.Steps
	}
	request, err := NewRequest(tick)
	if err != nil {
		return Response{}, err
	}
	response, err := c.tickRequestLocked(ctx, request)
	return withSentRequest(response, request), err
}

func (c *Client) TickRequest(ctx context.Context, request Request) (Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.conn == nil {
		return Response{}, fmt.Errorf("flyd client is not connected")
	}
	if request.Type == "" {
		request.Type = "tick"
	}
	if request.Type != "tick" {
		return Response{}, fmt.Errorf("unsupported request type %q", request.Type)
	}
	if len(request.Inputs) > MaxGroups {
		return Response{}, fmt.Errorf("got %d input groups, want at most %d", len(request.Inputs), MaxGroups)
	}
	for i, input := range request.Inputs {
		if input > MaxInputUnits {
			return Response{}, fmt.Errorf("input %d strength %d exceeds 24 bits", i, input)
		}
	}
	if request.Steps < 0 {
		return Response{}, fmt.Errorf("steps must not be negative, got %d", request.Steps)
	}
	if len(c.config.Readout) != 0 && request.Steps > maximumTickSteps {
		return Response{}, fmt.Errorf("%d steps exceed the readout interval", request.Steps)
	}
	request.Inputs = append([]uint32(nil), request.Inputs...)
	response, err := c.tickRequestLocked(ctx, request)
	return withSentRequest(response, request), err
}

func withSentRequest(response Response, request Request) Response {
	request.Inputs = append([]uint32(nil), request.Inputs...)
	response.SentRequest = &request
	return response
}

func (c *Client) tickRequestLocked(ctx context.Context, request Request) (Response, error) {
	operation, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()
	raw, err := c.exchangeLocked(operation, request)
	if err != nil {
		c.closeConnLocked()
		return Response{}, c.tickError(operation, err)
	}
	var response Response
	if err := json.Unmarshal(raw, &response); err != nil {
		c.closeConnLocked()
		return Response{}, c.tickError(operation, err)
	}
	var header struct {
		Type  string `json:"type"`
		OK    *bool  `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return response, fmt.Errorf("flyd returned invalid tick response: %w", err)
	}
	if header.Type == "error" || header.OK != nil && !*header.OK {
		message := header.Error
		if message == "" {
			message = "unsuccessful response"
		}
		serviceError := &ServiceError{Message: message, Response: response}
		if response.StepsDone != 0 {
			return response, fmt.Errorf("%w: %w", ErrMayHaveRun, serviceError)
		}
		return response, serviceError
	}
	if !response.OK {
		return response, &ServiceError{Message: "unsuccessful response", Response: response}
	}
	return response, nil
}

func (c *Client) tickError(ctx context.Context, err error) error {
	if ctx.Err() != nil || isTimeout(err) {
		if errors.Is(ctx.Err(), context.Canceled) {
			return fmt.Errorf("%w: %w: %v", ErrDropped, ErrMayHaveRun, ctx.Err())
		}
		return fmt.Errorf("%w: %w: %v", ErrTimeout, ErrMayHaveRun, err)
	}
	return fmt.Errorf("%w: %w: %v", ErrDropped, ErrMayHaveRun, err)
}

func (c *Client) exchangeLocked(ctx context.Context, request any) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.conn == nil {
		return nil, fmt.Errorf("not connected")
	}
	deadline := time.Now().Add(c.config.Timeout)
	if requested, ok := ctx.Deadline(); ok && requested.Before(deadline) {
		deadline = requested
	}
	if err := c.conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	defer c.conn.SetDeadline(time.Time{})
	if err := c.enc.Encode(request); err != nil {
		if isTimeout(err) || ctx.Err() != nil {
			return nil, err
		}
		readDeadline := time.Now().Add(50 * time.Millisecond)
		if requested, ok := ctx.Deadline(); ok && requested.Before(readDeadline) {
			readDeadline = requested
		}
		_ = c.conn.SetDeadline(readDeadline)
		var raw json.RawMessage
		if decodeErr := c.dec.Decode(&raw); decodeErr == nil {
			return raw, nil
		}
		return nil, err
	}
	var raw json.RawMessage
	if err := c.dec.Decode(&raw); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return raw, nil
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var networkError net.Error
	return errors.As(err, &networkError) && networkError.Timeout()
}
