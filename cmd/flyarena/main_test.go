package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestSelfcheckIsDeterministicAndCoversThirtyWorlds(t *testing.T) {
	var firstOut, firstErr bytes.Buffer
	if code := run([]string{"selfcheck"}, &firstOut, &firstErr); code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, firstErr.String())
	}
	if firstErr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", firstErr.String())
	}
	var secondOut, secondErr bytes.Buffer
	if code := run([]string{"selfcheck"}, &secondOut, &secondErr); code != 0 {
		t.Fatalf("second exit code %d, stderr: %s", code, secondErr.String())
	}
	if !bytes.Equal(firstOut.Bytes(), secondOut.Bytes()) || !bytes.Equal(firstErr.Bytes(), secondErr.Bytes()) {
		t.Fatal("repeated selfcheck output differs")
	}
	output := firstOut.String()
	if !strings.Contains(output, "synthetic harness check; not a fly result") {
		t.Fatal("missing synthetic non-claim line")
	}
	if got := strings.Count(output, "seed="); got != 90 {
		t.Fatalf("got %d arm results, want 90", got)
	}
	if !strings.Contains(output, "selfcheck worlds=30 arms=90 mismatches=0") {
		t.Fatalf("missing final summary: %s", output)
	}
}

func TestSelfcheckRejectsScoreMismatch(t *testing.T) {
	expectations := syntheticExpectations
	expectations[0].HighestRung++
	var stdout, stderr bytes.Buffer
	if code := selfcheckWithExpectations(&stdout, &stderr, expectations); code == 0 {
		t.Fatal("selfcheck accepted a mismatched expectation")
	}
	if !strings.Contains(stderr.String(), "seed 1 arm still") {
		t.Fatalf("missing mismatch diagnostic: %s", stderr.String())
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage: flyarena selfcheck") {
		t.Fatalf("missing usage: %s", stderr.String())
	}
}
