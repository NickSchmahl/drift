# Angefangen von MIRA, Stations-KI der Drift-7.
#
# Hier soll die Station als Code stehen: was es geben soll, nicht nur, was es gerade gibt.
# Bisher steht hier nur, mit wem tofu spricht. Der Rest fehlt noch.

terraform {
  required_providers {
    station = {
      source  = "drift/station"
      version = "~> 0.1"
    }
  }
}

# Der Provider spricht mit der Welt-API der Station (Adresse aus $DRIFT_API).
provider "station" {}
