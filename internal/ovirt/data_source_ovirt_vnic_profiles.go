package ovirt

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (p *provider) vnicProfilesDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: p.vnicProfilesDataSourceRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Name of the VNIC profile to filter by. If not provided, all VNIC profiles are returned.",
				ValidateDiagFunc: validateNonEmpty,
			},
			"network_id": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Filter VNIC profiles by network ID.",
				ValidateDiagFunc: validateUUID,
			},
			"fail_on_empty": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Fail if no VNIC profiles with the given name were found.",
			},
			"vnic_profiles": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "oVirt identifier for the VNIC profile",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the VNIC profile.",
						},
						"network_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "ID of the network this VNIC profile belongs to.",
						},
					},
				},
			},
		},
		Description: `List oVirt VNIC profiles, optionally filtered by name or network ID.`,
	}
}

func (p *provider) vnicProfilesDataSourceRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	vnicProfiles, err := client.ListVNICProfiles()
	if err != nil {
		return errorToDiags("list VNIC profiles", err)
	}

	name, hasName := data.GetOk("name")
	networkID, hasNetworkID := data.GetOk("network_id")
	var result []map[string]interface{}

	for _, profile := range vnicProfiles {
		// Apply name filter if specified
		if hasName && profile.Name() != name.(string) {
			continue
		}

		// Apply network_id filter if specified
		if hasNetworkID && string(profile.NetworkID()) != networkID.(string) {
			continue
		}

		result = append(
			result, map[string]interface{}{
				"id":         string(profile.ID()),
				"name":       profile.Name(),
				"network_id": string(profile.NetworkID()),
			},
		)
	}

	// Set ID based on filters
	if hasName && hasNetworkID {
		data.SetId(fmt.Sprintf("%s:%s", name.(string), networkID.(string)))
	} else if hasName {
		data.SetId(name.(string))
	} else if hasNetworkID {
		data.SetId(networkID.(string))
	} else {
		data.SetId("all")
	}

	if err := data.Set("vnic_profiles", result); err != nil {
		return errorToDiags("set vnic_profiles", err)
	}

	if data.Get("fail_on_empty").(bool) && len(result) == 0 {
		nameFilter := "any"
		if hasName {
			nameFilter = name.(string)
		}
		networkFilter := ""
		if hasNetworkID {
			networkFilter = fmt.Sprintf(" for network %s", networkID.(string))
		}
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "No VNIC profiles found",
				Detail:   fmt.Sprintf("No VNIC profiles with the name %s%s found.", nameFilter, networkFilter),
			},
		}
	}
	return nil
}
