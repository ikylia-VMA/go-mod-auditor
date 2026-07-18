package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Finding is one diagnostic discovered while scanning a go.mod file.
type Finding struct {
	Path   string
	Line   int
	Kind   string
	Detail string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", f.Path, f.Line, f.Kind, f.Detail)
}

// Report summarizes a completed audit.
type Report struct {
	Files    int
	Findings []Finding
}

func (r Report) OK() bool {
	return len(r.Findings) == 0
}

// AuditPath accepts a directory or a go.mod file path.
func AuditPath(root string) (Report, error) {
	info, err := os.Stat(root)
	if err != nil {
		return Report{}, err
	}
	if !info.IsDir() {
		if filepath.Base(root) != "go.mod" {
			return Report{}, fmt.Errorf("%s is not a go.mod file", root)
		}
		return auditFile(root)
	}

	var report Report
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Name() != "go.mod" {
			return nil
		}
		part, err := auditFile(path)
		if err != nil {
			return err
		}
		report.Files += part.Files
		report.Findings = append(report.Findings, part.Findings...)
		return nil
	})
	return report, err
}

func auditFile(path string) (Report, error) {
	file, err := os.Open(path)
	if err != nil {
		return Report{}, err
	}
	defer file.Close()

	report := Report{Files: 1}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	block := ""
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(stripComment(scanner.Text()))
		if line == "" {
			continue
		}
		if block != "" {
			if line == ")" {
				block = ""
				continue
			}
			report.Findings = append(report.Findings, scanDirective(path, lineNo, block, line)...)
			continue
		}
		switch {
		case line == "require (":
			block = "require"
		case line == "replace (":
			block = "replace"
		case strings.HasPrefix(line, "require "):
			rest := strings.TrimSpace(strings.TrimPrefix(line, "require "))
			report.Findings = append(report.Findings, scanDirective(path, lineNo, "require", rest)...)
		case strings.HasPrefix(line, "replace "):
			rest := strings.TrimSpace(strings.TrimPrefix(line, "replace "))
			report.Findings = append(report.Findings, scanDirective(path, lineNo, "replace", rest)...)
		}
	}
	if err := scanner.Err(); err != nil {
		return report, err
	}
	return report, nil
}

func scanDirective(path string, lineNo int, kind, line string) []Finding {
	if kind == "replace" {
		return []Finding{{
			Path:   path,
			Line:   lineNo,
			Kind:   "replace",
			Detail: line,
		}}
	}

	fields := strings.Fields(line)
	if len(fields) == 0 {
		return []Finding{{
			Path:   path,
			Line:   lineNo,
			Kind:   "missing-version",
			Detail: "empty require directive",
		}}
	}
	if len(fields) < 2 {
		return []Finding{{
			Path:   path,
			Line:   lineNo,
			Kind:   "missing-version",
			Detail: fmt.Sprintf("module %q has no version", fields[0]),
		}}
	}
	return nil
}

func stripComment(line string) string {
	if index := strings.Index(line, "//"); index >= 0 {
		return line[:index]
	}
	return line
}
