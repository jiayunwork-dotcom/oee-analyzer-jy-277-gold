package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_NoCommand(t *testing.T) {
	if err := run([]string{}, nil, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatalf("expected error for missing command")
	}
}

func TestRun_UnknownCommand(t *testing.T) {
	if err := run([]string{"bogus"}, nil, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatalf("expected error for unknown command")
	}
}

func TestRun_Calc(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run([]string{"calc", "--planned", "480", "--downtime", "60", "--cycle", "1.0", "--total", "400", "--good", "380"}, nil, &out, &errOut)
	if err != nil {
		t.Fatalf("unexpected error: %v (stderr=%s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "OEE=") {
		t.Fatalf("expected OEE output, got %q", out.String())
	}
}

func TestRun_Analyze_File(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "recs.csv")
	os.WriteFile(csvPath, []byte("planned,downtime,ideal_cycle,total,good\n480,60,1.0,400,380\n"), 0o644)
	var out, errOut bytes.Buffer
	err := run([]string{"analyze", "--csv", csvPath}, nil, &out, &errOut)
	if err != nil {
		t.Fatalf("unexpected error: %v (stderr=%s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "average OEE") {
		t.Fatalf("expected average OEE, got %q", out.String())
	}
}

func TestRun_CalcInvalidTotal(t *testing.T) {
	err := run([]string{"calc", "--planned", "480", "--downtime", "60", "--cycle", "1.0", "--total", "nope", "--good", "380"}, nil, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil {
		t.Fatalf("expected error for invalid --total")
	}
}

func TestRun_Analyze_MissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run([]string{"analyze", "--csv", "nope.csv"}, nil, &out, &errOut)
	if err == nil {
		t.Fatalf("expected error for missing file")
	}
}
