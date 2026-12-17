"""Bausteine für Drifts Pixel-Art: Isometrie, Ebenen, Boxen, Umriss, PNG.

Nur Standardbibliothek. Koordinaten:
- Welt: x nach rechts unten, y nach links unten, z nach oben.
- Bild: iso(x, y, z) -> (OX + 2*(x - y), OY + (x + y) - z), Isometrie 2:1.
Ebenen sind unbegrenzt (dünn besetzt); erst beim Ausgeben wird zugeschnitten.
"""
import struct
import zlib

from palette import PAL


def iso(x, y, z, ox=0, oy=0):
    return ox + 2 * (x - y), oy + (x + y) - z


class Layer:
    """Eine Ebene pro Objekt. Pixel sind Palettennamen."""

    def __init__(self, ox=0, oy=0, clip=None):
        self.px = {}
        self.ox, self.oy = ox, oy
        self.clip = clip  # (w, h) oder None

    def iso(self, x, y, z):
        return iso(x, y, z, self.ox, self.oy)

    def plot(self, x, y, c):
        if self.clip and not (0 <= x < self.clip[0] and 0 <= y < self.clip[1]):
            return
        self.px[(x, y)] = c

    def block(self, x, y, c):
        """2×2-Block: Flächen damit füllen, sonst entstehen Schachbrettlücken."""
        for dx in (0, 1):
            for dy in (0, 1):
                self.plot(x + dx, y + dy, c)

    def wplot(self, x, y, z, c, wide=True):
        """Einen Weltpunkt setzen, 2 Pixel breit wie eine 2:1-Linie."""
        sx, sy = self.iso(x, y, z)
        self.plot(sx, sy, c)
        if wide:
            self.plot(sx + 1, sy, c)

    def wblock(self, x, y, z, c):
        self.block(*self.iso(x, y, z), c)

    def outlined(self, c="outline"):
        """Jeder leere Nachbar eines gefüllten Pixels wird Umriss."""
        out = dict(self.px)
        for (x, y) in self.px:
            for n in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                if n not in self.px:
                    if self.clip and not (0 <= n[0] < self.clip[0] and 0 <= n[1] < self.clip[1]):
                        continue
                    out[n] = c
        self.px = out
        return self

    def merge(self, other):
        """other liegt vorne."""
        self.px.update(other.px)
        return self

    def bounds(self):
        xs = [p[0] for p in self.px]
        ys = [p[1] for p in self.px]
        return min(xs), min(ys), max(xs) + 1, max(ys) + 1


def box(layer, X, Y, Z, w, d, h, top="hull_top", left="hull_l", right="hull_r", hi=True):
    """Quader von (X, Y, Z) mit Breite w (x), Tiefe d (y), Höhe h (z).

    Sichtbar sind Deckel, linke Seite (y = Y + d) und rechte Seite (x = X + w).
    Mit hi bekommen die beiden vorderen Deckelkanten eine durchgehende Glanzkante.
    """
    for x in range(w):
        for z in range(h):
            layer.wblock(X + x, Y + d, Z + z, left)
    for y in range(d):
        for z in range(h):
            layer.wblock(X + w, Y + y, Z + z, right)
    for z in range(h):  # vordere Ecke, sonst bleibt dort eine Lücke
        sx, sy = layer.iso(X + w, Y + d, Z + z)
        layer.plot(sx, sy, left)
        layer.plot(sx + 1, sy, right)
        layer.plot(sx + 1, sy + 1, right)
    for x in range(w):
        for y in range(d):
            layer.wblock(X + x, Y + y, Z + h, top)
    if hi:
        edge_hi(layer, X, Y, Z, w, d, h)


def edge_hi(layer, X, Y, Z, w, d, h, c="hull_hi"):
    """Glanzkante: vordere linke und rechte Deckelkante als lückenlose 2:1-Linien."""
    for x in range(w + 1):
        layer.wplot(X + x, Y + d, Z + h, c)
    for y in range(d + 1):
        layer.wplot(X + w, Y + y, Z + h, c)


def compose(layers, bg=None):
    """Ebenen von hinten nach vorne zu einem Bild {(x, y): (r, g, b)} zusammensetzen."""
    img = dict(bg or {})
    for layer in layers:
        for p, c in layer.px.items():
            img[p] = PAL[c]
    return img


def png_bytes(w, h, pixels, scale=1, alpha=True):
    """pixels: {(x, y): (r, g, b)}; fehlende Pixel sind durchsichtig (oder schwarz ohne alpha)."""
    rows = []
    for y in range(h):
        line = bytearray()
        for x in range(w):
            c = pixels.get((x, y))
            if alpha:
                px = bytes((*c, 255)) if c else b"\x00\x00\x00\x00"
            else:
                px = bytes(c) if c else b"\x00\x00\x00"
            line += px * scale
        rows.append(b"\x00" + bytes(line))
    raw = b"".join(r for r in rows for _ in range(scale))

    def chunk(t, data):
        return struct.pack(">I", len(data)) + t + data + struct.pack(">I", zlib.crc32(t + data) & 0xFFFFFFFF)

    color_type = 6 if alpha else 2
    head = struct.pack(">IIBBBBB", w * scale, h * scale, 8, color_type, 0, 0, 0)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", head) + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b"")


def write_png(path, w, h, pixels, scale=1, alpha=True):
    with open(path, "wb") as f:
        f.write(png_bytes(w, h, pixels, scale, alpha))
