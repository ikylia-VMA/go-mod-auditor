package main

import (
	"strings"
	"testing"
)

func TestRunStrictFlagAfterTarget(t *testing.T) {
	dir := t.TempDir()
	path := writeModule(t, dir, "go.mod", "module example.test/late\n\ngo 1.22\n\nreplace example.test/a => ../a\n")

	var out strings.Builder
	var errOut strings.Builder
	if code := run([]string{path, "--strict"}, &out, &errOut); code != 1 {
		t.Fatalf("code = %d, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "replace") {
		t.Fatalf("missing replace finding in %q", out.String())
	}
}

func TestRunRejectsUnknownFlag(t *testing.T) {
	var out strings.Builder
	var errOut strings.Builder
	if code := run([]string{"--verbose"}, &out, &errOut); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
}
