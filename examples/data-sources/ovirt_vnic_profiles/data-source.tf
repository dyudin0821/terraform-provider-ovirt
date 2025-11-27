data "ovirt_vnic_profiles" "management" {
  name = "ovirtmgmt"
}

# Get all VNIC profiles
data "ovirt_vnic_profiles" "all" {}

# Filter by network ID
data "ovirt_vnic_profiles" "by_network" {
  network_id = data.ovirt_networks.example.networks[0].id
}

# Use in NIC resource
resource "ovirt_nic" "vm_nic" {
  vm_id           = ovirt_vm.example.id
  vnic_profile_id = data.ovirt_vnic_profiles.management.vnic_profiles[0].id
  name            = "eth0"
}

output "vnic_profile_ids" {
  value = [for profile in data.ovirt_vnic_profiles.all.vnic_profiles : profile.id]
}
