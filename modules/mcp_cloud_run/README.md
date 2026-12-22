# MCP Cloud Run

This module deploys containerized Model Context Protocol (MCP) server tools on [Cloud Run](https://cloud.google.com/run/docs/overview/what-is-cloud-run) with dedicated runtime service accounts, internal load balancer ingress restriction, custom OIDC audiences, and least-privilege invoker IAM bindings.

## Resources configured in this module

- Per-service dedicated runtime service accounts (`google_service_account`)
- Project-level IAM role bindings for observability and service usage on each runtime service account (`google_project_iam_member`)
- Cloud Run v2 services restricted to `INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER` with custom OIDC audiences for internal LB hostnames and OpenTelemetry environment variables (`google_cloud_run_v2_service`)
- Cloud Run invoker IAM bindings (`roles/run.invoker`) granting access strictly to the configured agent invoker service account (`google_cloud_run_v2_service_iam_member`)

## References

- [Cloud Run overview](https://cloud.google.com/run/docs/overview/what-is-cloud-run)
- [Restricting ingress for Cloud Run](https://cloud.google.com/run/docs/securing/ingress)
- [Configuring custom audiences in Cloud Run](https://cloud.google.com/run/docs/configuring/custom-audiences)

## Usage

```hcl
module "mcp_cloud_run" {
  source = "../../modules/mcp_cloud_run"

  project_id              = "<PROJECT-ID>"
  project_number          = "<PROJECT-NUMBER>"
  region                  = "us-central1"
  invoker_sa_email        = module.agent_engine.agent_mcp_invoker_email
  mcp_internal_dns_domain = "mcp-server.internal."

  services = {
    legacy-dms = {
      image              = "us-central1-docker.pkg.dev/<PROJECT-ID>/mcp/legacy-dms:latest"
      container_port     = 8080
      min_instance_count = 0
      max_instance_count = 3
    }
  }
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| invoker\_sa\_email | Email of the service account granted `roles/run.invoker` on every MCP Cloud Run service. | `string` | n/a | yes |
| mcp\_internal\_dns\_domain | Internal DNS domain fronting the MCP services behind the internal LB (e.g. "mcp.example.com."). When set, each service registers `https://<name>.<domain>` as a Cloud Run custom audience so it accepts the OIDC token the agent mints for the LB-fronted host (the agent's audience is the request origin, not the *.run.app URL). | `string` | n/a | yes |
| project\_id | The GCP project ID | `string` | n/a | yes |
| project\_number | The GCP project number | `string` | n/a | yes |
| region | The GCP region for the Cloud Run services | `string` | n/a | yes |
| service\_account\_roles | IAM roles granted at the project level to each per-service GSA | `list(string)` | <pre>[<br>  "roles/cloudtrace.agent",<br>  "roles/monitoring.metricWriter",<br>  "roles/logging.logWriter",<br>  "roles/serviceusage.serviceUsageConsumer",<br>  "roles/telemetry.writer"<br>]</pre> | no |
| services | Map of MCP service name to deployment configuration. Service name is used as the Cloud Run service name and as the URL-mask token (e.g. <name>.mcp-server.internal). | <pre>map(object({<br>    image              = string<br>    container_port     = optional(number, 8080)<br>    otel_service_name  = optional(string)<br>    min_instance_count = optional(number, 0)<br>    max_instance_count = optional(number, 3)<br>    cpu                = optional(string, "1")<br>    memory             = optional(string, "512Mi")<br>    env                = optional(map(string), {})<br>  }))</pre> | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| service\_account\_emails | Map of MCP service key to runtime service account email |
| service\_names | Map of MCP service key to Cloud Run service name |
| service\_url\_list | Map of MCP service key to the full list of Cloud Run URLs (both the hash form `<svc>-<hash>-<region-abbrev>.a.run.app` and the project-number form `<svc>-<project-number>.<region>.run.app`). Use this when scoping authz/security policies to Host headers — agents may legitimately call either URL form. |
| service\_urls | Map of MCP service key to Cloud Run *.run.app URL (only reachable via the internal LB) |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
