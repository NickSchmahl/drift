package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/function"
)

// powerFor is provider::station::power_for(model, strength): the energy a shield draws. The same
// formula as in the world API, so a plan can do the arithmetic before anything is built.
type powerFor struct{}

func newPowerFor() function.Function { return powerFor{} }

func (powerFor) Metadata(_ context.Context, _ function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "power_for"
}

func (powerFor) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:     "Energiebedarf eines Schilds",
		Description: "Wie viel Energie ein Schild eines Modells bei einer Stärke zieht: Mk1 Stärke / 2, Mk2 Stärke * 3 / 4, jeweils aufgerundet.",
		Parameters: []function.Parameter{
			function.StringParameter{Name: "model", Description: "mk1 oder mk2"},
			function.Int64Parameter{Name: "strength", Description: "Stärke 1 bis 100"},
		},
		Return: function.Int64Return{},
	}
}

func (powerFor) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var model string
	var strength int64
	resp.Error = function.ConcatFuncErrors(req.Arguments.Get(ctx, &model, &strength))
	if resp.Error != nil {
		return
	}
	if model != "mk1" && model != "mk2" {
		resp.Error = function.NewArgumentFuncError(0, "model muss mk1 oder mk2 sein, nicht "+model)
		return
	}
	if strength < 1 || strength > 100 {
		resp.Error = function.NewArgumentFuncError(1, "strength muss zwischen 1 und 100 liegen")
		return
	}
	draw := (strength + 1) / 2
	if model == "mk2" {
		draw = (3*strength + 3) / 4
	}
	resp.Error = resp.Result.Set(ctx, draw)
}
