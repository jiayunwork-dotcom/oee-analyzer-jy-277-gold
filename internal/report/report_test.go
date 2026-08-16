package report

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"oee-analyzer/internal/metrics"
)

func TestReport_AverageOEE(t *testing.T) {
	r := Build([]metrics.Record{
		{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380},
		{PlannedTime: 500, Downtime: 50, IdealCycle: 0.5, TotalCount: 900, GoodCount: 870},
	})
	if r.AverageOEE() <= 0 {
		t.Fatalf("expected positive average OEE, got %v", r.AverageOEE())
	}
	if len(r.OEEs) != 2 {
		t.Fatalf("expected 2 oees, got %d", len(r.OEEs))
	}
}

func TestReport_AverageOEE_Empty(t *testing.T) {
	r := Build(nil)
	if r.AverageOEE() != 0 {
		t.Fatalf("expected 0 for empty report, got %v", r.AverageOEE())
	}
}

func TestReport_AverageOEEMean(t *testing.T) {
	recs := []metrics.Record{
		{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380},
		{PlannedTime: 500, Downtime: 50, IdealCycle: 0.5, TotalCount: 900, GoodCount: 870},
	}
	r := Build(recs)
	want := (recs[0].OEE() + recs[1].OEE()) / 2
	if math.Abs(r.AverageOEE()-want) > 1e-9 {
		t.Fatalf("average=%v want %v", r.AverageOEE(), want)
	}
}

func TestBuildOEEsIndependent(t *testing.T) {
	r1 := Build([]metrics.Record{{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380}})
	if len(r1.OEEs) != 1 {
		t.Fatalf("expected 1 oee, got %d", len(r1.OEEs))
	}
	saved := r1.OEEs[0]
	r2 := Build([]metrics.Record{{PlannedTime: 100, Downtime: 0, IdealCycle: 1.0, TotalCount: 100, GoodCount: 100}})
	if r1.OEEs[0] != saved {
		t.Fatalf("first report OEEs changed after second Build: got %v want %v", r1.OEEs[0], saved)
	}
	if len(r2.OEEs) != 1 || r2.OEEs[0] == saved {
		t.Fatalf("second report should have its own OEE, got %v", r2.OEEs)
	}
}

func TestReport_JSON(t *testing.T) {
	r := Build([]metrics.Record{{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380}})
	var buf bytes.Buffer
	if err := r.RenderJSON(&buf); err != nil {
		t.Fatalf("json error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if _, ok := out["oees"]; !ok {
		t.Fatalf("json missing oees key: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "records") {
		t.Fatalf("json missing records key: %s", buf.String())
	}
}
