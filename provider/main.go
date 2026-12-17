// Command terraform-provider-station is the OpenTofu provider drift/station.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/NickSchmahl/drift/provider/internal/provider"
)

// version is set at build time: -ldflags "-X main.version=0.1.0".
var version = "dev"

func main() {
	debug := flag.Bool("debug", false, "mit Debugger starten (siehe Terraform Plugin Framework)")
	flag.Parse()
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.opentofu.org/drift/station",
		Debug:   *debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
