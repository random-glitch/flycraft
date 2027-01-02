package main

import (
	"os/exec"
	"testing"
)

func TestJavaScriptLogic(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not available")
	}
	command := exec.Command(node, "--test", "logic.test.js")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("node --test: %v\n%s", err, output)
	}
}
