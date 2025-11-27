package ovirt

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestStorageDomainFilesDataSource(t *testing.T) {
	p := newProvider(newTestLogger(t))
	storageDomainID := p.getTestHelper().GetStorageDomainID()

	config := fmt.Sprintf(`
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_storage_domain_files" "all" {
			storage_domain_id = "%s"
		}

		output "file_count" {
			value = length(data.ovirt_storage_domain_files.all.files)
		}`, storageDomainID)

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check:  resource.TestCheckResourceAttrSet("data.ovirt_storage_domain_files.all", "files.#"),
				},
			},
		},
	)
}

func TestStorageDomainFilesDataSourceWithFilter(t *testing.T) {
	p := newProvider(newTestLogger(t))
	storageDomainID := p.getTestHelper().GetStorageDomainID()

	config := fmt.Sprintf(`
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_storage_domain_files" "filtered" {
			storage_domain_id = "%s"
			name = "test.iso"
		}`, storageDomainID)

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check:  resource.TestCheckResourceAttrSet("data.ovirt_storage_domain_files.filtered", "files.#"),
				},
			},
		},
	)
}
