package gpu

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed engine.cu
var cudaSource string

var ErrCUDUnavailable = errors.New("CUDA unavailable")

type Final struct {
	Counts []uint32
	Stats  Stats
}

type CUDA struct {
	dir  string
	exe  string
	name string
}

func NewCUDA() (c *CUDA, err error) {
	dir, err := os.MkdirTemp("", "flycraft-gpu-")
	if err != nil {
		return nil, fmt.Errorf("create CUDA temporary directory: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	source := filepath.Join(dir, "engine.cu")
	if err = os.WriteFile(source, []byte(cudaSource), 0o600); err != nil {
		return nil, fmt.Errorf("write CUDA temporary source: %w", err)
	}
	exe := filepath.Join(dir, "gpucheck-engine")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nvcc", "-std=c++17", "-O2", "-arch=sm_86", "-o", exe, source)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if runErr := cmd.Run(); runErr != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("nvcc build timeout")
		}
		return nil, fmt.Errorf("nvcc build failed: %s", sanitizeOutput(output.String(), dir))
	}
	return &CUDA{dir: dir, exe: exe}, nil
}

func (c *CUDA) Close() error {
	if c == nil || c.dir == "" {
		return nil
	}
	err := os.RemoveAll(c.dir)
	c.dir = ""
	c.exe = ""
	return err
}

func (c *CUDA) GPUName() string {
	if c == nil {
		return ""
	}
	return c.name
}

func (c *CUDA) Run(g *Graph, seed uint32, steps int, queueCapacity int, yield func(StepResult) error) (final Final, err error) {
	if c == nil || c.dir == "" || c.exe == "" {
		return Final{}, fmt.Errorf("CUDA engine is closed")
	}
	if err := g.Validate(); err != nil {
		return Final{}, err
	}
	if steps < 0 || uint64(steps) > uint64(^uint32(0)) {
		return Final{}, fmt.Errorf("invalid step count %d", steps)
	}
	if queueCapacity <= 0 || uint64(queueCapacity) > uint64(^uint32(0)) {
		return Final{}, fmt.Errorf("invalid queue capacity %d", queueCapacity)
	}
	graphPath := filepath.Join(c.dir, "graph.bin")
	resultPath := filepath.Join(c.dir, "result.bin")
	if err := writeGraphFile(graphPath, g, queueCapacity); err != nil {
		return Final{}, fmt.Errorf("write CUDA graph: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.exe,
		graphPath, resultPath,
		strconv.FormatUint(uint64(seed), 10),
		strconv.Itoa(steps), strconv.Itoa(queueCapacity))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if runErr := cmd.Run(); runErr != nil {
		if ctx.Err() != nil {
			return Final{}, fmt.Errorf("CUDA helper timeout")
		}
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) && exitErr.ExitCode() == 2 {
			return Final{}, fmt.Errorf("%w: %s", ErrCUDUnavailable, sanitizeOutput(stderr.String(), c.dir))
		}
		message := sanitizeOutput(stderr.String(), c.dir)
		if message == "" {
			message = runErr.Error()
		}
		return Final{}, fmt.Errorf("CUDA helper failed: %s", message)
	}
	name := strings.TrimSpace(stdout.String())
	if !strings.HasPrefix(name, "GPU ") || len(name) == len("GPU ") {
		return Final{}, fmt.Errorf("CUDA helper returned no GPU name")
	}
	c.name = strings.TrimPrefix(name, "GPU ")
	final, err = readResultFile(resultPath, g.N, steps, yield)
	if err != nil {
		return Final{}, fmt.Errorf("read CUDA result: %w", err)
	}
	return final, nil
}

func sanitizeOutput(s, dir string) string {
	s = strings.ReplaceAll(s, dir, "<tmp>")
	return strings.TrimSpace(s)
}

