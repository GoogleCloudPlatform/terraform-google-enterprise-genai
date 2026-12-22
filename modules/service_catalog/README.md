# Service Catalog

This module provisions a [Service Catalog](https://cloud.google.com/service-catalog/docs/overview) CI/CD pipeline consisting of a Cloud Source Repository, CMEK-encrypted Cloud Storage buckets, service accounts with Cloud KMS IAM bindings, and a Cloud Build trigger that packages and publishes reusable Terraform module archives (`.tar.gz`) to Cloud Storage on commits to `main`.

## Resources configured in this module

- Dedicated trigger service account and project-level IAM bindings for the Service Catalog pipeline and Cloud Build service agent (`google_service_account`, `google_project_iam_member`, `google_service_account_iam_member`)
- Service identities and Cloud KMS CMEK IAM bindings for Cloud Storage and Secret Manager (`google_project_service_identity`, `google_kms_crypto_key_iam_member`)
- CMEK-encrypted, versioned Cloud Storage bucket for packaged Terraform solutions and regional bucket for Cloud Build logs (`google_storage_bucket`, `google_storage_bucket_iam_member`)
- Cloud Source Repository for Service Catalog Terraform modules (`google_sourcerepo_repository`, `google_sourcerepo_repository_iam_member`)
- Cloud Build trigger (`zip-tf-files-trigger`) that archives changed Terraform modules and uploads `.tar.gz` bundles to Cloud Storage (`google_cloudbuild_trigger`)

## References

- [Service Catalog overview](https://cloud.google.com/service-catalog/docs/overview)
- [Managing Terraform configurations in Service Catalog](https://cloud.google.com/service-catalog/docs/create-terraform-solution)
- [Cloud Build triggers](https://cloud.google.com/build/docs/triggers)

## Usage

```hcl
module "service_catalog" {
  source = "../../modules/service_catalog"

  name                            = "service-catalog"
  project_name                    = "service-catalog"
  project_id                      = "<SERVICE-CATALOG-PROJECT-ID>"
  project_number                  = "<SERVICE-CATALOG-PROJECT-NUMBER>"
  region                          = "us-central1"
  service_catalog_pipeline_sa     = "service-catalog-pipeline@<SEED-PROJECT-ID>.iam.gserviceaccount.com"
  machine_learning_project_number = "<ML-PROJECT-NUMBER>"
  log_bucket                      = "<LOGGING-BUCKET-NAME>"

  kms_crypto_key  = "<KMS-CRYPTO-KEY-ID>"
  key_rings       = { "us-central1" = "<KEYRING-ID>" }
  keyring_regions = ["us-central1"]
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| bucket\_force\_destroy | When deleting a bucket, this boolean option will delete all contained objects. If false, Terraform will fail to delete buckets which contain objects. | `bool` | `false` | no |
| gcs\_bucket\_prefix | Name prefix to be used for GCS Bucket. | `string` | `"bkt"` | no |
| key\_rings | Keyrings to attach project key to. | `map(string)` | n/a | yes |
| key\_rotation\_period | Rotation period in seconds to be used for KMS Key | `string` | `"7776000s"` | no |
| keyring\_regions | Regions to create keyrings in | `list(string)` | <pre>[<br>  "us-central1",<br>  "us-east4"<br>]</pre> | no |
| kms\_crypto\_key | KMS Key to be used | `string` | n/a | yes |
| kms\_prevent\_destroy | If set to true, delete KMS keyring and keys when destroying the module; otherwise, destroying the module will fail if KMS keys are present. | `bool` | `true` | no |
| log\_bucket | Bucket to store logs from service catalog bucket | `string` | n/a | yes |
| machine\_learning\_project\_number | Machine Learning (Vertex) project number | `string` | n/a | yes |
| name | Name of the repository. | `string` | n/a | yes |
| project\_id | Project ID | `string` | n/a | yes |
| project\_name | Service Catalog project name | `string` | n/a | yes |
| project\_number | Project number | `string` | n/a | yes |
| region | Location of the repository. | `string` | n/a | yes |
| service\_catalog\_pipeline\_sa | Full email of the terraform service account for service-catalog | `string` | n/a | yes |
| trigger\_sa\_id | Account Id of Docker Build Pipeline SA | `string` | `"svc-catalog"` | no |

## Outputs

| Name | Description |
|------|-------------|
| cloudbuild\_trigger\_id | Id of Cloud Build Trigger |
| service\_catalog\_repo\_id | ID of the Service Catalog repository |
| storage\_bucket\_name | Name of storage bucket created |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
