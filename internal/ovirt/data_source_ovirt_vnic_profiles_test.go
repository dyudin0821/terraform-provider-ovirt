package ovirt

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestVNICProfilesDataSource(t *testing.T) {
	p := newProvider(newTestLogger(t))
	vnicProfileID := p.getTestHelper().GetVNICProfileID()

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_vnic_profiles" "all" {}

		output "vnic_profile_ids" {
			value = data.ovirt_vnic_profiles.all.vnic_profiles.*.id
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: func(s *terraform.State) error {
						vnicProfileIDs := s.RootModule().Outputs["vnic_profile_ids"].Value.([]interface{})
						if len(vnicProfileIDs) == 0 {
							return fmt.Errorf("no VNIC profiles found")
						}

						// Verify that the test VNIC profile is in the list
						found := false
						for _, id := range vnicProfileIDs {
							if id.(string) == string(vnicProfileID) {
								found = true
								break
							}
						}
						if !found {
							return fmt.Errorf("test VNIC profile %s not found in results", vnicProfileID)
						}
						return nil
					},
				},
			},
		},
	)
}

func TestVNICProfilesDataSourceFilterByName(t *testing.T) {
	p := newProvider(newTestLogger(t))

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_vnic_profiles" "filtered" {
			name = "test"
		}

		output "filtered_count" {
			value = length(data.ovirt_vnic_profiles.filtered.vnic_profiles)
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: func(s *terraform.State) error {
						// Just verify the data source executes without error
						return nil
					},
				},
			},
		},
	)
}
