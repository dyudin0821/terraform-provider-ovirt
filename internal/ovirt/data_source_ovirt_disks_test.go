package ovirt

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestDisksDataSource(t *testing.T) {
	p := newProvider(newTestLogger(t))

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_disks" "all" {}

		output "disk_ids" {
			value = data.ovirt_disks.all.disks.*.id
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: func(s *terraform.State) error {
						diskIDs := s.RootModule().Outputs["disk_ids"].Value.([]interface{})
						if len(diskIDs) == 0 {
							return fmt.Errorf("no disks found")
						}
						return nil
					},
				},
			},
		},
	)
}

func TestDisksDataSourceWithFilter(t *testing.T) {
	p := newProvider(newTestLogger(t))
	storageDomainID := p.getTestHelper().GetStorageDomainID()

	config := fmt.Sprintf(`
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_disks" "filtered" {
			storage_domain_id = "%s"
		}

		output "disk_count" {
			value = length(data.ovirt_disks.filtered.disks)
		}`, storageDomainID)

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check:  resource.TestCheckResourceAttrSet("data.ovirt_disks.filtered", "disks.#"),
				},
			},
		},
	)
}

func TestDisksDataSourceWithNameFilter(t *testing.T) {
	p := newProvider(newTestLogger(t))

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_disks" "by_name" {
			name = "test-disk"
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check:  resource.TestCheckResourceAttrSet("data.ovirt_disks.by_name", "disks.#"),
				},
			},
		},
	)
}
