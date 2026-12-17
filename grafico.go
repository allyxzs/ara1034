package main

import (
	"fmt"
	"strings"
)

// graficoSVG renders the demo trajectory as a deterministic SVG chart:
// restoration richness (turquoise), no-action richness (muted) and the
// Shannon index scaled to the same axis (dashed lime).
func graficoSVG() string {
	res, err := Simular(CenarioDemo())
	if err != nil {
		panic(err)
	}
	const w, h = 960, 540
	const ml, mr, mt, mb = 70, 30, 56, 56
	pw, ph := float64(w-ml-mr), float64(h-mt-mb)
	maxY := res.CapacidadeEfetiva * 1.12
	maxShannon := 0.0
	for _, a := range res.Serie {
		if a.Shannon > maxShannon {
			maxShannon = a.Shannon
		}
	}
	x := func(ano int) float64 { return float64(ml) + pw*float64(ano)/float64(res.Cenario.Anos) }
	y := func(v float64) float64 { return float64(mt) + ph*(1-v/maxY) }
	yShannon := func(v float64) float64 { return float64(mt) + ph*(1-v/(maxShannon*1.15)) }

	linha := func(pontos [][2]float64) string {
		var b strings.Builder
		for i, p := range pontos {
			if i == 0 {
				fmt.Fprintf(&b, "M%.1f,%.1f", p[0], p[1])
			} else {
				fmt.Fprintf(&b, " L%.1f,%.1f", p[0], p[1])
			}
		}
		return b.String()
	}
	var pRiqueza, pBase, pShannon [][2]float64
	for _, a := range res.Serie {
		pRiqueza = append(pRiqueza, [2]float64{x(a.Ano), y(a.Riqueza)})
		pBase = append(pBase, [2]float64{x(a.Ano), y(a.RiquezaBase)})
		pShannon = append(pShannon, [2]float64{x(a.Ano), yShannon(a.Shannon)})
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString(`<rect width="100%" height="100%" fill="#06231f"/>` + "\n")
	b.WriteString(`<text x="70" y="34" font-family="sans-serif" font-size="21" font-weight="bold" fill="#e6fff9">ARA 1034 — Biodiversity Lab · restoration scenario (demo)</text>` + "\n")
	for i := 0; i <= 4; i++ {
		v := maxY * float64(i) / 4
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#ffffff" stroke-opacity="0.12"/>`+"\n", ml, y(v), w-mr, y(v))
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" font-family="sans-serif" font-size="12" fill="#9fd8cc" text-anchor="end">%.0f</text>`+"\n", ml-8, y(v)+4, v)
	}
	for ano := 0; ano <= res.Cenario.Anos; ano += 5 {
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="sans-serif" font-size="12" fill="#9fd8cc" text-anchor="middle">%d</text>`+"\n", x(ano), h-mb+22, ano)
	}
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#5b7a72" stroke-width="2.5"/>`+"\n", linha(pBase))
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#b6f09c" stroke-width="2.5" stroke-dasharray="7 5"/>`+"\n", linha(pShannon))
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#2dd4bf" stroke-width="3.5"/>`+"\n", linha(pRiqueza))
	ultimo := res.Serie[len(res.Serie)-1]
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5" fill="#2dd4bf"/>`+"\n", x(ultimo.Ano), y(ultimo.Riqueza))
	fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="sans-serif" font-size="14" fill="#e6fff9" text-anchor="end">%.0f species · Shannon %.2f</text>`+"\n", x(ultimo.Ano)-10, y(ultimo.Riqueza)-12, ultimo.Riqueza, ultimo.Shannon)
	b.WriteString(`<text x="70" y="516" font-family="sans-serif" font-size="13" fill="#2dd4bf">— richness, restoration</text>` + "\n")
	b.WriteString(`<text x="330" y="516" font-family="sans-serif" font-size="13" fill="#8fb3aa">— richness, no action</text>` + "\n")
	b.WriteString(`<text x="580" y="516" font-family="sans-serif" font-size="13" fill="#b6f09c">- - Shannon index (scaled)</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
