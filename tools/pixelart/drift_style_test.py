"""Stiltest fuer Drift: isometrische Pixel-Art ohne Abhaengigkeiten (nur Standardbibliothek)."""
import random
import struct
import sys
import zlib

PAL = {
    "bg0": (11, 14, 26), "bg1": (20, 26, 46),
    "star": (200, 211, 245), "star_dim": (90, 100, 136),
    "hull_hi": (214, 222, 234), "hull_top": (184, 196, 214), "hull_l": (125, 138, 163), "hull_r": (74, 84, 107),
    "outline": (16, 19, 32),
    "win": (255, 211, 110), "win_glow": (255, 158, 61),
    "pan_dark": (31, 59, 115), "pan_l": (62, 111, 201), "pan_line": (143, 179, 255),
    "shield": (95, 227, 255), "shield_dim": (42, 143, 176),
    "rock": (138, 106, 82), "rock_dark": (77, 58, 46), "fire": (255, 106, 61), "fire2": (255, 211, 110),
    "red": (224, 72, 72), "green": (92, 220, 120),
    "planet1": (52, 40, 84), "planet2": (74, 56, 112), "planet_rim": (150, 120, 200),
}

W, H, SCALE = 192, 128, 4


class Layer:
    def __init__(self):
        self.px = {}

    def plot(self, x, y, c):
        if 0 <= x < W and 0 <= y < H:
            self.px[(x, y)] = c

    def block(self, x, y, c):
        for dx in (0, 1):
            for dy in (0, 1):
                self.plot(x + dx, y + dy, c)

    def outlined(self, c="outline"):
        out = dict(self.px)
        for (x, y) in self.px:
            for nx, ny in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                if (nx, ny) not in self.px and 0 <= nx < W and 0 <= ny < H:
                    out[(nx, ny)] = c
        self.px = out
        return self


OX, OY = 40, 34


def iso(x, y, z):
    return OX + 2 * (x - y), OY + (x + y) - z


def box(layer, X, Y, Z, w, d, h, top="hull_top", left="hull_l", right="hull_r", hi=True):
    for x in range(w):
        for z in range(h):
            layer.block(*iso(X + x, Y + d, Z + z), left)
    for y in range(d):
        for z in range(h):
            layer.block(*iso(X + w, Y + y, Z + z), right)
    for x in range(w):
        for y in range(d):
            layer.block(*iso(X + x, Y + y, Z + h), top)
    if hi:
        for x in range(w):
            sx, sy = iso(X + x, Y + d, Z + h)
            layer.plot(sx, sy, "hull_hi"); layer.plot(sx + 1, sy, "hull_hi")
        for y in range(d):
            sx, sy = iso(X + w, Y + y, Z + h)
            layer.plot(sx + 1, sy, "hull_hi")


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

    raw = b""
    for row in img:
        line = b"".join(bytes(c) * SCALE for c in row)
        raw += (b"\x00" + line) * SCALE

    def chunk(t, data):
        return struct.pack(">I", len(data)) + t + data + struct.pack(">I", zlib.crc32(t + data) & 0xFFFFFFFF)

    png = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", W * SCALE, H * SCALE, 8, 2, 0, 0, 0))
    png += chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b"")
    with open(path, "wb") as f:
        f.write(png)


if __name__ == "__main__":
    render(sys.argv[1])
