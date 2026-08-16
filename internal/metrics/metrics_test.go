package metrics

import (
	"math"
	"testing"
)

func approx(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestAvailability(t *testing.T) {
	r := Record{PlannedTime: 480, Downtime: 60}
	if !approx(r.Availability(), 420.0/480.0) {
		t.Fatalf("availability=%v", r.Availability())
	}
}

func TestAvailability_ZeroPlanned(t *testing.T) {
	r := Record{PlannedTime: 0, Downtime: 0}
	if r.Availability() != 0 {
		t.Fatalf("expected 0 for zero planned, got %v", r.Availability())
	}
}

func TestPerformance(t *testing.T) {
	r := Record{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400}
	// run time 420; (1.0*400)/420
	if !approx(r.Performance(), 400.0/420.0) {
		t.Fatalf("performance=%v", r.Performance())
	}
}

func TestPerformance_ZeroRunTime(t *testing.T) {
	r := Record{PlannedTime: 10, Downtime: 10, TotalCount: 100}
	if r.Performance() != 0 {
		t.Fatalf("expected 0 for zero run time, got %v", r.Performance())
	}
}

func TestQuality(t *testing.T) {
	r := Record{TotalCount: 400, GoodCount: 380}
	if !approx(r.Quality(), 0.95) {
		t.Fatalf("quality=%v", r.Quality())
	}
}

func TestQuality_ZeroTotal(t *testing.T) {
	r := Record{TotalCount: 0, GoodCount: 0}
	if r.Quality() != 0 {
		t.Fatalf("expected 0 for zero total, got %v", r.Quality())
	}
}

func TestOEE(t *testing.T) {
	r := Record{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380}
	want := (420.0 / 480.0) * (400.0 / 420.0) * (380.0 / 400.0)
	if !approx(r.OEE(), want) {
		t.Fatalf("oee=%v want %v", r.OEE(), want)
	}
}
