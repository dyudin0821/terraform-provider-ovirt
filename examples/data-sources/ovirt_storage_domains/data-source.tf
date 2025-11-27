data "ovirt_storage_domains" "nfs" {
  name = "nfs-storage"
}

# Get all storage domains
data "ovirt_storage_domains" "all" {}

output "storage_domain_ids" {
  value = [for sd in data.ovirt_storage_domains.all.storage_domains : sd.id]
}

# Use in disk resource
resource "ovirt_disk" "example" {
  storage_domain_id = data.ovirt_storage_domains.nfs.storage_domains[0].id
  format            = "cow"
  size              = 10737418240
}
