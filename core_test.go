package main

import "testing"

func TestDemoFlow(t *testing.T) {
	r := Analyze(DemoInput())
	if r.Poses[0].Key != "easy_breath" || r.Poses[len(r.Poses)-1].Key != "savasana" {
		t.Fatalf("warmup/cooldown missing: %s ... %s", r.Poses[0].Key, r.Poses[len(r.Poses)-1].Key)
	}
	// 30 min target: holds sum close to 1800s (transitions excluded).
	if r.TotalSec < 1500 || r.TotalSec > 1800 {
		t.Fatalf("total %d", r.TotalSec)
	}
	if len(r.Poses) != 28 {
		t.Fatalf("poses %d", len(r.Poses))
	}
	if r.Breaths <= 0 || r.Intensity <= 0 || r.Intensity > 10 {
		t.Fatalf("breaths %d intensity %v", r.Breaths, r.Intensity)
	}
	for _, p := range r.Poses {
		if p.MinLevel > 2 {
			t.Fatalf("level 3 pose %s in level 2 flow", p.Key)
		}
	}
}

func TestFocusAndClamps(t *testing.T) {
	calm := Analyze(Input{DurationMin: 15, Level: 1, Focus: "calm"})
	if calm.Focus != "calm" || calm.TotalSec > 900 {
		t.Fatalf("calm %+v", calm)
	}
	bad := Analyze(Input{DurationMin: 999, Level: 9, Focus: "nope"})
	if bad.Level != 3 || bad.Focus != "balance" || bad.TotalSec > 5400 {
		t.Fatalf("clamps level %d focus %s total %d", bad.Level, bad.Focus, bad.TotalSec)
	}
	// No adjacent same category in the main flow.
	r := Analyze(Input{DurationMin: 45, Level: 3, Focus: "strength"})
	for i := 3; i < len(r.Poses)-2; i++ {
		if r.Poses[i].Category == r.Poses[i-1].Category {
			t.Fatalf("adjacent category %s at %d", r.Poses[i].Category, i)
		}
	}
	if FormatClock(3661) != "61:01" || FormatClock(50) != "0:50" {
		t.Fatal("clock format")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
