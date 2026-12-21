package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/NickSchmahl/drift/provider/internal/client"
)

// manifestDataSource reads the passenger list of a ship. Only the ferry's on-board system has
// one, so it needs a provider configuration with the ferry's endpoint (provider = station.ferry).
type manifestDataSource struct {
	client *client.Client
}

type manifestModel struct {
	Passengers types.List `tfsdk:"passengers"`
	Cargo      types.List `tfsdk:"cargo"`
	Docked     types.Bool `tfsdk:"docked"`
}

func newManifestDataSource() datasource.DataSource { return &manifestDataSource{} }

func (d *manifestDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_manifest"
}

func (d *manifestDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Die Passagierliste eines Schiffs, gelesen aus seinem Bordsystem. Baut nichts. Braucht einen provider-Block mit dem endpoint des Schiffs.",
		Attributes: map[string]schema.Attribute{
			"passengers": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Namen der Passagiere, die an Bord der Station kommen."},
			"cargo":      schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Was das Schiff geladen hat."},
			"docked":     schema.BoolAttribute{Computed: true, Description: "Ob das Schiff an der Station angedockt hat."},
		},
	}
}

func (d *manifestDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Interner Fehler", fmt.Sprintf("unerwartete Provider-Daten %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *manifestDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	m, err := d.client.Manifest(ctx)
	if err != nil {
		var e *client.APIError
		if errors.As(err, &e) {
			resp.Diagnostics.AddError(e.Summary, e.Detail+" (gefragt: "+d.client.Endpoint+")")
		} else {
			resp.Diagnostics.AddError("Passagierliste nicht lesbar", err.Error())
		}
		return
	}
	passengers, diags := types.ListValueFrom(ctx, types.StringType, nonNil(m.Passengers))
	resp.Diagnostics.Append(diags...)
	cargo, diags := types.ListValueFrom(ctx, types.StringType, nonNil(m.Cargo))
	resp.Diagnostics.Append(diags...)
	out := manifestModel{Passengers: passengers, Cargo: cargo, Docked: types.BoolValue(m.Docked)}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &out)...)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
