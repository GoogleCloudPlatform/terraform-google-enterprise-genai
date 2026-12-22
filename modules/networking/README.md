# Networking

This module provisions the dedicated [VPC network](https://cloud.google.com/vpc/docs/vpc) and regional networking foundations for the Enterprise Agent Platform, including primary, proxy-only (`REGIONAL_MANAGED_PROXY`), Private Service Connect (PSC), PSC Interface, and Agent Gateway co-location subnets, Cloud NAT, firewall rules, and private Cloud DNS zones.

## Resources configured in this module

- Regional VPC network with primary, proxy-only (`REGIONAL_MANAGED_PROXY`), and `PRIVATE_SERVICE_CONNECT` subnets (`terraform-google-modules/network/google`)
- Cloud Router and Cloud NAT gateway for outbound internet access (`google_compute_router`, `google_compute_router_nat`)
- Dedicated PSC Interface subnet, network attachment (`ACCEPT_AUTOMATIC`), and ingress firewall rule (`google_compute_subnetwork`, `google_compute_network_attachment`, `google_compute_firewall`)
- Dedicated Agent Gateway subnet for the Agent Gateway PSC-I network attachment and MCP internal load balancer VIP (`google_compute_subnetwork`)
- Optional private Cloud DNS managed zone for MCP internal services (`terraform-google-modules/cloud-dns/google`)

## References

- [VPC network overview](https://cloud.google.com/vpc/docs/vpc)
- [Private Service Connect interfaces](https://cloud.google.com/vpc/docs/about-private-service-connect-interfaces)
- [Proxy-only subnets for Envoy-based load balancers](https://cloud.google.com/load-balancing/docs/proxy-only-subnets)
- [Cloud NAT overview](https://cloud.google.com/nat/docs/overview)

## Usage

```hcl
module "networking" {
  source = "../../modules/networking"

  project_id  = "<PROJECT-ID>"
  region      = "us-central1"
  vpc_name    = "enterprise-genai-vpc"
  subnet_name = "enterprise-genai-subnet"
  name_prefix = "enterprise"

  mcp_internal_dns_zone = {
    name   = "mcp-server-internal"
    domain = "mcp-server.internal."
  }
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| agent\_gateway\_subnet\_cidr | CIDR for the Agent Gateway dedicated subnet. Must be within RFC1918, min /28. If inside 10.0.0.0/8, must not overlap 10.0.0.0/24, 10.0.1.0/24, or 10.0.2.0/24 (Agent Gateway egress restrictions). | `string` | `"10.20.0.0/28"` | no |
| mcp\_internal\_dns\_zone | Private DNS zone for MCP servers (attached to the VPC). `domain` MUST end with a trailing dot. | <pre>object({<br>    name   = optional(string, "mcp-server-internal")<br>    domain = string<br>  })</pre> | `null` | no |
| name\_prefix | Prefix for resource names | `string` | n/a | yes |
| primary\_subnet\_cidr | CIDR range for the primary subnet | `string` | `"10.0.0.0/20"` | no |
| project\_id | The GCP project ID | `string` | n/a | yes |
| proxy\_subnet\_cidr | CIDR range for the proxy-only subnet | `string` | `"10.9.0.0/24"` | no |
| psc\_interface\_subnet\_cidr | CIDR for the PSC Interface subnet (min /28) | `string` | `"10.11.0.0/28"` | no |
| psc\_subnet\_cidr | CIDR range for the Private Service Connect subnet | `string` | `"10.10.0.0/24"` | no |
| region | The GCP region for resources | `string` | n/a | yes |
| subnet\_name | Name of the primary subnet | `string` | n/a | yes |
| vpc\_name | Name of the VPC network | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| agent\_gateway\_subnet\_cidr | CIDR range of the Agent Gateway dedicated subnet |
| agent\_gateway\_subnet\_id | ID of the Agent Gateway dedicated subnet |
| agent\_gateway\_subnet\_self\_link | Self link of the Agent Gateway dedicated subnet |
| available\_zones | List of available zones in the region |
| mcp\_internal\_dns\_domain | Domain of the MCP servers internal DNS zone (ends with a dot) |
| mcp\_internal\_dns\_zone\_name | Name of the MCP servers internal DNS zone |
| nat\_gateway\_name | Cloud NAT gateway name |
| nat\_router\_name | Cloud Router name |
| network\_id | VPC network ID |
| network\_name | VPC network name |
| network\_self\_link | VPC network self link |
| proxy\_subnet\_id | ID of the proxy-only subnet for internal load balancers |
| proxy\_subnet\_name | Name of the proxy-only subnet |
| proxy\_subnet\_self\_link | Self link of the proxy-only subnet for internal load balancers |
| psc\_interface\_dns\_domain | Domain name for PSC Interface DNS peering (ends with a dot) |
| psc\_interface\_dns\_zone\_name | Name of the PSC Interface private DNS zone |
| psc\_interface\_network\_attachment\_id | Full resource ID of the PSC Interface network attachment |
| psc\_interface\_network\_attachment\_name | Name of the PSC Interface network attachment |
| psc\_interface\_subnet\_self\_link | Self link of the PSC Interface subnet |
| psc\_subnet\_id | ID of the Private Service Connect subnet |
| psc\_subnet\_self\_link | Self link of the Private Service Connect subnet |
| subnet\_id | Primary subnet ID |
| subnet\_name | Primary subnet name |
| subnet\_self\_link | Primary subnet self link |
| subnet\_self\_links | Map of subnet self links |
| subnets | All subnets |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
