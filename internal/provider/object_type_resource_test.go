package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// planInherited runs the inherited attribute's plan modifiers in order, as the framework does.
func planInherited(t *testing.T, config, state, plan types.Bool) planmodifier.BoolResponse {
	t.Helper()

	r := &objectTypeResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	attribute, ok := schemaResp.Schema.Attributes["inherited"].(schema.BoolAttribute)
	if !ok {
		t.Fatal("inherited is not a bool attribute")
	}

	// An existing resource being updated: neither the whole state nor the plan is null.
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatal("resource schema is not an object type")
	}
	nulls := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, typ := range objectType.AttributeTypes {
		nulls[name] = tftypes.NewValue(typ, nil)
	}
	raw := tftypes.NewValue(objectType, nulls)

	resp := planmodifier.BoolResponse{PlanValue: plan}
	for _, m := range attribute.PlanModifiers {
		req := planmodifier.BoolRequest{
			Path:        path.Root("inherited"),
			Config:      tfsdk.Config{Schema: schemaResp.Schema, Raw: raw},
			Plan:        tfsdk.Plan{Schema: schemaResp.Schema, Raw: raw},
			State:       tfsdk.State{Schema: schemaResp.Schema, Raw: raw},
			ConfigValue: config,
			StateValue:  state,
			PlanValue:   resp.PlanValue,
		}
		m.PlanModifyBool(context.Background(), req, &resp)
	}
	return resp
}

func TestInheritedUnsetOnDescendantKeepsState(t *testing.T) {
	resp := planInherited(t, types.BoolNull(), types.BoolValue(true), types.BoolUnknown())
	if resp.RequiresReplace {
		t.Error("an unset inherited forced replacement")
	}
	if !resp.PlanValue.Equal(types.BoolValue(true)) {
		t.Errorf("plan value = %s, want true from state", resp.PlanValue)
	}
}

func TestInheritedChangedInConfigReplaces(t *testing.T) {
	resp := planInherited(t, types.BoolValue(false), types.BoolValue(true), types.BoolValue(false))
	if !resp.RequiresReplace {
		t.Error("changing inherited in config did not force replacement")
	}
}
