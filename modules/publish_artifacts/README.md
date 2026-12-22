# Publish Artifacts

This module provisions a CMEK-encrypted [Artifact Registry](https://cloud.google.com/artifact-registry/docs/overview) repository, Cloud Source Repository, Cloud Storage logs bucket, dedicated service accounts, and a [Cloud Build](https://cloud.google.com/build/docs/overview) trigger to automatically build and push container images on commits to `main`.

## Resources configured in this module

- Service identities and Cloud KMS CMEK IAM bindings for Artifact Registry and Cloud Storage (`google_project_service_identity`, `google_kms_crypto_key_iam_member`)
- Dedicated pipeline and Docker build trigger service accounts with scoped IAM roles (`google_service_account`, `google_project_iam_member`, `google_service_account_iam_member`)
- Cloud Source Repository for container image source code (`google_sourcerepo_repository`, `google_sourcerepo_repository_iam_member`)
- CMEK-encrypted Artifact Registry repository with configurable cleanup policies (`google_artifact_registry_repository`, `google_artifact_registry_repository_iam_member`)
- CMEK-encrypted Cloud Storage bucket for Cloud Build logs (`google_storage_bucket`, `google_storage_bucket_iam_member`)
- Cloud Build trigger that detects modified image folders on pushes to `main` and builds and pushes Docker images to Artifact Registry (`google_cloudbuild_trigger`)

## References

- [Artifact Registry overview](https://cloud.google.com/artifact-registry/docs/overview)
- [Artifact Registry cleanup policies](https://cloud.google.com/artifact-registry/docs/repositories/cleanup-policy)
- [Cloud Build triggers](https://cloud.google.com/build/docs/triggers)

## Usage

```hcl
module "publish_artifacts" {
  source = "../../modules/publish_artifacts"

  project_id                  = "<ARTIFACTS-PROJECT-ID>"
  project_name                = "publish-artifacts"
  project_number              = "<ARTIFACTS-PROJECT-NUMBER>"
  region                      = "us-central1"
  name                        = "publish-artifacts"
  description                 = "Artifact Registry repository for ML container images"
  format                      = "DOCKER"
  artifacts_infra_pipeline_sa = "artifacts-pipeline@<SEED-PROJECT-ID>.iam.gserviceaccount.com"

  kms_crypto_key  = "<KMS-CRYPTO-KEY-ID>"
  key_rings       = { "us-central1" = "<KEYRING-ID>" }
  keyring_regions = ["us-central1"]

  cleanup_policies = [
    {
      id     = "keep-recent-versions"
      action = "KEEP"
      most_recent_versions = [
        {
          keep_count = 5
        }
      ]
    }
  ]
}
```

<!-- BEGINNING OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| artifacts\_infra\_pipeline\_sa | Full email of the terraform service account for artifact publish | `string` | n/a | yes |
| bucket\_force\_destroy | When deleting a bucket, this boolean option will delete all contained objects. If false, Terraform will fail to delete buckets which contain objects. | `bool` | `false` | no |
| cleanup\_policies | List of cleanup policies. | <pre>list(object({<br>    id     = string<br>    action = optional(string)<br>    condition = optional(list(object({<br>      tag_state             = optional(string)<br>      tag_prefixes          = optional(list(string))<br>      package_name_prefixes = optional(list(string))<br>      older_than            = optional(string)<br>    })))<br>    most_recent_versions = optional(list(object({<br>      package_name_prefixes = optional(list(string))<br>      keep_count            = optional(number)<br>    })))<br>  }))</pre> | n/a | yes |
| cleanup\_policy\_dry\_run | Whether to perform a dry run of the cleanup policy. | `bool` | `false` | no |
| cloud\_source\_artifacts\_repo\_name | Name to give the could source repository for Artifacts. | `string` | `"publish-artifacts"` | no |
| description | Description of the repository. | `string` | n/a | yes |
| docker\_build\_sa\_id | Account Id of Docker Build Pipeline SA | `string` | `"docker-build"` | no |
| format | Format of the repository. | `string` | n/a | yes |
| key\_rings | Keyrings to attach project key to. | `map(string)` | n/a | yes |
| key\_rotation\_period | Rotation period in seconds to be used for KMS Key | `string` | `"7776000s"` | no |
| keyring\_regions | n/a | `list(string)` | n/a | yes |
| kms\_crypto\_key | KMS Key to be used | `string` | n/a | yes |
| kms\_prevent\_destroy | If set to true, delete KMS keyring and keys when destroying the module; otherwise, destroying the module will fail if KMS keys are present. | `bool` | `true` | no |
| name | Name of the repository. | `string` | n/a | yes |
| project\_id | Project ID | `string` | n/a | yes |
| project\_name | Artifact Publish project name. | `string` | n/a | yes |
| project\_number | Project number | `string` | n/a | yes |
| region | Location of the repository. | `string` | n/a | yes |

## Outputs

| Name | Description |
|------|-------------|
| artifacts\_repo\_id | ID of the Artifacts repository |
| cloudbuild\_trigger\_id | Id of Cloud Build Trigger |

<!-- END OF PRE-COMMIT-TERRAFORM DOCS HOOK -->
