"""Erzeugt die Pixel-Schrift von Drift als BMFont (Text-Format) nach game/assets/font/.

Aufruf aus dem Repo-Root: python3 tools/pixelart/make_font.py [Zielordner] [--preview datei.png]

Die Schrift ist gezeichnet wie die übrige Pixel-Art: Jede Glyphe steht unten als kleines Raster
(# = Pixel, . = leer). Godot importiert die .fnt-Datei als Bitmap-Schrift. Benutzt wird sie in
ganzen Vielfachen der Grundgröße (SIZE), dann bleibt jeder Schriftpixel ein sauberes Quadrat.

Maße einer Zeile (Pixel, von oben):
- Zeile 0–1: Punkte über Großbuchstaben (Ä, Ö, Ü)
- Zeile 2–8: Großbuchstaben und Ziffern (7 hoch), Oberlängen
- Zeile 4–8: Kleinbuchstaben (x-Höhe 5)
- Grundlinie unter Zeile 8, Unterlängen bis Zeile 10
Die Glyphen sind weiß; die Farbe kommt in Godot aus dem Thema. Das ist die einzige Ausnahme von
der festen Palette, denn eine Schrift ist eine Maske, keine Farbe.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from pxl import write_png  # noqa: E402

NAME = "drift_pixel"
SIZE = 11  # Zellenhöhe = Grundgröße in Godot (font_size 22 = doppelt, 33 = dreifach)
LINE_HEIGHT = 12
BASE = 9  # Grundlinie (Abstand von oben)
SPACING = 1  # leere Spalte nach jeder Glyphe
SPACE_ADVANCE = 4
WHITE = (255, 255, 255)

# Zeichen -> (oberste Zeile, Raster). Zeilen durch / getrennt, alle gleich breit.
GLYPHS = {
    # Großbuchstaben, Zeile 2–8
    "A": (2, ".###./#...#/#...#/#####/#...#/#...#/#...#"),
    "B": (2, "####./#...#/#...#/####./#...#/#...#/####."),
    "C": (2, ".###./#...#/#..../#..../#..../#...#/.###."),
    "D": (2, "####./#...#/#...#/#...#/#...#/#...#/####."),
    "E": (2, "#####/#..../#..../####./#..../#..../#####"),
    "F": (2, "#####/#..../#..../####./#..../#..../#...."),
    "G": (2, ".###./#...#/#..../#.###/#...#/#...#/.####"),
    "H": (2, "#...#/#...#/#...#/#####/#...#/#...#/#...#"),
    "I": (2, "###/.#./.#./.#./.#./.#./###"),
    "J": (2, "...#/...#/...#/...#/#..#/#..#/.##."),
    "K": (2, "#...#/#..#./#.#../##.../#.#../#..#./#...#"),
    "L": (2, "#.../#.../#.../#.../#.../#.../####"),
    "M": (2, "#...#/##.##/#.#.#/#.#.#/#...#/#...#/#...#"),
    "N": (2, "#...#/##..#/#.#.#/#..##/#...#/#...#/#...#"),
    "O": (2, ".###./#...#/#...#/#...#/#...#/#...#/.###."),
    "P": (2, "####./#...#/#...#/####./#..../#..../#...."),
    "Q": (2, ".###./#...#/#...#/#...#/#.#.#/#..#./.##.#"),
    "R": (2, "####./#...#/#...#/####./#.#../#..#./#...#"),
    "S": (2, ".####/#..../#..../.###./....#/....#/####."),
    "T": (2, "#####/..#../..#../..#../..#../..#../..#.."),
    "U": (2, "#...#/#...#/#...#/#...#/#...#/#...#/.###."),
    "V": (2, "#...#/#...#/#...#/#...#/#...#/.#.#./..#.."),
    "W": (2, "#...#/#...#/#...#/#.#.#/#.#.#/##.##/#...#"),
    "X": (2, "#...#/#...#/.#.#./..#../.#.#./#...#/#...#"),
    "Y": (2, "#...#/#...#/.#.#./..#../..#../..#../..#.."),
    "Z": (2, "#####/....#/...#./..#../.#.../#..../#####"),
    # Kleinbuchstaben, x-Höhe Zeile 4–8
    "a": (4, ".###./....#/.####/#...#/.####"),
    "b": (2, "#..../#..../####./#...#/#...#/#...#/####."),
    "c": (4, ".###/#.../#.../#.../.###"),
    "d": (2, "....#/....#/.####/#...#/#...#/#...#/.####"),
    "e": (4, ".###./#...#/#####/#..../.###."),
    "f": (2, "..##/.#../####/.#../.#../.#../.#.."),
    "g": (4, ".####/#...#/#...#/#...#/.####/....#/.###."),
    "h": (2, "#..../#..../####./#...#/#...#/#...#/#...#"),
    "i": (2, "#/./#/#/#/#/#"),
    "j": (2, "..#/.../..#/..#/..#/..#/..#/..#/##."),
    "k": (2, "#.../#.../#..#/#.#./##../#.#./#..#"),
    "l": (2, "#./#./#./#./#./#./.#"),
    "m": (4, "##.#./#.#.#/#.#.#/#.#.#/#.#.#"),
    "n": (4, "####./#...#/#...#/#...#/#...#"),
    "o": (4, ".###./#...#/#...#/#...#/.###."),
    "p": (4, "####./#...#/#...#/#...#/####./#..../#...."),
    "q": (4, ".####/#...#/#...#/#...#/.####/....#/....#"),
    "r": (4, "#.##/##../#.../#.../#..."),
    "s": (4, ".###/#.../.##./...#/###."),
    "t": (3, ".#./###/.#./.#./.#./..#"),
    "u": (4, "#...#/#...#/#...#/#...#/.####"),
    "v": (4, "#...#/#...#/#...#/.#.#./..#.."),
    "w": (4, "#...#/#...#/#.#.#/#.#.#/.#.#."),
    "x": (4, "#...#/.#.#./..#../.#.#./#...#"),
    "y": (4, "#...#/#...#/#...#/#...#/.####/....#/.###."),
    "z": (4, "#####/...#./..#../.#.../#####"),
    "ß": (2, ".##../#..#./#.#../#..#./#...#/#...#/#.##."),
    # Ziffern
    "0": (2, ".###./#...#/#..##/#.#.#/##..#/#...#/.###."),
    "1": (2, ".#./##./.#./.#./.#./.#./###"),
    "2": (2, ".###./#...#/....#/...#./..#../.#.../#####"),
    "3": (2, "####./....#/....#/.###./....#/....#/####."),
    "4": (2, "...#./..##./.#.#./#..#./#####/...#./...#."),
    "5": (2, "#####/#..../####./....#/....#/#...#/.###."),
    "6": (2, ".###./#..../#..../####./#...#/#...#/.###."),
    "7": (2, "#####/....#/...#./..#../..#../..#../..#.."),
    "8": (2, ".###./#...#/#...#/.###./#...#/#...#/.###."),
    "9": (2, ".###./#...#/#...#/.####/....#/....#/.###."),
    # Satzzeichen
    ".": (8, "#"),
    ",": (8, "#/#"),
    ":": (5, "#/././#"),
    ";": (5, "#/././#/#"),
    "!": (2, "#/#/#/#/#/./#"),
    "?": (2, ".###./#...#/....#/...#./..#../...../..#.."),
    "'": (2, "#/#"),
    '"': (2, "#.#/#.#"),
    "-": (6, "###"),
    "–": (6, "#####"),
    "—": (6, "#######"),
    "_": (9, "#####"),
    "(": (2, ".#/#./#./#./#./#./.#"),
    ")": (2, "#./.#/.#/.#/.#/.#/#."),
    "[": (2, "##/#./#./#./#./#./##"),
    "]": (2, "##/.#/.#/.#/.#/.#/##"),
    "{": (2, ".##/.#./.#./#../.#./.#./.##"),
    "}": (2, "##./.#./.#./..#/.#./.#./##."),
    "/": (2, "....#/...#./...#./..#../.#.../.#.../#...."),
    "\\": (2, "#..../.#.../.#.../..#../...#./...#./....#"),
    "|": (2, "#/#/#/#/#/#/#/#"),
    "+": (4, "..#../..#../#####/..#../..#.."),
    "=": (5, "#####/...../#####"),
    "<": (4, "..#/.#./#../.#./..#"),
    ">": (4, "#../.#./..#/.#./#.."),
    "*": (3, "#.#/.#./#.#"),
    "%": (2, "##..#/##..#/...#./..#../.#.../#..##/#..##"),
    "&": (2, ".##../#..#./#.#../.#.../#.#.#/#..#./.##.#"),
    "#": (3, ".#.#./#####/.#.#./#####/.#.#."),
    "@": (2, ".###./#...#/#.###/#.#.#/#.###/#..../.###."),
    "$": (2, "..#../.####/#.#../.###./..#.#/####./..#.."),
    "~": (5, ".#..#/#.##."),
    "^": (2, ".#./#.#"),
    "`": (2, "#./.#"),
    "·": (6, "#"),
    "…": (8, "#.#.#"),
    "„": (8, "#.#/#.#"),
    "“": (2, "#.#/#.#"),
    "”": (2, "#.#/#.#"),
    "‚": (8, "#/#"),
    "‘": (2, "#/#"),
    "’": (2, "#/#"),
    "›": (4, "#../.#./..#/.#./#.."),
    "‹": (4, "..#/.#./#../.#./..#"),
    "»": (4, "#..#../.#..#./..#..#/.#..#./#..#.."),
    "«": (4, "..#..#/.#..#./#..#../.#..#./..#..#"),
    "→": (4, "..#../...#./#####/...#./..#.."),
    "←": (4, "..#../.#.../#####/.#.../..#.."),
    "↑": (2, "..#../.###./#.#.#/..#../..#../..#../..#.."),
    "↓": (2, "..#../..#../..#../..#../#.#.#/.###./..#.."),
    "×": (5, "#.#/.#./#.#"),
    "°": (2, ".#./#.#/.#."),
    "▸": (4, "#../##./###/##./#.."),
    "✓": (4, "....#/...#./#.#../.#..."),
    "⌘": (2, ".#...#./#.#.#.#/.#####./..#.#../.#####./#.#.#.#/.#...#."),
    "⇧": (2, "..#../.#.#./#...#/##.##/.#.#./.#.#./.###."),
}

# Umlaute: Grundbuchstabe plus zwei Punkte darüber.
UMLAUTS = {"Ä": "A", "Ö": "O", "Ü": "U", "ä": "a", "ö": "o", "ü": "u"}


def parse(top, raster):
    rows = raster.split("/")
    width = max(len(r) for r in rows)
    if any(len(r) != width for r in rows):
        raise ValueError("ungleich breite Zeilen: %r" % raster)
    return top, [r.ljust(width, ".") for r in rows]


def umlaut(base):
    top, rows = parse(*GLYPHS[base])
    width = len(rows[0])
    dots = "".join("#" if x in (1, width - 2) else "." for x in range(width))
    gap = "." * width
    # Großbuchstaben: Punkte in Zeile 0, Kleinbuchstaben in Zeile 2, je mit einer Leerzeile.
    return top - 2, [dots, gap] + rows


def glyphs():
    out = {}
    for ch, spec in GLYPHS.items():
        out[ch] = parse(*spec)
    for ch, base in UMLAUTS.items():
        out[ch] = umlaut(base)
    for ch, (top, rows) in out.items():
        if top < 0 or top + len(rows) > SIZE:
            raise ValueError("Glyphe %r ragt aus der Zelle" % ch)
    return out


def build(out_dir, name, preview=None):
    table = glyphs()
    chars = sorted(table, key=ord)
    # Atlas: Glyphen in Zeilen, je ein Pixel Abstand.
    atlas_w = 256
    pixels = {}
    placed = []
    x, y = 1, 1
    for ch in chars:
        top, rows = table[ch]
        w, h = len(rows[0]), len(rows)
        if x + w + 1 > atlas_w:
            x, y = 1, y + SIZE + 1
        for ry, row in enumerate(rows):
            for rx, c in enumerate(row):
                if c == "#":
                    pixels[(x + rx, y + ry)] = WHITE
        placed.append((ch, x, y, w, h, top))
        x += w + 1
    atlas_h = y + SIZE + 1
    atlas_h = 1 << (atlas_h - 1).bit_length()

    os.makedirs(out_dir, exist_ok=True)
    write_png(os.path.join(out_dir, name + ".png"), atlas_w, atlas_h, pixels)
    lines = [
        'info face="Drift Pixel" size=%d bold=0 italic=0 charset="" unicode=1 stretchH=100 '
        "smooth=0 aa=0 padding=0,0,0,0 spacing=1,1 outline=0" % SIZE,
        "common lineHeight=%d base=%d scaleW=%d scaleH=%d pages=1 packed=0" % (LINE_HEIGHT, BASE, atlas_w, atlas_h),
        'page id=0 file="%s.png"' % name,
        "chars count=%d" % (len(placed) + 1),
        "char id=32 x=0 y=0 width=0 height=0 xoffset=0 yoffset=0 xadvance=%d page=0 chnl=15"
        % SPACE_ADVANCE,
    ]
    for ch, gx, gy, w, h, top in placed:
        lines.append(
            "char id=%d x=%d y=%d width=%d height=%d xoffset=0 yoffset=%d xadvance=%d page=0 chnl=15"
            % (ord(ch), gx, gy, w, h, top, w + SPACING)
        )
    lines.append("kernings count=0")
    with open(os.path.join(out_dir, name + ".fnt"), "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n")
    if preview:
        write_preview(preview, table)
    return len(placed) + 1


SAMPLE = [
    "DRIFT · Station Drift-7",
    "Kapitel 1 · Der erste Schild  4/13",
    "Halte das Habitat dicht: E gedrückt halten.",
    "MIRA: „Größere Brocken diesmal.“ Schau zu…",
    "Energie 50 / 40  ·  T+ 01:22  ×30  → ⌘T ⇧",
    "ÄÖÜ äöü ß 0123456789 (tofu apply) {x=1} [a] 100%",
    "abcdefghijklmnopqrstuvwxyz ABCDEFGHIJKLMNOPQRSTUVWXYZ",
]


def write_preview(path, table, scale=3):
    """Ein paar Beispielzeilen, hell auf Stationsdunkel, zum Ansehen."""
    bg, fg = (11, 14, 26), (214, 222, 234)
    width = 0
    for line in SAMPLE:
        width = max(width, sum(_advance(table, c) for c in line))
    w, h = width + 8, LINE_HEIGHT * len(SAMPLE) + 8
    px = {(x, y): bg for x in range(w) for y in range(h)}
    for i, line in enumerate(SAMPLE):
        x, y = 4, 4 + i * LINE_HEIGHT
        for c in line:
            if c in table:
                top, rows = table[c]
                for ry, row in enumerate(rows):
                    for rx, v in enumerate(row):
                        if v == "#":
                            px[(x + rx, y + top + ry)] = fg
            x += _advance(table, c)
    write_png(path, w, h, px, scale=scale, alpha=False)


def _advance(table, c):
    if c == " " or c not in table:
        return SPACE_ADVANCE
    return len(table[c][1][0]) + SPACING


def main():
    args = sys.argv[1:]
    preview = None
    if "--preview" in args:
        i = args.index("--preview")
        preview = args[i + 1]
        del args[i : i + 2]
    root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    out = args[0] if args else os.path.join(root, "game", "assets", "font")
    n = build(out, NAME, preview=preview)
    print("%d Zeichen nach %s" % (n, out))


if __name__ == "__main__":
    main()
