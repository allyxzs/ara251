# ARA 251 — Mapas Colaborativos

![Demonstração do ARA 251](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: pinos sobre grade verde-azulada com rota tracejada">

**Lugares e rotas mapeados pela comunidade — o mapa do bairro feito
por quem mora nele, analisado na sua máquina.**

O ARA 251 recebe um JSON com os lugares mapeados pela comunidade
(nome, categoria, coordenadas, avaliação e contribuições) e as rotas
que ligam esses lugares, e devolve o retrato do mapa: lugares por
categoria, **distâncias reais trecho a trecho** (haversine), os mais
bem avaliados, a cobertura da grade 4×4 sobre a região e um índice
de cobertura de 0 a 100 com recomendações. É Go só com biblioteca
padrão, sem dependências.

> **Ressalva honesta:** as distâncias são em linha reta entre os
> pontos (haversine), não o caminho pelas ruas. Use como estimativa
> de planejamento da caminhada, não como navegação passo a passo.

## O que ele faz

- **Categorias** — quantos lugares de cada tipo a comunidade mapeou.
- **Rotas da comunidade** — total em km e cada trecho entre pontos,
  calculados das coordenadas.
- **Mais bem avaliados** — top 5 por avaliação (desempate por
  contribuições).
- **Cobertura da grade** — quantas das 16 células da região têm ao
  menos um lugar; mapa concentrado gera recomendação.
- **Índice de cobertura** — combina grade ocupada, variedade de
  categorias, quantidade de lugares e existência de rotas.
- **Segredos mascarados** — `token=••••`, `Bearer ••••`, e-mails e
  números longos nas notas nunca aparecem por inteiro.

## Formato de entrada (JSON)

```json
{
  "mapa": "Mapa do bairro das figueiras",
  "lugares": [
    {"nome": "Praça da figueira", "categoria": "praça",
     "lat": -23.5505, "lon": -46.6333, "avaliacao": 4.8, "contribuicoes": 32}
  ],
  "rotas": [
    {"nome": "Caminhada do sábado",
     "pontos": ["Praça da figueira", "Horta da esquina"]}
  ]
}
```

Veja o arquivo completo em `exemplo/mapa-exemplo.json`.

## Demonstração (valores conferidos)

```console
$ ./bin/ara251 demo
ARA 251 · Mapas Colaborativos — Mapa do bairro das figueiras
10 lugares · 6 categorias · 186 contribuições · índice de cobertura 80/100

Categorias:
  verde — 3 lugares
  comércio — 2 lugares
  cultura — 2 lugares
  educação — 1 lugar
  esporte — 1 lugar
  praça — 1 lugar

Mais bem avaliados:
  4.9 · Biblioteca comunitária (cultura, 27 contribuições)
  4.9 · Padaria do seu antonio (comércio, 24 contribuições)
  4.8 · Praça da figueira (praça, 32 contribuições)
  4.7 · Horta da esquina (verde, 21 contribuições)
  4.6 · Mirante do córrego (verde, 13 contribuições)

Rotas da comunidade:
  Caminhada do sábado — 1.66 km (Praça da figueira → Horta da esquina → Feira de sábado → Quadra poliesportiva → Biblioteca comunitária)
    Praça da figueira → Horta da esquina: 0.33 km
    Horta da esquina → Feira de sábado: 0.36 km
    Feira de sábado → Quadra poliesportiva: 0.45 km
    Quadra poliesportiva → Biblioteca comunitária: 0.51 km
  Rota verde — 1.64 km (Mirante do córrego → Praça da figueira → Ponto de coleta seletiva → Galpão da associação)
    Mirante do córrego → Praça da figueira: 0.72 km
    Praça da figueira → Ponto de coleta seletiva: 0.44 km
    Ponto de coleta seletiva → Galpão da associação: 0.48 km

Grade do mapa: 9 de 16 células ocupadas · centro -23.55049, -46.63255

Recomendações:
  - Mapa bem coberto: categorias variadas, grade ocupada e rotas desenhadas.
```

A demo embutida (simulação local, data de referência 2026-12-16) é o
"Mapa do bairro das figueiras": **10 lugares** em 6 categorias, **186
contribuições**, grade **9/16** ocupada, rotas de **1,66 km** e
**1,64 km** e **índice de cobertura 80/100**.

![Interface: verde-azulado escuro, mapa em grade com pinos e rota tracejada](assets/print.png)

![Gráfico de lugares por categoria](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara251 demo                              # ensaio offline
./bin/ara251 analisar exemplo/mapa-exemplo.json
./bin/ara251 grafico                           # regenera assets/grafico.svg
./bin/ara251 serve                             # http://127.0.0.1:2510
./bin/ara251 --version
```

## Interface web

Verde-azulado escuro, vidro fosco: o **mapa em grade** é o herói, com
pinos coloridos por categoria desenhados das coordenadas reais e a
rota em tracejado amarelo; as **pílulas de rota** no topo trocam o
caminho exibido. Ao lado, os mais bem avaliados e as categorias;
embaixo, números grandes de cobertura.

## API JSON (local)

| Rota | O que devolve |
| --- | --- |
| `GET /api/health` | `{"ok": true, "agente": "ara251", "porta": 2510}` |
| `GET /api/demo` | análise completa do mapa fictício |
| `POST /api/analisar` | análise do JSON enviado no corpo |

## Testes

```bash
make check   # go vet + go test + gráfico byte a byte + demo + exemplo
```

## Privacidade

Servidor só em `127.0.0.1:2510`, sem rede externa, sem CDN, sem
telemetria. Coordenadas e notas não saem da sua máquina; segredos na
entrada são mascarados antes de qualquer saída.

## Licença

MIT © 2026 allyxzs — veja `LICENSE`.
