# Machine Learning Environment

This module configures a dedicated Machine Learning project environment with Vertex AI, Cloud Build, Notebooks, and Secret Manager service identities, Cloud KMS Customer-Managed Encryption Key (CMEK) IAM bindings, a CMEK-encrypted Secret Manager secret, and a Pub/Sub topic for secret rotation notifications.

## Resources configured in this module

- Project-level IAM role bindings for the Machine Learning Terraform pipeline service account (`google_project_iam_member`)
- Service identities for Cloud Build, Vertex AI Workbench Notebooks, Secret Manager, and Vertex AI (`google_project_service_identity`)
- Cloud KMS crypto key IAM bindings for the pipeline service account, Cloud Build, and Secret Manager service agents (`google_kms_crypto_key_iam_member`, `google_project_iam_member`)
- Cross-project IAM bindings granting read access to the Service Catalog Cloud Source Repository and Artifact Registry (`google_sourcerepo_repository_iam_member`, `google_project_iam_member`)
- Pub/Sub topic and Secret Manager publisher binding for secret rotation notifications (`google_pubsub_topic`, `google_pubsub_topic_iam_member`)
- CMEK-encrypted Secret Manager secret (`github-api-token`) with user-managed regional replication (`google_secret_manager_secret`)

## References

- [Vertex AI documentation](https://cloud.google.com/vertex-ai/docs)
- [Secret Manager CMEK encryption](https://cloud.google.com/secret-manager/docs/cmek)
- [Cloud KMS overview](https://cloud.google.com/kms/docs/overview)

## Usage

```hcl
module "ml_env" {
  source = "../../modules/ml_env"

  machine_learning_project_id     = "<ML-PROJECT-ID>"
  machine_learning_project_number = "<ML-PROJECT-NUMBER>"
  machine_learning_project_name   = "ml-project"
  machine_learning_pipeline_sa    = "ml-pipeline@<SEED-PROJECT-ID>.iam.gserviceaccount.com"
  region                          = "us-central1"

  kms_project_id              = "<KMS-PROJECT-ID>"
  kms_crypto_key              = "<KMS-CRYPTO-KEY-ID>"
  key_rings                   = { "us-central1" = "<KEYRING-ID>" }
  keyring_regions             = ["us-central1"]
  service_catalog_project_id  = "<SERVICE-CATALOG-PROJECT-ID>"
  artifact_publish_project_id = "<ARTIFACTS-PROJECT-ID>"
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| artifact\_publish\_project\_id | Publish Artifacts Project ID for ML Projects | `string` | n/a | yes |
| cloud\_source\_artifacts\_repo\_name | Name to give the could source repository for Artifacts | `string` | `"publish-artifacts"` | no |
| key\_rings | Keyrings to attach project key to. | `map(string)` | n/a | yes |
| key\_rotation\_period | Rotation period in seconds to be used for KMS Key | `string` | `"7776000s"` | no |
| keyring\_regions | n/a | `list(string)` | n/a | yes |
| kms\_crypto\_key | KMS Key to be used | `string` | n/a | yes |
| kms\_prevent\_destroy | If set to true, delete KMS keyring and keys when destroying the module; otherwise, destroying the module will fail if KMS keys are present. | `bool` | `true` | no |
| kms\_project\_id | KMS Project Number | `string` | n/a | yes |
| machine\_learning\_pipeline\_sa | The email address of the service account that will run the Terraform code. | `string` | n/a | yes |
| machine\_learning\_project\_id | Machine Learning Project ID | `string` | n/a | yes |
| machine\_learning\_project\_name | Machine Learning Project Name | `string` | n/a | yes |
| machine\_learning\_project\_number | Machine Learning Project Number | `string` | n/a | yes |
| region | The resource region, one of [us-central1, us-east4]. | `string` | `"us-central1"` | no |
| service\_catalog\_project\_id | Service Catalog Project ID | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| machine\_learning\_project\_id | Project machine learning project. |
| machine\_learning\_project\_number | Project number of machine learning project. |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
