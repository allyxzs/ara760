#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (PIL): torneira com hidrômetro."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")

AZULEJO = (223, 234, 230)
REJUNTE = (179, 200, 192)
TINTA = (18, 59, 60)
MUTED = (65, 96, 94)
LATAO = (201, 162, 39)
LATAO_CLARO = (227, 197, 88)
COBRE = (184, 115, 51)
VERMELHO = (163, 59, 46)
AGUA = (29, 122, 158)
AGUA_CLARA = (87, 182, 217)
FERRUGEM = (176, 81, 47)
CREME = (247, 243, 227)


def fonte(tam, bold=False):
    nome = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        try:
            return ImageFont.truetype(base + nome, tam)
        except OSError:
            continue
    return ImageFont.load_default()


def parede(d, w, h):
    d.rectangle([0, 0, w, h], fill=AZULEJO)
    for x in range(0, w + 1, 76):
        d.line([x, 0, x, h], fill=REJUNTE, width=2)
    for y in range(0, h + 1, 76):
        d.line([0, y, w, y], fill=REJUNTE, width=2)


def torneira_hidrometro(d, cx, topo, escala=1.0, fracao=0.71, gota_y=0):
    s = escala
    def X(v): return cx + v * s
    def Y(v): return topo + v * s
    # cano de cobre
    d.rectangle([X(-12), Y(0), X(12), Y(70)], fill=COBRE)
    d.rectangle([X(-12), Y(0), X(-4), Y(70)], fill=(217, 154, 91))
    # volante do registro
    ang = math.radians(180 * fracao)
    r = 34 * s
    d.ellipse([X(-34), Y(62), X(34), Y(130)], outline=VERMELHO, width=max(3, int(9 * s)))
    for da in (0, math.pi / 2):
        a = ang + da
        d.line([X(-r / s * math.cos(a)), Y(96 - r / s * math.sin(a)),
                X(r / s * math.cos(a)), Y(96 + r / s * math.sin(a))],
               fill=VERMELHO, width=max(3, int(8 * s)))
    d.ellipse([X(-11), Y(85), X(11), Y(107)], fill=(124, 42, 32))
    # corpo da torneira
    d.rounded_rectangle([X(-18), Y(126), X(18), Y(160)], radius=int(6 * s), fill=LATAO)
    d.rectangle([X(-104), Y(140), X(0), Y(162)], fill=LATAO)
    d.rectangle([X(-104), Y(140), X(0), Y(148)], fill=LATAO_CLARO)
    d.rectangle([X(-104), Y(140), X(-74), Y(188)], fill=LATAO)
    d.rectangle([X(-100), Y(186), X(-62), Y(198)], fill=(138, 106, 47))
    # jato + gota
    largura = (4 + 16 * fracao) * s
    d.rectangle([X(-81) - largura / 2, Y(198), X(-81) + largura / 2, Y(256)], fill=AGUA_CLARA)
    gy = 206 + gota_y
    d.ellipse([X(-86), Y(gy), X(-76), Y(gy + 12)], fill=AGUA)
    d.ellipse([X(-115), Y(256), X(-47), Y(270)], fill=AGUA_CLARA)
    # hidrômetro
    d.ellipse([X(-86), Y(244), X(86), Y(416)], fill=TINTA)
    d.ellipse([X(-76), Y(254), X(76), Y(406)], fill=CREME)
    for i in range(12):
        a = i * math.pi / 6
        d.line([X(64 * math.sin(a)), Y(330 - 64 * math.cos(a)),
                X(72 * math.sin(a)), Y(330 - 72 * math.cos(a))], fill=MUTED, width=2)
    d.text((cx, Y(292)), "HIDRÔMETRO", font=fonte(int(13 * s), True), fill=MUTED, anchor="mm")
    a = math.radians(-120 + 240 * fracao)
    d.line([cx, Y(330), X(58 * math.sin(a)), Y(330 - 58 * math.cos(a))],
           fill=VERMELHO, width=max(3, int(5 * s)))
    d.ellipse([X(-9), Y(321), X(9), Y(339)], fill=TINTA)
    d.rounded_rectangle([X(-48), Y(352), X(48), Y(378)], radius=4, fill=TINTA)
    d.text((cx, Y(365)), f"{round(45 * fracao):05d}", font=fonte(int(19 * s), True),
           fill=(233, 196, 106), anchor="mm")
    # medidor de vazão
    d.rounded_rectangle([X(106), Y(210), X(132), Y(360)], radius=int(12 * s),
                        fill=(255, 255, 255), outline=(138, 163, 155), width=2)
    alt = max(6, 146 * fracao) * s
    d.rounded_rectangle([X(110), Y(356) - alt, X(128), Y(356)], radius=int(8 * s), fill=AGUA)
    d.text((X(119), Y(196)), "VAZÃO", font=fonte(int(12 * s), True), fill=MUTED, anchor="mm")
    d.text((X(119), Y(376)), f"{round(100 * fracao)}%", font=fonte(int(14 * s), True),
           fill=TINTA, anchor="mm")


