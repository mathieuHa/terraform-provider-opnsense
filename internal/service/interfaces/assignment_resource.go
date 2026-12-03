package interfaces

import (
	"context"
	"errors"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &assignmentResource{}
var _ resource.ResourceWithConfigure = &assignmentResource{}
var _ resource.ResourceWithImportState = &assignmentResource{}

func newAssignmentResource() resource.Resource {
	return &assignmentResource{}
}

type assignmentResource struct {
	client opnsense.Client
}

func (r *assignmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interfaces_assignment"
}

func (r *assignmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = assignmentResourceSchema()
}

func (r *assignmentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}
	r.client = opnsense.NewClient(apiClient)
}

func (r *assignmentResource) identifierFor(ctx context.Context, device string) (string, error) {
	rows, err := r.client.Interfaces().AssignmentsSearch(ctx)
	if err != nil {
		return "", err
	}
	for _, row := range rows.Rows {
		if row.Device == device {
			return row.Identifier, nil
		}
	}
	return "", fmt.Errorf("no interface is assigned to device %s", device)
}

func (r *assignmentResource) read(ctx context.Context, id string) (*assignmentResourceModel, error) {
	a, err := r.client.Interfaces().GetAssignment(ctx, id)
	if err != nil {
		return nil, err
	}
	model, err := convertAssignmentStructToSchema(a)
	if err != nil {
		return nil, err
	}
	model.Id = types.StringValue(id)
	return model, nil
}

func (r *assignmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data assignmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Check support before assigning: an error after AddAssignment would taint the new interface, and replacing it strips it from firewall rules
	if assignmentIPConfigured(&data) {
		defaults, err := r.client.Interfaces().GetAssignment(ctx, "")
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read the interface defaults, got error: %s", err))
			return
		}
		if !assignmentIPFieldsSupported(defaults) {
			resp.Diagnostics.AddError("Unsupported OPNsense version", fmt.Sprintf("Unable to assign %s: its IP configuration requires OPNsense 26.7.6 or later", data.Device.ValueString()))
			return
		}
	}

	assignment, err := convertAssignmentSchemaToStruct(&data, nil)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to convert interface %s, got error: %s", data.Device.ValueString(), err))
		return
	}
	_, addErr := r.client.Interfaces().AddAssignment(ctx, assignment)
	id, err := r.identifierFor(ctx, data.Device.ValueString())
	if err != nil {
		if addErr != nil {
			err = addErr
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to assign %s, got error: %s", data.Device.ValueString(), err))
		return
	}

	model, err := r.read(ctx, id)
	if err != nil {
		data.Id = types.StringValue(id)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read interface %s, got error: %s", id, err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
	if addErr != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Interface %s was assigned, but applying it failed: %s", id, addErr))
	}
}

func (r *assignmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data assignmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	model, err := r.read(ctx, data.Id.ValueString())
	if err != nil {
		var notFound *errs.NotFoundError
		if errors.As(err, &notFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read interface %s, got error: %s", data.Id.ValueString(), err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *assignmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data assignmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	current, err := r.client.Interfaces().GetAssignment(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read interface %s, got error: %s", data.Id.ValueString(), err))
		return
	}
	if assignmentIPConfigured(&data) && !assignmentIPFieldsSupported(current) {
		resp.Diagnostics.AddError("Unsupported OPNsense version", fmt.Sprintf("Unable to update interface %s: its IP configuration requires OPNsense 26.7.6 or later", data.Id.ValueString()))
		return
	}

	assignment, err := convertAssignmentSchemaToStruct(&data, current)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to convert interface %s, got error: %s", data.Id.ValueString(), err))
		return
	}
	if err := r.client.Interfaces().UpdateAssignment(ctx, data.Id.ValueString(), assignment); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update interface %s, got error: %s", data.Id.ValueString(), err))
		return
	}

	model, err := r.read(ctx, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read interface %s, got error: %s", data.Id.ValueString(), err))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *assignmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data assignmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := data.Id.ValueString()
	current, err := r.client.Interfaces().GetAssignment(ctx, id)
	if err != nil {
		var notFound *errs.NotFoundError
		if errors.As(err, &notFound) {
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read interface %s, got error: %s", id, err))
		return
	}
	if tools.StringToBool(current.Lock) {
		// The API client sends every field: send the current values, only unlocked
		current.Lock = "0"
		current.Identifier = ""
		if err := r.client.Interfaces().UpdateAssignment(ctx, id, current); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to unlock interface %s, got error: %s", id, err))
			return
		}
	}

	if err := r.client.Interfaces().DeleteAssignment(ctx, id); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete interface %s, got error: %s", id, err))
	}
}

func (r *assignmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
