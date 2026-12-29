package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type variablesModel struct {
	Params  types.Map `tfsdk:"params"`
	Values  types.Map `tfsdk:"values"`
	Exports types.Map `tfsdk:"exports"`
}

const (
	attrParamsDescription  = "Optional policy parameters sent with the variables request."
	attrValuesDescription  = "Map of variable names to their values."
	attrExportsDescription = "Map of exported variable names to their values. Only variables with an export name are included."
)

func fetchVariables(ctx context.Context, client *apiClient, params types.Map) (types.Map, types.Map, diag.Diagnostics) {
	var diags diag.Diagnostics

	paramValues := map[string]string{}
	if !params.IsNull() && !params.IsUnknown() {
		diags.Append(params.ElementsAs(ctx, &paramValues, false)...)
		if diags.HasError() {
			return types.MapNull(types.StringType), types.MapNull(types.StringType), diags
		}
	}

	variables, err := client.GetVariables(ctx, paramValues)
	if err != nil {
		diags.AddError("Failed to read ezoidc variables", err.Error())
		return types.MapNull(types.StringType), types.MapNull(types.StringType), diags
	}

	values, valueDiags := types.MapValueFrom(ctx, types.StringType, variables.Values)
	diags.Append(valueDiags...)
	exports, exportDiags := types.MapValueFrom(ctx, types.StringType, variables.Exports)
	diags.Append(exportDiags...)

	return values, exports, diags
}

func configureClient(providerData any) (*apiClient, diag.Diagnostics) {
	var diags diag.Diagnostics
	if providerData == nil {
		return nil, diags
	}
	client, ok := providerData.(*apiClient)
	if !ok {
		diags.AddError(
			"Unexpected provider data type",
			"Expected *provider.apiClient, got an unexpected type. Please report this issue to the provider developer.",
		)
		return nil, diags
	}
	return client, diags
}
