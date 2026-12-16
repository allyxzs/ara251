// Gráfico SVG determinístico: lugares por categoria, verde-azulado.
package main

import (
	"fmt"
	"html"
	"strings"
)

var coresCategoria = []string{"#2dd4bf", "#34d399", "#38bdf8", "#a3e635", "#facc15", "#f472b6"}

func graficoSVG(a Analise) string {
	maximo := 1
	for _, c := range a.Categorias {
		if c.Lugares > maximo {
			maximo = c.Lugares
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="880" height="420" viewBox="0 0 880 420">` + "\n")
	b.WriteString(`<rect width="100%" height="100%" fill="#04211d"/>` + "\n")
	b.WriteString(`<text x="40" y="52" font-family="sans-serif" font-size="26" font-weight="bold" fill="#ecfdf5">ARA 251 · Mapas Colaborativos</text>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="82" font-family="sans-serif" font-size="16" fill="#5eead4">%s — lugares por categoria</text>`+"\n",
		html.EscapeString(a.Mapa))
	y := 118
	for i, c := range a.Categorias {
		largura := 520 * c.Lugares / maximo
		if largura < 8 {
			largura = 8
		}
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="sans-serif" font-size="16" fill="#ecfdf5">%s</text>`+"\n",
			y+20, html.EscapeString(c.Nome))
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="%d" height="30" rx="9" fill="%s"/>`+"\n",
			y, largura, coresCategoria[i%len(coresCategoria)])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="16" font-weight="bold" fill="#ecfdf5">%d</text>`+"\n",
			202+largura, y+21, c.Lugares)
		y += 44
	}
	fmt.Fprintf(&b, `<text x="40" y="392" font-family="sans-serif" font-size="16" fill="#a3e635">%d lugares · grade %d/%d células · índice de cobertura %d/100</text>`+"\n",
		a.TotalLugares, a.CelulasOcupadas, a.CelulasTotal, a.IndiceCobertura)
	b.WriteString("</svg>\n")
	return b.String()
}
