package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders catalog titles per decade (gold bars; decades represented
// in the demo program get a bright marquee bulb), deterministic byte-for-byte.
func ChartSVG(req CurateRequest) string {
	c, _ := Curate(req)
	counts := map[int]int{}
	inProg := map[int]bool{}
	for _, f := range req.Films {
		counts[Decade(f.Year)]++
	}
	for _, p := range c.Program {
		inProg[p.Decade] = true
	}
	var decades []int
	for d := range counts {
		decades = append(decades, d)
	}
	sort.Ints(decades)
	max := 1
	for _, d := range decades {
		if counts[d] > max {
			max = counts[d]
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Catalog titles per decade">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#0a0906"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#f5d97e">ARA 1340 — Catalog titles per decade</text>` + "\n")
	// marquee bulbs along the top
	for i := 0; i < 22; i++ {
		fill := "#8a6d1f"
		if i%2 == 0 {
			fill = "#ffd75e"
		}
		b.WriteString(fmt.Sprintf(`<circle cx="%d" cy="66" r="6" fill="%s"/>`, 48+i*38, fill))
	}
	b.WriteString("\n")
	for i, d := range decades {
		y := 96 + i*46
		w := float64(counts[d]) / float64(max) * 520
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#e8dcc0">%ds</text>`, y+22, d))
		b.WriteString(fmt.Sprintf(`<rect x="140" y="%d" width="%.1f" height="30" rx="8" fill="#c9a227"/>`, y, w))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%d</text>`, 152+w, y+22, counts[d]))
		if inProg[d] {
			b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%d" r="7" fill="#ffd75e"/><text x="%.1f" y="%d" font-family="monospace" font-size="13" fill="#f5d97e">in program</text>`+"\n", 196+w, y+15, 210+w, y+20))
		} else {
			b.WriteString("\n")
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
