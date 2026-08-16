package parse

import (
	"strings"
	"testing"
)

const sampleCSV = `planned,downtime,ideal_cycle,total,good
480,60,1.0,400,380
500,50,0.5,900,870
`

func TestParseCSV(t *testing.T) {
	recs, err := ParseCSV(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(recs) != 2 {
		t.Fatalf("expected 2 records, got %d", len(recs))
	}
	if recs[0].PlannedTime != 480 || recs[0].GoodCount != 380 {
		t.Fatalf("unexpected first record: %+v", recs[0])
	}
	if recs[0].OEE() <= 0 {
		t.Fatalf("expected positive OEE, got %v", recs[0].OEE())
	}
}

func TestParseCSV_MissingColumn(t *testing.T) {
	_, err := ParseCSV(strings.NewReader("planned,downtime,total,good\n480,60,400,380\n"))
	if err == nil {
		t.Fatalf("expected error for missing ideal_cycle column")
	}
}

func TestParseCSV_InvalidNumber(t *testing.T) {
	_, err := ParseCSV(strings.NewReader("planned,downtime,ideal_cycle,total,good\nabc,60,1.0,400,380\n"))
	if err == nil {
		t.Fatalf("expected error for invalid number")
	}
}

func TestParseCSV_WithBOM(t *testing.T) {
	bomCSV := "\ufeffplanned,downtime,ideal_cycle,total,good\n480,60,1.0,400,380\n"
	recs, err := ParseCSV(strings.NewReader(bomCSV))
	if err != nil {
		t.Fatalf("unexpected error with BOM: %v", err)
	}
	if len(recs) != 1 || recs[0].PlannedTime != 480 {
		t.Fatalf("BOM not stripped correctly: %+v", recs)
	}
}

func TestParseCSV_InvalidGood(t *testing.T) {
	_, err := ParseCSV(strings.NewReader("planned,downtime,ideal_cycle,total,good\n480,60,1.0,400,xyz\n"))
	if err == nil {
		t.Fatalf("expected error for invalid good")
	}
}

func TestParseCSV_HeaderCase(t *testing.T) {
	recs, err := ParseCSV(strings.NewReader("Planned,Downtime,Ideal_Cycle,Total,Good\n480,60,1.0,400,380\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(recs) != 1 || recs[0].PlannedTime != 480 || recs[0].GoodCount != 380 {
		t.Fatalf("mixed-case header not accepted: %+v", recs)
	}
}
