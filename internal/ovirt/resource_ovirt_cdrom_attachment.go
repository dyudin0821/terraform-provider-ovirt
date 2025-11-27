package ovirt

import (
	"context"
	"fmt"

	ovirtclient "github.com/dyudin0821/go-ovirt-client/v3"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var cdromAttachmentSchema = map[string]*schema.Schema{
	"id": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "ID of the CDROM attachment.",
	},
	"vm_id": {
		Type:             schema.TypeString,
		Required:         true,
		Description:      "ID of the VM the CDROM should be attached to.",
		ForceNew:         true,
		ValidateDiagFunc: validateUUID,
	},
	"file_id": {
		Type:        schema.TypeString,
		Required:    true,
		Description: "ID of the ISO file to attach to the VM as CDROM. Leave empty to eject the CDROM.",
	},
	"file_name": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Name of the ISO file attached to the CDROM.",
	},
}

func (p *provider) cdromAttachmentResource() *schema.Resource {
	return &schema.Resource{
		CreateContext: p.cdromAttachmentCreate,
		ReadContext:   p.cdromAttachmentRead,
		UpdateContext: p.cdromAttachmentUpdate,
		DeleteContext: p.cdromAttachmentDelete,
		Importer: &schema.ResourceImporter{
			StateContext: p.cdromAttachmentImport,
		},
		Schema: cdromAttachmentSchema,
		Description: `The ovirt_cdrom_attachment resource attaches an ISO file to a VM as a CDROM.

This resource allows you to manage CDROM attachments (ISO files) for virtual machines.`,
	}
}

func (p *provider) cdromAttachmentCreate(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	vmID := data.Get("vm_id").(string)
	fileID := data.Get("file_id").(string)

	cdrom, err := client.AttachCDROM(
		ovirtclient.VMID(vmID),
		fileID,
	)
	if err != nil {
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Failed to attach CDROM.",
				Detail:   err.Error(),
			},
		}
	}

	return cdromAttachmentResourceUpdate(cdrom, data)
}

func (p *provider) cdromAttachmentRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	vmID := data.Get("vm_id").(string)
	cdromID := ovirtclient.CDROMID(data.Id())

	cdrom, err := client.GetCDROM(
		ovirtclient.VMID(vmID),
		cdromID,
	)
	if err != nil {
		if isNotFound(err) {
			data.SetId("")
			return nil
		}
		return errorToDiags("read CDROM attachment", err)
	}

	return cdromAttachmentResourceUpdate(cdrom, data)
}

func (p *provider) cdromAttachmentUpdate(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	vmID := data.Get("vm_id").(string)
	cdromID := ovirtclient.CDROMID(data.Id())
	fileID := data.Get("file_id").(string)

	cdrom, err := client.ChangeCDROM(
		ovirtclient.VMID(vmID),
		cdromID,
		fileID,
	)
	if err != nil {
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Failed to update CDROM.",
				Detail:   err.Error(),
			},
		}
	}

	return cdromAttachmentResourceUpdate(cdrom, data)
}

func (p *provider) cdromAttachmentDelete(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	vmID := data.Get("vm_id").(string)
	cdromID := ovirtclient.CDROMID(data.Id())

	_, err := client.EjectCDROM(ovirtclient.VMID(vmID), cdromID)
	if err != nil {
		if isNotFound(err) {
			data.SetId("")
			return nil
		}
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  fmt.Sprintf("Failed to eject CDROM from VM %s", vmID),
				Detail:   err.Error(),
			},
		}
	}
	data.SetId("")
	return nil
}

func (p *provider) cdromAttachmentImport(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) ([]*schema.ResourceData, error) {
	client := p.client.WithContext(ctx)
	// For import, the ID should be in format "vmID:cdromID"
	// For now, we'll just use vmID and list CDROMs to get the first one
	vmID := data.Id()

	cdroms, err := client.ListCDROMs(ovirtclient.VMID(vmID))
	if err != nil {
		return nil, fmt.Errorf("failed to list CDROMs for VM %s (%w)", vmID, err)
	}

	if len(cdroms) == 0 {
		return nil, fmt.Errorf("no CDROMs found for VM %s", vmID)
	}

	// Use the first CDROM
	cdrom := cdroms[0]

	if err := data.Set("vm_id", vmID); err != nil {
		return nil, fmt.Errorf("failed to set vm_id (%w)", err)
	}

	d := cdromAttachmentResourceUpdate(cdrom, data)
	if err := diagsToError(d); err != nil {
		return nil, fmt.Errorf("failed to import CDROM attachment for VM %s (%w)", vmID, err)
	}

	return []*schema.ResourceData{data}, nil
}

// nolint:U1000 // Used internally by CRUD operations
func cdromAttachmentResourceUpdate(cdrom ovirtclient.CDROM, data *schema.ResourceData) diag.Diagnostics {
	diags := diag.Diagnostics{}
	data.SetId(string(cdrom.ID()))

	fileID := cdrom.FileID()
	if fileID != "" {
		diags = setResourceField(data, "file_id", fileID, diags)
	}

	fileName := cdrom.FileName()
	if fileName != "" {
		diags = setResourceField(data, "file_name", fileName, diags)
	}

	return diags
}
