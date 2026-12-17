"""Stiltest fuer Drift: isometrische Pixel-Art ohne Abhaengigkeiten (nur Standardbibliothek)."""
import random
import sys

from palette import PAL
from pxl import Layer as BaseLayer, box, write_png

W, H, SCALE = 192, 128, 4


OX, OY = 40, 34


class Layer(BaseLayer):
    def __init__(self):
        super().__init__(OX, OY, clip=(W, H))


def iso(x, y, z):
    return OX + 2 * (x - y), OY + (x + y) - z


def window_row(layer, X, Y, Z, n, step):
    for i in range(n):
        x = X + i * step
        for dx in range(2):
            sx, sy = iso(x + dx, Y, Z)
            layer.plot(sx, sy, "win"); layer.plot(sx + 1, sy, "win")
            layer.plot(sx, sy + 1, "win_glow"); layer.plot(sx + 1, sy + 1, "win_glow")


def station(layer):
    # Habitat
    box(layer, 0, 0, 0, 22, 14, 14)
    for x in range(5, 22, 6):
        for y in range(14):
            layer.plot(*iso(x, y, 14), "hull_l")
    window_row(layer, 2, 14, 8, 6, 3)
    # Korridor
    box(layer, 22, 5, 4, 10, 4, 5)
    for x in range(24, 32, 3):
        sx, sy = iso(x, 9, 6)
        layer.plot(sx, sy, "win")
    # Dock
    box(layer, 32, 3, 0, 10, 9, 10)
    for y in range(4, 7):
        for z in range(0, 6):
            sx, sy = iso(42, 3 + y, z)
            layer.plot(sx, sy, "outline"); layer.plot(sx + 1, sy, "outline")
    for z in range(0, 7):
        sx, sy = iso(42, 6, z)
        layer.plot(sx, sy, "win_glow")
    # Antenne
    for z in range(14, 21):
        layer.plot(*iso(17, 3, z), "hull_l")
    sx, sy = iso(17, 3, 21)
    layer.plot(sx, sy, "red"); layer.plot(sx + 1, sy, "red")


def solar(layer):
    box(layer, 42, 7, 5, 14, 1, 1, top="hull_l", left="hull_r", right="hull_r", hi=False)
    for x in range(16):
        for y in range(8):
            c = "pan_line" if (x % 4 == 0 or y % 3 == 0) else "pan_l"
            layer.block(*iso(44 + x, 2 + y, 8), c)
    for x in range(16):
        layer.block(*iso(44 + x, 10, 7), "pan_dark")
    sx, sy = iso(56, 8, 6)
    layer.plot(sx, sy + 1, "green")


def shield(layer, cx, cy, rx, ry, hit):
    import math
    for y in range(cy - ry - 1, cy + ry + 2):
        for x in range(cx - rx - 1, cx + rx + 2):
            e = ((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2
            if e <= 1.0:
                if e > 0.88:
                    upper_left = (x - cx) < 0 and (y - cy) < 0
                    layer.plot(x, y, "shield" if upper_left or e > 0.95 else "shield_dim")
                elif e > 0.62 and (x + 2 * y) % 8 == 0:
                    layer.plot(x, y, "shield_dim")
    hx, hy = hit
    for a in range(0, 360, 30):
        for r in (3, 4):
            layer.plot(hx + round(r * 1.6 * math.cos(math.radians(a))), hy + round(r * 0.8 * math.sin(math.radians(a))), "shield")
    for a in range(0, 360, 45):
        layer.plot(hx + round(7 * math.cos(math.radians(a))), hy + round(3.5 * math.sin(math.radians(a))), "shield_dim")
    for dx in range(-1, 2):
        for dy in range(-1, 1):
            layer.plot(hx + dx, hy + dy, "fire2")


def meteor(layer, x, y):
    blob = ["  ##  ", " #### ", "######", " ####d", "  dd  "]
    for j, row in enumerate(blob):
        for i, ch in enumerate(row):
            if ch == "#":
                layer.plot(x + i, y + j, "rock")
            elif ch == "d":
                layer.plot(x + i, y + j, "rock_dark")
    for k in range(1, 18):
        c = "fire2" if k < 4 else ("fire" if k < 10 else "red")
        if k < 10 or k % 2 == 0:
            layer.plot(x + 5 + k * 2, y - k, c)
            if k < 7:
                layer.plot(x + 4 + k * 2, y - k, c)


def render(path):
    rnd = random.Random(7)
    img = [[PAL["bg0"]] * W for _ in range(H)]
    # Planet unten rechts
    pcx, pcy, pr = W + 30, H + 150, 190
    for y in range(H):
        for x in range(W):
            dd = ((x - pcx) ** 2 + (y - pcy) ** 2) ** 0.5
            if dd < pr:
                band = int((y + x // 3) / 5) % 3
                c = ("planet1", "planet2", "planet1")[band]
                if dd > pr - 2:
                    c = "planet_rim"
                elif dd > pr - 5 and (x + y) % 2 == 0:
                    c = "planet2"
                img[y][x] = PAL[c]
    for _ in range(90):
        x, y = rnd.randrange(W), rnd.randrange(H)
        if img[y][x] == PAL["bg0"]:
            img[y][x] = PAL["star" if rnd.random() < 0.3 else "star_dim"]

    st = Layer(); station(st); st.outlined()
    so = Layer(); solar(so); so.outlined()
    sh = Layer(); shield(sh, 49, 47, 44, 31, hit=(84, 29))
    me = Layer(); meteor(me, 87, 18); me.outlined()
    for layer in (st, so, sh, me):
        for (x, y), c in layer.px.items():
            img[y][x] = PAL[c]

    write_png(path, W, H, {(x, y): img[y][x] for y in range(H) for x in range(W)}, scale=SCALE, alpha=False)

if __name__ == "__main__":
    render(sys.argv[1])
