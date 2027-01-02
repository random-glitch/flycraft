package flyarena

import (
	"math"
	"slices"
	"testing"

	"github.com/random-glitch/flycraft/body"
)

var _ interface {
	Next() body.Input
} = (*CoinFlip)(nil)

var _ func() body.Input = (&CoinFlip{}).Next

type fakeRandom struct {
	t         *testing.T
	ints      []int
	floats    []float64
	intBounds []int
}

func (f *fakeRandom) IntN(n int) int {
	f.t.Helper()
	if len(f.ints) == 0 {
		f.t.Fatal("unexpected IntN call")
	}
	f.intBounds = append(f.intBounds, n)
	value := f.ints[0]
	f.ints = f.ints[1:]
	if value < 0 || value >= n {
		f.t.Fatalf("IntN(%d) fixture value %d is out of range", n, value)
	}
	return value
}

func (f *fakeRandom) Float64() float64 {
	f.t.Helper()
	if len(f.floats) == 0 {
		f.t.Fatal("unexpected Float64 call")
	}
	value := f.floats[0]
	f.floats = f.floats[1:]
	if value < 0 || value >= 1 {
		f.t.Fatalf("Float64 fixture value %v is out of range", value)
	}
	return value
}

func TestCoinFlipRangesBoundariesAndHold(t *testing.T) {
	nearOne := math.Nextafter(1, 0)
	fake := &fakeRandom{
		t: t,
		ints: []int{
			0, 2, 0, 1,
			0, 2, 0, 1,
			2, 0, 1, 0,
			1, 1, 0, 1,
		},
		floats: []float64{0, 0, nearOne, 0.5},
	}
	coin := newCoinFlip(fake, 2)
	choices := []body.Input{
		{Forward: -1, Left: 1, Jump: false, Sprint: true, Yaw: 0},
		{Forward: -1, Left: 1, Jump: false, Sprint: true, Yaw: 0},
		{Forward: 1, Left: -1, Jump: true, Sprint: false, Yaw: nearOne * 360},
		{Forward: 0, Left: 0, Jump: false, Sprint: true, Yaw: 180},
	}
	for choice, want := range choices {
		for call := 0; call < 2; call++ {
			got := coin.Next()
			if got != want {
				t.Fatalf("choice %d call %d: got %+v, want %+v", choice, call, got, want)
			}
		}
	}
	if len(fake.ints) != 0 || len(fake.floats) != 0 {
		t.Fatalf("unused random fixtures: ints=%v floats=%v", fake.ints, fake.floats)
	}
	wantBounds := []int{3, 3, 2, 2, 3, 3, 2, 2, 3, 3, 2, 2, 3, 3, 2, 2}
	if !slices.Equal(fake.intBounds, wantBounds) {
		t.Fatalf("IntN bounds: got %v, want %v", fake.intBounds, wantBounds)
	}
}

func TestCoinFlipRejectsNonPositiveHold(t *testing.T) {
	for _, hold := range []int{0, -1} {
		if _, err := NewCoinFlip(7, hold); err == nil {
			t.Errorf("NewCoinFlip hold %d: got nil error", hold)
		}
	}
}

func TestCoinFlipFixedSeeds(t *testing.T) {
	sevenA, err := NewCoinFlip(7, 3)
	if err != nil {
		t.Fatal(err)
	}
	sevenB, err := NewCoinFlip(7, 3)
	if err != nil {
		t.Fatal(err)
	}
	eight, err := NewCoinFlip(8, 3)
	if err != nil {
		t.Fatal(err)
	}
	different := false
	for call := 0; call < 1000; call++ {
		a, b, c := sevenA.Next(), sevenB.Next(), eight.Next()
		if a != b {
			t.Fatalf("seed 7 sequences differ at call %d: %+v != %+v", call, a, b)
		}
		if a != c {
			different = true
		}
	}
	if !different {
		t.Fatal("seed 7 and seed 8 sequences are identical")
	}
}
