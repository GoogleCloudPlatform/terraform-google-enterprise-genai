# Agent Engine

This module configures [Vertex AI Agent Engine](https://cloud.google.com/vertex-ai/generative-ai/docs/agent-engine/overview) IAM permissions and runtime service accounts for AI agents with [Agent Identity](https://cloud.google.com/agent-builder/agent-engine/agent-identity) enabled.

## Resources configured in this module

- Project-level IAM role bindings for the Agent Engine project-wide Agent Identity `principalSet` (`google_project_iam_member`)
- Dedicated Agent MCP invoker service account (`agent-mcp-invoker`) used by agents to mint OIDC ID tokens when invoking Model Context Protocol (MCP) Cloud Run services (`google_service_account`)
- Service Account Token Creator IAM binding (`roles/iam.serviceAccountTokenCreator`) allowing the Agent Identity `principalSet` to impersonate the Agent MCP invoker service account (`google_service_account_iam_member`)

## Security considerations

By default, `agent_identity_roles` grants project-level roles (including `roles/aiplatform.user` and `roles/aiplatform.expressUser`) to the project-wide Agent Identity `principalSet`. With this default configuration, **every agent in the project can call models directly**.

To restrict access per agent, use [IAM deny policies](https://cloud.google.com/iam/docs/deny-overview) to deny specific permissions for individual agent identities (or override `agent_identity_roles` to narrow the project-wide baseline roles).

## References

- [Vertex AI Agent Engine overview](https://cloud.google.com/vertex-ai/generative-ai/docs/agent-engine/overview)
- [Agent Identity in Vertex AI Agent Engine](https://cloud.google.com/agent-builder/agent-engine/agent-identity)
- [IAM deny policies](https://cloud.google.com/iam/docs/deny-overview)

## Usage

```hcl
module "agent_engine" {
  source = "../../modules/agent_engine"

  project_id     = "<PROJECT-ID>"
  project_number = "<PROJECT-NUMBER>"
  org_id         = "<ORGANIZATION-ID>"
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| agent\_identity\_roles | Roles granted to every agent identity in the project (project-wide principal set). | `list(string)` | <pre>[<br>  "roles/serviceusage.serviceUsageConsumer",<br>  "roles/browser",<br>  "roles/aiplatform.expressUser",<br>  "roles/aiplatform.user",<br>  "roles/cloudapiregistry.viewer",<br>  "roles/agentregistry.viewer",<br>  "roles/logging.logWriter",<br>  "roles/monitoring.metricWriter",<br>  "roles/cloudtrace.agent",<br>  "roles/telemetry.writer"<br>]</pre> | no |
| org\_id | GCP organization ID (numeric). Required for Agent Identity IAM bindings. | `string` | n/a | yes |
| project\_id | GCP project ID | `string` | n/a | yes |
| project\_number | GCP project number (for Agent Identity IAM bindings) | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| agent\_identity\_principal | The Agent Identity principalSet for all Agent Engine agents in this project |
| agent\_mcp\_invoker\_email | Email of the SA agents impersonate when invoking MCP Cloud Run services. Pass this to the mcp-cloud-run module's invoker\_sa\_email and to the agent runtime as MCP\_INVOKER\_SA\_EMAIL. |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
