package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha aceitas × recusadas da demo por algoritmo (determinístico).
func GraficoSVG() string {
	rel := RelatorioDemo()
	var b strings.Builder
	altura := 96 + len(rel.Resultados)*46
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="%d" viewBox="0 0 760 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="760" height="100%" fill="#e8f0ee"/>` + "\n")
	// rejunte dos azulejos
	for x := 0; x <= 760; x += 76 {
		fmt.Fprintf(&b, `<line x1="%d" y1="0" x2="%d" y2="%d" stroke="#c9d8d2" stroke-width="2"/>`+"\n", x, x, altura)
	}
	for y := 0; y <= altura; y += 76 {
		fmt.Fprintf(&b, `<line x1="0" y1="%d" x2="760" y2="%d" stroke="#c9d8d2" stroke-width="2"/>`+"\n", y, y)
	}
	fmt.Fprintf(&b, `<text x="28" y="38" font-family="Georgia,serif" font-size="21" fill="#123b3c">ARA 760 — vazão por algoritmo (demo, limite %d/%gs)</text>`+"\n", rel.Limite, rel.JanelaSegundos)
	fmt.Fprintf(&b, `<text x="28" y="62" font-family="Georgia,serif" font-size="13" fill="#41605e">%d requisições · azul = aceitas · ferrugem = recusadas (429)</text>`+"\n", rel.TotalEventos)
	esc := 420.0 / float64(rel.TotalEventos)
	for i, r := range rel.Resultados {
		y := 84 + i*46
		wa := int(float64(r.Aceitas) * esc)
		wr := int(float64(r.Recusadas) * esc)
		fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="13" fill="#123b3c">%s</text>`+"\n", y+17, r.Nome)
		// cano
		fmt.Fprintf(&b, `<rect x="220" y="%d" width="420" height="24" fill="#ffffff" stroke="#8aa39b"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="220" y="%d" width="%d" height="24" fill="#1d7a9e"/>`+"\n", y, wa)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="24" fill="#b0512f"/>`+"\n", 220+wa, y, wr)
		fmt.Fprintf(&b, `<text x="652" y="%d" font-family="monospace" font-size="13" fill="#123b3c">%d ✓ / %d ✗</text>`+"\n", y+17, r.Aceitas, r.Recusadas)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
