data "ovirt_disks" "all" {}

# Filter by name (alias)
data "ovirt_disks" "talos_iso" {
  name = "talos-metal-amd64.iso"
}

# Filter by storage domain
data "ovirt_disks" "in_storage_domain" {
  storage_domain_id = data.ovirt_storage_domains.main.storage_domains[0].id
}

# Combine filters
data "ovirt_disks" "specific_disk" {
  name              = "talos-metal-amd64.iso"
  storage_domain_id = data.ovirt_storage_domains.main.storage_domains[0].id
}

# Use with fail_on_empty to ensure disk exists
data "ovirt_disks" "required_disk" {
  name          = "required-disk.iso"
  fail_on_empty = true
}

# Use disk ID in CDROM attachment
resource "ovirt_cdrom_attachment" "vm_cdrom" {
  vm_id   = ovirt_vm.example.id
  disk_id = data.ovirt_disks.talos_iso.disks[0].id
}

# Output disk information
output "disk_ids" {
  value = [for disk in data.ovirt_disks.all.disks : disk.id]
}

output "first_disk_storage_domains" {
  value = length(data.ovirt_disks.talos_iso.disks) > 0 ? data.ovirt_disks.talos_iso.disks[0].storage_domain_ids : []
}
