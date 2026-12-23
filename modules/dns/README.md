# Cloud DNS

This module manages [Cloud DNS](https://cloud.google.com/dns/docs/overview) certificate validation records in an existing public managed zone and provisions a private Cloud DNS managed zone for internal gateways attached to the specified VPC networks.

## Resources configured in this module

- Lookup of an existing public Cloud DNS managed zone (`data.google_dns_managed_zone`)
- DNS-01 certificate validation record sets for regional Certificate Manager authorizations (`google_dns_record_set`)
- Private Cloud DNS managed zone attached to VPC networks for internal gateway routing (`terraform-google-modules/cloud-dns/google`)

## References

- [Cloud DNS overview](https://cloud.google.com/dns/docs/overview)
- [Cloud DNS private zones](https://cloud.google.com/dns/docs/zones/zones-overview#private_zones)

## Usage

```hcl
module "dns" {
  source = "../../modules/dns"

  project_id      = "<PROJECT-ID>"
  dns_zone_domain = "example.com."
  vpc_self_links  = [module.networking.network_self_link]

  certificate_dns_authorizations_regional = module.certificates.regional_dns_authorizations
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| certificate\_dns\_authorizations\_regional | DNS authorizations from regional certificates module (output from module.certificates.regional\_dns\_authorizations) | <pre>map(object({<br>    id     = string<br>    domain = string<br>    dns_resource_record = list(object({<br>      name = string<br>      type = string<br>      data = string<br>    }))<br>  }))</pre> | `null` | no |
| certificate\_validation\_ttl | TTL for certificate validation DNS records (in seconds) | `number` | `300` | no |
| dns\_zone\_domain | DNS zone domain (must end with dot, e.g., 'example.com.'). Set to null to skip DNS configuration. | `string` | `null` | no |
| dns\_zone\_name | The name of the existing Cloud DNS managed zone. If null, derived from dns\_zone\_domain. | `string` | `null` | no |
| gateway\_dns\_ttl | TTL for gateway DNS A records (in seconds) | `number` | `300` | no |
| internal\_dns\_domain | Domain for internal DNS zone (must end with dot). If null, will be derived from dns\_zone\_domain as 'internal.{dns\_zone\_domain}' | `string` | `null` | no |
| internal\_dns\_ttl | TTL for internal DNS A records (in seconds) | `number` | `300` | no |
| internal\_dns\_zone\_name | Name of the internal DNS zone | `string` | `"internal-zone"` | no |
| project\_id | GCP project ID | `string` | n/a | yes |
| vpc\_self\_links | List of VPC self links to attach to the private DNS zone | `list(string)` | `[]` | no |

## Outputs

| Name | Description |
|------|-------------|
| certificate\_validation\_records\_count | Number of certificate validation DNS records created |
| dns\_records\_summary | Summary of all DNS records created by this module |
| dns\_zone\_id | ID of the public DNS zone |
| dns\_zone\_name | Name of the public DNS zone |
| dns\_zone\_name\_servers | Name servers for the public DNS zone |
| internal\_dns\_domain | Domain for the internal DNS zone |
| internal\_dns\_zone\_id | ID of the internal DNS zone |
| internal\_dns\_zone\_name | Name of the internal DNS zone |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
