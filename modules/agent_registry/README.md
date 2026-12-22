# Agent Registry

This module registers approved Google APIs, custom third-party endpoints, and Model Context Protocol (MCP) servers in Google Cloud Agent Registry so they can be discovered and governed by the Agent Gateway.

## Resources configured in this module

- Google API service registrations with global, mTLS, locational, locational mTLS, and regional (REP) endpoint variants (`google_agent_registry_service`)
- Custom (non-Google) service endpoint registrations (`google_agent_registry_service`)
- MCP server service registrations with inline `TOOL_SPEC` definitions loaded from `toolspec.json` files (`google_agent_registry_service`)
- Plan-time input validation preconditions verifying DNS domain, Cloud Run URL mappings, and `toolspec.json` file existence (`terraform_data`)

## References

- [Model Context Protocol (MCP) specification](https://modelcontextprotocol.io/)
- [Vertex AI Agent Builder overview](https://cloud.google.com/products/agent-builder)

## Usage

```hcl
module "agent_registry" {
  source = "../../modules/agent_registry"

  project_id              = "<PROJECT-ID>"
  location                = "us-central1"
  mcp_url_mode            = "internal_lb"
  mcp_internal_dns_domain = "mcp-server.internal."

  mcp_servers = {
    legacy-dms = {
      display_name   = "Legacy DMS"
      description    = "Document Management System MCP server"
      tool_spec_path = "${path.module}/src/legacy-dms/toolspec.json"
    }
  }
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| custom\_services | List of custom services to register | <pre>list(object({<br>    id           = string<br>    display_name = string<br>    url          = string<br>    description  = optional(string)<br>  }))</pre> | <pre>[<br>  {<br>    "display_name": "Github",<br>    "id": "github",<br>    "url": "https://github.com"<br>  }<br>]</pre> | no |
| google\_apis | Map of Google API IDs to their display names to register with all regional/mtls variants | `map(string)` | <pre>{<br>  "agentregistry": "Agent Registry",<br>  "aiplatform": "Vertex AI Platform",<br>  "cloudresourcemanager": "Cloud Resource Manager",<br>  "discoveryengine": "Discovery Engine",<br>  "global-discoveryengine": "Global Discovery Engine",<br>  "iamcredentials": "IAM Credentials",<br>  "iap": "Identity-Aware Proxy",<br>  "logging": "Logging",<br>  "monitoring": "Monitoring",<br>  "oauth2": "OAuth2",<br>  "telemetry": "Telemetry",<br>  "trace": "Trace"<br>}</pre> | no |
| location | The GCP location for the Agent Registry | `string` | n/a | yes |
| mcp\_internal\_dns\_domain | Internal DNS domain for MCP services (e.g. 'mcp-server.internal.' or 'mcp-server.internal'). Trailing dot is stripped before constructing URLs. Required when mcp\_url\_mode = 'internal\_lb'. | `string` | `null` | no |
| mcp\_servers | Map of MCP service name -> registration metadata. The map key becomes the Agent Registry service ID. Every entry must set tool\_spec\_path to an existing toolspec.json (validated at plan time); display\_name defaults to the map key when null. | <pre>map(object({<br>    display_name   = optional(string)<br>    description    = optional(string)<br>    tool_spec_path = optional(string)<br>  }))</pre> | `{}` | no |
| mcp\_service\_urls | Map of MCP service name -> *.run.app URL. Pass module.mcp\_services.service\_urls. Required when mcp\_url\_mode = 'cloud\_run'; must contain a URL for every key in mcp\_servers. | `map(string)` | `{}` | no |
| mcp\_url\_mode | URL strategy for MCP server registration. 'internal\_lb' registers https://<key>.<mcp\_internal\_dns\_domain> (the canonical private hostname fronted by the MCP internal LB). 'cloud\_run' registers the *.run.app URL from mcp\_service\_urls. | `string` | `"internal_lb"` | no |
| project\_id | The GCP project ID | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| service\_ids | Map of registered Agent Registry service resource IDs, keyed by service\_id. |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
