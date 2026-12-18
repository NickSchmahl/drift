#!/usr/bin/env python3
"""Soundeffekte für Drift, per Code synthetisiert. Reines Python, keine Abhängigkeiten.

Jeder Effekt ist eine kleine Funktion, die eine Liste von Abtastwerten (-1..1) liefert.
Zufall nur mit festem Seed, damit jeder Lauf dieselben Dateien erzeugt.

    python3 tools/sound/make_sfx.py            # schreibt nach game/assets/sfx/
    python3 tools/sound/make_sfx.py --out DIR

Ausgabe: 16-Bit-Mono-WAV mit 22050 Hz. Der Klang ist bewusst schlicht und etwas körnig,
passend zur Pixel-Art. Das Brummen der Station (hum) ist nahtlos schleifbar: Alle Frequenzen
schwingen in der Schleifenlänge ganzzahlig oft.
"""
import argparse
import math
import os
import random
import struct
import wave

RATE = 22050
TAU = 2 * math.pi
ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))


# --- Bausteine ---------------------------------------------------------------


def frames(seconds):
    return int(seconds * RATE)


def silence(seconds):
    return [0.0] * frames(seconds)


def env(n, attack=0.005, release=None, curve=2.0):
    """Hüllkurve: kurzer Anstieg, dann Abfall bis 0 (Potenz curve)."""
    a = max(1, frames(attack))
    out = []
    for i in range(n):
        if i < a:
            out.append(i / a)
        else:
            t = (i - a) / max(1, n - a)
            out.append((1 - t) ** curve)
    return out


def tone(seconds, f0, f1=None, shape="sine", duty=0.5):
    """Ton mit Tonhöhenverlauf von f0 nach f1 (exponentiell)."""
    n = frames(seconds)
    f1 = f0 if f1 is None else f1
    out, phase = [], 0.0
    for i in range(n):
        t = i / max(1, n - 1)
        f = f0 * (f1 / f0) ** t
        phase = (phase + f / RATE) % 1.0
        if shape == "sine":
            out.append(math.sin(TAU * phase))
        elif shape == "square":
            out.append(1.0 if phase < duty else -1.0)
        elif shape == "triangle":
            out.append(4 * abs(phase - 0.5) - 1)
        elif shape == "saw":
            out.append(2 * phase - 1)
    return out


def noise(seconds, rng, step=1):
    """Weißes Rauschen; step > 1 hält Werte (körniger, tiefer)."""
    out, v = [], 0.0
    for i in range(frames(seconds)):
        if i % step == 0:
            v = rng.uniform(-1, 1)
        out.append(v)
    return out


def lowpass(xs, cutoff):
    """Einfacher Tiefpass erster Ordnung. cutoff in Hz, auch als Liste pro Wert."""
    out, y = [], 0.0
    for i, x in enumerate(xs):
        c = cutoff[i] if isinstance(cutoff, list) else cutoff
        a = 1 - math.exp(-TAU * c / RATE)
        y += a * (x - y)
        out.append(y)
    return out


def mul(xs, ys):
    return [x * y for x, y in zip(xs, ys)]


def scale(xs, k):
    return [x * k for x in xs]


def mix(*tracks):
    n = max(len(t) for t in tracks)
    out = [0.0] * n
    for t in tracks:
        for i, x in enumerate(t):
            out[i] += x
    return out


def at(seconds, xs):
    """Verschiebt einen Klang nach hinten."""
    return silence(seconds) + xs


def crush(xs, levels=24):
    """Weniger Stufen: der leicht körnige Klang alter Konsolen."""
    return [round(x * levels) / levels for x in xs]


