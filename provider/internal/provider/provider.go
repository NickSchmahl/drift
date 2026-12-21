// Package provider implements the OpenTofu provider drift/station.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/NickSchmahl/drift/provider/internal/client"
)

// DefaultEndpoint is used when neither the endpoint attribute nor DRIFT_API is set.
const DefaultEndpoint = "http://localhost:8080"

type stationProvider struct {
	version string
}

var _ provider.ProviderWithFunctions = &stationProvider{}

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
}

// New returns the provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &stationProvider{version: version} }
}

func (p *stationProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "station"
	resp.Version = p.version
}

func (p *stationProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Verwaltet die Hardware der Raumstation Drift über die Welt-API.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "Adresse der Welt-API. Standard: Umgebungsvariable DRIFT_API, sonst " + DefaultEndpoint + ".",
			},
		},
	}
}

func (p *stationProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := os.Getenv("DRIFT_API")
	if !cfg.Endpoint.IsNull() && !cfg.Endpoint.IsUnknown() {
		endpoint = cfg.Endpoint.ValueString()
	}
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	c := client.New(endpoint)
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *stationProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{newModuleResource, newSolarArrayResource, newShieldResource,
		newAirlockResource, newBerthResource}
}

func (p *stationProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newManifestDataSource}
}

func (p *stationProvider) Functions(_ context.Context) []func() function.Function {
	return []func() function.Function{newPowerFor}
}