func writeGraphFile(path string, g *Graph, queueCapacity int) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	w := bufio.NewWriter(f)
	write := func(value any) error {
		return binary.Write(w, binary.LittleEndian, value)
	}
	if err := write([4]byte{'G', 'P', 'U', '1'}); err != nil {
		return err
	}
	for _, value := range []uint32{uint32(g.N), uint32(len(g.Links)), uint32(queueCapacity)} {
		if err := write(value); err != nil {
			return err
		}
	}
	if err := write(g.Rates); err != nil {
		return err
	}
	if err := write(g.CSR); err != nil {
		return err
	}
	for _, link := range g.Links {
		if err := write(link.Target); err != nil {
			return err
		}
		if err := write(link.Weight); err != nil {
			return err
		}
	}
	if err := write(g.Groups); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return nil
}

func readResultFile(path string, n, steps int, yield func(StepResult) error) (Final, error) {
	f, err := os.Open(path)
	if err != nil {
		return Final{}, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	var magic [4]byte
	if err := binary.Read(r, binary.LittleEndian, &magic); err != nil {
		return Final{}, err
	}
	if magic != [4]byte{'G', 'P', 'R', '1'} {
		return Final{}, fmt.Errorf("bad result magic")
	}
	var gotN, gotSteps, reserved uint32
	for _, value := range []*uint32{&gotN, &gotSteps, &reserved} {
		if err := binary.Read(r, binary.LittleEndian, value); err != nil {
			return Final{}, err
		}
	}
	if int(gotN) != n || int(gotSteps) != steps || reserved != 0 {
		return Final{}, fmt.Errorf("result header mismatch")
	}
	last := Stats{Hash: hashInit}
	for i := 0; i < steps; i++ {
		var step, firedCount uint32
		var hash, spikes, gsat, vsat uint64
		for _, value := range []any{&step, &firedCount, &hash, &spikes, &gsat, &vsat} {
			if err := binary.Read(r, binary.LittleEndian, value); err != nil {
				return Final{}, err
			}
		}
		if step != uint32(i) || firedCount > uint32(n) {
			return Final{}, fmt.Errorf("invalid step record %d", i)
		}
		fired := make([]uint32, int(firedCount))
		if err := binary.Read(r, binary.LittleEndian, fired); err != nil {
			return Final{}, err
		}
		for j, id := range fired {
			if id >= uint32(n) || j > 0 && id <= fired[j-1] {
				return Final{}, fmt.Errorf("invalid fired IDs at step %d", i)
			}
		}
		last = Stats{Spikes: spikes, Hash: hash, GSat: gsat, VSat: vsat}
		if yield != nil {
			result := StepResult{Step: step, Fired: fired, Stats: last}
			if err := yield(result); err != nil {
				return Final{}, err
			}
		}
	}
	var hash, spikes, gsat, vsat uint64
	for _, value := range []any{&hash, &spikes, &gsat, &vsat} {
		if err := binary.Read(r, binary.LittleEndian, value); err != nil {
			return Final{}, err
		}
	}
	final := Final{Stats: Stats{Spikes: spikes, Hash: hash, GSat: gsat, VSat: vsat}}
	if final.Stats != last {
		return Final{}, fmt.Errorf("final stats do not match last step")
	}
	final.Counts = make([]uint32, n)
	if err := binary.Read(r, binary.LittleEndian, final.Counts); err != nil {
		return Final{}, err
	}
	if _, err := r.ReadByte(); err != io.EOF {
		if err == nil {
			return Final{}, fmt.Errorf("trailing result data")
		}
		return Final{}, err
	}
	return final, nil
}

func RunCUDA(g *Graph, seed uint32, steps int) ([]StepResult, Final, error) {
	if steps < 0 {
		return nil, Final{}, fmt.Errorf("negative step count")
	}
	if err := g.Validate(); err != nil {
		return nil, Final{}, err
	}
	c, err := NewCUDA()
	if err != nil {
		return nil, Final{}, err
	}
	defer c.Close()
	results := make([]StepResult, 0, steps)
	final, err := c.Run(g, seed, steps, g.N, func(result StepResult) error {
		results = append(results, result)
		return nil
	})
	if err != nil {
		return nil, Final{}, err
	}
	return results, final, nil
}
