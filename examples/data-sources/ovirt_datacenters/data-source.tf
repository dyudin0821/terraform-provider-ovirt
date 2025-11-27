data "ovirt_datacenters" "example" {
  name = "Default"
}

# Get all datacenters
data "ovirt_datacenters" "all" {}

output "datacenter_ids" {
  value = [for dc in data.ovirt_datacenters.example.datacenters : dc.id]
}
