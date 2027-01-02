package flyview

import (
	"bytes"
	"strings"
	"testing"

	"github.com/random-glitch/flycraft/evolve"
)

func TestWinnerDemoFixtureMatchesGoExporter(t *testing.T) {
	want, err := evolve.MadeUpWinnerJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal([]byte(winnersDemoJSON), want) {
		t.Fatal("embedded winner demonstration differs from the Go exporter")
	}
}

func TestRenderPageIncludesWinnerComparison(t *testing.T) {
	page, err := renderPage()
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	for _, want := range []string{
		`id="winners-pane"`,
		`id="winner-left-generation"`,
		`id="winner-right-generation"`,
		`id="winner-comparison"`,
		`id="winners-status"`,
		"FlyviewWinners",
		"globalThis.FlyviewWinnerDemo",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("rendered page does not contain %q", want)
		}
	}
	if strings.Contains(text, "%%FLYVIEW_WINNERS_JS%%") || strings.Contains(text, "%%FLYVIEW_WINNERS_DEMO%%") {
		t.Fatal("rendered page contains an unresolved winner placeholder")
	}
}
