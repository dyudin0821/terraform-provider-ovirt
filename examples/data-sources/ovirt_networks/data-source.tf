data "ovirt_networks" "example" {
  name = "ovirtmgmt"
}

# Get all networks
data "ovirt_networks" "all" {}

output "network_ids" {
  value = [for net in data.ovirt_networks.example.networks : net.id]
}
