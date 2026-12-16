#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (1100x640) com PIL.
Verde-azulado escuro: mapa em grade com pinos nas coordenadas reais
da demo e a rota tracejada andando entre os pontos."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 1100, 640
LUGARES = [
    ("Praça da figueira", "praça", -23.5505, -46.6333),
    ("Biblioteca comunitária", "cultura", -23.5489, -46.6310),
    ("Horta da esquina", "verde", -23.5521, -46.6360),
    ("Feira de sábado", "comércio", -23.5498, -46.6385),
    ("Ponto de coleta seletiva", "verde", -23.5533, -46.6302),
    ("Quadra poliesportiva", "esporte", -23.5468, -46.6355),
    ("Padaria do seu antonio", "comércio", -23.5512, -46.6295),
    ("Galpão da associação", "cultura", -23.5540, -46.6348),
    ("Mirante do córrego", "verde", -23.5455, -46.6288),
    ("Escola municipal", "educação", -23.5528, -46.6279),
]
CORES = {"verde": (45, 212, 191), "comércio": (52, 211, 153),
         "cultura": (56, 189, 248), "educação": (163, 230, 53),
         "esporte": (250, 204, 21), "praça": (244, 114, 182)}
ROTA = ["Praça da figueira", "Horta da esquina", "Feira de sábado",
        "Quadra poliesportiva", "Biblioteca comunitária"]


def fonte(t, b=False):
    nome = "DejaVuSans-Bold.ttf" if b else "DejaVuSans.ttf"
    for pasta in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        if os.path.exists(pasta + nome):
            return ImageFont.truetype(pasta + nome, t)
    return ImageFont.load_default()


def cena(quadro):
    img = Image.new("RGB", (L, A), (4, 33, 29))
    dr = ImageDraw.Draw(img, "RGBA")
    dr.ellipse([-260, -300, 560, 240], fill=(6, 95, 70, 120))
    dr.ellipse([800, -260, 1320, 220], fill=(15, 118, 110, 100))
    dr.ellipse([36, 28, 96, 88], fill=(45, 212, 191))
    dr.text((50, 45), "251", font=fonte(23, True), fill=(4, 33, 29))
    dr.text((112, 32), "ARA 251 · Mapas Colaborativos",
            font=fonte(30, True), fill=(236, 253, 245))
    dr.text((114, 70), "lugares e rotas da comunidade — 127.0.0.1:2510",
            font=fonte(16), fill=(143, 216, 200))
    for i, rotulo in enumerate(["Caminhada do sábado · 1,66 km",
                                "Rota verde · 1,64 km"]):
        x = 640 + i * 222
        ativa = i == 0
        dr.rounded_rectangle([x, 36, x + 212, 76], 20,
                             fill=(45, 212, 191) if ativa else (8, 47, 41),
                             outline=(94, 234, 212), width=1)
        dr.text((x + 14, 48), rotulo, font=fonte(13, True),
                fill=(4, 33, 29) if ativa else (236, 253, 245))
    # mapa em grade
    dr.rounded_rectangle([36, 108, 740, 606], 24, fill=(6, 40, 35),
                         outline=(45, 212, 191), width=2)
    for i in range(9):
        x = 76 + i * 78
        dr.line([x, 138, x, 576], fill=(94, 234, 212, 36), width=1)
        y = 138 + i * 55
        if y <= 576:
            dr.line([76, y, 700, y], fill=(94, 234, 212, 36), width=1)
    lats = [l[2] for l in LUGARES]
    lons = [l[3] for l in LUGARES]

    def xy(lat, lon):
        return (76 + (lon - min(lons)) / (max(lons) - min(lons)) * 624,
                576 - (lat - min(lats)) / (max(lats) - min(lats)) * 438)

    por_nome = {l[0]: l for l in LUGARES}
    pontos = [xy(por_nome[n][2], por_nome[n][3]) for n in ROTA]
    # rota tracejada revelada aos poucos conforme o quadro
    revelado = 1 + (quadro % 12) / 3.0
    for i in range(len(pontos) - 1):
        if i + 1 > revelado:
            break
        x1, y1 = pontos[i]
        x2, y2 = pontos[i + 1]
        passos = 14
        for s in range(passos):
            if s % 2 == 0:
                xa = x1 + (x2 - x1) * s / passos
                ya = y1 + (y2 - y1) * s / passos
                xb = x1 + (x2 - x1) * (s + 1) / passos
                yb = y1 + (y2 - y1) * (s + 1) / passos
                dr.line([xa, ya, xb, yb], fill=(250, 204, 21), width=4)
    for nome, categoria, lat, lon in LUGARES:
        x, y = xy(lat, lon)
        cor = CORES[categoria]
        pulso = 15 + int(3 * math.sin(quadro / 2.0))
        dr.ellipse([x - pulso, y - pulso, x + pulso, y + pulso],
                   fill=cor + (45,))
        dr.polygon([(x - 10, y - 6), (x + 10, y - 6), (x, y + 15)], fill=cor)
        dr.ellipse([x - 10, y - 22, x + 10, y - 2], fill=cor)
        dr.ellipse([x - 4, y - 16, x + 4, y - 8], fill=(4, 33, 29))
        dr.text((x + 14, y - 8), nome, font=fonte(13),
                fill=(236, 253, 245))
    # painel lateral
    dr.rounded_rectangle([764, 108, 1064, 606], 24, fill=(255, 255, 255, 14),
                         outline=(94, 234, 212, 90), width=1)
    dr.text((790, 130), "ÍNDICE DE COBERTURA", font=fonte(14, True),
            fill=(94, 234, 212))
    dr.text((786, 152), "80", font=fonte(84, True), fill=(236, 253, 245))
    dr.text((906, 206), "/100", font=fonte(26, True), fill=(143, 216, 200))
    linhas = [("10", "lugares mapeados"), ("9/16", "células da grade"),
              ("186", "contribuições"), ("6", "categorias")]
    y = 268
    for valor, rotulo in linhas:
        dr.text((790, y), valor, font=fonte(30, True), fill=(45, 212, 191))
        dr.text((880, y + 8), rotulo, font=fonte(15), fill=(214, 245, 235))
        y += 52
    dr.text((790, y + 8), "★ 4.9 Biblioteca comunitária", font=fonte(15, True),
            fill=(250, 204, 21))
    dr.text((790, y + 38), "★ 4.9 Padaria do seu antonio", font=fonte(15, True),
            fill=(250, 204, 21))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(11).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=200, loop=0)
    print("print.png e demo.gif gerados (1100x640, 12 quadros)")


if __name__ == "__main__":
    main()
