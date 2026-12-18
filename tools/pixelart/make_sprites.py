"""Erzeugt die Sprites für die Stationsansicht nach game/assets/sprites/.

Aufruf aus dem Repo-Root: python3 tools/pixelart/make_sprites.py [Zielordner] [--preview datei.png]

Jedes Sprite wird um den Weltursprung gezeichnet. Der Anker ist der Bildpunkt von iso(0, 0, 0);
Godot setzt ihn auf die Bildschirmposition des Objekts. Alles steht in sprites.json:
{"name": {"anchor": [x, y], "size": [w, h], "frames": n}}. Mehrere Bilder liegen nebeneinander.

Maße (Welteinheiten, 1 Einheit = 1 Bildzeile):
- Modul: Grundfläche 16 × 16, Mittelpunkt im Ursprung.
- Rastermaß zwischen Modulen: 26 (16 Modul + 10 Gang).
"""
import json
import math
import os
import random
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from palette import PAL  # noqa: E402
from pxl import Layer, box, compose, edge_hi, write_png  # noqa: E402

MODULE = 16
HALF = MODULE // 2
GRID = 26
CORRIDOR = GRID - MODULE

SPRITES = {}


# --- Hilfen ---------------------------------------------------------------


def window(layer, x, y, z, lit=True):
    """Fenster auf der linken Seite (Fläche y = const), zwei Einheiten breit."""
    c1, c2 = ("win", "win_glow") if lit else ("hull_r", "outline")
    for dx in range(2):
        sx, sy = layer.iso(x + dx, y, z)
        layer.plot(sx, sy, c1); layer.plot(sx + 1, sy, c1)
        layer.plot(sx, sy + 1, c2); layer.plot(sx + 1, sy + 1, c2)


def window_r(layer, x, y, z, lit=True):
    """Fenster auf der rechten Seite (Fläche x = const)."""
    c1, c2 = ("win", "win_glow") if lit else ("hull_hi", "hull_l")
    for dy in range(2):
        sx, sy = layer.iso(x, y + dy, z)
        layer.plot(sx, sy, c1); layer.plot(sx + 1, sy, c1)
        layer.plot(sx, sy + 1, c2); layer.plot(sx + 1, sy + 1, c2)


def roof_ribs(layer, x0, y0, w, d, z, step=4):
    for x in range(x0 + step, x0 + w, step):
        for y in range(y0, y0 + d):
            layer.wplot(x, y, z, "hull_l", wide=False)


def beacon(layer, x, y, z0, z1, on):
    for z in range(z0, z1):
        layer.wplot(x, y, z, "hull_l", wide=False)
    sx, sy = layer.iso(x, y, z1)
    c = "red" if on else "rock_dark"
    layer.plot(sx, sy, c); layer.plot(sx + 1, sy, c)


def module_base(layer, h):
    box(layer, -HALF, -HALF, 0, MODULE, MODULE, h)


# --- Module ---------------------------------------------------------------


def habitat(layer, frame):
    h = 14
    module_base(layer, h)
    roof_ribs(layer, -HALF, -HALF, MODULE, MODULE, h)
    for i, x in enumerate(range(-6, 7, 3)):
        window(layer, x, HALF, 8, lit=(i + frame) % 5 != 2)
    for y in range(-6, 7, 4):
        window_r(layer, HALF, y, 8)
    beacon(layer, -4, -4, h, h + 6, on=frame == 0)


def lab(layer, frame):
    h = 10
    module_base(layer, h)
    # Kuppel aus Glas in Stufen
    for i, (size, dz) in enumerate(((12, 2), (8, 2), (4, 1))):
        z = h + sum(s[1] for s in ((12, 2), (8, 2), (4, 1))[:i])
        box(layer, -size // 2, -size // 2, z, size, size, dz,
            top="shield", left="shield_dim", right="pan_dark", hi=False)
    sx, sy = layer.iso(0, 0, h + 5)
    layer.plot(sx, sy, "star"); layer.plot(sx + 1, sy, "star")
    for x in range(-5, 6, 4):
        window(layer, x, HALF, 5, lit=True)
    beacon(layer, 6, -6, h, h + 3, on=frame == 1)


