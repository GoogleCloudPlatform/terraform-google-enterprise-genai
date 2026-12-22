# Machine Learning Cloud DNS Notebooks Service Endpoints

This module configures [Cloud DNS](https://cloud.google.com/dns/docs/overview) private zones for Vertex AI Workbench Notebooks service endpoints to resolve to a custom Private Service Connect (PSC) IP address.

## DNS zones configured in this module

- `*.notebooks.cloud.google.com`
- `*.notebooks.googleusercontent.com`
- `*.kernels.googleusercontent.com`

## References

- [Private Service Connect for Google APIs](https://cloud.google.com/vpc/docs/private-service-connect-endpoints-overview)
- [Cloud DNS private zones](https://cloud.google.com/dns/docs/zones/zones-overview#private_zones)

## Usage

```hcl
module "ml_dns_notebooks" {
  source = "../../modules/ml_dns_notebooks"

  project_id                         = "<PROJECT-ID>"
  private_service_connect_ip         = "10.0.0.2"
  private_visibility_config_networks = [module.networking.network_self_link]

  zone_names = {
    notebooks_googleusercontent_zone = "notebooks-googleusercontent"
    kernels_googleusercontent_zone   = "kernels-googleusercontent"
    notebooks_cloudgoogle_zone       = "notebooks-cloudgoogle"
  }
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| private\_service\_connect\_ip | Google Private Service Connect IP Address. | `string` | n/a | yes |
| private\_visibility\_config\_networks | List of VPC self links that can see this zone. | `list(string)` | `[]` | no |
| project\_id | Project ID of the project in which Cloud DNS configurations will be made. | `string` | n/a | yes |
| zone\_names | Defines the names of each zone created in the module:<br>  - "notebooks\_googleusercontent\_zone" corresponds to "notebooks.googleusercontent.com." domain zone name.<br>  - "kernels\_googleusercontent\_zone" corresponds to "kernels.googleusercontent.com." domain zone name.<br>  - "notebooks\_cloudgoogle\_zone" corresponds to "notebooks.cloud.google.com." domain zone name. | <pre>object({<br>    notebooks_googleusercontent_zone = string<br>    kernels_googleusercontent_zone   = string<br>    notebooks_cloudgoogle_zone       = string<br>  })</pre> | n/a | yes |

## Outputs

No outputs.

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