ALGOS = [("Janela fixa", 40, 5), ("Janela deslizante", 30, 15),
         ("Token bucket", 32, 13), ("Leaky bucket", 34, 11)]


def barras(d, x, y, progresso=1.0):
    d.text((x, y), "Leitura do hidrômetro — demo (limite 10/10s, 45 req)", font=fonte(21, True), fill=TINTA)
    y += 44
    for nome, ok, nao in ALGOS:
        d.text((x, y + 4), nome, font=fonte(18), fill=TINTA)
        bx, bw = x + 215, 330
        d.rectangle([bx, y, bx + bw, y + 26], fill=(255, 255, 255), outline=(138, 163, 155))
        wa = bw * ok / 45 * progresso
        wr = bw * nao / 45 * progresso
        d.rectangle([bx, y, bx + wa, y + 26], fill=AGUA)
        d.rectangle([bx + wa, y, bx + wa + wr, y + 26], fill=FERRUGEM)
        d.text((bx + bw + 12, y + 4), f"{ok} ✓ / {nao} ✗", font=fonte(18, True), fill=TINTA)
        y += 52
    d.text((x, y + 6), "Efeito de fronteira: a janela fixa aceitou 10 a mais que a deslizante.",
           font=fonte(17), fill=VERMELHO)
    d.text((x, y + 36), "Azul = aceitas · ferrugem = recusadas (429)", font=fonte(16), fill=MUTED)


def print_png():
    img = Image.new("RGB", (1200, 760), AZULEJO)
    d = ImageDraw.Draw(img)
    parede(d, 1200, 760)
    d.text((36, 28), "ARA 760 — Rate Limit Lab", font=fonte(34, True), fill=TINTA)
    d.text((36, 72), "Limites testados antes do pico · torneira com hidrômetro",
           font=fonte(19), fill=MUTED)
    torneira_hidrometro(d, 235, 120, escala=1.25, fracao=0.71, gota_y=22)
    barras(d, 470, 190)
    img.save(os.path.join(ASSETS, "print.png"))


def demo_gif():
    frames = []
    for i in range(24):
        p = i / 23
        img = Image.new("RGB", (900, 540), AZULEJO)
        d = ImageDraw.Draw(img)
        parede(d, 900, 540)
        d.text((28, 20), "ARA 760 — abrindo a torneira…", font=fonte(26, True), fill=TINTA)
        torneira_hidrometro(d, 190, 78, escala=0.98, fracao=0.71 * p, gota_y=(i * 9) % 48)
        barras(d, 380, 130, progresso=p)
        frames.append(img)
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:] + [frames[-1]] * 6,
                   duration=110, loop=0)


if __name__ == "__main__":
    os.makedirs(ASSETS, exist_ok=True)
    print_png()
    demo_gif()
    print("assets gerados: print.png, demo.gif")
