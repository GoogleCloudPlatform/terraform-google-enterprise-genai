# Observability

This module configures [Cloud Logging](https://cloud.google.com/logging/docs/overview) Log Analytics, Data Access audit logging, [Cloud Monitoring](https://cloud.google.com/monitoring/docs) authorization debugging dashboards, and optional log export sinks for the Enterprise Agent Platform.

## Resources configured in this module

- Log Analytics enabled on the project's `_Default` log bucket (`google_logging_project_bucket_config`)
- Cloud Monitoring authorization debugging dashboard backed by Log Analytics queries (`google_monitoring_dashboard`)
- Data Access audit log configuration (`DATA_READ` and `DATA_WRITE`) for IAP, Network Services, and Network Security APIs (`terraform-google-modules/iam/google//modules/audit_config`)
- Optional primary and custom Cloud Logging sinks for exporting agent platform logs (`terraform-google-modules/log-export/google`)

## References

- [Log Analytics overview](https://cloud.google.com/logging/docs/log-analytics)
- [Cloud Monitoring dashboards](https://cloud.google.com/monitoring/charts/dashboards)
- [Cloud Audit Logs overview](https://cloud.google.com/logging/docs/audit)

## Usage

```hcl
module "observability" {
  source = "../../modules/observability"

  project_id = "<PROJECT-ID>"

  enable_logs_sink     = true
  log_sink_name        = "agent-platform-log-sink"
  log_sink_destination = "bigquery.googleapis.com/projects/<PROJECT-ID>/datasets/<DATASET-ID>"
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| audit\_log\_services | List of services to enable Data Access audit logging (DATA\_READ and DATA\_WRITE) for authorization debugging. | `list(string)` | <pre>[<br>  "iap.googleapis.com",<br>  "networkservices.googleapis.com",<br>  "networksecurity.googleapis.com"<br>]</pre> | no |
| enable\_logs\_sink | Enable creation of log sink resources. | `bool` | `false` | no |
| log\_sink\_destination | Destination URI for the primary log sink (e.g. 'storage.googleapis.com/<bucket>', 'bigquery.googleapis.com/projects/<project>/datasets/<dataset>', 'pubsub.googleapis.com/projects/<project>/topics/<topic>', or 'logging.googleapis.com/projects/<project>/locations/<location>/buckets/<bucket>'). If null, primary log sink creation is skipped. | `string` | `null` | no |
| log\_sink\_filter | Filter for the primary log sink. If null, a default filter covering Agent Gateway, Reasoning Engine, Cloud Run MCPs and IAP audit logs will be used. | `string` | `null` | no |
| log\_sink\_name | Name of the log sink for exporting agent platform logs. | `string` | `"agent-platform-log-sink"` | no |
| log\_sinks | Map of additional custom log sinks to create. | <pre>map(object({<br>    destination = string<br>    filter      = string<br>    disabled    = optional(bool, false)<br>    exclusions = optional(list(object({<br>      name        = string<br>      description = optional(string)<br>      filter      = string<br>      disabled    = optional(bool, false)<br>    })), [])<br>  }))</pre> | `{}` | no |
| project\_id | GCP project ID hosting the \_Default log bucket and the Cloud Monitoring dashboard. | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| custom\_log\_sinks\_writer\_identities | Map of writer identities for additional custom log sinks. |
| dashboard\_id | Resource ID of the authorization-debugging Cloud Monitoring dashboard. |
| log\_bucket\_id | Resource ID of the \_Default log bucket with Log Analytics enabled. |
| log\_sink\_name | The name of the primary log sink created. |
| log\_sink\_writer\_identity | The identity associated with the primary log sink (service account). |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
