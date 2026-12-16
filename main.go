// CLI do ARA 251: demo, analisar, grafico, serve, --version.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const ajuda = `ARA 251 · Mapas Colaborativos — lugares e rotas mapeados pela comunidade

Uso:
  ara251 demo                       mapa fictício analisado (offline)
  ara251 analisar <arquivo.json>    analisa o seu mapa colaborativo
  ara251 grafico [caminho.svg]      gera o gráfico (padrão: assets/grafico.svg)
  ara251 serve [--porta N]          página local em 127.0.0.1:2510
  ara251 --version
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	comando := ""
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "", "-h", "--help", "ajuda":
		fmt.Print(ajuda)
	case "--version":
		fmt.Printf("ara251 %s\n", versaoAgente)
	case "demo":
		fmt.Println(formatar(demo()))
	case "analisar":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara251 analisar <arquivo.json>")
		}
		bruto, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(bruto, &entrada); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		analise, err := analisar(entrada)
		if err != nil {
			return err
		}
		fmt.Println(formatar(analise))
	case "grafico":
		destino := filepath.Join("assets", "grafico.svg")
		if len(args) > 1 {
			destino = args[1]
		}
		if pasta := filepath.Dir(destino); pasta != "." {
			if err := os.MkdirAll(pasta, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(destino, []byte(graficoSVG(demo())), 0o644); err != nil {
			return err
		}
		fmt.Printf("gráfico gerado em %s\n", destino)
	case "serve":
		porta := portaAgente
		for i, a := range args {
			if a == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
			}
		}
		return serve(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
	return nil
}
