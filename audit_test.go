package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeModule(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

func TestAuditCleanModule(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, "go.mod", `module example.test/clean

go 1.22

require (
	example.test/a v1.2.3
	example.test/b v0.4.0
)
`)
	report, err := AuditPath(dir)
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	if report.Files != 1 || len(report.Findings) != 0 {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestAuditReplaceAndMissingVersion(t *testing.T) {
	dir := t.TempDir()
	path := writeModule(t, dir, "go.mod", `module example.test/broken

go 1.22

require (
	example.test/a v1.2.3
	example.test/b
)

replace example.test/a => ../a
`)
	report, err := AuditPath(path)
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	if report.Files != 1 || len(report.Findings) != 2 {
		t.Fatalf("expected two findings, got %+v", report)
	}
	if report.Findings[0].Kind != "missing-version" {
		t.Fatalf("first finding = %q", report.Findings[0].Kind)
	}
	if report.Findings[1].Kind != "replace" {
		t.Fatalf("second finding = %q", report.Findings[1].Kind)
	}
}

func TestAuditSkipsVendor(t *testing.T) {
	dir := t.TempDir()
	writeModule(t, dir, "go.mod", "module example.test/root\n\ngo 1.22\n")
	writeModule(t, dir, filepath.Join("vendor", "go.mod"), "module example.test/vendor\n\ngo 1.22\n\nreplace example.test/a => ../a\n")
	report, err := AuditPath(dir)
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	if report.Files != 1 || len(report.Findings) != 0 {
		t.Fatalf("vendor should be skipped: %+v", report)
	}
}

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	path := writeModule(t, dir, "go.mod", "module example.test/app\n\ngo 1.22\n\nreplace example.test/a => ../a\n")

	var out strings.Builder
	var errOut strings.Builder
	if code := run([]string{path}, &out, &errOut); code != 0 {
		t.Fatalf("non-strict code = %d, stderr = %s", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"--strict", path}, &out, &errOut); code != 1 {
		t.Fatalf("strict code = %d, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "replace") {
		t.Fatalf("expected replace finding, got %q", out.String())
	}
}
