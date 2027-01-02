package brain

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func packGroupsForTest(n int, groups []uint8) (low, hi []byte) {
	rows := (n + 15) / 16
	lowWords := make([]uint32, rows*2)
	hiWords := make([]uint32, rows)
	for id, group := range groups {
		row, lane := id/16, id%16
		lowWords[row*2+lane/8] |= uint32(group&7) << uint((lane%8)*3)
		hiWords[row] |= uint32((group>>3)&3) << uint(lane*2)
	}
	low = make([]byte, rows*8)
	hi = make([]byte, rows*4)
	for i, word := range lowWords {
		binary.LittleEndian.PutUint32(low[i*4:], word)
	}
	for i, word := range hiWords {
		binary.LittleEndian.PutUint32(hi[i*4:], word)
	}
	return low, hi
}

func copySmallBundle(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "small"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoad32GroupRowsAndGroupZero(t *testing.T) {
	dir := copySmallBundle(t)
	n := 601
	groups := make([]uint8, n)
	for i := range groups {
		groups[i] = 1
	}
	for _, id := range []int{0, 7, 8, 15, 16, 31, 32, 600} {
		groups[id] = 31
	}
	groups[1] = 0
	groups[2] = 8
	low, hi := packGroupsForTest(n, groups)
	if err := os.WriteFile(filepath.Join(dir, "stim_rows.bin"), low, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "stim_rows_hi.bin"), hi, 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range groups {
		if b.groups[i] != want {
			t.Fatalf("cell %d group = %d, want %d", i, b.groups[i], want)
		}
	}
	b.SetRate(0, 1<<24)
	b.SetRate(8, 1<<24)
	b.SetRate(31, 1<<24)
	b.Run(9, 1)
	for i, group := range groups {
		want := uint32(0)
		if group == 0 || group == 8 || group == 31 {
			want = 1
		}
		if got := b.Counts()[i]; got != want {
			t.Errorf("cell %d count = %d, want %d (group %d)", i, got, want, group)
		}
	}
}

func TestSetInputGroupsIsIndependent(t *testing.T) {
	b := load(t, filepath.Join("testdata", "small"))
	groups := make([][]uint32, Groups)
	for i := 1; i < b.N(); i++ {
		groups[1] = append(groups[1], uint32(i))
	}
	groups[0] = []uint32{0}
	if err := b.SetInputGroups(groups); err != nil {
		t.Fatal(err)
	}
	clone := b.Clone()
	b.SetRate(0, 1<<24)
	b.Run(1, 1)
	if got := b.Counts()[0]; got != 1 {
		t.Fatalf("group-zero cell count = %d, want 1", got)
	}
	for i := 1; i < b.N(); i++ {
		if got := b.Counts()[i]; got != 0 {
			t.Fatalf("ordinary cell %d fired with zero rate", i)
		}
	}
	// Changing the original table must not change the clone's table.
	nextGroups := make([][]uint32, Groups)
	nextGroups[0] = []uint32{1}
	for i := 0; i < b.N(); i++ {
		if i != 1 {
			nextGroups[1] = append(nextGroups[1], uint32(i))
		}
	}
	if err := b.SetInputGroups(nextGroups); err != nil {
		t.Fatal(err)
	}
	if clone.groups[0] != 0 || clone.groups[1] != 1 {
		t.Fatalf("clone groups changed with original: %d, %d", clone.groups[0], clone.groups[1])
	}
	bad := make([][]uint32, Groups)
	bad[0] = []uint32{0}
	bad[1] = []uint32{0}
	if err := b.SetInputGroups(bad); err == nil {
		t.Fatal("duplicate cell assignment was accepted")
	}
}

func TestLearnWrappedMatchesCardCounts(t *testing.T) {
	a := load(t, filepath.Join("testdata", "small"))
	b := a.Clone()
	params := LearnParams{KDep: 4971, Lam: 655}
	for _, id := range a.dan {
		a.counts[id] = 3*65536 + 7
		b.counts[id] = a.counts[id]
	}
	for _, link := range a.plastic {
		a.counts[link.memory] = 2*65536 + 11
		a.counts[link.shuffled] = 4*65536 + 13
		b.counts[link.memory] = a.counts[link.memory]
		b.counts[link.shuffled] = a.counts[link.shuffled]
	}
	a.LearnWrapped(params)
	for i := range b.counts {
		b.counts[i] = uint32(uint16(b.counts[i]))
	}
	b.Learn(params)
	wa, wb := a.Weights(), b.Weights()
	for i := range wa {
		if wa[i] != wb[i] {
			t.Fatalf("weight %d = %d, want %d", i, wa[i], wb[i])
		}
	}
}
