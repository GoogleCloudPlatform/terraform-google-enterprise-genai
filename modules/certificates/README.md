# Certificates

This module provisions TLS certificates for internal Model Context Protocol (MCP) endpoints and Agent Gateway, supporting both `self_signed` mode (private Root CA, regional SSL certificate, and Certificate Manager `TrustConfig`) and `public_ca` mode (Google-managed regional [Certificate Manager](https://cloud.google.com/certificate-manager/docs/overview) certificates with DNS-01 authorizations).

## Resources configured in this module

- **Self-signed mode (`tls_mode = "self_signed"`)**:
  - Private Root CA key pair and self-signed Root CA certificate (`tls_private_key`, `tls_self_signed_cert`)
  - MCP server key pair, CSR, and CA-signed leaf certificate (`tls_private_key`, `tls_cert_request`, `tls_locally_signed_cert`)
  - Regional Compute Engine SSL certificate for the Internal Application Load Balancer (`google_compute_region_ssl_certificate`)
  - Regional Certificate Manager `TrustConfig` anchoring the Root CA for Agent Gateway TLS verification (`google_certificate_manager_trust_config`)
- **Public CA mode (`tls_mode = "public_ca"`)**:
  - Regional DNS-01 authorizations for public, internal, and MCP domains (`google_certificate_manager_dns_authorization`)
  - Google-managed regional Certificate Manager certificates for public and internal/MCP domains (`google_certificate_manager_certificate`)

## References

- [Certificate Manager overview](https://cloud.google.com/certificate-manager/docs/overview)
- [DNS authorization in Certificate Manager](https://cloud.google.com/certificate-manager/docs/dns-authorizations)
- [TrustConfig resources](https://cloud.google.com/certificate-manager/docs/reference/certificate-manager/rest/v1/projects.locations.trustConfigs)

## Usage

```hcl
module "certificates" {
  source = "../../modules/certificates"

  project_id  = "<PROJECT-ID>"
  region      = "us-central1"
  name_prefix = "enterprise"
  tls_mode    = "self_signed"

  mcp_dns_names = [
    "mcp-server.internal",
    "*.mcp-server.internal",
  ]
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| ca\_common\_name | Common Name (CN) for the self-signed Root CA | `string` | `"Enterprise MCP Root CA"` | no |
| ca\_early\_renewal\_hours | Hours before expiration to trigger early renewal of the self-signed Root CA. | `number` | `8760` | no |
| ca\_ecdsa\_curve | ECDSA curve for the self-signed Root CA if ca\_private\_key\_algorithm is 'ECDSA'. | `string` | `"P384"` | no |
| ca\_private\_key\_algorithm | Cryptographic algorithm for the self-signed Root CA private key ('RSA' or 'ECDSA'). | `string` | `"RSA"` | no |
| ca\_rsa\_bits | Size of the RSA key in bits for the self-signed Root CA (minimum 2048). | `number` | `4096` | no |
| ca\_validity\_period\_hours | Validity period in hours for the self-signed Root CA (default 10 years) | `number` | `87600` | no |
| cert\_early\_renewal\_hours | Hours before expiration to trigger early renewal of the MCP server certificate. | `number` | `720` | no |
| cert\_ecdsa\_curve | ECDSA curve to use for the MCP server certificate private key if cert\_private\_key\_algorithm is 'ECDSA'. | `string` | `"P256"` | no |
| cert\_private\_key\_algorithm | Cryptographic algorithm for the MCP server certificate private key ('ECDSA' or 'RSA'). | `string` | `"ECDSA"` | no |
| cert\_rsa\_bits | Size of the RSA key in bits for the MCP server certificate if cert\_private\_key\_algorithm is 'RSA'. | `number` | `2048` | no |
| dns\_zone\_domain | DNS zone domain (must end with dot, e.g., 'example.com.'). Required when tls\_mode = 'public\_ca'. | `string` | `null` | no |
| internal\_certificate\_name | Name for the internal certificate covering base domain and wildcard (private endpoints) | `string` | `"internal-certificate-regional"` | no |
| labels | Labels to apply to certificate resources | `map(string)` | `{}` | no |
| mcp\_dns\_names | List of DNS Subject Alternative Names (SANs) for the self-signed MCP server certificate | `list(string)` | `[]` | no |
| name\_prefix | Prefix for certificate resource names | `string` | `"mcp"` | no |
| project\_id | GCP project ID | `string` | n/a | yes |
| public\_ca\_internal\_subdomain | Subdomain prefix for internal regional endpoints in public\_ca mode. | `string` | `"internal"` | no |
| public\_ca\_mcp\_subdomain | Subdomain prefix for MCP endpoints in public\_ca mode. | `string` | `"mcp"` | no |
| region | GCP region for regional certificates | `string` | n/a | yes |
| regional\_certificate\_name | Name for the regional certificate (public domain) | `string` | `"main-certificate-regional"` | no |
| tls\_mode | TLS certificate provisioning mode: 'self\_signed' (default, uses private CA + TrustConfig) or 'public\_ca' (uses Certificate Manager + DNS-01 authorizations with public domain). | `string` | `"self_signed"` | no |
| trust\_config\_name | Optional custom name for the Certificate Manager TrustConfig. If null, derived as '<name\_prefix>-mcp-trust'. | `string` | `null` | no |
| validity\_period\_hours | Validity period in hours for the MCP server certificate (default ~397 days, max 398 days) | `number` | `9528` | no |

## Outputs

| Name | Description |
|------|-------------|
| ca\_cert\_pem | CA root certificate PEM (null if public\_ca mode) |
| certificate\_ids | All certificate IDs in a consistent format |
| dns\_authorizations | All DNS authorizations (regional) |
| domains\_covered | List of domains covered by the certificates |
| global\_certificate\_id | ID of the global certificate for public domain (null) |
| global\_dns\_authorizations | Map of global DNS authorizations for certificate validation (empty) |
| internal\_certificate\_id | ID of the internal certificate |
| internal\_certificate\_name | Name of the internal certificate |
| regional\_certificate\_id | ID of the regional certificate for public domain |
| regional\_certificate\_name | Name of the regional certificate for public domain |
| regional\_dns\_authorizations | Map of regional DNS authorizations for certificate validation |
| ssl\_certificate\_id | ID of the SSL certificate to attach to the MCP Internal Load Balancer |
| trust\_config\_id | ID of the Certificate Manager TrustConfig for Agent Gateway (null if public\_ca mode) |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
