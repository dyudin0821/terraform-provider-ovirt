data "ovirt_storage_domains" "iso" {
  name = "iso-domain"
}

# Get all files in storage domain
data "ovirt_storage_domain_files" "all_isos" {
  storage_domain_id = data.ovirt_storage_domains.iso.storage_domains[0].id
}

# Filter by file name
data "ovirt_storage_domain_files" "centos_iso" {
  storage_domain_id = data.ovirt_storage_domains.iso.storage_domains[0].id
  name              = "CentOS-8-Stream-x86_64-latest-dvd1.iso"
}

# Use with fail_on_empty to ensure file exists
data "ovirt_storage_domain_files" "required_iso" {
  storage_domain_id = data.ovirt_storage_domains.iso.storage_domains[0].id
  name              = "required.iso"
  fail_on_empty     = true
}

# Force refresh from storage
data "ovirt_storage_domain_files" "refreshed" {
  storage_domain_id = data.ovirt_storage_domains.iso.storage_domains[0].id
  refresh           = true
}

# Use file ID in CDROM attachment
resource "ovirt_cdrom_attachment" "vm_cdrom" {
  vm_id   = ovirt_vm.example.id
  file_id = data.ovirt_storage_domain_files.centos_iso.files[0].id
}

output "all_file_names" {
  value = [for file in data.ovirt_storage_domain_files.all_isos.files : file.name]
}

output "centos_file_id" {
  value = length(data.ovirt_storage_domain_files.centos_iso.files) > 0 ? data.ovirt_storage_domain_files.centos_iso.files[0].id : null
}
