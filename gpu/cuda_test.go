package gpu

import (
	"errors"
	"os"
	"os/exec"
	"reflect"
	"testing"
)

func TestRunCUDARejectsInvalidGraph(t *testing.T) {
	if _, _, err := RunCUDA(nil, 1, 1); err == nil {
		t.Fatal("nil graph was accepted")
	}
}

func TestRealCUDAParity(t *testing.T) {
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
	c, err := NewCUDA()
	if err != nil {
		t.Skipf("CUDA unavailable: %v", err)
	}
	defer c.Close()
	var got []StepResult
	final, err := c.Run(g, 1, 80, g.N, func(result StepResult) error {
		got = append(got, result)
		return nil
	})
	if errors.Is(err, ErrCUDUnavailable) {
		t.Skip("CUDA device unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	want, err := reference.Run(1, 80)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(final.Counts, reference.Counts()) || final.Stats != reference.Stats() {
		t.Fatal("CUDA and integer reference differ")
	}
}
