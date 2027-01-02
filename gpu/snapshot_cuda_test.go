package gpu

import (
	"errors"
	"os"
	"os/exec"
	"reflect"
	"testing"
)

func TestRealCUDAPlasticSnapshotParity(t *testing.T) {
	if os.Getenv("FLYCRAFT_GPU_TEST") == "" {
		t.Skip("real CUDA test disabled")
	}
	if _, err := exec.LookPath("nvcc"); err != nil {
		t.Skip("nvcc unavailable")
	}
	g := snapshotTestPlasticGraph(t)
	g.Rates[0] = 100000
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	params := LearnParams{KDep: 200000, Lam: 655}
	const steps = 24
	const checkpoint = 6
	learningBaseline := make([]int64, len(g.Plastic))
	for i, link := range g.Plastic {
		learningBaseline[i] = link.InitialWeight
	}
	wholeReference, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	wholeInitial := wholeReference.Weights()
	want := make([]StepResult, 0, steps)
	wantCheckpoints := make([][]int64, 0, steps/checkpoint)
	for step := 0; step < steps; step++ {
		result, err := wholeReference.Step(1)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, result)
		if (step+1)%checkpoint == 0 {
			if err := wholeReference.Learn(params); err != nil {
				t.Fatal(err)
			}
			wantCheckpoints = append(wantCheckpoints, wholeReference.Weights())
		}
	}
	c, err := NewCUDA()
	if err != nil {
		t.Skipf("CUDA unavailable: %v", err)
	}
	defer c.Close()
	wholeResults := make([]StepResult, 0, steps)
	wholeFinal, err := c.RunPlastic(g, 1, steps, g.N, checkpoint, params, func(result StepResult) error {
		wholeResults = append(wholeResults, result)
		return nil
	})
	if errors.Is(err, ErrCUDUnavailable) {
		t.Skip("CUDA device unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(wholeResults, want) || !reflect.DeepEqual(wholeFinal.CheckpointWeights, wantCheckpoints) {
		t.Fatal("uninterrupted plastic CUDA and reference differ")
	}
	if !reflect.DeepEqual(wholeFinal.InitialWeights, wholeInitial) {
		t.Errorf("uninterrupted initial current weights = %v, want %v", wholeFinal.InitialWeights, wholeInitial)
	}
	if !reflect.DeepEqual(wholeFinal.Counts, wholeReference.Counts()) || wholeFinal.Stats != wholeReference.Stats() {
		t.Fatal("uninterrupted plastic CUDA final state differs")
	}
	pausedReference, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	pausedInitial := pausedReference.Weights()
	if !reflect.DeepEqual(pausedInitial, wholeInitial) {
		t.Errorf("paused initial current weights = %v, want %v", pausedInitial, wholeInitial)
	}
	var referenceSnapshot []byte
	var cudaSnapshot []byte
	pausedResults := make([]StepResult, 0, steps)
	cudaResults := make([]StepResult, 0, steps)
	pausedCheckpoints := make([][]int64, 0, steps/checkpoint)
	cudaCheckpoints := make([][]int64, 0, steps/checkpoint)
	segmentStart := 0
	var pausedFinal PlasticFinal
	for segmentIndex, segmentSteps := range []int{7, 8, 9} {
		if segmentIndex > 0 {
			if err := pausedReference.Restore(referenceSnapshot, 1, params); err != nil {
				t.Fatal(err)
			}
		}
		segmentInitial := pausedReference.Weights()
		for i := 0; i < segmentSteps; i++ {
			result, err := pausedReference.Step(1)
			if err != nil {
				t.Fatal(err)
			}
			pausedResults = append(pausedResults, result)
			if (segmentStart+i+1)%checkpoint == 0 {
				if err := pausedReference.Learn(params); err != nil {
					t.Fatal(err)
				}
				pausedCheckpoints = append(pausedCheckpoints, pausedReference.Weights())
			}
		}
		referenceSnapshot, err = pausedReference.Snapshot(1, params)
		if err != nil {
			t.Fatal(err)
		}
		pausedFinal, cudaSnapshot, err = c.RunPlasticSnapshot(g, 1, segmentSteps, g.N, checkpoint, params, cudaSnapshot, func(result StepResult) error {
			cudaResults = append(cudaResults, result)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(referenceSnapshot, cudaSnapshot) {
			t.Fatalf("plastic snapshot bytes differ at segment %d", segmentIndex)
		}
		if !reflect.DeepEqual(pausedFinal.InitialWeights, segmentInitial) {
			t.Errorf("plastic segment %d initial current weights = %v, want %v", segmentIndex, pausedFinal.InitialWeights, segmentInitial)
		}
		state, err := decodeSnapshot(referenceSnapshot, g, 1, params, uint64(g.N))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(state.initialWeights, learningBaseline) {
			t.Errorf("plastic segment %d snapshot learning baseline = %v, want %v", segmentIndex, state.initialWeights, learningBaseline)
		}
		if !reflect.DeepEqual(state.currentWeights, pausedReference.Weights()) {
			t.Errorf("plastic segment %d snapshot current weights = %v, want %v", segmentIndex, state.currentWeights, pausedReference.Weights())
		}
		cudaCheckpoints = append(cudaCheckpoints, pausedFinal.CheckpointWeights...)
		segmentStart += segmentSteps
	}
	if segmentStart != steps || !reflect.DeepEqual(pausedResults, want) || !reflect.DeepEqual(cudaResults, want) {
		t.Fatal("paused plastic CUDA or reference results differ")
	}
	if !reflect.DeepEqual(pausedCheckpoints, wantCheckpoints) || !reflect.DeepEqual(cudaCheckpoints, wantCheckpoints) {
		t.Fatal("paused plastic checkpoint weights differ")
	}
	if !reflect.DeepEqual(pausedFinal.Counts, wholeReference.Counts()) || pausedFinal.Stats != wholeReference.Stats() {
		t.Fatal("paused plastic CUDA final state differs")
	}
	if !reflect.DeepEqual(pausedReference.Weights(), wholeReference.Weights()) {
		t.Fatal("paused plastic reference weights differ")
	}
}

func TestRealCUDASnapshotParity(t *testing.T) {
	if os.Getenv("FLYCRAFT_GPU_TEST") == "" {
		t.Skip("real CUDA test disabled")
	}
	if _, err := exec.LookPath("nvcc"); err != nil {
		t.Skip("nvcc unavailable")
	}
	csr := make([]uint32, 33)
	for i := range csr {
		if i < 3 {
			csr[i] = uint32(i)
		} else {
			csr[i] = 3
		}
	}
	groups := make([]uint8, 32)
	groups[0] = 1
	g, err := NewGraph(32, csr, []Link{{Target: 1, Weight: 3}, {Target: 2, Weight: -2}, {Target: 3, Weight: 1}}, groups, [Groups]uint32{0, 100000})
	if err != nil {
		t.Fatal(err)
	}
	reference, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	want, err := reference.Run(1, 48)
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewCUDA()
	if err != nil {
		t.Skipf("CUDA unavailable: %v", err)
	}
	defer c.Close()
	var uninterrupted []StepResult
	_, err = c.Run(g, 1, 48, g.N, func(result StepResult) error {
		uninterrupted = append(uninterrupted, result)
		return nil
	})
	if errors.Is(err, ErrCUDUnavailable) {
		t.Skip("CUDA device unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(uninterrupted, want) {
		t.Fatal("uninterrupted CUDA and reference differ")
	}
	paused, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	var referenceSnapshot []byte
	var cudaSnapshot []byte
	var pausedResults []StepResult
	var cudaResults []StepResult
	var final Final
	offset := 0
	for segmentIndex, segmentSteps := range []int{17, 23, 8} {
		if segmentIndex > 0 {
			if err := paused.Restore(referenceSnapshot, 1); err != nil {
				t.Fatal(err)
			}
		}
		for i := 0; i < segmentSteps; i++ {
			result, err := paused.Step(1)
			if err != nil {
				t.Fatal(err)
			}
			pausedResults = append(pausedResults, result)
		}
		referenceSnapshot, err = paused.Snapshot(1)
		if err != nil {
			t.Fatal(err)
		}
		final, cudaSnapshot, err = c.RunSnapshot(g, 1, segmentSteps, g.N, cudaSnapshot, func(result StepResult) error {
			cudaResults = append(cudaResults, result)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(referenceSnapshot, cudaSnapshot) {
			t.Fatalf("snapshot bytes differ at segment %d", segmentIndex)
		}
		offset += segmentSteps
	}
	if offset != 48 || !reflect.DeepEqual(pausedResults, want) || !reflect.DeepEqual(cudaResults, want) {
		t.Fatal("paused CUDA or reference results differ")
	}
	if !reflect.DeepEqual(final.Counts, reference.Counts()) || final.Stats != reference.Stats() {
		t.Fatal("paused CUDA final state differs")
	}
}
