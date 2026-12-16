package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestDemoDeterministicaEValores(t *testing.T) {
	a := demo()
	if formatar(a) != formatar(demo()) || graficoSVG(a) != graficoSVG(demo()) {
		t.Fatal("demo/gráfico devem ser determinísticos")
	}
	if a.TotalLugares != 10 || len(a.Categorias) != 6 || a.Contribuicoes != 186 {
		t.Fatalf("valores inesperados: %+v", a)
	}
	if a.IndiceCobertura != 80 || a.CelulasOcupadas != 9 || a.CelulasTotal != 16 {
		t.Fatalf("cobertura inesperada: %d, %d/%d", a.IndiceCobertura, a.CelulasOcupadas, a.CelulasTotal)
	}
	if a.Categorias[0].Nome != "verde" || a.Categorias[0].Lugares != 3 {
		t.Fatalf("categoria líder inesperada: %+v", a.Categorias[0])
	}
	if a.Melhores[0].Nome != "Biblioteca comunitária" {
		t.Fatalf("melhor lugar inesperado: %s", a.Melhores[0].Nome)
	}
}

func TestRotasDistancias(t *testing.T) {
	a := demo()
	if len(a.Rotas) != 2 {
		t.Fatalf("esperava 2 rotas, veio %d", len(a.Rotas))
	}
	if math.Abs(a.Rotas[0].TotalKm-1.66) > 0.01 {
		t.Fatalf("caminhada deveria ter ~1,66 km, veio %.2f", a.Rotas[0].TotalKm)
	}
	if math.Abs(a.Rotas[1].TotalKm-1.64) > 0.01 {
		t.Fatalf("rota verde deveria ter ~1,64 km, veio %.2f", a.Rotas[1].TotalKm)
	}
	// 1 grau de latitude ≈ 111,19 km.
	d := distanciaKm(Lugar{Lat: 0, Lon: 0}, Lugar{Lat: 1, Lon: 0})
	if math.Abs(d-111.19) > 0.5 {
		t.Fatalf("haversine errado: %.2f", d)
	}
}

func TestSegredoMascarado(t *testing.T) {
	a := demo()
	bruto, _ := json.Marshal(a)
	tudo := string(bruto) + formatar(a)
	if strings.Contains(tudo, "exemplo-secreto-7") {
		t.Fatal("segredo vazou na saída")
	}
	if !strings.Contains(tudo, "token=••••") {
		t.Fatal("máscara não apareceu")
	}
	if mascarar("Bearer abc123") != "Bearer ••••" {
		t.Fatal("Bearer não mascarado")
	}
}

func TestEntradasInvalidas(t *testing.T) {
	casos := []Entrada{
		{},
		{Lugares: []Lugar{{Nome: "", Lat: 0, Lon: 0}}},
		{Lugares: []Lugar{{Nome: "X", Lat: 999, Lon: 0}}},
		{Lugares: []Lugar{{Nome: "X", Lat: 0, Lon: 0, Avaliacao: 9}}},
		{Lugares: []Lugar{{Nome: "X"}, {Nome: "X"}}},
		{Lugares: []Lugar{{Nome: "X"}},
			Rotas: []RotaEntrada{{Nome: "R", Pontos: []string{"X", "Y"}}}},
		{Lugares: []Lugar{{Nome: "X"}},
			Rotas: []RotaEntrada{{Nome: "R", Pontos: []string{"X"}}}},
	}
	for i, caso := range casos {
		if _, err := analisar(caso); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}

func TestSemRotaECategoriaRecomenda(t *testing.T) {
	a, err := analisar(Entrada{Lugares: []Lugar{
		{Nome: "A", Lat: -23.55, Lon: -46.63},
		{Nome: "B", Categoria: "verde", Lat: -23.56, Lon: -46.64},
	}})
	if err != nil {
		t.Fatal(err)
	}
	juntas := strings.Join(a.Recomendacoes, " ")
	if !strings.Contains(juntas, "sem categoria") || !strings.Contains(juntas, "rota") {
		t.Fatalf("recomendações inesperadas: %s", juntas)
	}
}

func TestGraficoEFormatar(t *testing.T) {
	svg := graficoSVG(demo())
	if !strings.Contains(svg, "ARA 251") || !strings.Contains(svg, "verde") ||
		!strings.HasSuffix(svg, "</svg>\n") {
		t.Fatal("gráfico inesperado")
	}
	if !strings.Contains(formatar(demo()), "índice de cobertura 80/100") {
		t.Fatal("formatar sem índice")
	}
}
