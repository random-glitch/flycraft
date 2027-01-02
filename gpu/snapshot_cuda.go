package gpu

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (c *CUDA) RunSnapshot(g *Graph, seed uint32, steps int, queueCapacity int, input []byte, yield func(StepResult) error) (Final, []byte, error) {
	final, _, data, err := c.runSnapshot(g, seed, steps, queueCapacity, 0, LearnParams{}, input, yield)
	if err != nil {
		return Final{}, nil, err
	}
	return final, data, nil
}

func (c *CUDA) RunPlasticSnapshot(g *Graph, seed uint32, steps int, queueCapacity int, checkpoint int, params LearnParams, input []byte, yield func(StepResult) error) (PlasticFinal, []byte, error) {
	if g != nil && !g.HasPlastic() {
		return PlasticFinal{}, nil, fmt.Errorf("plastic CUDA snapshot requires plastic links")
	}
	_, final, data, err := c.runSnapshot(g, seed, steps, queueCapacity, checkpoint, params, input, yield)
	if err != nil {
		return PlasticFinal{}, nil, err
	}
	return final, data, nil
}

func (c *CUDA) runSnapshot(g *Graph, seed uint32, steps int, queueCapacity int, checkpoint int, params LearnParams, input []byte, yield func(StepResult) error) (Final, PlasticFinal, []byte, error) {
	if c == nil || c.dir == "" || c.exe == "" {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA engine is closed")
	}
	if g == nil {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("nil graph")
	}
	if err := g.Validate(); err != nil {
		return Final{}, PlasticFinal{}, nil, err
	}
	plastic := g.HasPlastic()
	if !plastic {
		if err := validateOrdinarySnapshotLearning(g, params); err != nil {
			return Final{}, PlasticFinal{}, nil, err
		}
		params = LearnParams{}
		if steps < 0 || uint64(steps) > uint64(math.MaxUint32) {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("invalid step count %d", steps)
		}
	} else {
		if err := validateLearnParams(params); err != nil {
			return Final{}, PlasticFinal{}, nil, err
		}
		if steps <= 0 || uint64(steps) > uint64(math.MaxUint32) || checkpoint <= 0 || uint64(checkpoint) > uint64(math.MaxUint32) {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("invalid plastic step or checkpoint schedule")
		}
	}
	if queueCapacity <= 0 || uint64(queueCapacity) > uint64(math.MaxUint32) {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("invalid queue capacity %d", queueCapacity)
	}
	start := uint32(0)
	initialStats := Stats{Hash: hashInit}
	var inputState snapshotState
	if input != nil {
		var err error
		inputState, err = decodeSnapshot(input, g, seed, params, uint64(queueCapacity))
		if err != nil {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("invalid CUDA snapshot: %w", err)
		}
		start = inputState.step
		initialStats = inputState.stats
	}
	if uint64(start)+uint64(steps) > uint64(math.MaxUint32) {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("snapshot step range overflow")
	}
	identity, err := snapshotIdentity(g, seed, params, uint64(queueCapacity))
	if err != nil {
		return Final{}, PlasticFinal{}, nil, err
	}
	graphPath := filepath.Join(c.dir, "snapshot-graph.bin")
	resultPath := filepath.Join(c.dir, "snapshot-result.bin")
	inputPath := filepath.Join(c.dir, "snapshot-input.bin")
	outputPath := filepath.Join(c.dir, "snapshot-output.bin")
	if plastic {
		if err := writePlasticGraphFile(graphPath, g, queueCapacity); err != nil {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("write plastic CUDA graph: %w", err)
		}
	} else if err := writeGraphFile(graphPath, g, queueCapacity); err != nil {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("write CUDA graph: %w", err)
	}
	if input != nil {
		if err := os.WriteFile(inputPath, input, 0o600); err != nil {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("write CUDA snapshot input: %w", err)
		}
	} else {
		inputPath = "-"
	}
	if err := os.Remove(outputPath); err != nil && !os.IsNotExist(err) {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("remove old CUDA snapshot output: %w", err)
	}
	args := []string{graphPath, resultPath, strconv.FormatUint(uint64(seed), 10), strconv.Itoa(steps), strconv.Itoa(queueCapacity)}
	if plastic {
		args = append(args, strconv.Itoa(checkpoint), strconv.FormatInt(params.KDep, 10), strconv.FormatInt(params.Lam, 10))
	}
	args = append(args, inputPath, outputPath, hex.EncodeToString(identity[:]))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.exe, args...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if runErr := cmd.Run(); runErr != nil {
		if ctx.Err() != nil {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA snapshot helper timeout")
		}
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) && exitErr.ExitCode() == 2 {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("%w: %s", ErrCUDUnavailable, sanitizeOutput(stderr.String(), c.dir))
		}
		message := sanitizeOutput(stderr.String(), c.dir)
		if message == "" {
			message = runErr.Error()
		}
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA snapshot helper failed: %s", message)
	}
	name := strings.TrimSpace(stdout.String())
	if !strings.HasPrefix(name, "GPU ") || len(name) == len("GPU ") {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA helper returned no GPU name")
	}
	c.name = strings.TrimPrefix(name, "GPU ")
	var final Final
	var plasticFinal PlasticFinal
	if plastic {
		plasticFinal, err = readSnapshotPlasticResultFile(resultPath, g.N, steps, len(g.Plastic), checkpoint, start, initialStats, yield)
	} else {
		final, err = readSnapshotResultFile(resultPath, g.N, steps, start, initialStats, yield)
	}
	if err != nil {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("read CUDA snapshot result: %w", err)
	}
	data, outputState, err := readBoundedSnapshot(outputPath, g, seed, params, queueCapacity)
	if err != nil {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("read CUDA snapshot output: %w", err)
	}
	if outputState.step != start+uint32(steps) {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA snapshot step mismatch")
	}
	if plastic {
		startWeights := make([]int64, len(g.Plastic))
		if input != nil {
			startWeights = inputState.currentWeights
		} else {
			for i, link := range g.Plastic {
				startWeights[i] = link.Weight
			}
		}
		if outputState.stats != plasticFinal.Stats || !equalSnapshotCounts(outputState.counts, plasticFinal.Counts) || !equalSnapshotWeights(plasticFinal.InitialWeights, startWeights) {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA plastic snapshot does not match final result")
		}
		if len(plasticFinal.CheckpointWeights) != 0 && !equalSnapshotWeights(outputState.currentWeights, plasticFinal.CheckpointWeights[len(plasticFinal.CheckpointWeights)-1]) {
			return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA plastic snapshot weights do not match final checkpoint")
		}
	} else if outputState.stats != final.Stats || !equalSnapshotCounts(outputState.counts, final.Counts) {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("CUDA snapshot does not match final result")
	}
	if input != nil && steps == 0 && (!equalSnapshotCounts(inputState.counts, final.Counts) || inputState.stats != final.Stats) {
		return Final{}, PlasticFinal{}, nil, fmt.Errorf("zero-step CUDA restore changed state")
	}
	if plastic {
		return Final{}, plasticFinal, data, nil
	}
	return final, PlasticFinal{}, data, nil
}

