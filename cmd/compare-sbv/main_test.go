package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseArgsInterspersed(t *testing.T) {
	opts, err := parseArgs([]string{"-o", "out.csv", "a.sbv", "b.sbv", "-f", "database", "--no-diff"})
	if err != nil {
		t.Fatalf("parseArgs failed: %v", err)
	}
	if opts.outFile != "out.csv" {
		t.Errorf("outFile = %q, want out.csv", opts.outFile)
	}
	if opts.format != "database" {
		t.Errorf("format = %q, want database", opts.format)
	}
	if !opts.noDiff {
		t.Errorf("noDiff = false, want true")
	}
	if len(opts.positional) != 2 || opts.positional[0] != "a.sbv" || opts.positional[1] != "b.sbv" {
		t.Errorf("positional = %v, want [a.sbv b.sbv]", opts.positional)
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.py")
	content := `# -*- coding: utf-8 -*-
#CHINESE_FILE = "should_be_ignored.sbv"
CHINESE_FILE = ""  # no reference file
FROM_FILE="path/with spaces/a.sbv"
REVISED_FILE = "C:\\Users\\test\\b.sbv"
OUT_FILE = 'out.xlsx'
`
	if err := os.WriteFile(cfg, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	var from, to, ref, out string
	if err := loadConfig(cfg, &from, &to, &ref, &out); err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}
	if from != "path/with spaces/a.sbv" {
		t.Errorf("from = %q", from)
	}
	if to != `C:\Users\test\b.sbv` {
		t.Errorf("to = %q", to)
	}
	if ref != "" {
		t.Errorf("ref = %q, want empty", ref)
	}
	if out != "out.xlsx" {
		t.Errorf("out = %q, want out.xlsx", out)
	}
}
