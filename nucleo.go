// ARA 251 — Mapas Colaborativos.
// Lugares e rotas mapeados pela comunidade: categorias, distâncias
// reais (haversine) das rotas, cobertura da grade do mapa, lugares
// mais bem avaliados e um índice de cobertura. Tudo local, só stdlib.
package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

const (
	versaoAgente   = "1.0.0"
	nomeAgente     = "ara251"
	portaAgente    = 2510
	dataReferencia = "2026-12-16"
)

type Lugar struct {
	Nome          string  `json:"nome"`
	Categoria     string  `json:"categoria"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	Avaliacao     float64 `json:"avaliacao"`
	Contribuicoes int     `json:"contribuicoes"`
	Nota          string  `json:"nota,omitempty"`
}

type RotaEntrada struct {
	Nome   string   `json:"nome"`
	Pontos []string `json:"pontos"`
}

type Entrada struct {
	Mapa    string        `json:"mapa"`
	Lugares []Lugar       `json:"lugares"`
	Rotas   []RotaEntrada `json:"rotas"`
}

type Categoria struct {
	Nome    string `json:"nome"`
	Lugares int    `json:"lugares"`
}

type Trecho struct {
	De  string  `json:"de"`
	Ate string  `json:"ate"`
	Km  float64 `json:"km"`
}

type Rota struct {
	Nome    string   `json:"nome"`
	Pontos  []string `json:"pontos"`
	Trechos []Trecho `json:"trechos"`
	TotalKm float64  `json:"total_km"`
}

type Analise struct {
	Agente          string      `json:"agente"`
	Mapa            string      `json:"mapa"`
	DataReferencia  string      `json:"data_referencia"`
	TotalLugares    int         `json:"total_lugares"`
	Categorias      []Categoria `json:"categorias"`
	Lugares         []Lugar     `json:"lugares"`
	Melhores        []Lugar     `json:"melhores"`
	Rotas           []Rota      `json:"rotas"`
	CentroLat       float64     `json:"centro_lat"`
	CentroLon       float64     `json:"centro_lon"`
	CelulasOcupadas int         `json:"celulas_ocupadas"`
	CelulasTotal    int         `json:"celulas_total"`
	Contribuicoes   int         `json:"contribuicoes"`
	IndiceCobertura int         `json:"indice_cobertura"`
	Recomendacoes   []string    `json:"recomendacoes"`
}

var (
	reSegredo = regexp.MustCompile(`(?i)\b(token|senha|password|segredo|api[_-]?key|chave)\s*[:=]\s*\S+`)
	reBearer  = regexp.MustCompile(`(?i)\bBearer\s+\S+`)
	reEmail   = regexp.MustCompile(`\b[\w.+-]+@[\w-]+\.[\w.]+\b`)
	reLongo   = regexp.MustCompile(`\b\d{9,}\b`)
)

// mascarar esconde segredos, e-mails e números longos antes da saída.
func mascarar(texto string) string {
	t := reSegredo.ReplaceAllString(texto, "$1=••••")
	t = reBearer.ReplaceAllString(t, "Bearer ••••")
	t = reEmail.ReplaceAllStringFunc(t, func(m string) string {
		return string([]rune(m)[0]) + "•••@•••"
	})
	return reLongo.ReplaceAllString(t, "••••")
}

// distanciaKm é a distância haversine entre dois pontos, em km.
func distanciaKm(a, b Lugar) float64 {
	const raioTerra = 6371.0
	rad := math.Pi / 180
	dLat := (b.Lat - a.Lat) * rad
	dLon := (b.Lon - a.Lon) * rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * raioTerra * math.Asin(math.Sqrt(h))
}

func arredondar(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

func analisar(entrada Entrada) (Analise, error) {
	if len(entrada.Lugares) == 0 {
		return Analise{}, fmt.Errorf("informe ao menos um lugar em 'lugares'")
	}
	mapa := mascarar(strings.TrimSpace(entrada.Mapa))
	if mapa == "" {
		mapa = "Mapa da comunidade"
	}
	porNome := map[string]Lugar{}
	lugares := make([]Lugar, 0, len(entrada.Lugares))
	porCategoria := map[string]int{}
	contribuicoes := 0
	minLat, maxLat := math.Inf(1), math.Inf(-1)
	minLon, maxLon := math.Inf(1), math.Inf(-1)
	somaLat, somaLon := 0.0, 0.0
	for i, l := range entrada.Lugares {
		l.Nome = mascarar(strings.TrimSpace(l.Nome))
		l.Categoria = mascarar(strings.TrimSpace(l.Categoria))
		l.Nota = mascarar(l.Nota)
		if l.Nome == "" {
			return Analise{}, fmt.Errorf("lugar %d sem nome", i+1)
		}
		if l.Lat < -90 || l.Lat > 90 || l.Lon < -180 || l.Lon > 180 {
			return Analise{}, fmt.Errorf("coordenadas inválidas em %q", l.Nome)
		}
		if l.Avaliacao < 0 || l.Avaliacao > 5 {
			return Analise{}, fmt.Errorf("avaliação fora de 0–5 em %q", l.Nome)
		}
		if l.Categoria == "" {
			l.Categoria = "sem categoria"
		}
		if _, existe := porNome[l.Nome]; existe {
			return Analise{}, fmt.Errorf("lugar repetido: %q", l.Nome)
		}
		porNome[l.Nome] = l
		lugares = append(lugares, l)
		porCategoria[l.Categoria]++
		contribuicoes += l.Contribuicoes
		somaLat += l.Lat
		somaLon += l.Lon
		minLat, maxLat = math.Min(minLat, l.Lat), math.Max(maxLat, l.Lat)
		minLon, maxLon = math.Min(minLon, l.Lon), math.Max(maxLon, l.Lon)
	}

	categorias := make([]Categoria, 0, len(porCategoria))
	for nome, n := range porCategoria {
		categorias = append(categorias, Categoria{nome, n})
	}
	sort.Slice(categorias, func(i, j int) bool {
		if categorias[i].Lugares != categorias[j].Lugares {
			return categorias[i].Lugares > categorias[j].Lugares
		}
		return categorias[i].Nome < categorias[j].Nome
	})

	melhores := append([]Lugar(nil), lugares...)
	sort.Slice(melhores, func(i, j int) bool {
		if melhores[i].Avaliacao != melhores[j].Avaliacao {
			return melhores[i].Avaliacao > melhores[j].Avaliacao
		}
		return melhores[i].Contribuicoes > melhores[j].Contribuicoes
	})
	if len(melhores) > 5 {
		melhores = melhores[:5]
	}

	rotas := make([]Rota, 0, len(entrada.Rotas))
	for _, r := range entrada.Rotas {
		if len(r.Pontos) < 2 {
			return Analise{}, fmt.Errorf("rota %q precisa de ao menos 2 pontos", r.Nome)
		}
		rota := Rota{Nome: mascarar(r.Nome), Pontos: r.Pontos}
		for i := 1; i < len(r.Pontos); i++ {
			de, okDe := porNome[r.Pontos[i-1]]
			ate, okAte := porNome[r.Pontos[i]]
			if !okDe || !okAte {
				return Analise{}, fmt.Errorf(
					"rota %q cita lugar desconhecido: %q/%q", r.Nome, r.Pontos[i-1], r.Pontos[i])
			}
			km := distanciaKm(de, ate)
			rota.Trechos = append(rota.Trechos, Trecho{de.Nome, ate.Nome, arredondar(km, 2)})
			rota.TotalKm += km
		}
		rota.TotalKm = arredondar(rota.TotalKm, 2)
		rotas = append(rotas, rota)
	}

	// Cobertura: grade 4×4 sobre a caixa envolvente dos lugares.
	const grade = 4
	celulas := map[[2]int]bool{}
	for _, l := range lugares {
		coluna, linha := 0, 0
		if maxLon > minLon {
			coluna = int((l.Lon - minLon) / (maxLon - minLon) * grade)
		}
		if maxLat > minLat {
			linha = int((l.Lat - minLat) / (maxLat - minLat) * grade)
		}
		if coluna >= grade {
			coluna = grade - 1
		}
		if linha >= grade {
			linha = grade - 1
		}
		celulas[[2]int{coluna, linha}] = true
	}

	indice := 0
	indice += int(math.Round(45 * float64(len(celulas)) / (grade * grade)))
	indice += min(25, len(categorias)*5)
	indice += min(20, len(lugares)*2)
	if len(rotas) > 0 {
		indice += 10
	}
	if indice > 100 {
		indice = 100
	}

	recomendacoes := []string{}
	if len(celulas) < grade*grade/2 {
		recomendacoes = append(recomendacoes, fmt.Sprintf(
			"Mapa concentrado: só %d de %d células da grade têm lugares — mapeiem os cantos vazios.",
			len(celulas), grade*grade))
	}
	semCategoria := porCategoria["sem categoria"]
	if semCategoria > 0 {
		recomendacoes = append(recomendacoes, fmt.Sprintf(
			"%d lugar(es) sem categoria: classificar ajuda quem chega novo.", semCategoria))
	}
	if len(rotas) == 0 {
		recomendacoes = append(recomendacoes,
			"Nenhuma rota desenhada: liguem os lugares num caminho da comunidade.")
	}
	if len(recomendacoes) == 0 {
		recomendacoes = append(recomendacoes,
			"Mapa bem coberto: categorias variadas, grade ocupada e rotas desenhadas.")
	}

	return Analise{
		Agente: nomeAgente, Mapa: mapa, DataReferencia: dataReferencia,
		TotalLugares: len(lugares), Categorias: categorias, Lugares: lugares,
		Melhores: melhores, Rotas: rotas,
		CentroLat:       arredondar(somaLat/float64(len(lugares)), 5),
		CentroLon:       arredondar(somaLon/float64(len(lugares)), 5),
		CelulasOcupadas: len(celulas), CelulasTotal: grade * grade,
		Contribuicoes: contribuicoes, IndiceCobertura: indice,
		Recomendacoes: recomendacoes,
	}, nil
}

func demoEntrada() Entrada {
	return Entrada{
		Mapa: "Mapa do bairro das figueiras",
		Lugares: []Lugar{
			{Nome: "Praça da figueira", Categoria: "praça", Lat: -23.5505, Lon: -46.6333, Avaliacao: 4.8, Contribuicoes: 32},
			{Nome: "Biblioteca comunitária", Categoria: "cultura", Lat: -23.5489, Lon: -46.6310, Avaliacao: 4.9, Contribuicoes: 27},
			{Nome: "Horta da esquina", Categoria: "verde", Lat: -23.5521, Lon: -46.6360, Avaliacao: 4.7, Contribuicoes: 21},
			{Nome: "Feira de sábado", Categoria: "comércio", Lat: -23.5498, Lon: -46.6385, Avaliacao: 4.5, Contribuicoes: 18},
			{Nome: "Ponto de coleta seletiva", Categoria: "verde", Lat: -23.5533, Lon: -46.6302, Avaliacao: 4.2, Contribuicoes: 9},
			{Nome: "Quadra poliesportiva", Categoria: "esporte", Lat: -23.5468, Lon: -46.6355, Avaliacao: 4.4, Contribuicoes: 15},
			{Nome: "Padaria do seu antonio", Categoria: "comércio", Lat: -23.5512, Lon: -46.6295, Avaliacao: 4.9, Contribuicoes: 24},
			{Nome: "Galpão da associação", Categoria: "cultura", Lat: -23.5540, Lon: -46.6348, Avaliacao: 4.1, Contribuicoes: 11,
				Nota: "Chave com a associação (token=exemplo-secreto-7)"},
			{Nome: "Mirante do córrego", Categoria: "verde", Lat: -23.5455, Lon: -46.6288, Avaliacao: 4.6, Contribuicoes: 13},
			{Nome: "Escola municipal", Categoria: "educação", Lat: -23.5528, Lon: -46.6279, Avaliacao: 4.3, Contribuicoes: 16},
		},
		Rotas: []RotaEntrada{
			{Nome: "Caminhada do sábado", Pontos: []string{
				"Praça da figueira", "Horta da esquina", "Feira de sábado",
				"Quadra poliesportiva", "Biblioteca comunitária"}},
			{Nome: "Rota verde", Pontos: []string{
				"Mirante do córrego", "Praça da figueira",
				"Ponto de coleta seletiva", "Galpão da associação"}},
		},
	}
}

func demo() Analise {
	a, err := analisar(demoEntrada())
	if err != nil {
		panic(err)
	}
	return a
}

func formatar(a Analise) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 251 · Mapas Colaborativos — %s\n", a.Mapa)
	fmt.Fprintf(&b, "%d lugares · %d categorias · %d contribuições · índice de cobertura %d/100\n\n",
		a.TotalLugares, len(a.Categorias), a.Contribuicoes, a.IndiceCobertura)
	b.WriteString("Categorias:\n")
	for _, c := range a.Categorias {
		rotulo := "lugares"
		if c.Lugares == 1 {
			rotulo = "lugar"
		}
		fmt.Fprintf(&b, "  %s — %d %s\n", c.Nome, c.Lugares, rotulo)
	}
	b.WriteString("\nMais bem avaliados:\n")
	for _, l := range a.Melhores {
		fmt.Fprintf(&b, "  %.1f · %s (%s, %d contribuições)\n",
			l.Avaliacao, l.Nome, l.Categoria, l.Contribuicoes)
	}
	b.WriteString("\nRotas da comunidade:\n")
	for _, r := range a.Rotas {
		fmt.Fprintf(&b, "  %s — %.2f km (%s)\n", r.Nome, r.TotalKm, strings.Join(r.Pontos, " → "))
		for _, t := range r.Trechos {
			fmt.Fprintf(&b, "    %s → %s: %.2f km\n", t.De, t.Ate, t.Km)
		}
	}
	fmt.Fprintf(&b, "\nGrade do mapa: %d de %d células ocupadas · centro %.5f, %.5f\n",
		a.CelulasOcupadas, a.CelulasTotal, a.CentroLat, a.CentroLon)
	b.WriteString("\nRecomendações:\n")
	for _, r := range a.Recomendacoes {
		fmt.Fprintf(&b, "  - %s\n", r)
	}
	return strings.TrimRight(b.String(), "\n")
}
