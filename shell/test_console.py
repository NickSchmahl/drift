"""Technik-Test der Bordkonsole ohne Godot: spricht wie das Spiel per TCP mit dem Shell-Container.

Aufruf (Container muss laufen, z. B. per `docker compose up -d shell`):
    python3 shell/test_console.py [host] [port]

Prueft Handshake, Fenstergroesse, Groessenaenderung, Farben, vim, die Werkzeuge und die Startdateien
der Station.
Nur Standardbibliothek.
"""
import re
import socket
import sys
import time

HOST = sys.argv[1] if len(sys.argv) > 1 else "127.0.0.1"
PORT = int(sys.argv[2]) if len(sys.argv) > 2 else 7681
RESIZE_PORT = PORT + 1
TOKEN = "selftest%d" % (time.time() * 1000 % 100000)


class Console:
    def __init__(self):
        self.sock = socket.create_connection((HOST, PORT), timeout=5)
        self.buf = b""

    def send(self, data):
        self.sock.sendall(data.encode() if isinstance(data, str) else data)

    def read_until(self, pattern, timeout=10):
        """Liest, bis `pattern` (bytes-Regex) im Puffer seit dem letzten Aufruf auftaucht."""
        deadline = time.time() + timeout
        start = len(self.buf)
        rx = re.compile(pattern)
        while time.time() < deadline:
            m = rx.search(self.buf, start)
            if m:
                return m
            self.sock.settimeout(max(0.05, deadline - time.time()))
            try:
                chunk = self.sock.recv(65536)
            except socket.timeout:
                continue
            if not chunk:
                break
            self.buf += chunk
        tail = self.buf[start:][-400:]
        raise AssertionError("nicht gefunden: %r\nzuletzt empfangen: %r" % (pattern, tail))

    def run(self, cmd, timeout=10):
        """Fuehrt einen Befehl aus und gibt die Ausgabe zwischen zwei Markern zurueck."""
        marker = "M%d" % (time.time() * 1e6 % 1e9)
        # Marker per printf zusammensetzen, damit das Echo der Eingabe nicht passt.
        self.send("printf '%%s\\n' %s-begin; %s; printf '%%s\\n' %s-end\r" % (marker, cmd, marker))
        m = self.read_until((r"(?s)[\r\n]%s-begin\r?\n(.*?)\r?\n?%s-end" % (marker, marker)).encode(), timeout)
        return m.group(1).decode(errors="replace").replace("\r", "")


def check(name, ok, detail=""):
    print(("OK    " if ok else "FEHLER") + "  " + name + ("  (" + detail + ")" if detail else ""))
    return ok


def main():
    results = []
    c = Console()
    c.send("DRIFT %s 100 30\n" % TOKEN)
    c.read_until(rb"\$ ", timeout=15)
    results.append(check("Prompt erscheint", True))
    results.append(check("Handshake nicht sichtbar", b"DRIFT" not in c.buf))
    results.append(check("Prompt farbig", b"\x1b[38;5;81m" in c.buf))

    size = c.run("stty size").strip()
    results.append(check("Fenstergroesse aus Handshake", size == "30 100", size))

    out = c.run("ls ~/station; git -C ~/station log --oneline | wc -l").split()
    results.append(check("Neue Station mit Notiz, main.tf und Logbuch",
                         "UEBERGABE.md" in out and "main.tf" in out and out[-1] == "1", " ".join(out)))
    out = c.run("mira help | head -1")
    results.append(check("mira ist da", "Stations-KI" in out, out.strip()))
    out = c.run("declare -p PROMPT_COMMAND")
    results.append(check("Shell meldet Befehle an die Station", "__drift_report" in out, out.strip()))

    r = socket.create_connection((HOST, RESIZE_PORT), timeout=5)
    r.sendall(("%s 120 40\n" % TOKEN).encode())
    time.sleep(0.5)
    size = c.run("stty size").strip()
    results.append(check("Groessenaenderung ueber Port %d" % RESIZE_PORT, size == "40 120", size))

    term = c.run("echo $TERM $COLORTERM; tput colors").split()
    results.append(check("TERM und 256 Farben", term == ["xterm-256color", "truecolor", "256"], " ".join(term)))

    out = c.run("mkdir -p farbtest && ls --color=always -d farbtest")
    results.append(check("ls mit Farben", "\x1b[" in out, repr(out.strip())))

    for tool, pattern in (("tofu version", r"OpenTofu v\d"), ("kubectl version --client", r"Client Version: v\d"),
                          ("git --version", r"git version \d"), ("vim --version | head -1", r"VIM - Vi IMproved"),
                          ("nano --version | head -1", r"GNU nano")):
        out = c.run(tool)
        results.append(check(tool, re.search(pattern, out) is not None, out.splitlines()[0] if out else ""))

    results.append(check("Shell schaltet Bracketed Paste ein", b"\x1b[?2004h" in c.buf))
    # So fuegt die Konsole ein: Text in ESC[200~ ... ESC[201~, Zeilenenden als CR.
    c.send("\x1b[200~printf '%s\\n' eingefuegt-$((40+2))\x1b[201~\r")
    c.read_until(rb"[\r\n]eingefuegt-42\r?\n", timeout=10)
    results.append(check("Einfuegen per Bracketed Paste", True))

    out = c.run("mkdir -p tofutest && cd tofutest && printf '%s\\n' "
                "'terraform {' '  required_providers {' '    station = { source = \"drift/station\" }' '  }' '}' > main.tf "
                "&& tofu init -no-color -input=false | grep -E 'Installed drift/station|successfully initialized'; cd ..")
    results.append(check("tofu init findet drift/station ohne Netz",
                         "Installed drift/station" in out and "successfully initialized" in out, out.replace("\n", " | ")))

    c.send("rm -f vimtest.txt; vim vimtest.txt\r")
    c.read_until(rb"\x1b\[\?1049h", timeout=10)
    results.append(check("vim schaltet auf alternativen Bildschirm", True))
    time.sleep(0.5)
    c.send("iHallo Station\x1b:wq\r")
    c.read_until(rb"\x1b\[\?1049l", timeout=10)
    out = c.run("cat vimtest.txt").strip()
    results.append(check("vim schreibt Datei", out == "Hallo Station", out))

    # Das Spiel steckt das Gerät weg, wenn die Sitzung endet: exit muss die Verbindung schließen.
    c.send("exit\r")
    closed = False
    deadline = time.time() + 5
    while time.time() < deadline:
        c.sock.settimeout(0.5)
        try:
            if not c.sock.recv(65536):
                closed = True
                break
        except socket.timeout:
            continue
    results.append(check("exit beendet die Sitzung", closed))
    c.sock.close()
    r.close()
    print("\n%d/%d Pruefungen bestanden" % (sum(results), len(results)))
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main())