def dock(layer, frame):
    h = 9
    module_base(layer, h)
    roof_ribs(layer, -HALF, -HALF, MODULE, MODULE, h, step=8)
    # Tor auf der rechten Seite
    for y in range(-4, 4):
        for z in range(1, 7):
            sx, sy = layer.iso(HALF, y, z)
            layer.plot(sx, sy, "outline"); layer.plot(sx + 1, sy, "outline")
    for z in range(1, 7):
        layer.wplot(HALF, -5, z, "win_glow" if frame == 0 else "fire", wide=False)
        layer.wplot(HALF, 4, z, "win_glow" if frame == 1 else "fire", wide=False)
    # Landelichter am Dachrand
    for x in range(-6, 8, 4):
        layer.wplot(x, HALF, h, "green" if (x // 4 + frame) % 2 else "hull_hi", wide=False)


def storage(layer, frame):
    h = 8
    module_base(layer, h)
    # Kisten auf dem Dach
    for (x, y, hh) in ((-7, -7, 4), (0, -7, 3), (-7, 0, 2), (1, 1, 5)):
        box(layer, x, y, h, 6, 6, hh, top="hull_top", left="rock", right="rock_dark")
    # Warnstreifen unten an der linken Seite
    for x in range(-HALF, HALF):
        layer.wplot(x, HALF, 1, "win" if (x // 2) % 2 == 0 else "outline")
    sx, sy = layer.iso(HALF, 0, 5)
    layer.plot(sx, sy, "green" if frame == 0 else "hull_r")


def datacenter(layer, frame):
    h = 12
    module_base(layer, h)
    roof_ribs(layer, -HALF, -HALF, MODULE, MODULE, h, step=3)
    rnd = random.Random(frame * 7 + 3)
    for x in range(-7, 8, 2):
        for z in range(2, 11, 2):
            c = "green" if rnd.random() < 0.6 else "shield"
            if rnd.random() < 0.2:
                c = "hull_r"
            layer.wplot(x, HALF, z, c, wide=False)
    for y in range(-7, 8, 2):
        for z in range(2, 11, 2):
            c = "green" if rnd.random() < 0.6 else "shield"
            if rnd.random() < 0.2:
                c = "hull_l"
            layer.wplot(HALF, y, z, c, wide=False)
    # Kühlrippen
    box(layer, -6, -6, h, 12, 3, 2, hi=False)


MODULES = {"habitat": habitat, "lab": lab, "dock": dock, "storage": storage, "datacenter": datacenter}


# --- Gänge, Solarpanel, Schild ----------------------------------------------


def corridor_x(layer, frame):
    box(layer, -CORRIDOR // 2, -3, 3, CORRIDOR, 6, 5)
    for x in range(-3, 4, 3):
        sx, sy = layer.iso(x, 3, 5)
        layer.plot(sx, sy, "win" if (x + frame) % 2 == 0 else "win_glow")


def corridor_y(layer, frame):
    box(layer, -3, -CORRIDOR // 2, 3, 6, CORRIDOR, 5)
    for y in range(-3, 4, 3):
        sx, sy = layer.iso(3, y, 5)
        layer.plot(sx + 1, sy, "win" if (y + frame) % 2 == 0 else "win_glow")


def solar_array(layer, frame):
    # Mast
    box(layer, -1, -1, 0, 2, 2, 6, top="hull_l", left="hull_l", right="hull_r", hi=False)
    # Panel 14 × 8, flach auf z = 7
    W, D, Z = 14, 8, 7
    box(layer, -W // 2, -D // 2, Z - 1, W, D, 1, top="pan_l", left="pan_dark", right="pan_dark", hi=False)
    for x in range(W):
        for y in range(D):
            c = "pan_line" if (x % 4 == 0 or y % 3 == 0) else "pan_l"
            layer.wblock(-W // 2 + x, -D // 2 + y, Z, c)
    edge_hi(layer, -W // 2, -D // 2, Z - 1, W, D, 1, c="pan_line")
    sx, sy = layer.iso(W // 2 - 1, D // 2, Z - 1)
    layer.plot(sx, sy + 1, "green" if frame == 0 else "pan_dark")


SHIELD_RX, SHIELD_RY, SHIELD_Z = 42, 31, 8


def shield(layer, frame):
    cx, cy = layer.iso(0, 0, SHIELD_Z)
    rx, ry = SHIELD_RX, SHIELD_RY
    for y in range(cy - ry - 1, cy + ry + 2):
        for x in range(cx - rx - 1, cx + rx + 2):
            e = ((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2
            if e > 1.0:
                continue
            if e > 0.88:
                upper_left = (x - cx) < 0 and (y - cy) < 0
                layer.plot(x, y, "shield" if upper_left or e > 0.95 else "shield_dim")
            elif e > 0.62 and (x + 2 * y + 2 * frame) % 8 == 0:
                layer.plot(x, y, "shield_dim")


def shield_hit(layer, frame):
    """Welle am Treffpunkt: wächst und wird dünner."""
    r = 2 + frame * 2
    for a in range(0, 360, 15 if frame < 2 else 20):
        x = round(r * 1.6 * math.cos(math.radians(a)))
        y = round(r * 0.8 * math.sin(math.radians(a)))
        layer.plot(x, y, "shield" if frame < 3 else "shield_dim")
    if frame < 2:
        for dx in range(-1, 2):
            for dy in range(-1, 1):
                layer.plot(dx, dy, "fire2")


def meteor(layer, frame):
    blob = ["  ##  ", " #### ", "######", " ####d", "  dd  "]
    for j, row in enumerate(blob):
        for i, ch in enumerate(row):
            if ch == "#":
                layer.plot(i - 3, j - 2, "rock")
            elif ch == "d":
                layer.plot(i - 3, j - 2, "rock_dark")


def meteor_trail(layer, frame):
    """Schweif nach oben rechts, Anker am Kopf."""
    for k in range(1, 18):
        c = "fire2" if k < 4 else ("fire" if k < 10 else "red")
        if k < 10 or (k + frame) % 2 == 0:
            layer.plot(2 + k * 2, -k - 2, c)
            if k < 7:
                layer.plot(1 + k * 2, -k - 2, c)


def burst(layer, frame):
    """Explosion: Feuerball, dann Rauchring."""
    rnd = random.Random(11)
    r = [2, 4, 6, 7, 8, 9][frame]
    for y in range(-r, r + 1):
        for x in range(-2 * r, 2 * r + 1):
            e = (x / (2 * r)) ** 2 + (y / r) ** 2
            if e > 1.0:
                continue
            if frame <= 1:
                c = "fire2" if e < 0.4 else "fire"
            elif frame <= 3:
                c = "fire" if e < 0.3 else ("red" if e < 0.7 else "rock_dark")
                if e < 0.7 and rnd.random() < 0.15:
                    continue
            else:
                if e < 0.55 or rnd.random() < 0.5:
                    continue
                c = "rock_dark" if frame == 4 else "hull_r"
            layer.plot(x, y, c)


def dot(color, size):
    def draw(layer, frame):
        for x in range(size):
            for y in range(size):
                layer.plot(x, y, color)
    return draw


def warning_light(layer, frame):
    for x, y in ((0, 0), (1, 0), (0, 1), (1, 1)):
        layer.plot(x, y, "red" if frame == 0 else "fire")



# --- Innenräume (Schnittansicht) ---------------------------------------------

MODULE_HEIGHT = {"habitat": 14, "lab": 10, "dock": 9, "storage": 8, "datacenter": 12}
STUB = 2  # Höhe der vorderen Wandstümpfe


def room_shell(layer, x0, y0, w, d, h, doors=True):
    """Boden, hintere Wände (bei x0 und y0) mit Schott, niedrige vordere Wandstümpfe fehlen noch."""
    # Boden mit Fugen
    for x in range(w):
        for y in range(d):
            c = "floor_line" if (x % 4 == 0 or y % 4 == 0) else "floor"
            layer.wblock(x0 + x, y0 + y, 0, c)
    # hintere linke Wand (Ebene x = x0), Innenseite schaut nach +x
    box(layer, x0 - 1, y0 - 1, 0, 1, d + 1, h, top="hull_top", left="hull_r", right="hull_l", hi=False)
    # hintere rechte Wand (Ebene y = y0), Innenseite schaut nach +y
    box(layer, x0, y0 - 1, 0, w, 1, h, top="hull_top", left="hull_l", right="hull_r", hi=False)
    if doors:
        mid_y, mid_x = y0 + d // 2, x0 + w // 2
        for z in range(0, min(8, h - 1)):
            for i in range(-2, 2):
                layer.wplot(x0, mid_y + i, z, "outline")
                layer.wplot(mid_x + i, y0, z, "outline")
        for i in range(-2, 2):
            layer.wplot(x0, mid_y + i, min(8, h - 1), "win_glow", wide=False)
            layer.wplot(mid_x + i, y0, min(8, h - 1), "win_glow", wide=False)


def room_front(layer, x0, y0, w, d):
    """Vordere Wandstümpfe, damit der Raum nicht offen wirkt."""
    box(layer, x0, y0 + d, 0, w, 1, STUB, top="hull_top", left="hull_l", right="hull_r", hi=False)
    box(layer, x0 + w, y0 - 1, 0, 1, d + 2, STUB, top="hull_top", left="hull_l", right="hull_r", hi=False)


def wall_window_y(layer, x, y0, z, n=3):
    """Fenster in der hinteren rechten Wand (Ebene y = y0): Sterne draußen."""
    for i in range(n):
        for dz in range(3):
            c = "star" if (i + dz) % 4 == 1 else "bg0"
            layer.wplot(x + i, y0, z + dz, c)


def bunk(layer, x, y):
    """Doppelkoje an der linken Wand: 3 breit, 6 lang (entlang y)."""
    box(layer, x, y, 0, 3, 6, 2, top="hull_top", left="hull_r", right="hull_r", hi=False)
    box(layer, x, y, 2, 3, 6, 1, top="pan_line", left="pan_dark", right="pan_dark", hi=False)
    box(layer, x, y + 5, 3, 3, 1, 3, top="hull_r", left="hull_l", right="hull_r", hi=False)
    box(layer, x, y, 6, 3, 6, 1, top="pan_line", left="pan_dark", right="pan_dark", hi=False)


def table(layer, x, y, w=3, d=3):
    box(layer, x, y, 0, w, d, 3, top="hull_top", left="hull_r", right="hull_r", hi=False)


def interior_habitat(layer, frame):
    h, x0 = MODULE_HEIGHT["habitat"], -HALF
    room_shell(layer, x0, x0, MODULE, MODULE, h)
    wall_window_y(layer, 1, x0, 6)
    bunk(layer, x0, x0 + 1)
    bunk(layer, x0, x0 + 9)
    # Kombüse an der rechten hinteren Wand
    box(layer, 2, x0, 0, 6, 2, 4, top="hull_top", left="hull_l", right="hull_r", hi=False)
    layer.wplot(4, x0 + 1, 4, "fire" if frame == 0 else "win", wide=False)
    table(layer, 1, 1)
    room_front(layer, x0, x0, MODULE, MODULE)


def interior_lab(layer, frame):
    h, x0 = MODULE_HEIGHT["lab"], -HALF
    room_shell(layer, x0, x0, MODULE, MODULE, h)
    for x in (-5, 1):
        box(layer, x, x0, 0, 5, 3, 3, top="hull_top", left="hull_l", right="hull_r", hi=False)
        box(layer, x + 1, x0, 3, 3, 1, 3, top="hull_r", left="pan_dark", right="hull_r", hi=False)
        layer.wplot(x + 2, x0 + 1, 4, "shield" if frame == 0 else "green", wide=False)
    # Probentank
    box(layer, x0, 2, 0, 3, 3, 7, top="shield", left="shield_dim", right="pan_dark", hi=False)
    layer.wplot(x0 + 1, 5, 3, "green", wide=False)
    room_front(layer, x0, x0, MODULE, MODULE)


def interior_dock(layer, frame):
    h, x0 = MODULE_HEIGHT["dock"], -HALF
    room_shell(layer, x0, x0, MODULE, MODULE, h)
    # Bodenluke
    for i in range(-3, 4):
        for j in (-3, 3):
            layer.wplot(i, j, 0, "win" if (i + frame) % 2 else "outline", wide=False)
            layer.wplot(j, i, 0, "win" if (i + frame) % 2 else "outline", wide=False)
    for (x, y, hh) in ((x0, x0, 4), (x0 + 4, x0, 3), (x0, x0 + 4, 2)):
        box(layer, x, y, 0, 4, 4, hh, top="hull_top", left="rock", right="rock_dark", hi=False)
    room_front(layer, x0, x0, MODULE, MODULE)


def interior_storage(layer, frame):
    h, x0 = MODULE_HEIGHT["storage"], -HALF
    room_shell(layer, x0, x0, MODULE, MODULE, h)
    for y in range(x0, x0 + 12, 4):
        box(layer, x0, y, 0, 3, 3, 6, top="hull_top", left="rock", right="rock_dark", hi=False)
    for x in range(x0 + 4, x0 + 14, 4):
        box(layer, x, x0, 0, 3, 3, 4 + (x % 3), top="hull_top", left="rock", right="rock_dark", hi=False)
    room_front(layer, x0, x0, MODULE, MODULE)


def interior_datacenter(layer, frame):
    h, x0 = MODULE_HEIGHT["datacenter"], -HALF
    room_shell(layer, x0, x0, MODULE, MODULE, h)
    rnd = random.Random(frame * 5 + 1)
    for x in range(x0 + 4, x0 + 15, 4):
        box(layer, x, x0, 0, 3, 3, 10, top="hull_r", left="bg1", right="outline", hi=False)
        for z in range(1, 10, 2):
            layer.wplot(x + rnd.randrange(3), x0 + 3, z, "green" if rnd.random() < 0.7 else "shield", wide=False)
    for y in range(x0 + 4, x0 + 12, 4):
        box(layer, x0, y, 0, 3, 3, 10, top="hull_r", left="outline", right="bg1", hi=False)
        for z in range(1, 10, 2):
            layer.wplot(x0 + 3, y + rnd.randrange(3), z, "green" if rnd.random() < 0.7 else "shield", wide=False)
    room_front(layer, x0, x0, MODULE, MODULE)


INTERIORS = {
    "habitat": interior_habitat,
    "lab": interior_lab,
    "dock": interior_dock,
    "storage": interior_storage,
    "datacenter": interior_datacenter,
}


def corridor_x_cut(layer, frame):
    x0, y0, w, d = -CORRIDOR // 2, -2, CORRIDOR, 4
    room_shell(layer, x0, y0, w, d, 5, doors=False)
    room_front(layer, x0, y0, w, d)


def corridor_y_cut(layer, frame):
    x0, y0, w, d = -2, -CORRIDOR // 2, 4, CORRIDOR
    room_shell(layer, x0, y0, w, d, 5, doors=False)
    room_front(layer, x0, y0, w, d)


# --- Figur -------------------------------------------------------------------

# Blick nach vorne links (Südwest). Nach rechts gespiegelt macht Godot (flip_h).
# h Haar, s Haut, S Haut dunkel, e Auge, o Overall, O Overall dunkel, d Gerät
CREW = {
    "front": [
        ".hhh.",
        "hhhhh",
        "hesSh",
        ".ssS.",
        "ooooO",
        "soooO",
        "soooS",
        ".oOO.",
        ".o.O.",
        ".o.O.",
        ".O.O.",
    ],
    "front_step": [
        ".hhh.",
        "hhhhh",
        "hesSh",
        ".ssS.",
        "ooooO",
        "soooO",
        ".oooS",
        ".oOO.",
        "o..O.",
        "o..O.",
        "O...O",
    ],
    "back": [
        ".hhh.",
        "hhhhh",
        "hhhhh",
        ".hhS.",
        "OoooO",
        "OoooO",
        "SoooS",
        ".OOO.",
        ".O.O.",
        ".O.O.",
        ".O.O.",
    ],
    "back_step": [
        ".hhh.",
        "hhhhh",
        "hhhhh",
        ".hhS.",
        "OoooO",
        "OoooO",
        ".oooS",
        ".OOO.",
        "O..O.",
        "O..O.",
        "O...O",
    ],
    "device": [
        ".hhh.",
        "hhhhh",
        "hesSh",
        ".ssS.",
        "ooooO",
        "sdddS",
        "odddO",
        ".oOO.",
        ".o.O.",
        ".o.O.",
        ".O.O.",
    ],
}
CREW_COLORS = {"h": "hair", "s": "skin", "S": "skin_dark", "e": "outline", "o": "suit",
               "O": "suit_dark", "d": "shield"}
CREW_FRAMES = ["front", "front_step", "front", "back", "back_step", "back", "device"]


def crew(layer, frame):
    rows = CREW[CREW_FRAMES[frame]]
    if frame in (2, 5):  # zweiter Schritt: das andere Bein
        rows = [r[::-1] if i >= 8 else r for i, r in enumerate(CREW[CREW_FRAMES[frame - 1]])]
    height = len(rows)
    for j, row in enumerate(rows):
        for i, ch in enumerate(row):
            if ch != ".":
                layer.plot(i - 2, j - height + 1, CREW_COLORS[ch])


# --- Handgerät ---------------------------------------------------------------

# Rahmen als Nine-Patch, in Kunstpixeln. Die Ränder dazwischen sind gleichförmig,
# damit Godot sie strecken kann; Details sitzen nur in den Ecken.
DEVICE_SIZE = 48
DEVICE_MARGIN = (10, 10, 10, 14)  # links, oben, rechts, unten
DEVICE_SCALE = 2  # passt zur Stationsansicht (stretch_shrink 2)


def device_frame():
    n = DEVICE_SIZE
    ml, mt, mr, mb = DEVICE_MARGIN
    layer = Layer()

    def cut(x, y):
        return ((min(x - 1, n - 2 - x), min(y - 1, n - 2 - y)) in
                {(0, 0), (1, 0), (0, 1)})

    for y in range(1, n - 1):
        for x in range(1, n - 1):
            if cut(x, y):
                continue
            c = "hull_r"
            if y == 2 or x == 2:
                c = "hull_l"
            elif y == n - 3 or x == n - 3:
                c = "bg1"
            layer.plot(x, y, c)
    # Vertiefung um den Bildschirm
    x0, y0, x1, y1 = ml - 2, mt - 2, n - mr + 1, n - mb + 1
    for x in range(x0, x1 + 1):
        layer.plot(x, y0, "bg1")
        layer.plot(x, y1, "hull_l")
        layer.plot(x, y0 + 1, "outline")
        layer.plot(x, y1 - 1, "outline")
    for y in range(y0, y1 + 1):
        layer.plot(x0, y, "bg1")
        layer.plot(x1, y, "hull_l")
        layer.plot(x0 + 1, y, "outline")
        layer.plot(x1 - 1, y, "outline")
    for y in range(y0 + 2, y1 - 1):
        for x in range(x0 + 2, x1 - 1):
            layer.plot(x, y, "bg0")
    # Lautsprecher oben links, Leuchten oben rechts, Taste unten rechts
    for x, y in ((3, 4), (5, 4), (4, 5), (3, 6), (5, 6)):
        layer.plot(x, y, "outline")
    layer.plot(n - 6, 4, "green")
    layer.plot(n - 4, 4, "win")
    for x in range(n - 8, n - 4):
        layer.plot(x, n - 6, "hull_l")
        layer.plot(x, n - 5, "outline")
    layer.outlined()
    return layer


# --- Logo -------------------------------------------------------------------------

LOGO_LETTERS = {
    "D": ["####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."],
    "R": ["####.", "#...#", "#...#", "####.", "#..#.", "#...#", "#...#"],
    "I": ["###", ".#.", ".#.", ".#.", ".#.", ".#.", "###"],
    "F": ["#####", "#....", "#....", "####.", "#....", "#....", "#...."],
    "T": ["#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."],
}
LOGO_CELL = 4
LOGO_DEPTH = 5


def logo(layer, frame):
    """DRIFT in Rumpfplatten: Vorderseite mit Lichtkante und einem Schildstreifen, schräg nach
    hinten oben ausgezogen. Jeder Buchstabe ist eine eigene Ebene mit Umriss; von links nach
    rechts gezeichnet, verdeckt ein Buchstabe den Auszug seines linken Nachbarn.
    Im zweiten Bild blinken die Positionslichter."""
    n = LOGO_CELL
    gap = LOGO_DEPTH + 3
    rows_total = 7 * n
    x0 = 0
    for ch in "DRIFT":
        rows = LOGO_LETTERS[ch]
        face = set()
        for r, row in enumerate(rows):
            for c, on in enumerate(row):
                if on == "#":
                    for dx in range(n):
                        for dy in range(n):
                            face.add((x0 + c * n + dx, r * n + dy))
        letter = Layer()
        for k in range(LOGO_DEPTH, 0, -1):
            for x, y in face:
                top = (x, y - 1) not in face
                letter.plot(x + k, y - k, "hull_l" if top else "hull_r")
        front = Layer()
        for x, y in face:
            c = "hull_top"
            if y < n // 2 or (x, y - 1) not in face:
                c = "hull_hi"
            elif y >= rows_total - n:
                c = "hull_l"
            if 3 * n + 1 <= y <= 3 * n + 2:
                c = "shield"
            elif y == 3 * n + 3:
                c = "shield_dim"
            elif (x - 1, y) not in face:
                c = "hull_hi"
            if y == 5 * n + 1 and x % 4 == 1 and (x + 1, y) in face and (x - 1, y) in face:
                c = "win"
            front.plot(x, y, c)
        letter.merge(front.outlined()).outlined()
        layer.merge(letter)
        x0 += len(rows[0]) * n + gap
    # Positionslichter auf dem D und dem T.
    right = x0 - gap - 3
    for i, lx in enumerate((1, right)):
        on = (frame + i) % 2 == 0
        layer.plot(lx + LOGO_DEPTH, -1 - LOGO_DEPTH, "red" if on else "rock_dark")
        layer.plot(lx + LOGO_DEPTH, -LOGO_DEPTH, "hull_r")

# --- Ausgabe --------------------------------------------------------------


def sprite(name, draw, frames=1, outline=True):
    layers = []
    for f in range(frames):
        layer = Layer()
        draw(layer, f)
        if outline:
            layer.outlined()
        layers.append(layer)
    x0 = min(lay.bounds()[0] for lay in layers)
    y0 = min(lay.bounds()[1] for lay in layers)
    x1 = max(lay.bounds()[2] for lay in layers)
    y1 = max(lay.bounds()[3] for lay in layers)
    w, h = x1 - x0, y1 - y0
    sheet = {}
    for f, layer in enumerate(layers):
        for (x, y), c in layer.px.items():
            sheet[(x - x0 + f * w, y - y0)] = PAL[c]
    SPRITES[name] = {"anchor": [-x0, -y0], "size": [w, h], "frames": frames, "pixels": sheet}


def space(w=160, h=120, seed=3):
    rnd = random.Random(seed)
    img = {(x, y): PAL["bg0"] for x in range(w) for y in range(h)}
    for _ in range(w * h // 210):
        x, y = rnd.randrange(w), rnd.randrange(h)
        img[(x, y)] = PAL["star" if rnd.random() < 0.3 else "star_dim"]
    return img


def planet(r=150, w=180, h=90):
    """Ausschnitt eines Planeten: oberer linker Rand, für die rechte untere Ecke."""
    img = {}
    cx, cy = w + 30, h + r - 70
    for y in range(h):
        for x in range(w):
            dd = ((x - cx) ** 2 + (y - cy) ** 2) ** 0.5
            if dd >= r:
                continue
            band = int((y + x // 3) / 5) % 3
            c = ("planet1", "planet2", "planet1")[band]
            if dd > r - 2:
                c = "planet_rim"
            elif dd > r - 5 and (x + y) % 2 == 0:
                c = "planet2"
            img[(x, y)] = PAL[c]
    return img, w, h


def build():
    for kind, draw in MODULES.items():
        sprite("module_" + kind, draw, frames=2)
    for kind, draw in INTERIORS.items():
        sprite("module_" + kind + "_cut", draw, frames=2)
    sprite("corridor_x_cut", corridor_x_cut)
    sprite("corridor_y_cut", corridor_y_cut)
    sprite("crew", crew, frames=len(CREW_FRAMES))
    sprite("corridor_x", corridor_x, frames=2)
    sprite("corridor_y", corridor_y, frames=2)
    sprite("solar_array", solar_array, frames=2)
    sprite("shield", shield, frames=4, outline=False)
    sprite("shield_hit", shield_hit, frames=5, outline=False)
    sprite("meteor", meteor)
    sprite("meteor_trail", meteor_trail, frames=2, outline=False)
    sprite("burst", burst, frames=6, outline=False)
    sprite("spark", dot("fire2", 1), outline=False)
    sprite("ember", dot("fire", 1), outline=False)
    sprite("smoke", dot("hull_r", 2), outline=False)
    sprite("warning_light", warning_light, frames=2, outline=False)
    sprite("logo", logo, frames=2, outline=False)


def preview(path):
    """Alle Sprites (erstes Bild) auf Sternenhimmel, vierfach vergrößert, zum Ansehen."""
    order = list(SPRITES)
    pad, cols = 6, 5
    cell_w = max(s["size"][0] for s in SPRITES.values()) + pad
    cell_h = max(s["size"][1] for s in SPRITES.values()) + pad
    rows = (len(order) + cols - 1) // cols
    W, H = cols * cell_w, rows * cell_h
    img = {(x, y): PAL["bg0"] for x in range(W) for y in range(H)}
    for i, name in enumerate(order):
        s = SPRITES[name]
        ox, oy = (i % cols) * cell_w + pad // 2, (i // cols) * cell_h + pad // 2
        for (x, y), c in s["pixels"].items():
            if x < s["size"][0]:
                img[(ox + x, oy + y)] = c
    write_png(path, W, H, img, scale=3, alpha=False)


def main():
    args = sys.argv[1:]
    prev = None
    if "--preview" in args:
        i = args.index("--preview")
        prev = args[i + 1]
        del args[i:i + 2]
    root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    out = args[0] if args else os.path.join(root, "game", "assets", "sprites")
    os.makedirs(out, exist_ok=True)
    build()
    meta = {}
    for name, s in SPRITES.items():
        w, h = s["size"]
        write_png(os.path.join(out, name + ".png"), w * s["frames"], h, s["pixels"])
        meta[name] = {k: s[k] for k in ("anchor", "size", "frames")}
    write_png(os.path.join(out, "space.png"), 160, 120, space(), alpha=False)
    frame = device_frame()
    pixels = {p: PAL[c] for p, c in frame.px.items()}
    write_png(os.path.join(out, "device_frame.png"), DEVICE_SIZE, DEVICE_SIZE, pixels, scale=DEVICE_SCALE)
    meta["device_frame"] = {
        "anchor": [0, 0],
        "size": [DEVICE_SIZE * DEVICE_SCALE] * 2,
        "frames": 1,
        "patch_margin": [m * DEVICE_SCALE for m in DEVICE_MARGIN],
        "scale": DEVICE_SCALE,
    }
    p, pw, ph = planet()
    write_png(os.path.join(out, "planet.png"), pw, ph, p)
    with open(os.path.join(out, "sprites.json"), "w") as f:
        json.dump(meta, f, indent=1, sort_keys=True)
        f.write("\n")
    if prev:
        preview(prev)
    print(f"{len(meta)} Sprites nach {out}")


if __name__ == "__main__":
    main()
