package flyview

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

const testEvolverCSV = "generation,selection_unseen_mean,random_parent_unseen_mean,selection_practice_mean,random_parent_practice_mean,selection_best,random_parent_best\n" +
	"1,2,2,1,1,made-up-g1-selection,made-up-g1-random\n" +
	"2,1,2,3,2,made-up-g2-selection,made-up-g2-random\n" +
	"3,1,1,2,2,made-up-g3-selection,made-up-g3-random\n"

func TestParseEvolverCSVFixedMadeUpCurves(t *testing.T) {
	points, err := ParseEvolverCSV([]byte(testEvolverCSV))
	if err != nil {
		t.Fatal(err)
	}
	want := []EvolverCurvePoint{
		{Generation: 1, SelectionUnseenMean: 2, RandomParentUnseenMean: 2, SelectionPracticeMean: 1, RandomParentPracticeMean: 1, SelectionBest: "made-up-g1-selection", RandomParentBest: "made-up-g1-random"},
		{Generation: 2, SelectionUnseenMean: 1, RandomParentUnseenMean: 2, SelectionPracticeMean: 3, RandomParentPracticeMean: 2, SelectionBest: "made-up-g2-selection", RandomParentBest: "made-up-g2-random"},
		{Generation: 3, SelectionUnseenMean: 1, RandomParentUnseenMean: 1, SelectionPracticeMean: 2, RandomParentPracticeMean: 2, SelectionBest: "made-up-g3-selection", RandomParentBest: "made-up-g3-random"},
	}
	if !reflect.DeepEqual(points, want) {
		t.Fatalf("parsed points = %+v, want %+v", points, want)
	}
	if points[0].SelectionUnseenMean != points[0].RandomParentUnseenMean || points[0].SelectionPracticeMean != points[0].RandomParentPracticeMean {
		t.Fatal("generation-one tie was not preserved")
	}
	if points[1].SelectionUnseenMean >= points[0].SelectionUnseenMean || points[2].SelectionPracticeMean >= points[1].SelectionPracticeMean {
		t.Fatal("made-up regressions were not preserved")
	}
}

func TestParseEvolverCSVQuotedLabelsAreData(t *testing.T) {
	input := "generation,selection_unseen_mean,random_parent_unseen_mean,selection_practice_mean,random_parent_practice_mean,selection_best,random_parent_best\n" +
		"1,2,2,1,1,\"made-up, selection\",\"made-up \"\"random\"\" & best\"\n"
	points, err := ParseEvolverCSV([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 1 || points[0].SelectionBest != "made-up, selection" || points[0].RandomParentBest != "made-up \"random\" & best" {
		t.Fatalf("quoted labels = %+v", points)
	}
}

func TestEvolverCurveModelRejectsAtomically(t *testing.T) {
	model := &EvolverCurveModel{}
	if err := model.AcceptCSV([]byte(testEvolverCSV)); err != nil {
		t.Fatal(err)
	}
	before := model.Points()
	badInputs := map[string]string{
		"header":            strings.Replace(testEvolverCSV, "generation,", "generations,", 1),
		"columns":           strings.Replace(testEvolverCSV, "made-up-g1-random", "made-up-g1-random,extra", 1),
		"number":            strings.Replace(testEvolverCSV, "1,2,2,1,1", "1,not-a-number,2,1,1", 1),
		"nan":               strings.Replace(testEvolverCSV, "1,2,2,1,1", "1,NaN,2,1,1", 1),
		"infinity":          strings.Replace(testEvolverCSV, "1,2,2,1,1", "1,+Inf,2,1,1", 1),
		"zero generation":   strings.Replace(testEvolverCSV, "1,2,2,1,1", "0,2,2,1,1", 1),
		"start at two":      strings.Replace(testEvolverCSV, "1,2,2,1,1", "2,2,2,1,1", 1),
		"generation gap":    strings.Replace(testEvolverCSV, "2,1,2,3,2", "4,1,2,3,2", 1),
		"unsafe generation": strings.Replace(testEvolverCSV, "1,2,2,1,1", "9007199254740992,2,2,1,1", 1),
		"trailing record":   testEvolverCSV + "trailing-record\n",
		"trailing blank":    testEvolverCSV + "\n",
		"HTML label":        strings.Replace(testEvolverCSV, "made-up-g1-selection", "<img src=x onerror=alert(1)>", 1),
		"long label":        strings.Replace(testEvolverCSV, "made-up-g1-selection", strings.Repeat("x", MaxEvolverCSVLabelBytes+1), 1),
		"oversized input":   strings.Repeat("x", MaxEvolverCSVBytes+1),
		"bad quote":         strings.Replace(testEvolverCSV, "1,2,2,1,1,made-up-g1-selection,made-up-g1-random", "1,2,2,1,1,\"unterminated,made-up-g1-random", 1),
	}
	for name, input := range badInputs {
		t.Run(name, func(t *testing.T) {
			if err := model.AcceptCSV([]byte(input)); err == nil {
				t.Fatal("accepted malformed Evolver CSV")
			}
			if after := model.Points(); !reflect.DeepEqual(after, before) {
				t.Fatalf("rejected input changed model: before=%+v after=%+v", before, after)
			}
		})
	}
	points := model.Points()
	points[0].SelectionBest = "caller mutation"
	if model.Points()[0].SelectionBest != before[0].SelectionBest {
		t.Fatal("Points exposed model storage")
	}
}

func TestEvolverCSVRowBound(t *testing.T) {
	var input strings.Builder
	input.WriteString("generation,selection_unseen_mean,random_parent_unseen_mean,selection_practice_mean,random_parent_practice_mean,selection_best,random_parent_best\n")
	for generation := 1; generation <= MaxEvolverCSVRows+1; generation++ {
		input.WriteString(strconv.Itoa(generation) + ",1,1,1,1,made-up-selection,made-up-random\n")
	}
	if _, err := ParseEvolverCSV([]byte(input.String())); err == nil {
		t.Fatal("accepted more than the bounded row count")
	}
}

func TestCurvePageAssetsIncludePaneAndPreserveExistingPanes(t *testing.T) {
	page, err := renderPage()
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, expected := range []string{`id="game-pane"`, `id="brain-pane"`, `id="growth-pane"`, `id="curves-pane"`, `id="curves-plot"`, `id="curves-readout"`, "FlyviewCurves"} {
		if !strings.Contains(text, expected) {
			t.Errorf("rendered page does not contain %q", expected)
		}
	}
	if strings.Contains(text, "%%FLYVIEW_CURVES_JS%%") {
		t.Fatal("curve script placeholder was not replaced")
	}
}
