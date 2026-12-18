package main

import (
	"fmt"
	"math"
)

// Deterministic breath-ribbon chart of the demo sequence holds.
func GraficoSVG() string {
	r := Analyze(DemoInput())
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420"><rect width="760" height="420" rx="24" fill="#140c06"/><text x="36" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="#fff7ed">ARA 1716 — Breath flow ribbon</text>`
	s += fmt.Sprintf(`<text x="36" y="92" font-family="sans-serif" font-size="16" fill="#d6b48f">%s total · %d poses · %d breaths · intensity %.1f/10</text>`,
		FormatClock(r.TotalSec), len(r.Poses), r.Breaths, r.Intensity)
	mx := 1
	for _, p := range r.Poses {
		if p.HoldSec > mx {
			mx = p.HoldSec
		}
	}
	pts := ""
	for i, p := range r.Poses {
		x := 50 + float64(i)*660/float64(len(r.Poses)-1)
		y := 245 - 85*math.Sin(float64(i)/2.4)*(0.45+0.55*float64(p.HoldSec)/float64(mx))
		pts += fmt.Sprintf("%.0f,%.0f ", x, y)
	}
	s += fmt.Sprintf(`<polyline fill="none" stroke="#fb923c" stroke-width="20" stroke-linecap="round" stroke-linejoin="round" opacity="0.8" points="%s"/>`, pts)
	for i, p := range r.Poses {
		x := 50 + float64(i)*660/float64(len(r.Poses)-1)
		y := 245 - 85*math.Sin(float64(i)/2.4)*(0.45+0.55*float64(p.HoldSec)/float64(mx))
		s += fmt.Sprintf(`<circle cx="%.0f" cy="%.0f" r="%.0f" fill="#fff7ed" stroke="#fb923c" stroke-width="2"/>`,
			x, y, 6+9*float64(p.HoldSec)/float64(mx))
	}
	s += `<text x="36" y="392" font-family="sans-serif" font-size="15" fill="#d6b48f">node size = hold seconds · warm-up first, savasana last</text></svg>` + "\n"
	return s
}
