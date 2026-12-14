package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netradns/terraform-provider-netra/internal/client"
)

var _ resource.Resource = &dnsRecordResource{}
var _ resource.ResourceWithImportState = &dnsRecordResource{}

// NewDNSRecordResource returns a new netra_dns_record resource.
func NewDNSRecordResource() resource.Resource { return &dnsRecordResource{} }

type dnsRecordResource struct{ client *client.Client }

type dnsRecordModel struct {
	ID       types.String `tfsdk:"id"`
	Domain   types.String `tfsdk:"domain"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	Value    types.String `tfsdk:"value"`
	TTL      types.Int64  `tfsdk:"ttl"`
	Priority types.Int64  `tfsdk:"priority"`
	// ChangeTicket is sent with every change (create, update, delete).
	ChangeTicket types.String `tfsdk:"change_ticket"`
}

func (r *dnsRecordResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_record"
}

func (r *dnsRecordResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a DNS record in Netra. Changes are applied immediately via the configured DNS provider — no approval queue. A change outside a Netra maintenance window is applied when the window opens.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Netra request ID for this record.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "DNS zone name, e.g. `corp.local`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Record name relative to the zone, e.g. `app` or `@` for the zone apex.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Record type: `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `SRV`, `PTR`, or `NS`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"value": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Record value, e.g. an IPv4 address for A records.",
			},
			"ttl": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Time-to-live in seconds. Defaults to `3600`.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"priority": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Priority for MX and SRV records.",
			},
			"change_ticket": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Change ticket reference (e.g. a ServiceNow CR or Jira key), sent with every create, update and delete. Required when Netra's Settings → Change Management requires a ticket for the domain, unless pipelines and Terraform may make standard changes.",
			},
		},
	}
}

func (r *dnsRecordResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

// heldDetail explains a change Netra holds for its maintenance window.
func heldDetail(result *client.ApplyResponse) string {
	return fmt.Sprintf("Netra approved request %d and holds it until the maintenance window opens; it is applied then. %s", result.ID, result.Error)
}

// ticketOf returns the change_ticket attribute, or "" when it is not set.
func ticketOf(v types.String) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return v.ValueString()
}

// priorityOf returns the priority attribute, or nil when it is not set.
func priorityOf(v types.Int64) *int64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	p := v.ValueInt64()
	return &p
}

