package brain

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func readJSON(t testing.TB, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}

func load(t testing.TB, dir string) *Brain {
	t.Helper()
	b, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func parseHash(t testing.TB, s string) uint64 {
	t.Helper()
	h, err := strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestRNG(t *testing.T) {
	var cases []struct{ Seed, Step, ID, Want uint32 }
	readJSON(t, "testdata/rng.json", &cases)
	if len(cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range cases {
		if got := rng24(c.Seed, c.Step, c.ID); got != c.Want {
			t.Errorf("rng24(%d, %d, %d) = %d, want %d", c.Seed, c.Step, c.ID, got, c.Want)
		}
	}
}

type answers struct {
	N    int
	KDep int64 `json:"k_dep"`
	Lam  int64
	// Trials run in order; weights carry over from one to the next.
	Trials []struct {
		Seed         uint32
		Steps        int
		Prob         map[int]uint32
		ResetWeights bool `json:"reset_weights"`
		Spikes       uint64
		Hash         string
		GSat         uint64 `json:"g_sat"`
		VSat         uint64 `json:"v_sat"`
		Counts       []uint32
		Learn        bool
		Lesion       bool
		Shuffle      bool
		WeightsAfter []int32 `json:"weights_after"`
	}
}

// chunks splits a run up; the answer must not depend on it.
func testMadeUp(t *testing.T, name string, chunk int) {
	dir := filepath.Join("testdata", name)
	var a answers
	readJSON(t, filepath.Join(dir, "answers.json"), &a)
	b := load(t, dir)
	if b.N() != a.N {
		t.Fatalf("N = %d, want %d", b.N(), a.N)
	}
	for i, tr := range a.Trials {
		if tr.ResetWeights {
			b.ResetWeights()
		}
		for g := 1; g < Groups; g++ {
			b.SetRate(g, tr.Prob[g])
		}
		b.Reset()
		for done := 0; done < tr.Steps; done += chunk {
			b.Run(tr.Seed, min(chunk, tr.Steps-done))
		}
		if b.Step() != uint32(tr.Steps) {
			t.Errorf("trial %d: Step = %d, want %d", i, b.Step(), tr.Steps)
		}
		want := Stats{tr.Spikes, parseHash(t, tr.Hash), tr.GSat, tr.VSat}
		if got := b.Stats(); got != want {
			t.Errorf("trial %d: stats %+v, want %+v", i, got, want)
		}
		if !slices.Equal(b.Counts(), tr.Counts) {
			t.Errorf("trial %d: wrong spike counts", i)
		}
		if tr.Learn {
			b.Learn(LearnParams{KDep: a.KDep, Lam: a.Lam, Lesion: tr.Lesion, Shuffle: tr.Shuffle})
		}
		if !slices.Equal(b.Weights(), tr.WeightsAfter) {
			t.Errorf("trial %d: wrong weights after the trial", i)
		}
		if t.Failed() {
			t.FailNow() // later trials depend on this one
		}
	}
}

func TestMadeUpBrains(t *testing.T) {
	for _, name := range []string{"small", "hot"} {
		for _, chunk := range []int{1000, 50, 7, 1} {
			t.Run(fmt.Sprintf("%s/chunk%d", name, chunk), func(t *testing.T) { testMadeUp(t, name, chunk) })
		}
	}
}

func TestClearCountsChangesNothingElse(t *testing.T) {
	a := load(t, "testdata/small")
	a.SetRate(1, 200000)
	b := a.Clone()
	b.SetRate(1, 200000)
	a.Run(3, 600)
	b.Run(3, 400)
	first := slices.Clone(b.Counts())
	b.ClearCounts()
	b.Run(3, 200)
	if a.Stats() != b.Stats() || a.Stats().Spikes == 0 {
		t.Errorf("stats differ or are empty: %+v, %+v", a.Stats(), b.Stats())
	}
	for i, c := range b.Counts() {
		if first[i]+c != a.Counts()[i] {
			t.Fatalf("neuron %d: %d + %d, want %d", i, first[i], c, a.Counts()[i])
		}
	}
}

func TestCloneIsIndependent(t *testing.T) {
	a := load(t, "testdata/small")
	a.SetRate(1, 200000)
	a.SetRate(4, 200000)
	a.Run(1, 500)
	w0 := a.Weights()
	b := a.Clone()
	if b.Step() != 0 || b.Stats().Spikes != 0 {
		t.Error("a clone must start at rest")
	}
	a.Learn(LearnParams{KDep: 200000, Lam: 655})
	if slices.Equal(a.Weights(), w0) {
		t.Error("Learn changed nothing")
	}
	if !slices.Equal(b.Weights(), w0) {
		t.Error("learning in one brain leaked into its clone")
	}
}

func TestLoadRejectsBadBundles(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil {
		t.Error("an empty directory must be an error")
	}
	for _, name := range []string{"csr_ptr", "ddr_edges", "stim_rows", "pptr", "pmeta", "pw0", "dan"} {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS("testdata/small")); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, name+".bin")
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, raw[:len(raw)-4], 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(dir); err == nil {
			t.Errorf("%s.bin cut short by 4 bytes must be an error", name)
		}
	}
}

// The real thing: 138,639 neurons, checked against the card project's recorded reference runs.
// Needs the private FlyWire bundle, so it skips without FLYCRAFT_BUNDLE.
func TestWholeBrain(t *testing.T) {
	dir := os.Getenv("FLYCRAFT_BUNDLE")
	if dir == "" {
		t.Skip("FLYCRAFT_BUNDLE not set")
	}
	var meta struct {
		KDepQ  int64 `json:"k_dep_q"`
		LamQ   int64 `json:"lam_q"`
		Golden map[string]struct {
			Trials []struct {
				Tag, Odour, Us, Lesion string
				Shuffle                bool
				Seed                   uint32
				NSteps                 int    `json:"n_steps"`
				Spikes                 uint64 `json:"total_spikes"`
				Hash                   string `json:"spike_hash"`
				GSat                   uint64 `json:"g_sat"`
				VSat                   uint64 `json:"v_sat"`
			}
		}
	}
	readJSON(t, filepath.Join(dir, "meta.json"), &meta)
	base := load(t, dir)
	const orn80Hz, dan100Hz = 134218, 167772
	group := map[string]int{"dc2": 1, "d": 2, "da1": 3, "punish": 4, "reward": 5}
	for _, arm := range []string{"learn", "lesion", "shuffle", "reversed"} {
		t.Run(arm, func(t *testing.T) {
			t.Parallel()
			trials := meta.Golden[arm+"_s0"].Trials
			if len(trials) == 0 {
				t.Fatal("no reference runs")
			}
			if testing.Short() {
				trials = trials[:2]
			}
			b := base.Clone()
			for i, tr := range trials {
				for g := 1; g < Groups; g++ {
					b.SetRate(g, 0)
				}
				b.SetRate(group[tr.Odour], orn80Hz)
				if tr.Us != "" {
					b.SetRate(group[tr.Us], dan100Hz)
				}
				b.Reset()
				b.Run(tr.Seed, tr.NSteps)
				want := Stats{tr.Spikes, parseHash(t, tr.Hash), tr.GSat, tr.VSat}
				if got := b.Stats(); got != want {
					t.Fatalf("trial %d (%s seed %d): %+v, want %+v", i, tr.Tag, tr.Seed, got, want)
				}
				if tr.Us != "" {
					b.Learn(LearnParams{KDep: meta.KDepQ, Lam: meta.LamQ, Lesion: tr.Lesion == "all", Shuffle: tr.Shuffle})
				}
			}
		})
	}
}

// One game tick is 500 steps and has 50 ms to finish.
func BenchmarkGameTick(b *testing.B) {
	dir := os.Getenv("FLYCRAFT_BUNDLE")
	if dir == "" {
		b.Skip("FLYCRAFT_BUNDLE not set")
	}
	br := load(b, dir)
	br.SetRate(1, 134218)
	br.Run(1, 1000)
	b.ResetTimer()
	start := time.Now()
	for range b.N {
		br.Run(1, 500)
	}
	b.ReportMetric(float64(time.Since(start).Milliseconds())/float64(b.N), "ms/tick")
}