func equalSnapshotCounts(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalSnapshotWeights(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func readBoundedSnapshot(path string, g *Graph, seed uint32, params LearnParams, queueCapacity int) ([]byte, snapshotState, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, snapshotState{}, err
	}
	data, readErr := io.ReadAll(io.LimitReader(f, int64(maxSnapshotBytes)+1))
	closeErr := f.Close()
	if readErr != nil {
		return nil, snapshotState{}, readErr
	}
	if closeErr != nil {
		return nil, snapshotState{}, closeErr
	}
	if len(data) > maxSnapshotBytes {
		return nil, snapshotState{}, fmt.Errorf("snapshot exceeds %d bytes", maxSnapshotBytes)
	}
	state, err := decodeSnapshot(data, g, seed, params, uint64(queueCapacity))
	if err != nil {
		return nil, snapshotState{}, err
	}
	return data, state, nil
}

func readSnapshotResultFile(path string, n, steps int, start uint32, initial Stats, yield func(StepResult) error) (Final, error) {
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
		return Final{}, fmt.Errorf("bad snapshot result magic")
	}
	var gotN, gotSteps, reserved uint32
	for _, value := range []*uint32{&gotN, &gotSteps, &reserved} {
		if err := binary.Read(r, binary.LittleEndian, value); err != nil {
			return Final{}, err
		}
	}
	if int(gotN) != n || int(gotSteps) != steps || reserved != 0 {
		return Final{}, fmt.Errorf("snapshot result header mismatch")
	}
	last := initial
	for i := 0; i < steps; i++ {
		var step, firedCount uint32
		var hash, spikes, gsat, vsat uint64
		for _, value := range []any{&step, &firedCount, &hash, &spikes, &gsat, &vsat} {
			if err := binary.Read(r, binary.LittleEndian, value); err != nil {
				return Final{}, err
			}
		}
		if step != start+uint32(i) || firedCount > uint32(n) {
			return Final{}, fmt.Errorf("invalid snapshot step record %d", i)
		}
		fired := make([]uint32, int(firedCount))
		if err := binary.Read(r, binary.LittleEndian, fired); err != nil {
			return Final{}, err
		}
		for j, id := range fired {
			if id >= uint32(n) || j > 0 && id <= fired[j-1] {
				return Final{}, fmt.Errorf("invalid snapshot fired IDs at step %d", i)
			}
		}
		last = Stats{Spikes: spikes, Hash: hash, GSat: gsat, VSat: vsat}
		if yield != nil {
			if err := yield(StepResult{Step: step, Fired: fired, Stats: last}); err != nil {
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
		return Final{}, fmt.Errorf("snapshot final stats do not match last step")
	}
	final.Counts = make([]uint32, n)
	if err := binary.Read(r, binary.LittleEndian, final.Counts); err != nil {
		return Final{}, err
	}
	if _, err := r.ReadByte(); err != io.EOF {
		if err == nil {
			return Final{}, fmt.Errorf("trailing snapshot result data")
		}
		return Final{}, err
	}
	return final, nil
}

func snapshotCheckpointCount(start uint32, steps, checkpoint int) int {
	if steps <= 0 || checkpoint <= 0 {
		return 0
	}
	end := uint64(start) + uint64(steps)
	period := uint64(checkpoint)
	first := (uint64(start)/period + 1) * period
	if first > end {
		return 0
	}
	return int((end-first)/period + 1)
}

func readSnapshotPlasticResultFile(path string, n, steps, plasticCount, checkpoint int, start uint32, initial Stats, yield func(StepResult) error) (PlasticFinal, error) {
	f, err := os.Open(path)
	if err != nil {
		return PlasticFinal{}, err
	}
	defer f.Close()
	r := bufio.NewReader(f)
	var magic [4]byte
	if err := binary.Read(r, binary.LittleEndian, &magic); err != nil {
		return PlasticFinal{}, err
	}
	if magic != [4]byte{'G', 'P', 'R', '2'} {
		return PlasticFinal{}, fmt.Errorf("bad snapshot plastic result magic")
	}
	var gotN, gotSteps, reserved, gotPlastic, gotCheckpoint uint32
	for _, value := range []*uint32{&gotN, &gotSteps, &reserved, &gotPlastic, &gotCheckpoint} {
		if err := binary.Read(r, binary.LittleEndian, value); err != nil {
			return PlasticFinal{}, err
		}
	}
	if int(gotN) != n || int(gotSteps) != steps || reserved != 0 || int(gotPlastic) != plasticCount || int(gotCheckpoint) != checkpoint {
		return PlasticFinal{}, fmt.Errorf("snapshot plastic result header mismatch")
	}
	initialWeights := make([]int64, plasticCount)
	if err := binary.Read(r, binary.LittleEndian, initialWeights); err != nil {
		return PlasticFinal{}, err
	}
	last := initial
	checkpointCount := snapshotCheckpointCount(start, steps, checkpoint)
	checkpoints := make([][]int64, 0, checkpointCount)
	for i := 0; i < steps; i++ {
		var step, firedCount uint32
		var hash, spikes, gsat, vsat uint64
		for _, value := range []any{&step, &firedCount, &hash, &spikes, &gsat, &vsat} {
			if err := binary.Read(r, binary.LittleEndian, value); err != nil {
				return PlasticFinal{}, err
			}
		}
		if step != start+uint32(i) || firedCount > uint32(n) {
			return PlasticFinal{}, fmt.Errorf("invalid snapshot plastic step record %d", i)
		}
		fired := make([]uint32, int(firedCount))
		if err := binary.Read(r, binary.LittleEndian, fired); err != nil {
			return PlasticFinal{}, err
		}
		for j, id := range fired {
			if id >= uint32(n) || j > 0 && id <= fired[j-1] {
				return PlasticFinal{}, fmt.Errorf("invalid snapshot plastic fired IDs at step %d", i)
			}
		}
		last = Stats{Spikes: spikes, Hash: hash, GSat: gsat, VSat: vsat}
		if yield != nil {
			if err := yield(StepResult{Step: step, Fired: fired, Stats: last}); err != nil {
				return PlasticFinal{}, err
			}
		}
		if (step+1)%uint32(checkpoint) == 0 {
			var index uint32
			if err := binary.Read(r, binary.LittleEndian, &index); err != nil {
				return PlasticFinal{}, err
			}
			if int(index) != len(checkpoints) {
				return PlasticFinal{}, fmt.Errorf("snapshot plastic checkpoint index mismatch")
			}
			weights := make([]int64, plasticCount)
			if err := binary.Read(r, binary.LittleEndian, weights); err != nil {
				return PlasticFinal{}, err
			}
			checkpoints = append(checkpoints, weights)
		}
	}
	var hash, spikes, gsat, vsat uint64
	for _, value := range []any{&hash, &spikes, &gsat, &vsat} {
		if err := binary.Read(r, binary.LittleEndian, value); err != nil {
			return PlasticFinal{}, err
		}
	}
	final := Final{Stats: Stats{Spikes: spikes, Hash: hash, GSat: gsat, VSat: vsat}}
	if final.Stats != last {
		return PlasticFinal{}, fmt.Errorf("snapshot plastic final stats do not match last step")
	}
	final.Counts = make([]uint32, n)
	if err := binary.Read(r, binary.LittleEndian, final.Counts); err != nil {
		return PlasticFinal{}, err
	}
	if _, err := r.ReadByte(); err != io.EOF {
		if err == nil {
			return PlasticFinal{}, fmt.Errorf("trailing snapshot plastic result data")
		}
		return PlasticFinal{}, err
	}
	if len(checkpoints) != checkpointCount {
		return PlasticFinal{}, fmt.Errorf("missing snapshot plastic checkpoints")
	}
	return PlasticFinal{Final: final, InitialWeights: initialWeights, CheckpointWeights: checkpoints}, nil
}
