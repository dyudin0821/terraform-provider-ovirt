package ovirt

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestNetworksDataSource(t *testing.T) {
	p := newProvider(newTestLogger(t))

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_networks" "all" {}

		output "network_ids" {
			value = data.ovirt_networks.all.networks.*.id
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: func(s *terraform.State) error {
						networkIDs := s.RootModule().Outputs["network_ids"].Value.([]interface{})
						if len(networkIDs) == 0 {
							return fmt.Errorf("no networks found")
						}
						return nil
					},
				},
			},
		},
	)
}
