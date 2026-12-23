# Agent Gateway

This module configures a Google-managed [Agent Gateway](https://cloud.google.com/service-extensions/docs/overview) (`AGENT_TO_ANYWHERE`) with Private Service Connect (PSC) Interface egress, Identity-Aware Proxy (IAP) request authorization, and optional Model Armor content screening via Service Extensions.

## Resources configured in this module

- Private Service Connect Interface (PSC-I) network attachment in the dedicated Agent Gateway subnet (`google_compute_network_attachment`)
- VPC ingress firewall rule allowing TCP traffic from the Agent Gateway subnet to the MCP Internal Load Balancer port (`google_compute_firewall`)
- Agent Connectivity Template with VPC egress, optional DNS peering, and optional Certificate Manager `TrustConfig` for private CAs (`google_network_services_agent_connectivity_template`)
- Google-managed Agent Gateway bound to the project-local Agent Registry (`google_network_services_agent_gateway`)
- IAP authorization Service Extension and `REQUEST_AUTHZ` security policy (`google_network_services_authz_extension`, `google_network_security_authz_policy`)
- Optional Model Armor authorization Service Extension, `CONTENT_AUTHZ` security policy, and IAM role bindings for the Service Extensions service account (`google_network_services_authz_extension`, `google_network_security_authz_policy`, `google_project_iam_member`)

## References

- [Service Extensions overview](https://cloud.google.com/service-extensions/docs/overview)
- [Model Armor overview](https://cloud.google.com/security-command-center/docs/model-armor-overview)
- [Identity-Aware Proxy (IAP) overview](https://cloud.google.com/iap/docs/concepts-overview)
- [Private Service Connect interfaces](https://cloud.google.com/vpc/docs/about-private-service-connect-interfaces)

## Usage

```hcl
module "agent_gateway" {
  source = "../../modules/agent_gateway"

  project_id                     = "<PROJECT-ID>"
  project_number                 = "<PROJECT-NUMBER>"
  region                         = "us-central1"
  name                           = "agent-gateway"
  network_self_link              = module.networking.network_self_link
  agent_gateway_subnet_self_link = module.networking.agent_gateway_subnet_self_link
  agent_gateway_subnet_cidr      = module.networking.agent_gateway_subnet_cidr

  enable_model_armor                 = true
  model_armor_request_template_id    = module.model_armor.request_template_id
  model_armor_response_template_id   = module.model_armor.response_template_id
  trust_config_id                    = module.certificates.trust_config_id

  dns_peering_config = {
    domains        = ["mcp.internal."]
    target_project = "<PROJECT-ID>"
    target_network = module.networking.network_self_link
  }
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| agent\_gateway\_subnet\_cidr | CIDR of the dedicated subnet — used to scope the inbound firewall rule | `string` | n/a | yes |
| agent\_gateway\_subnet\_self\_link | Self link of the dedicated subnet that hosts the Agent Gateway PSC-I network attachment (and the relocated MCP internal LB VIP) | `string` | n/a | yes |
| authz\_extension\_fail\_open | If true, allow traffic through when an authz extension call fails. Set false in production to fail-closed. | `bool` | `true` | no |
| authz\_extension\_timeout | gRPC call timeout for the authz extensions (string format e.g. "1s") | `string` | `"2s"` | no |
| dns\_peering\_config | Optional DNS peering for the Agent Gateway. When set, the gateway resolves the listed `domains` (must end with a dot) against the target VPC's private Cloud DNS zones — required for the gateway to reach upstream MCP servers by hostname. Typical entries: the LB-fronted MCP zone (e.g. `mcp.<your-domain>.`). Applied natively via `network_config.dns_peering_config` on the Agent Gateway resource. | <pre>object({<br>    domains        = list(string)<br>    target_project = string<br>    target_network = string<br>  })</pre> | `null` | no |
| enable\_model\_armor | When true, also create the Model Armor CONTENT\_AUTHZ extension and policy. Requires both model\_armor\_request\_template\_id and model\_armor\_response\_template\_id. | `bool` | `false` | no |
| iap\_iam\_enforcement\_mode | Set to "DRY\_RUN" to write metadata.iamEnforcementMode = DRY\_RUN on the IAP authz extension — IAP evaluates IAM allow policies and emits decision logs but does not block. Leave null (the default) to omit iamEnforcementMode, which matches the IAP default of enforcing. Independent of this setting, the extension always sends metadata.iapPolicyVersion = "V1", which IAP now requires. | `string` | `null` | no |
| mcp\_lb\_target\_port | TCP port on the MCP internal LB that the Agent Gateway PSC-I needs to reach | `number` | `443` | no |
| model\_armor\_authz\_hosts | Optional list of Host header values to scope the Model Armor CONTENT\_AUTHZ policy to. Hosts match exact strings, so callers must include every Host value the agent might send — including BOTH Cloud Run URL forms when targeting Cloud Run services directly: the hash form `<svc>-<hash>-<region-abbrev>.a.run.app` AND the project-number form `<svc>-<project-number>.<region>.run.app`. Either URL routes to the same service, but a host missing from this list bypasses Model Armor / SDP. When empty, the policy applies to all gateway traffic. When non-empty, http\_rules.to.operations.hosts is generated with one exact-match entry per element. | `list(string)` | `[]` | no |
| model\_armor\_request\_template\_id | Model Armor request-side template ID (regional, in this project + region). Required when enable\_model\_armor = true. | `string` | `null` | no |
| model\_armor\_response\_template\_id | Model Armor response-side template ID (regional, in this project + region). Required when enable\_model\_armor = true. | `string` | `null` | no |
| name | Name of the Agent Gateway resource. Also used as a prefix for the network attachment, authz extensions, and authz policies. | `string` | `"agent-gateway"` | no |
| network\_self\_link | Self link of the VPC network where the PSC-Interface network attachment lives | `string` | n/a | yes |
| project\_id | GCP project ID hosting the Agent Gateway, registry IAM, and authz extensions | `string` | n/a | yes |
| project\_number | GCP project number hosting the Agent Gateway, registry IAM, and authz extensions | `string` | n/a | yes |
| region | Region for the Agent Gateway, agent registry, network attachment, authz extensions, and authz policies. The regional Model Armor endpoint is derived from this. | `string` | n/a | yes |
| trust\_config\_id | ID do Certificate Manager TrustConfig para ancoragem de CAs privadas no handshake TLS do gateway | `string` | `null` | no |

## Outputs

| Name | Description |
|------|-------------|
| agent\_gateway\_id | Full resource ID of the Agent Gateway |
| agent\_gateway\_name | Short name of the Agent Gateway |
| iap\_authz\_extension\_id | ID of the IAP authz service extension |
| model\_armor\_authz\_extension\_id | ID of the Model Armor authz service extension (null when enable\_model\_armor is false) |
| mtls\_endpoint | mTLS endpoint clients use to reach the Agent Gateway |
| network\_attachment\_id | Full resource ID of the PSC-Interface network attachment created for the gateway |
| registry\_uri | URI of the project-local agent registry the gateway is bound to |
| root\_certificates | Root certificates clients use to validate the Agent Gateway mTLS endpoint |
| service\_extensions\_service\_account | Service account the Agent Gateway uses to call out to authz extensions. Grant additional invoker permissions to this SA on backend services as needed. |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
