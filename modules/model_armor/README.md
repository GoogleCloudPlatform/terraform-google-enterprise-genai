# Model Armor

This module configures [Model Armor](https://cloud.google.com/security-command-center/docs/model-armor-overview) request and response templates, [Sensitive Data Protection (SDP / Cloud DLP)](https://cloud.google.com/sensitive-data-protection/docs) inspect and de-identification templates for PII redaction, project-level floor settings for MCP servers and Vertex AI, and the required service agent IAM bindings.

## Resources configured in this module

- Regional Model Armor request and response templates with Responsible AI (RAI), Prompt Injection & Jailbreak, Malicious URI, and custom error/logging configurations (`GoogleCloudPlatform/vertex-ai/google//modules/model-armor-template`)
- Cloud DLP inspect and de-identification templates wired into the response template's advanced SDP configuration for PII redaction (`google_data_loss_prevention_inspect_template`, `google_data_loss_prevention_deidentify_template`)
- Model Armor floor settings for Google MCP servers and optional Vertex AI integration (`GoogleCloudPlatform/vertex-ai/google//modules/model-armor-floorsetting`)
- Service identity and IAM role bindings for Model Armor (`gcp-sa-modelarmor`), Service Extensions (`gcp-sa-dep`), and Vertex AI (`gcp-sa-aiplatform`) service agents (`google_project_service_identity`, `google_project_iam_member`)

## References

- [Model Armor overview](https://cloud.google.com/security-command-center/docs/model-armor-overview)
- [Model Armor templates](https://cloud.google.com/security-command-center/docs/manage-model-armor-templates)
- [Model Armor floor settings](https://cloud.google.com/security-command-center/docs/model-armor-floor-settings)
- [Sensitive Data Protection (DLP) overview](https://cloud.google.com/sensitive-data-protection/docs)

## Usage

```hcl
module "model_armor" {
  source = "../../modules/model_armor"

  project_id = "<PROJECT-ID>"
  region     = "us-central1"

  enable_model_armor           = true
  enable_mcp_floor_setting     = true
  enable_vertex_ai_integration = false
  sdp_enforcement              = "ENABLED"
  pi_jailbreak_enforcement     = "ENABLED"
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| deidentify\_template\_id | ID for the DLP de-identify template wired into the response Model Armor template's sdp\_settings.advanced\_config (only created when sdp\_enforcement = ENABLED) | `string` | `"agw-ssn-redaction-template"` | no |
| enable\_iam\_bindings | Enable IAM role bindings for Model Armor service account | `bool` | `true` | no |
| enable\_mcp\_floor\_setting | Enable Model Armor floor setting for MCP server protection | `bool` | `true` | no |
| enable\_model\_armor | Enable Model Armor template and IAM bindings | `bool` | `true` | no |
| enable\_vertex\_ai\_integration | Enable Model Armor integration with Vertex AI (floor setting + IAM for AI Platform service agent) | `bool` | `false` | no |
| ignore\_partial\_failures | Whether to ignore partial invocation failures | `bool` | `true` | no |
| inspect\_template\_id | ID for the DLP inspect template wired into the response Model Armor template's sdp\_settings.advanced\_config (only created when sdp\_enforcement = ENABLED) | `string` | `"agw-ssn-inspect-template"` | no |
| llm\_response\_error\_code | Custom error code for LLM response safety evaluation failures | `number` | `798` | no |
| llm\_response\_error\_message | Custom error message for LLM response safety evaluation failures | `string` | `"LLM response blocked by content filter"` | no |
| log\_sanitize\_operations | Whether to log sanitize operations | `bool` | `true` | no |
| log\_template\_operations | Whether to log template CRUD operations | `bool` | `true` | no |
| malicious\_uri\_enforcement | Malicious URI filter enforcement setting (ENABLED or DISABLED) | `string` | `"ENABLED"` | no |
| pi\_jailbreak\_confidence\_level | PI and jailbreak filter confidence level (LOW\_AND\_ABOVE, MEDIUM\_AND\_ABOVE, or HIGH) | `string` | `"LOW_AND_ABOVE"` | no |
| pi\_jailbreak\_enforcement | PI and jailbreak filter enforcement setting (ENABLED or DISABLED) | `string` | `"ENABLED"` | no |
| pii\_types | PII info types fed into the DLP inspect template's info\_types (only consulted when sdp\_enforcement = ENABLED). Common types include: US\_SOCIAL\_SECURITY\_NUMBER, CREDIT\_CARD\_NUMBER, PHONE\_NUMBER, EMAIL\_ADDRESS, PASSPORT, DATE\_OF\_BIRTH, MEDICAL\_RECORD\_NUMBER, IP\_ADDRESS, STREET\_ADDRESS, PERSON\_NAME, etc. | `list(string)` | <pre>[<br>  "US_SOCIAL_SECURITY_NUMBER",<br>  "CREDIT_CARD_NUMBER",<br>  "PHONE_NUMBER",<br>  "EMAIL_ADDRESS",<br>  "PASSPORT",<br>  "DATE_OF_BIRTH",<br>  "MEDICAL_RECORD_NUMBER"<br>]</pre> | no |
| project\_id | GCP project ID | `string` | n/a | yes |
| prompt\_error\_code | Custom error code for prompt safety evaluation failures | `number` | `799` | no |
| prompt\_error\_message | Custom error message for prompt safety evaluation failures | `string` | `"Your request was blocked by our content filter. Please rephrase your prompt and try again."` | no |
| rai\_filters | RAI (Responsible AI) filter configurations. filter\_type can be: SEXUALLY\_EXPLICIT, HATE\_SPEECH, HARASSMENT, DANGEROUS. confidence\_level can be: LOW\_AND\_ABOVE, MEDIUM\_AND\_ABOVE, HIGH | <pre>list(object({<br>    filter_type      = string<br>    confidence_level = string<br>  }))</pre> | <pre>[<br>  {<br>    "confidence_level": "MEDIUM_AND_ABOVE",<br>    "filter_type": "HATE_SPEECH"<br>  },<br>  {<br>    "confidence_level": "MEDIUM_AND_ABOVE",<br>    "filter_type": "HARASSMENT"<br>  },<br>  {<br>    "confidence_level": "MEDIUM_AND_ABOVE",<br>    "filter_type": "SEXUALLY_EXPLICIT"<br>  }<br>]</pre> | no |
| region | GCP region for Model Armor template | `string` | n/a | yes |
| request\_template\_id | ID for the request-side Model Armor template | `string` | `"agw-request-template"` | no |
| response\_template\_id | ID for the response-side Model Armor template | `string` | `"agw-response-template"` | no |
| sdp\_enforcement | Sensitive Data Protection filter enforcement (ENABLED builds DLP inspect/de-identify templates and wires them into the response template's sdp\_settings.advanced\_config; DISABLED creates no DLP/SDP resources) | `string` | `"ENABLED"` | no |
| vertex\_ai\_enable\_cloud\_logging | Enable Cloud Logging for Vertex AI Model Armor sanitization | `bool` | `true` | no |
| vertex\_ai\_inspect\_only | When true, Vertex AI uses INSPECT\_ONLY mode; when false, uses INSPECT\_AND\_BLOCK | `bool` | `false` | no |

## Outputs

| Name | Description |
|------|-------------|
| deidentify\_template\_id | ID of the DLP de-identify template referenced by the response template's advanced SDP config (null when sdp\_enforcement = DISABLED) |
| error\_configuration | Custom error codes and messages |
| filter\_configuration | Summary of filter configuration |
| iam\_roles\_granted | List of IAM roles granted to Service Extensions service account (gcp-sa-dep) for Model Armor |
| inspect\_template\_id | ID of the DLP inspect template referenced by the response template's advanced SDP config (null when sdp\_enforcement = DISABLED) |
| logging\_configuration | Logging and operation settings |
| mcp\_floor\_setting\_name | Name of the MCP floor setting |
| model\_armor\_service\_agent\_email | Email of the Model Armor service agent (gcp-sa-modelarmor) granted DLP read access (null when advanced SDP is DISABLED) |
| rai\_filters | Configured RAI filters |
| request\_template\_id | ID of the request-side Model Armor template |
| request\_template\_name | Full resource name of the request-side Model Armor template |
| response\_template\_id | ID of the response-side Model Armor template |
| response\_template\_name | Full resource name of the response-side Model Armor template |
| service\_account\_email | Email of the Service Extensions service account (gcp-sa-dep) used for Model Armor |
| template\_location | Location of the Model Armor templates |
| vertex\_ai\_service\_account\_email | Email of the AI Platform service agent granted Model Armor access |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
