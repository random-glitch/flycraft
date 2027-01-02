package senses

import (
	"math"
	"math/rand"
	"testing"
)

func TestBearingDegreesAccuracy(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	worst := 0.0
	for range 100000 {
		left := rng.Float64()*20 - 10
		forward := rng.Float64()*20 - 10
		got := bearingDegrees(left, forward)
		want := math.Atan2(left, forward) * 180 / math.Pi
		difference := math.Abs(got - want)
		if difference > worst {
			worst = difference
		}
		if difference > 1e-7 {
			t.Fatalf("bearing(%v, %v) = %.12f, want %.12f; error %g", left, forward, got, want, difference)
		}
	}
	for _, test := range []struct {
		left, forward, want float64
	}{{0, 1, 0}, {1, 0, 90}, {0, -1, 180}, {-1, 0, -90}, {1, 1, 45}, {-1, -1, -135}} {
		if got := bearingDegrees(test.left, test.forward); math.Abs(got-test.want) > 1e-7 {
			t.Errorf("bearing(%v, %v) = %v, want %v", test.left, test.forward, got, test.want)
		}
	}
	t.Logf("worst error %.3g degrees", worst)
}
