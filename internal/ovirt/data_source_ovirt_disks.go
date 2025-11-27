package ovirt

import (
	"context"
	"fmt"

	ovirtclient "github.com/dyudin0821/go-ovirt-client/v3"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (p *provider) disksDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: p.disksDataSourceRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Name of the disk to filter by. If not provided, all disks are returned.",
				ValidateDiagFunc: validateNonEmpty,
			},
			"alias": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Alias of the disk to filter by. Can be used together with name filter.",
				ValidateDiagFunc: validateNonEmpty,
			},
			"storage_domain_id": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Filter disks by storage domain ID.",
				ValidateDiagFunc: validateUUID,
			},
			"fail_on_empty": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Fail if no disks with the given filters were found.",
			},
			"disks": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "oVirt identifier for the disk",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the disk.",
						},
						"alias": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Alias of the disk.",
						},
						"storage_domain_ids": {
							Type:        schema.TypeList,
							Computed:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
							Description: "List of storage domain IDs where the disk is located.",
						},
						"format": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Format of the disk (cow or raw).",
						},
						"provisioned_size": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "Provisioned size of the disk in bytes.",
						},
					},
				},
			},
		},
		Description: `List oVirt disks, optionally filtered by name, alias, or storage domain.

This data source can be used to find disk IDs for ISO images or other disks stored in oVirt storage domains.`,
	}
}

func (p *provider) disksDataSourceRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)

	name, hasName := data.GetOk("name")
	alias, hasAlias := data.GetOk("alias")
	storageDomainID, hasStorageDomain := data.GetOk("storage_domain_id")

	var disks []ovirtclient.Disk
	var err error

	// If we have a name filter, use ListDisksByAlias for better performance and error handling
	if hasName {
		disks, err = client.ListDisksByAlias(name.(string))
		if err != nil {
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Error,
					Summary:  "Failed to list disks by name",
					Detail:   fmt.Sprintf("Error: %v", err),
				},
			}
		}
	} else if hasAlias {
		// Alias is the same as name in oVirt
		disks, err = client.ListDisksByAlias(alias.(string))
		if err != nil {
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Error,
					Summary:  "Failed to list disks by alias",
					Detail:   fmt.Sprintf("Error: %v", err),
				},
			}
		}
	} else {
		// List all disks - this may fail for disks with incomplete metadata
		disks, err = client.ListDisks()
		if err != nil {
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Error,
					Summary:  "Failed to list disks",
					Detail: fmt.Sprintf(
						"Failed to retrieve disk list. Some disks may have incomplete metadata. "+
							"Try filtering by name to avoid this issue. Error: %v", err),
				},
			}
		}
	}

	var result []map[string]interface{}

	for _, disk := range disks {
		// Apply storage domain filter if specified
		if hasStorageDomain {
			found := false
			targetID := ovirtclient.StorageDomainID(storageDomainID.(string))
			for _, sdID := range disk.StorageDomainIDs() {
				if sdID == targetID {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Convert storage domain IDs to string slice
		sdIDs := make([]string, len(disk.StorageDomainIDs()))
		for i, sdID := range disk.StorageDomainIDs() {
			sdIDs[i] = string(sdID)
		}

		// Get provisioned size, default to 0 if not available
		provisionedSize := uint64(0)
		if disk.ProvisionedSize() > 0 {
			provisionedSize = disk.ProvisionedSize()
		}

		result = append(
			result, map[string]interface{}{
				"id":                 string(disk.ID()),
				"name":               disk.Alias(), // In oVirt, Alias is typically used as the display name
				"alias":              disk.Alias(),
				"storage_domain_ids": sdIDs,
				"format":             string(disk.Format()),
				"provisioned_size":   int(provisionedSize),
			},
		)
	}

	// Set ID based on filters
	idParts := []string{}
	if hasName {
		idParts = append(idParts, fmt.Sprintf("name=%s", name.(string)))
	}
	if hasAlias {
		idParts = append(idParts, fmt.Sprintf("alias=%s", alias.(string)))
	}
	if hasStorageDomain {
		idParts = append(idParts, fmt.Sprintf("sd=%s", storageDomainID.(string)))
	}

	if len(idParts) > 0 {
		data.SetId(fmt.Sprintf("disks[%s]", idParts))
	} else {
		data.SetId("disks[all]")
	}

	if err := data.Set("disks", result); err != nil {
		return errorToDiags("set disks", err)
	}

	if data.Get("fail_on_empty").(bool) && len(result) == 0 {
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "No disks found",
				Detail:   "No disks found matching the specified filters.",
			},
		}
	}

	return nil
}