func (r *dnsRecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dnsRecordModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ttl := int(plan.TTL.ValueInt64())
	if ttl == 0 {
		ttl = 3600
	}

	applyReq := client.ApplyRequest{
		Domain: plan.Domain.ValueString(),
		Name:   plan.Name.ValueString(),
		Type:   strings.ToUpper(plan.Type.ValueString()),
		Value:  plan.Value.ValueString(),
		TTL:    ttl,
		Action: "create",
		ChangeTicket: ticketOf(plan.ChangeTicket),
	}
	if !plan.Priority.IsNull() && !plan.Priority.IsUnknown() {
		p := int(plan.Priority.ValueInt64())
		applyReq.Priority = &p
	}

	result, err := r.client.ApplyDNS(ctx, applyReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create DNS record", err.Error())
		return
	}
	if result.Held {
		resp.Diagnostics.AddWarning("DNS record held for the maintenance window", heldDetail(result))
	}

	plan.ID  = types.StringValue(strconv.Itoa(result.ID))
	plan.TTL = types.Int64Value(int64(ttl))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dnsRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dnsRecordModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Look up the domain ID by name
	domainID, err := r.client.GetDomainByName(ctx, state.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to look up domain", err.Error())
		return
	}
	if domainID == 0 {
		// Domain no longer exists in Netra — resource was deleted externally
		resp.State.RemoveResource(ctx)
		return
	}

	// Fetch all records for this domain from the zone browser
	records, err := r.client.GetDomainRecords(ctx, domainID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read zone records", err.Error())
		return
	}

	// Find the matching record by name + type + value, allowing for the
	// way DNS servers list values (match.go).
	recordName := state.Name.ValueString()
	recordType := strings.ToUpper(state.Type.ValueString())
	recordValue := state.Value.ValueString()

	var found *client.ZoneRecord
	for i := range records {
		if recordMatches(records[i].RecordName, records[i].RecordType, records[i].Value, recordName, recordType, recordValue, priorityOf(state.Priority)) {
			found = &records[i]
			break
		}
	}

	if found == nil {
		// Not in Netra's zone snapshot. The snapshot is refreshed by zone
		// sync, so a record created a moment ago, or a change held for a
		// maintenance window, is not in it yet. Removing the resource here
		// made the next apply create the record a second time, so the state
		// is kept; a record deleted outside Terraform is recreated with
		// terraform apply -replace.
		if len(records) > 0 {
			resp.Diagnostics.AddWarning(
				"DNS record not in Netra's zone snapshot",
				fmt.Sprintf("No %s record %q with value %q is in Netra's last snapshot of zone %q. It may not be synced yet. Terraform keeps it in state; if it was deleted outside Terraform, recreate it with terraform apply -replace=<resource address>.", recordType, recordName, recordValue, state.Domain.ValueString()),
			)
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}

	// Update state with live values (TTL might have changed externally)
	state.TTL = types.Int64Value(int64(found.TTL))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dnsRecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan dnsRecordModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ttl := int(plan.TTL.ValueInt64())
	if ttl == 0 {
		ttl = 3600
	}

	applyReq := client.ApplyRequest{
		Domain: plan.Domain.ValueString(),
		Name:   plan.Name.ValueString(),
		Type:   strings.ToUpper(plan.Type.ValueString()),
		Value:  plan.Value.ValueString(),
		TTL:    ttl,
		Action: "update",
		ChangeTicket: ticketOf(plan.ChangeTicket),
	}
	if !plan.Priority.IsNull() && !plan.Priority.IsUnknown() {
		p := int(plan.Priority.ValueInt64())
		applyReq.Priority = &p
	}

	result, err := r.client.ApplyDNS(ctx, applyReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update DNS record", err.Error())
		return
	}
	if result.Held {
		resp.Diagnostics.AddWarning("DNS record change held for the maintenance window", heldDetail(result))
	}

	// The id stays the one from Create. The plan already holds it
	// (UseStateForUnknown), and returning a different value fails every
	// update with "Provider produced inconsistent result after apply".
	if plan.ID.IsNull() || plan.ID.IsUnknown() {
		plan.ID = types.StringValue(strconv.Itoa(result.ID))
	}
	plan.TTL = types.Int64Value(int64(ttl))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dnsRecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dnsRecordModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.ApplyDNS(ctx, client.ApplyRequest{
		Domain: state.Domain.ValueString(),
		Name:   state.Name.ValueString(),
		Type:   strings.ToUpper(state.Type.ValueString()),
		Value:  state.Value.ValueString(),
		Action: "delete",
		ChangeTicket: ticketOf(state.ChangeTicket),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete DNS record", err.Error())
		return
	}
	if result.Held {
		resp.Diagnostics.AddWarning("DNS record deletion held for the maintenance window", heldDetail(result))
	}
}

// ImportState allows `terraform import netra_dns_record.example "domain/name/type/value"`
// Example: terraform import netra_dns_record.app "corp.local/app/A/10.0.0.5"
func (r *dnsRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Parse import ID: "domain/name/type/value"
	parts := strings.SplitN(req.ID, "/", 4)
	if len(parts) != 4 {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			`Expected format: "domain/name/type/value" (e.g. "corp.local/app/A/10.0.0.5")`,
		)
		return
	}

	domain := parts[0]
	name := parts[1]
	recordType := strings.ToUpper(parts[2])
	value := parts[3]

	// Look up the domain to verify it exists
	domainID, err := r.client.GetDomainByName(ctx, domain)
	if err != nil {
		resp.Diagnostics.AddError("Failed to look up domain", err.Error())
		return
	}
	if domainID == 0 {
		resp.Diagnostics.AddError("Domain not found", fmt.Sprintf("Domain %q is not managed by Netra", domain))
		return
	}

	// Fetch records and find the matching one
	records, err := r.client.GetDomainRecords(ctx, domainID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read zone records", err.Error())
		return
	}

	var found *client.ZoneRecord
	for i := range records {
		if recordMatches(records[i].RecordName, records[i].RecordType, records[i].Value, name, recordType, value, nil) {
			found = &records[i]
			break
		}
	}

	if found == nil {
		resp.Diagnostics.AddError(
			"Record not found",
			fmt.Sprintf("No %s record for %q with value %q found in zone %q. Import the zone first.", recordType, name, value, domain),
		)
		return
	}

	// Set state from the live record
	state := dnsRecordModel{
		ID:     types.StringValue("imported"),
		Domain: types.StringValue(domain),
		Name:   types.StringValue(name),
		Type:   types.StringValue(recordType),
		Value:  types.StringValue(value),
		TTL:    types.Int64Value(int64(found.TTL)),
		ChangeTicket: types.StringNull(),
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