def fade(xs, seconds=0.004):
    """Kurzes Ein- und Ausblenden gegen Knackser."""
    n = min(frames(seconds), len(xs) // 2)
    out = list(xs)
    for i in range(n):
        out[i] *= i / n
        out[-1 - i] *= i / n
    return out


def normalize(xs, peak=0.8):
    m = max((abs(x) for x in xs), default=0)
    return xs if m == 0 else [x * peak / m for x in xs]


def note(name):
    """Frequenz eines Notennamens wie A4 oder C#5."""
    names = {"C": -9, "C#": -8, "D": -7, "D#": -6, "E": -5, "F": -4, "F#": -3, "G": -2, "G#": -1, "A": 0,
             "A#": 1, "B": 2}
    return 440.0 * 2 ** ((names[name[:-1]] + 12 * (int(name[-1]) - 4)) / 12)


def blip(f, seconds, shape="square", duty=0.5, curve=2.0):
    t = tone(seconds, f, shape=shape, duty=duty)
    return mul(t, env(len(t), 0.002, curve=curve))


# --- Effekte -------------------------------------------------------------------


def ui_click(rng):
    return normalize(crush(blip(1200, 0.035, duty=0.25, curve=3)), 0.5)


def ui_open(rng):
    t = tone(0.11, 500, 1100, shape="square", duty=0.25)
    return normalize(crush(mul(t, env(len(t), 0.003, curve=1.5))), 0.45)


def ui_close(rng):
    t = tone(0.09, 900, 420, shape="square", duty=0.25)
    return normalize(crush(mul(t, env(len(t), 0.003, curve=1.5))), 0.4)


def type_blip(rng):
    """MIRA tippt: sehr kurz und leise, die Tonhöhe variiert das Spiel."""
    return normalize(mul(tone(0.025, 880, 820, shape="triangle"), env(frames(0.025), 0.001, curve=2.5)), 0.35)


def hint(rng):
    a = blip(note("E5"), 0.22, "triangle", curve=1.6)
    b = blip(note("B5"), 0.34, "triangle", curve=1.6)
    return normalize(mix(a, at(0.09, b)), 0.6)


def milestone(rng):
    seq = ["C5", "E5", "G5", "C6"]
    parts = [at(0.085 * i, blip(note(n), 0.5 - 0.06 * i, "square", duty=0.25, curve=1.8)) for i, n in enumerate(seq)]
    shimmer = at(0.26, scale(blip(note("G6"), 0.45, "triangle", curve=2.2), 0.4))
    return normalize(crush(mix(*parts, shimmer), 32), 0.6)


def chapter(rng):
    """Ein Kapitel beginnt oder endet: langsamer, feierlicher."""
    seq = [("G4", 0.0), ("C5", 0.16), ("E5", 0.32), ("G5", 0.48), ("C6", 0.64)]
    parts = [at(t, blip(note(n), 0.9, "square", duty=0.3, curve=1.4)) for n, t in seq]
    pad = at(0.64, scale(mul(tone(1.4, note("C4"), shape="triangle"), env(frames(1.4), 0.2, curve=1.2)), 0.6))
    return normalize(crush(mix(*parts, pad), 32), 0.6)


def warning(rng):
    """Sensoren: zwei Doppelpiepser."""
    beep = blip(1320, 0.09, "square", duty=0.5, curve=0.6)
    out = mix(beep, at(0.14, beep), at(0.45, beep), at(0.59, beep))
    return normalize(crush(out), 0.45)


def alarm(rng):
    """Der Schauer beginnt: auf- und abschwellender Ton."""
    n = frames(1.4)
    out, phase = [], 0.0
    for i in range(n):
        t = i / RATE
        f = 520 + 180 * math.sin(TAU * 1.6 * t)
        phase = (phase + f / RATE) % 1.0
        out.append(1.0 if phase < 0.5 else -1.0)
    out = lowpass(out, 2400)
    return normalize(crush(mul(out, env(n, 0.05, curve=0.8))), 0.45)


def impact(rng):
    """Einschlag auf der Hülle: dumpfer Schlag und Splitter."""
    thump = mul(tone(0.35, 120, 40), env(frames(0.35), 0.002, curve=2.5))
    grit = noise(0.3, rng, step=3)
    grit = mul(lowpass(grit, 1800), env(len(grit), 0.001, curve=3))
    return normalize(crush(mix(scale(thump, 1.0), scale(grit, 0.6))), 0.85)


def shield_hit(rng):
    """Treffer auf den Schild: elektrisches Zischen, absteigend."""
    n = frames(0.32)
    zap = tone(0.32, 1600, 180, shape="saw")
    wob = [1 + 0.5 * math.sin(TAU * 38 * i / RATE) for i in range(n)]
    zap = mul(mul(zap, wob), env(n, 0.001, curve=2.2))
    fizz = mul(lowpass(noise(0.32, rng), 5000), env(n, 0.001, curve=4))
    return normalize(crush(mix(scale(zap, 0.6), scale(fizz, 0.4))), 0.6)


def explode(rng):
    """Etwas geht verloren: langes Rumpeln."""
    n = frames(1.3)
    rumble = noise(1.3, rng, step=4)
    cut = [1800 * (1 - i / n) ** 2 + 120 for i in range(n)]
    rumble = mul(lowpass(rumble, cut), env(n, 0.003, curve=1.6))
    boom = mul(tone(0.7, 90, 28), env(frames(0.7), 0.002, curve=1.8))
    return normalize(crush(mix(rumble, scale(boom, 0.9))), 0.9)


def build(rng):
    """Etwas wird gebaut: aufsteigender Ton und zwei metallische Klonks."""
    rise = mul(tone(0.35, 220, 880, shape="square", duty=0.3), env(frames(0.35), 0.02, curve=0.7))
    rise = scale(lowpass(rise, 3000), 0.5)

    def clank():
        partials = [tone(0.18, f, shape="sine") for f in (630, 1490, 2210)]
        body = mix(*[scale(p, k) for p, k in zip(partials, (1.0, 0.6, 0.35))])
        return mul(body, env(len(body), 0.001, curve=3))

    return normalize(crush(mix(rise, at(0.33, clank()), at(0.45, scale(clank(), 0.7)))), 0.6)


def repair(rng):
    """Flicken: Schweißgeknister mit kurzem Summen."""
    n = frames(0.45)
    crackle = []
    for i in range(n):
        crackle.append(rng.uniform(-1, 1) if rng.random() < 0.18 else 0.0)
    crackle = lowpass(crackle, 4200)
    hum = scale(tone(0.45, 240, shape="square", duty=0.5), 0.25)
    out = mul(mix(crackle, hum), env(n, 0.01, curve=1.2))
    return normalize(crush(out), 0.5)


def device_open(rng):
    a = blip(660, 0.06, "square", duty=0.25, curve=1.2)
    b = blip(990, 0.09, "square", duty=0.25, curve=1.5)
    return normalize(crush(mix(a, at(0.05, b))), 0.4)


def device_close(rng):
    a = blip(990, 0.05, "square", duty=0.25, curve=1.2)
    b = blip(560, 0.08, "square", duty=0.25, curve=1.5)
    return normalize(crush(mix(a, at(0.045, b))), 0.35)


def sleep(rng):
    """Schlafen gehen: absteigende, weiche Töne."""
    seq = ["E5", "C5", "A4", "E4"]
    parts = [at(0.2 * i, blip(note(n), 0.7, "triangle", curve=1.4)) for i, n in enumerate(seq)]
    return normalize(mix(*parts), 0.5)


def wake(rng):
    """Der Morgen: aufsteigend, hell."""
    seq = ["C5", "G5", "E5", "C6"]
    parts = [at(0.13 * i, blip(note(n), 0.6, "triangle", curve=1.5)) for i, n in enumerate(seq)]
    return normalize(mix(*parts), 0.55)


def step(rng):
    """Schritt auf Metallboden."""
    t = mul(lowpass(noise(0.05, rng, step=2), 1400), env(frames(0.05), 0.001, curve=3))
    ping = scale(mul(tone(0.05, 300), env(frames(0.05), 0.001, curve=4)), 0.5)
    return normalize(mix(t, ping), 0.25)


def hum(rng):
    """Das Brummen der Station, 8 Sekunden, nahtlos schleifbar."""
    seconds = 8
    n = frames(seconds)
    # Frequenzen mit ganzzahligen Schwingungen pro Schleife: f = k / seconds.
    voices = [(55.0, 0.5), (55.125, 0.4), (110.25, 0.18), (165.0, 0.06)]
    out = []
    for i in range(n):
        t = i / RATE
        s = sum(a * math.sin(TAU * f * t) for f, a in voices)
        breath = 0.85 + 0.15 * math.sin(TAU * t / seconds)
        out.append(s * breath)
    # Rauschen eine Sekunde länger erzeugen und das Ende in den Anfang überblenden: Auf den
    # letzten Wert der Schleife folgt so genau der Wert, der im Rauschen danach käme.
    k = frames(1.0)
    long_air = lowpass(noise(seconds + 1.0, rng), 300)
    air = long_air[:n]
    for i in range(k):
        w = i / k
        air[i] = long_air[i] * w + long_air[n + i] * (1 - w)
    return normalize(mix(out, scale(air, 0.8)), 0.5)


EFFECTS = {
    "ui_click": ui_click,
    "ui_open": ui_open,
    "ui_close": ui_close,
    "type": type_blip,
    "hint": hint,
    "milestone": milestone,
    "chapter": chapter,
    "warning": warning,
    "alarm": alarm,
    "impact": impact,
    "shield_hit": shield_hit,
    "explode": explode,
    "build": build,
    "repair": repair,
    "device_open": device_open,
    "device_close": device_close,
    "sleep": sleep,
    "wake": wake,
    "step": step,
    "hum": hum,
}


def write_wav(path, samples):
    with wave.open(path, "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(RATE)
        w.writeframes(b"".join(struct.pack("<h", int(max(-1.0, min(1.0, s)) * 32767)) for s in samples))


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--out", default=os.path.join(ROOT, "game", "assets", "sfx"))
    args = ap.parse_args()
    os.makedirs(args.out, exist_ok=True)
    for i, (name, make) in enumerate(sorted(EFFECTS.items())):
        rng = random.Random(7000 + i)
        samples = make(rng)
        if name != "hum":
            samples = fade(samples)
        write_wav(os.path.join(args.out, name + ".wav"), samples)
    print("%d Klänge nach %s" % (len(EFFECTS), args.out))


if __name__ == "__main__":
    main()
