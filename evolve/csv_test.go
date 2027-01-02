package evolve

import (
	"bytes"
	"encoding/csv"
	"reflect"
	"testing"
)

func TestCurveCSVPreservesGenerationOneTiesAndRegressions(t *testing.T) {
	selection := []CurvePoint{
		{Generation: 1, UnseenMean: 2, PracticeMean: 1, BestLabel: "g001-c001"},
		{Generation: 2, UnseenMean: 1, PracticeMean: 3, BestLabel: "g002-c002"},
		{Generation: 3, UnseenMean: 1, PracticeMean: 2, BestLabel: "g003-c001"},
	}
	randomParents := []CurvePoint{
		{Generation: 1, UnseenMean: 2, PracticeMean: 1, BestLabel: "g001-c001"},
		{Generation: 2, UnseenMean: 2, PracticeMean: 2, BestLabel: "g002-c001"},
		{Generation: 3, UnseenMean: 1, PracticeMean: 2, BestLabel: "g003-c003"},
	}
	var output bytes.Buffer
	requireNoError(t, WriteCurvesCSV(&output, selection, randomParents))
	rows, err := csv.NewReader(&output).ReadAll()
	requireNoError(t, err)
	if len(rows) != 4 {
		t.Fatalf("got %d CSV rows, want header plus 3 generations", len(rows))
	}
	want := [][]string{
		{"1", "2", "2", "1", "1", "g001-c001", "g001-c001"},
		{"2", "1", "2", "3", "2", "g002-c002", "g002-c001"},
		{"3", "1", "1", "2", "2", "g003-c001", "g003-c003"},
	}
	for i := range want {
		if !reflect.DeepEqual(rows[i+1][0:7], want[i]) {
			t.Errorf("row %d: got %v want %v", i+1, rows[i+1], want[i])
		}
	}
	if err := WriteCurvesCSV(&bytes.Buffer{}, selection, randomParents[:2]); err == nil {
		t.Fatal("mismatched arm curve lengths were accepted")
	}
}
