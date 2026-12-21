# provider

OpenTofu-Provider `drift/station`, gebaut mit dem Terraform Plugin Framework. Er spricht HTTP mit der Welt-API und gibt deren Regeln als echte Diagnosen zurück: mit Datei, Zeile und dem betroffenen Attribut.

## Benutzung

In der Bordkonsole ist alles vorbereitet: Der Provider liegt in einem lokalen Mirror im Shell-Container (`/usr/local/share/drift/providers`, eingerichtet über `TF_CLI_CONFIG_FILE=/etc/drift/tofurc`). `tofu init` braucht deshalb kein Netz und schreibt ein normales Lockfile.

```hcl
terraform {
  required_providers {
    station = {
      source  = "drift/station"
      version = "~> 0.1"
    }
  }
}

provider "station" {}

# Das Habitat der Vorgängercrew übernehmen statt neu bauen.
import {
  to = station_module.habitat
  id = "mod-1"
}

resource "station_module" "habitat" {
  name = "habitat"
  kind = "habitat"
}

resource "station_solar_array" "east" {
  count    = 2
  module   = station_module.habitat.id
  capacity = 50
}

resource "station_shield" "habitat" {
  module   = station_module.habitat.id
  strength = 80

  lifecycle {
    create_before_destroy = true
  }
}
```

## Provider-Einstellungen

| Attribut | Bedeutung |
| --- | --- |
| `endpoint` | Adresse der Welt-API. Standard: `DRIFT_API`, sonst `http://localhost:8080`. |

## Ressourcen

Gemeinsam für alle: `id` (berechnet, z. B. `shd-1`), `name` (optional, sonst die ID), `health` (berechnet, 0–100), `status` (berechnet: `online`, `damaged`, `unpowered`).

| Ressource | Attribute | Neubau bei Änderung |
| --- | --- | --- |
| `station_module` | `kind` (habitat, lab, dock, storage, datacenter), `parent` + `port` (north, east, south, west) | `kind`, `parent`, `port` |
| `station_solar_array` | `module`, `capacity` (1–100) | `module` |
| `station_shield` | `module`, `strength` (1–100), `model` (mk1, mk2; Standard mk1). Mk1 braucht `strength / 2` Energie, Mk2 `strength * 3 / 4`, nimmt halben Schaden und läuft zwei Minuten an; der Provider wartet darauf | `module`, `model` |
| `station_airlock` | `module` (ein Dock, eine Schleuse je Dock) | `module` |
| `station_berth` | `module` (ein Habitat), `occupant` (Name von der Passagierliste der Fähre). 2 Energie; belegte Kojen lassen sich nicht abreißen | `module`, `occupant` |

## Data Sources und Funktionen

| Name | Wozu |
| --- | --- |
| `data "station_manifest"` | Passagierliste (`passengers`), Ladung (`cargo`) und `docked` eines Schiffs. Nur das Bordsystem der Fähre hat eine: zweiter `provider "station"` mit `alias` und `endpoint = "http://world-api:8080/ferry"`, dann `provider = station.ferry` |
| `provider::station::power_for(model, strength)` | Energiebedarf eines Schilds, dieselbe Formel wie in der Welt |

## Verhalten, das man lernen soll

- **Drift:** Zerstört ein Meteorit ein Objekt, verschwindet es aus der Welt. `tofu plan` zeigt es dann als „will be created“; `tofu plan -refresh-only` zeigt, was sich draußen geändert hat. `health` und `status` werden beim Refresh aktualisiert.
- **Import:** `tofu import` oder ein `import`-Block übernimmt Bestand der Vorgängercrew (oder ein Provisorium). Die Welt zählt es danach als deklariert. Beim `import`-Block passiert das schon während `tofu plan`, weil OpenTofu dort importiert.
- **Diagnosen:** Energiebudget überschritten, Andockpunkt belegt, Modul nicht leer, Modul nicht gefunden. Sie erscheinen an der Zeile des betroffenen Attributs.
- **Abhängigkeiten:** Ein Schild braucht Strom. Wird nach einer Nacht ein zerstörtes Panel zusammen mit dem Schild neu gebaut, kann der Schild zuerst an der Reihe sein und am Energiebudget scheitern. Abhilfe: `depends_on = [station_solar_array.east]`.

## Bauen und testen

```bash
go build -ldflags "-X main.version=0.1.0" -o terraform-provider-station .
```

```bash
./test-e2e.sh
```

`test-e2e.sh` baut Provider und Welt-API, startet die Welt mit Seed 1 und spielt mit echtem `tofu` durch: Bestand importieren, Schild bauen, Energiefehler, eine Nacht schlafen, Drift erkennen, wiederaufbauen, abbauen. Danach Kapitel 3 aus `e2e/ferry/main.tf`: Passagierliste über einen zweiten Provider, Kojen mit `for_each`, Andocken, einer fliegt zurück, Schildtausch auf Mk2 mit `create_before_destroy` ohne Staubtreffer. Die Fähre steuert der Test über die Entwickler-Route der Welt-API (`DRIFT_DEV=1`). Er braucht `go` und `tofu`, aber kein Netz. Das Beispiel dafür liegt in `e2e/main.tf`.
