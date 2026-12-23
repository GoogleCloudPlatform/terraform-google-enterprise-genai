# MCP Internal Load Balancer

This module deploys a regional [Internal Application Load Balancer](https://cloud.google.com/load-balancing/docs/l7-internal) fronting Model Context Protocol (MCP) Cloud Run services using a single Serverless Network Endpoint Group (NEG) with URL mask routing (`<service>.<dns_domain>`).

## Resources configured in this module

- Optional internal IP address reservation for the load balancer VIP (`google_compute_address`)
- Regional Serverless NEG with Cloud Run URL mask routing by `Host` header (`google_compute_region_network_endpoint_group`)
- Regional `INTERNAL_MANAGED` backend service with request logging enabled (`google_compute_region_backend_service`)
- Regional URL map and HTTPS target proxy supporting Compute Engine SSL certificates or Certificate Manager certificates (`google_compute_region_url_map`, `google_compute_region_target_https_proxy`)
- Regional `INTERNAL_MANAGED` forwarding rule on TCP port 443 with proxy-only subnet settle wait (`google_compute_forwarding_rule`, `time_sleep`)

## References

- [Regional internal Application Load Balancer overview](https://cloud.google.com/load-balancing/docs/l7-internal)
- [Serverless network endpoint groups overview](https://cloud.google.com/load-balancing/docs/negs/serverless-neg-concepts)

## Usage

```hcl
module "mcp_internal_lb" {
  source = "../../modules/mcp_internal_lb"

  project_id             = "<PROJECT-ID>"
  region                 = "us-central1"
  name_prefix            = "enterprise"
  network_self_link      = module.networking.network_self_link
  subnet_self_link       = module.networking.agent_gateway_subnet_self_link
  proxy_subnet_self_link = module.networking.proxy_subnet_self_link
  dns_domain             = "mcp-server.internal."
  ssl_certificate_id     = module.certificates.ssl_certificate_id
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| create\_address | Whether to create a new internal IP address for the LB. Set to false if internal\_ip\_address is provided. | `bool` | `true` | no |
| dns\_domain | Private DNS domain (with trailing dot) hosting the per-service A records, e.g. 'mcp-server.internal.'. The URL mask uses '<service>.<dns\_domain\_no\_dot>'. | `string` | n/a | yes |
| forwarding\_rule\_subnet\_self\_link | Self link of the subnet to bind the forwarding rule to. Defaults to subnet\_self\_link. Override when the LB VIP is allocated from a different subnet (e.g. an Agent Gateway co-location subnet). | `string` | `null` | no |
| internal\_ip\_address | Existing internal IP address to use as the LB VIP. If null a new one is allocated in subnet\_self\_link. | `string` | `null` | no |
| labels | Labels to apply to LB resources that support them | `map(string)` | `{}` | no |
| name\_prefix | Prefix for resource names | `string` | n/a | yes |
| network\_self\_link | Self link of the VPC network | `string` | n/a | yes |
| project\_id | The GCP project ID | `string` | n/a | yes |
| protocol | LB front-end protocol: HTTP or HTTPS. HTTPS auto-generates a self-signed cert for *.<dns\_domain>. | `string` | `"HTTPS"` | no |
| proxy\_only\_settle\_duration | Wait after the proxy-only subnet exists before creating the INTERNAL\_MANAGED forwarding rule. Subnet READY != Envoy ready; skipping this hangs or 503s the GCE insert. | `string` | `"15m"` | no |
| proxy\_subnet\_self\_link | Self link of the REGIONAL\_MANAGED\_PROXY subnet. Used to gate forwarding rule creation until regional Envoy is ready after VPC/proxy-subnet (re)create. | `string` | n/a | yes |
| region | The GCP region for the regional internal Application LB | `string` | n/a | yes |
| ssl\_certificate\_id | Existing SSL certificate ID to use for the HTTPS proxy. If provided, self-signed cert generation is skipped. | `string` | `null` | no |
| subnet\_self\_link | Self link of the subnet that hosts the LB internal IP. Also used as the forwarding rule's subnetwork unless forwarding\_rule\_subnet\_self\_link is set. | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| forwarding\_rule\_id | ID of the LB forwarding rule |
| ip\_address | Internal IP address that fronts the MCP services LB |
| url\_mask | URL mask configured on the Serverless NEG |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
