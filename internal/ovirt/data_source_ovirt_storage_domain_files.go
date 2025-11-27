package ovirt

import (
	"context"
	"fmt"

	ovirtclient "github.com/dyudin0821/go-ovirt-client/v3"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (p *provider) storageDomainFilesDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: p.storageDomainFilesDataSourceRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Name of the file to filter by. If not provided, all files are returned.",
			},
			"storage_domain_id": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "Storage domain ID where the files are located. Must be an ISO or Export storage domain.",
				ValidateDiagFunc: validateUUID,
			},
			"refresh": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Force refresh of file list from storage. Default: false",
			},
			"fail_on_empty": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Fail if no files with the given name were found.",
			},
			"files": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "oVirt identifier for the file",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the file.",
						},
					},
				},
			},
		},
		Description: `The ovirt_storage_domain_files data source lists ISO/VFD files in an oVirt storage domain, optionally filtered by name.

This data source retrieves actual files from the storage domain and can be used to find file IDs for use with the ovirt_cdrom_attachment resource.`,
	}
}

func (p *provider) storageDomainFilesDataSourceRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	storageDomainID := ovirtclient.StorageDomainID(data.Get("storage_domain_id").(string))
	refresh := data.Get("refresh").(bool)

	// First verify the storage domain exists
	storageDomain, err := client.GetStorageDomain(storageDomainID)
	if err != nil {
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Storage domain not found",
				Detail:   fmt.Sprintf("Storage domain with ID %s was not found or is not accessible. Error: %v", storageDomainID, err),
			},
		}
	}

	files, err := client.ListStorageDomainFiles(storageDomainID, refresh)
	if err != nil {
		// Check storage type to provide a helpful error message
		storageTypeStr := string(storageDomain.StorageType())

		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Failed to list storage domain files",
				Detail: fmt.Sprintf(
					"Failed to list files in storage domain '%s' (ID: %s, Type: %s). "+
						"This data source only works with ISO or Export storage domains. "+
						"The storage domain appears to be a different type (likely 'data', 'image', 'iscsi', 'nfs', etc.). "+
						"Error: %v",
					storageDomain.Name(),
					storageDomainID,
					storageTypeStr,
					err,
				),
			},
		}
	}

	name, hasName := data.GetOk("name")
	var result []map[string]interface{}

	for _, file := range files {
		if !hasName || file.Name() == name.(string) {
			result = append(
				result, map[string]interface{}{
					"id":   string(file.ID()),
					"name": file.Name(),
				},
			)
		}
	}

	if hasName {
		data.SetId(fmt.Sprintf("%s/%s", storageDomainID, name.(string)))
	} else {
		data.SetId(string(storageDomainID))
	}

	if err := data.Set("files", result); err != nil {
		return errorToDiags("set files", err)
	}

	if data.Get("fail_on_empty").(bool) && len(result) == 0 {
		nameFilter := "any"
		if hasName {
			nameFilter = name.(string)
		}
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "No files found",
				Detail:   fmt.Sprintf("No files with the name %s found in storage domain %s.", nameFilter, storageDomainID),
			},
		}
	}

	return nil
}
