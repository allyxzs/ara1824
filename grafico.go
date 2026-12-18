package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the deterministic demo chart (hours per leg).
func ChartSVG() string {
	res, _ := Analyze(DemoInput())
	max := 0.0
	for _, r := range res.Rows {
		if r.Hours > max {
			max = r.Hours
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 480">` + "\n")
	b.WriteString(`<rect width="920" height="480" fill="#0a1220"/>` + "\n")
	b.WriteString(`<text x="46" y="44" font-family="sans-serif" font-size="26" font-weight="bold" fill="#eef6ff">ARA 1824 — Hours per leg</text>` + "\n")
	b.WriteString(`<line x1="46" y1="400" x2="880" y2="400" stroke="#ffffff" stroke-opacity=".35"/>` + "\n")
	for i, r := range res.Rows {
		x := 70 + i*200
		h := r.Hours / max * 320
		y := 400 - h
		fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="120" height="%.1f" rx="10" fill="#60a5fa"/>`+"\n", x, y, h)
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" text-anchor="middle" font-family="sans-serif" font-size="19" font-weight="bold" fill="#eef6ff">%g</text>`+"\n", x+60, y-10, r.Hours)
		fmt.Fprintf(&b, `<text x="%d" y="430" text-anchor="middle" font-family="sans-serif" font-size="15" fill="#b9d2ea">%s</text>`+"\n", x+60, r.Name)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
