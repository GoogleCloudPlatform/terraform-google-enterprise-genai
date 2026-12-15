# Deploying Mortgage Agent on top of Terraform Example Foundation (v8.0.0 / Future v8 - Current Main)

These instructions explain how to deploy the [Gemini Enterprise Agent Platform](https://cloud.google.com/blog/products/ai-machine-learning/introducing-gemini-enterprise-agent-platform) reference implementation (**Mortgage Agent** (`examples/mortgage-agent`)) on top of the [Terraform Example Foundation](https://cloud.google.com/architecture/security-foundations/using-example-terraform) version [v8.0.0](https://github.com/terraform-google-modules/terraform-example-foundation) (current `main` branch, compatible with `v7.0.0+` and `v8.0.0`).

The deployment of the Mortgage Agent uses the `production` environment of Business Unit 1 of an existing Terraform Example Foundation and establishes an enterprise-grade AI agent architecture:

- A dedicated **Network Connectivity Center (NCC) VPC Spoke** connecting the agent workload VPC (`gateway-vpc`) to the Foundation's centralized enterprise Hub network (`3-networks-hub-and-spoke` or `3-networks-svpc`),
- Strict **VPC Service Controls (VPC-SC)** perimeter protection governed declaratively in Foundation Stage `1-org`,
- Automated **CI/CD Application Infrastructure Pipelines** created in Foundation Stage `4-projects` with Cloud Build Private Worker Pools,
- **Agent Gateway** in egress mode enforcing centralized identity-based access control via Identity-Aware Proxy (`REQUEST_AUTHZ` Service Extension with CEL conditional rules),
- **Model Armor** AI security guardrails (`CONTENT_AUTHZ` Service Extension) protecting against prompt injection attacks, jailbreaks, Responsible AI (RAI) violations, and automatic Sensitive Data Protection (DLP) de-identification/redaction of SSNs and PII,
- Containerized **Model Context Protocol (MCP)** server tools (`legacy-dms`, `income-verification-api`, `corporate-email`) running on Cloud Run behind an Internal Application Load Balancer with Serverless NEGs and Google-managed regional SSL certificates,
- **Agent Runtime** (Vertex AI Reasoning Engine) running the Python agent built with the open-source [Agent Development Kit (ADK)](https://google.github.io/adk-docs/) with Agent Identity (`--enable-agent-identity`) and Private Service Connect (PSC) Interface egress,
- **Agent Registry** cataloging approved tools and Google APIs,
- **Agent Observability** backed by Log Analytics and Cloud Monitoring for distributed OpenTelemetry tracing and auditing.

The following Foundation infrastructure will be created or reused:

- The restricted VPC Service Controls (VPC-SC) perimeter and enterprise Hub network created in Foundation steps `1-org`, `2-environments`, and `3-networks-hub-and-spoke` (or `3-networks-svpc`).
- The **Network Connectivity Center (NCC) Hub** (`projects/<INTERCONNECT_PROJECT_ID>/locations/global/hubs/ncc-hub-...`) hosted in the centralized Interconnect / Hub project.
- The Business Unit 1 GenAI service project (`prj-p-bu1-genai-agent-xxxx`) created in Foundation step `4-projects`.
- The Business Unit 1 shared application infrastructure pipeline (`prj-c-bu1-infra-pipeline-xxxx`) with Cloud Build Private Worker Pools.
- All organization policies, IAM service account role bindings, APIs, and VPC-SC perimeter ingress/egress rules are **100% managed declaratively by the Foundation steps**. **No manual `gcloud` workarounds are required.**

---

## Architectural Overview: Enterprise GenAI Agent Platform with NCC & VPC-SC

In enterprise deployments on top of **Foundation v8.0.0**, **Network Connectivity Center (NCC)** is the **standard networking topology** for connecting agent workloads, Cloud Run MCP services, and Cloud Build Private Worker Pools to the centralized enterprise Hub network.

```mermaid
flowchart TD
    subgraph Foundation["Enterprise Foundation v8.0.0 (3-networks-hub-and-spoke / 3-networks-svpc)"]
        HUB["Network Connectivity Center (NCC) Hub\n(projects/prj-p-interconnect/locations/global/hubs/...)"]
        HUB_VPC["Hub VPC / On-Prem Interconnect\n(vpc-p-hub)"]
        VPCSC["Restricted VPC-SC Security Perimeter\n(accessPolicies/.../servicePerimeters/...)"]
        HUB --> HUB_VPC
    end

    subgraph ServiceProject["GenAI Service Project (prj-p-bu1-genai-agent-xxxx)"]
        SPOKE["NCC VPC Spoke\n(spoke-mortgage-agent-vpc)"]
        VPC["Mortgage Agent VPC (gateway-vpc)\nPrimary: 10.0.0.0/20 | Proxy: 10.9.0.0/24\nPSC-I: 10.11.0.0/28 | Gateway: 10.20.0.0/28"]

        AGW["Agent Gateway\n(Egress Mode + mTLS)"]
        IAP["IAP Service Extension\n(REQUEST_AUTHZ + CEL)"]
        MA["Model Armor Guardrails\n(CONTENT_AUTHZ + DLP)"]

        ILB["Internal Application Load Balancer\n(Serverless NEGs + Google-Managed Cert)"]
        MCP["Cloud Run MCP Servers\n(legacy-dms, income-verification, corporate-email)"]

        RE["Agent Runtime (Vertex AI Reasoning Engine)\n(ADK Agent + Agent Identity + PSC Interface)"]

        SPOKE --> VPC
        VPC --> AGW
        AGW --> IAP
        AGW --> MA
        AGW --> ILB
        ILB --> MCP
        RE -->|"PSC Interface Network Attachment"| VPC
    end

    subgraph Pipeline["Application CI/CD Pipeline (prj-c-bu1-infra-pipeline-xxxx)"]
        WP["Cloud Build\nPrivate Worker Pool"]
        CSR["App Source / Infra Repositories\n(bu1-genai-app)"]
    end

    SPOKE -.->|"NCC Spoke Attachment\n(Route Exchange)"| HUB
    ServiceProject -.->|"Protected by"| VPCSC
```

### Key Architectural Benefits:
1. **Zero-Trust Tool Egress**: Agents cannot call MCP tools directly. All tool interactions egress through Agent Gateway where Identity-Aware Proxy (IAP) enforces fine-grained IAM and CEL conditions per tool.
2. **AI Content Guardrails**: Model Armor filters prompt injections, jailbreaks, and harmful content in real time, while DLP de-identification automatically redacts sensitive data (SSNs, PII) before responses reach the user or downstream systems.
3. **Enterprise Connectivity via NCC**: Network Connectivity Center connects the agent VPC to on-premises resources, databases, and core enterprise services without non-transitive VPC peering limitations.
4. **Isolated Private CI/CD Execution**: All Terraform deployments and container builds run inside Cloud Build Private Worker Pools attached to the restricted network perimeter.

---

## Prerequisites

### Code & Foundation Requirements
- [terraform-example-foundation](https://github.com/terraform-google-modules/terraform-example-foundation) version `v8.0.0` (or `v7.0.0+`) deployed through at least step `4-projects` with either `3-networks-hub-and-spoke` or `3-networks-svpc` (both network topologies provision the centralized NCC Hub).
- You must have the **Service Account User** (`roles/iam.serviceAccountUser`) role on the [Terraform Service Accounts](https://github.com/terraform-google-modules/terraform-example-foundation/blob/master/docs/GLOSSARY.md#terraform-service-account) created in the Foundation [Seed Project](https://github.com/terraform-google-modules/terraform-example-foundation/blob/master/docs/GLOSSARY.md#seed-project):
  - `sa-terraform-bootstrap@<SEED_PROJECT_ID>.iam.gserviceaccount.com`
  - `sa-terraform-env@<SEED_PROJECT_ID>.iam.gserviceaccount.com`
  - `sa-terraform-net@<SEED_PROJECT_ID>.iam.gserviceaccount.com`
  - `sa-terraform-proj@<SEED_PROJECT_ID>.iam.gserviceaccount.com`

> [!TIP]
> You can deploy the Terraform Example Foundation stages automatically using the built-in Go helper:
> ```bash
> cd terraform-example-foundation/helpers/foundation-deployer
> go run main.go -tfvars_file=global.tfvars -disable_prompt
> ```
> To deploy only the `production` environment, set `production_only_deploy = true` in `global.tfvars`.

### TLS Certificates and DNS Configuration (Self-Signed Mode)
By default, this deployment uses **self-signed certificates** (`tls_mode = "self_signed"`). In this mode, Terraform automatically creates a private Certificate Authority (CA), provisions an internal SSL certificate covering the private domain (`mcp.mortgage.internal`), and configures Certificate Manager `TrustConfig` so that Agent Gateway trusts the internal certificate natively. **No public domain or public Cloud DNS zone is required.**

> [!NOTE]
> If you optionally prefer to use Google-managed public certificates validated via Certificate Manager (DNS-01), you can set `tls_mode = "public_ca"` and provide a public `dns_zone_domain` and `dns_zone_name`.

### Organization Policy Exception for Agent Gateway (`constraints/iam.allowedPolicyMemberDomains`)
The `agent_gateway` module grants project IAM roles (`roles/modelarmor.user`, `roles/modelarmor.calloutUser`, and `roles/serviceusage.serviceUsageConsumer`) to the Google-managed Service Extensions service agent (`service-<TENANT_PROJECT_NUMBER>@gcp-sa-dep.iam.gserviceaccount.com`), which belongs to a Google-managed organization. Because Terraform Example Foundation enforces Domain Restricted Sharing (`constraints/iam.allowedPolicyMemberDomains`), you must configure a project-level override or exception for the GenAI service project (`genai_agent_project_id`) before applying Step 3.6.

### Software
Install the following local dependencies:
- [Google Cloud SDK](https://cloud.google.com/sdk/install) version 487.0.0 or later.
- [Terraform](https://www.terraform.io/downloads.html) version 1.6 or later.
- [Docker](https://docs.docker.com/engine/install/) to build MCP server container images.
- [Python](https://www.python.org/downloads/) 3.12 or later.
- [uv](https://docs.astral.sh/uv/) for Python dependency management.
- [Skaffold](https://skaffold.dev/docs/install/) v2.0 or later.
- [gettext-base](https://www.gnu.org/software/gettext/) (for `envsubst`).
- [jq](https://stedolan.github.io/jq/) version 1.6 or later.

### Cloud SDK Configuration
Ensure Application Default Credentials (ADC) are configured:

  ```bash
  gcloud auth login
  gcloud auth application-default login
  ```

---

## Directory Layout and Workspace Setup

For these instructions, we assume:
- Every Foundation repository is on the `production` branch and `terraform init` has been executed in each directory.
- The following folder layout exists in your local environment:

  ```text
  gcp-bootstrap/
  gcp-org/
  gcp-environments/
  gcp-networks/
  gcp-projects/
  bu1-example-app/
  terraform-google-enterprise-genai/
  ```

---

## Deployment Options

Choose one of the two deployment methods below to provision the infrastructure on top of the Foundation:

- **[Option A: Deploy via Foundation CI/CD Pipeline (Recommended)](#option-a-deploy-via-foundation-cicd-pipeline-recommended)**: Uses automated Cloud Build CI/CD pipelines in Private Worker Pools with Git branch triggers (`plan` and `production`) managed through Cloud Source Repositories.
- **[Option B: Direct Local Execution via Terraform CLI](#option-b-direct-local-execution-via-terraform-cli)**: Executes `terraform init`, `plan`, and `apply` locally from your workstation using privileged service account impersonation or local credentials.

After completing either **Option A** or **Option B**, proceed directly to **[Step 4: Build and Deploy Workload Components (Cloud Run MCPs & ADK Agent)](#step-4-build-and-deploy-workload-components-cloud-run-mcps--adk-agent)**.

---

## Deploy via Foundation CI/CD Pipeline (Recommended)

This workflow deploys all infrastructure stages through the Foundation's Git-driven Cloud Build pipelines.

### Create Dedicated GenAI Agent Service Project and Enable Workload APIs

All Google Cloud APIs and Service Account IAM roles must be enabled declaratively by the Foundation during Stage `4-projects`.

Create a dedicated project definition file in `gcp-projects/modules/base_env/` for the GenAI / Mortgage Agent workload.

#### Create `gcp-projects/modules/base_env/genai_agent_project.tf`

Create `gcp-projects/modules/base_env/genai_agent_project.tf` with the `module "genai_agent_project"` resource, configuring `enable_cloudbuild_deploy = local.enable_cloudbuild_deploy`, `app_infra_pipeline_service_accounts = local.app_infra_pipeline_service_accounts`, the required `activate_apis`, and `sa_roles` granting permissions to the Cloud Build workspace service account:

```hcl
/**
 * Copyright 2026 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

module "genai_agent_project" {
  source = "../single_project"

  org_id                   = local.org_id
  billing_account          = local.billing_account
  folder_id                = google_folder.env_business_unit.name
  environment              = var.env
  project_budget           = var.project_budget
  project_prefix           = local.project_prefix
  universe_prefix          = local.universe_prefix
  billing_budget_available = local.available_universe_services.billing_budget

  project_deletion_policy = var.project_deletion_policy

  enable_cloudbuild_deploy            = local.enable_cloudbuild_deploy
  app_infra_pipeline_service_accounts = local.app_infra_pipeline_service_accounts

  sa_roles = {
    "${var.business_code}-example-app" = [
      "roles/compute.instanceAdmin.v1",
      "roles/compute.networkAdmin",
      "roles/compute.loadBalancerAdmin",
      "roles/compute.securityAdmin",
      "roles/iam.serviceAccountUser",
      "roles/iam.serviceAccountAdmin",
      "roles/resourcemanager.projectIamAdmin",
      "roles/cloudbuild.builds.editor",
      "roles/cloudbuild.workerPoolOwner",
      "roles/cloudbuild.workerPoolUser",
      "roles/artifactregistry.admin",
      "roles/secretmanager.admin",
      "roles/cloudkms.admin",
      "roles/serviceusage.serviceUsageAdmin",
      "roles/networkconnectivity.admin",
      "roles/networkservices.admin",
      "roles/networksecurity.admin",
      "roles/certificatemanager.owner",
      "roles/dns.admin",
      "roles/run.admin",
      "roles/storage.admin",
      "roles/aiplatform.admin",
      "roles/agentregistry.admin",
      "roles/discoveryengine.admin",
      "roles/iap.admin",
      "roles/modelarmor.admin",
      "roles/modelarmor.floorSettingsAdmin",
      "roles/dlp.admin",
      "roles/logging.admin",
      "roles/monitoring.admin",
      "roles/viewer",
    ]
  }

  activate_apis = [
    "aiplatform.googleapis.com",
    "agentregistry.googleapis.com",
    "modelarmor.googleapis.com",
    "certificatemanager.googleapis.com",
    "iap.googleapis.com",
    "dlp.googleapis.com",
    "compute.googleapis.com",
    "run.googleapis.com",
    "artifactregistry.googleapis.com",
    "cloudbuild.googleapis.com",
    "storage.googleapis.com",
    "storage-api.googleapis.com",
    "storage-component.googleapis.com",
    "dns.googleapis.com",
    "networkconnectivity.googleapis.com",
    "networkservices.googleapis.com",
    "networksecurity.googleapis.com",
    "servicenetworking.googleapis.com",
    "networkmanagement.googleapis.com",
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "sts.googleapis.com",
    "cloudkms.googleapis.com",
    "binaryauthorization.googleapis.com",
    "secretmanager.googleapis.com",
    "cloudresourcemanager.googleapis.com",
    "serviceusage.googleapis.com",
    "logging.googleapis.com",
    "monitoring.googleapis.com",
    "cloudtrace.googleapis.com",
    "cloudprofiler.googleapis.com",
    "telemetry.googleapis.com",
    "discoveryengine.googleapis.com",
    "apphub.googleapis.com",
    "cloudquotas.googleapis.com"
  ]

  vpc_service_control_attach_enabled = local.enforce_vpcsc ? "true" : "false"
  vpc_service_control_attach_dry_run = !local.enforce_vpcsc ? "true" : "false"
  vpc_service_control_perimeter_name = "accessPolicies/${local.access_context_manager_policy_id}/servicePerimeters/${local.perimeter_name}"
  vpc_service_control_sleep_duration = "60s"

  # Metadata
  project_suffix    = "genai-agent"
  application_name  = "${var.business_code}-genai-agent-platform"
  billing_code      = "1234"
  primary_contact   = "ai-platform-admin@example.com"
  secondary_contact = "sec-admin@example.com"
  business_code     = var.business_code
}

resource "google_project_iam_member" "ncc_hub_user" {
  for_each = local.app_infra_pipeline_service_accounts

  project = split("/", local.ncc_hub_uri)[1]
  role    = "roles/networkconnectivity.hubUser"
  member  = "serviceAccount:${each.value}"
}

resource "google_project_iam_member" "ncc_group_user" {
  for_each = local.app_infra_pipeline_service_accounts

  project = split("/", local.ncc_hub_uri)[1]
  role    = "roles/networkconnectivity.groupUser"
  member  = "serviceAccount:${each.value}"
}
```

#### Export GenAI Project Outputs

Add the outputs to `gcp-projects/modules/base_env/outputs.tf`:

```hcl
output "genai_agent_project_id" {
  description = "GenAI Agent service project ID."
  value       = module.genai_agent_project.project_id
}

output "genai_agent_project_number" {
  description = "GenAI Agent service project number."
  value       = module.genai_agent_project.project_number
}
```

And in `gcp-projects/business_unit_1/production/outputs.tf` (and `development/outputs.tf`, `nonproduction/outputs.tf`):

```hcl
output "genai_agent_project_id" {
  description = "GenAI Agent service project ID."
  value       = module.env.genai_agent_project_id
}

output "genai_agent_project_number" {
  description = "GenAI Agent service project number."
  value       = module.env.genai_agent_project_number
}
```

#### If using Foundation CI/CD Pipeline, enable required APIs on the CI/CD project

Add the following APIs to `gcp-projects/business_unit_1/shared/shared.auto.tfvars` as the value of `activate_apis`:

```hcl
  activate_apis = [
    "dlp.googleapis.com",
    "serviceusage.googleapis.com",
    "monitoring.googleapis.com"
  ]
```

#### Commit and Apply `4-projects` via CI/CD Pipeline

Apply the shared infrastructure pipeline first to provision the dedicated Cloud Source Repositories, Cloud Build triggers, and state buckets, followed by the service project:

1. **Trigger Plan**: Commit and push changes to the `plan` branch:

  ```bash
  cd gcp-projects
  git checkout -b plan || git checkout plan
  git add modules/base_env/genai_agent_project.tf modules/base_env/outputs.tf business_unit_1/shared/shared.auto.tfvars */*outputs.tf
  git commit -m "feat: add dedicated genai agent service project with workload APIs and NCC roles"
  git push origin plan
  ```

2. **Trigger Apply**: Merge or push the changes to the `production` branch to execute `terraform apply`:

  ```bash
  git checkout production
  git merge plan
  git push origin production
  ```

#### Retrieve Service Project Number

Initialize Terraform in the production environment and retrieve the newly provisioned service project number to be used in Step 2 for VPC Service Controls:

  ```bash
  terraform -chdir="gcp-projects/business_unit_1/production" init
  export SERVICE_PROJECT_ID=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_id)
  export SERVICE_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_number)

  echo "GenAI Service Project ID:     ${SERVICE_PROJECT_ID}"
  echo "GenAI Service Project Number: ${SERVICE_PROJECT_NUMBER}"
  ```

---

### `1-org` — Configure Workload VPC-SC Ingress & Egress Rules

All VPC Service Controls perimeter configurations should be governed exclusively by the Foundation in `1-org`.

When VPC Service Controls are enforced in the Foundation perimeter (`enforce_vpcsc = true`), declare the required ingress rules for Cloud Build Private Worker Pools, Agent Gateway, Vertex AI, and Model Armor in `gcp-org/envs/shared/terraform.tfvars`, using the `SERVICE_PROJECT_NUMBER` obtained in Step A.1.5.

#### Update `gcp-org/envs/shared/terraform.tfvars`

Add the `genai_agent_private_workerpool_deployment` rule to `ingress_policies_map` (and `ingress_policies_dry_run_map`):

```hcl
ingress_policies_map = {
  "genai_agent_private_workerpool_deployment" = {
    title = "GenAI Agent Platform Deployment to Service Project"
    from = {
      identity_type = "ANY_IDENTITY"
      sources = {
        resources = [
          "projects/SERVICE_PROJECT_NUMBER"
        ]
      }
    }
    to = {
      resources = [
        "projects/SERVICE_PROJECT_NUMBER"
      ]
      operations = {
        "storage.googleapis.com" = {
          methods = ["*"]
        }
        "logging.googleapis.com" = {
          methods = ["*"]
        }
        "artifactregistry.googleapis.com" = {
          methods = ["*"]
        }
        "aiplatform.googleapis.com" = {
          methods = ["*"]
        }
        "modelarmor.googleapis.com" = {
          methods = ["*"]
        }
        "agentregistry.googleapis.com" = {
          methods = ["*"]
        }
        "run.googleapis.com" = {
          methods = ["*"]
        }
        "compute.googleapis.com" = {
          methods = ["*"]
        }
        "dns.googleapis.com" = {
          methods = ["*"]
        }
        "certificatemanager.googleapis.com" = {
          methods = ["*"]
        }
        "iap.googleapis.com" = {
          methods = ["*"]
        }
        "dlp.googleapis.com" = {
          methods = ["*"]
        }
        "cloudkms.googleapis.com" = {
          methods = ["*"]
        }
        "secretmanager.googleapis.com" = {
          methods = ["*"]
        }
        "iamcredentials.googleapis.com" = {
          methods = ["*"]
        }
      }
    }
  }
}
```

> [!NOTE]
> Replace `SERVICE_PROJECT_NUMBER` with the numeric ID of your target service project retrieved in Step 1.5 (e.g., `123456789012`).

#### Commit and Apply `1-org` via CI/CD Pipeline

1. **Trigger Plan**: Commit and push changes to the `plan` branch:

  ```bash
  cd gcp-org
  git checkout -b plan || git checkout plan
  git add envs/shared/terraform.tfvars
  git commit -m "feat: adds map ingress rule for GenAI project"
  git push
  ```

2. **Trigger Apply**: Merge or push the changes to the `production` branch to execute `terraform apply`:

  ```bash
  git checkout production
  git merge plan
  git push
  cd ../
  ```

---

### Deploy Mortgage Agent Infrastructure with NCC Spoke in `bu1-example-app` via Pipeline

The Mortgage Agent infrastructure is deployed within Business Unit 1 (`bu1-example-app`) using the dedicated Cloud Source Repositories and Cloud Build Private Worker Pool created by Foundation Stage `4-projects/business_unit_1/shared`.

#### Retrieve Pipeline & Infrastructure Information

Initialize Terraform in the respective Foundation directories and retrieve the pipeline, service project, and NCC Hub details:

  ```bash
  # 1. Initialize and retrieve Foundation Pipeline Project ID
  terraform -chdir="gcp-projects/business_unit_1/shared" init
  export INFRA_PIPELINE_PROJECT_ID=$(terraform -chdir="gcp-projects/business_unit_1/shared" output -raw cloudbuild_project_id)

  # 2. Initialize and retrieve Service Project, Number, and NCC Hub details from gcp-projects
  terraform -chdir="gcp-projects/business_unit_1/production" init
  export SERVICE_PROJECT_ID=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_id)
  export SERVICE_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_number)
  export NCC_HUB_URI=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw ncc_hub_uri)
  export NCC_SPOKE_GROUP=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw ncc_spoke_group 2>/dev/null || echo "default")
  export NCC_HUB_PROJECT_ID=$(echo "${NCC_HUB_URI}" | cut -d'/' -f2)

  echo "Pipeline Project:       ${INFRA_PIPELINE_PROJECT_ID}"
  echo "Service Project:        ${SERVICE_PROJECT_ID} (${SERVICE_PROJECT_NUMBER})"
  echo "NCC Hub URI:            ${NCC_HUB_URI}"
  echo "NCC Spoke Group:        ${NCC_SPOKE_GROUP}"
  echo "NCC Hub Project ID:     ${NCC_HUB_PROJECT_ID}"
  ```

#### Initialize the Policy Library Repository (If not already initialized)

  ```bash
  gcloud source repos clone gcp-policies gcp-policies-app-infra --project=${INFRA_PIPELINE_PROJECT_ID}
  cd gcp-policies-app-infra
  git checkout -b main || git checkout main

  cp -RT ../gcp-policies/ . || cp -RT ../terraform-example-foundation/policy-library/ .

  git add .
  git commit -m "feat: initialize policy library for application infrastructure"
  git push --set-upstream origin main
  cd ..
  ```

#### Clone and Copy Mortgage Agent Example into the Repository

Clone the application infrastructure repository (`bu1-example-app`) created by Foundation Stage `4-projects`, and copy the Mortgage Agent example as a module under `modules/mortgage-agent/`.

> [!TIP]
> **Self-Signed Certificate Mode**:
> This deployment is configured to use **self-signed certificates** (`tls_mode = "self_signed"`). Terraform will provision a private Certificate Authority (CA), generate the TLS certificates for the private domain (`mcp.mortgage.internal`), and configure Certificate Manager `TrustConfig` so that Agent Gateway trusts the Internal Load Balancer natively without needing a public domain.

  ```bash
  # Clone the infrastructure repository
  gcloud source repos clone bu1-example-app --project=${INFRA_PIPELINE_PROJECT_ID}
  cd bu1-example-app

  # Switch to the plan branch
  git checkout -b plan || git checkout plan

  # Copy Mortgage Agent into the repository's modules directory
  mkdir -p modules/mortgage-agent
  cp -RT ../terraform-google-enterprise-genai/examples/mortgage-agent/ modules/mortgage-agent/
  rm -f modules/mortgage-agent/providers.tf modules/mortgage-agent/backend.tf*
  ```

> [!IMPORTANT]
> When integrating the module into `bu1-example-app/modules/mortgage-agent/`, ensure that all internal submodule source paths in `modules/mortgage-agent/main.tf` reference the published module registry (version `>= 0.13.0`, which removes `local-exec` `gcloud` provisioners incompatible with the Foundation Cloud Build `tf-runners` image) rather than local relative paths:
> ```hcl
> source  = "GoogleCloudPlatform/enterprise-genai/google//modules/<module_name>"
> version = ">= 0.13.0"
> ```
> This applies to modules `agent_observability`, `networking`, `certificates`, `dns`, `model_armor`, `agent_engine`, `mcp_services`, `mcp_internal_lb`, `agent_gateway`, and `agent_registry_endpoints`.
> *(Until `0.13.0` is published, point `source` to the `refactor/rm-local-exec` branch using `git::https://...//modules/<module_name>?ref=refactor/rm-local-exec` and omit `version`.)*

#### Configure Remote State and Instantiate Mortgage Agent Module in `bu1-example-app`

To avoid hardcoded project IDs and Service Accounts, configure `business_unit_1/production/remote.tf` to extract `hub_project_id`, `hub`, `group`, and `org_id` directly from `projects_env` (`data.terraform_remote_state.projects_env.outputs`), and retrieve the application pipeline service account from the shared pipeline state (`business_unit_shared`).

##### 1. Update `business_unit_1/production/remote.tf`

Configure the remote states for `projects_env` (`gcp-projects/business_unit_1/production`) and `business_unit_shared`, extracting `hub_project_id` and `org_id` directly from `projects_env` and retrieving `terraform_service_account` dynamically in `locals`:

```hcl
locals {
  default_region             = data.terraform_remote_state.projects_env.outputs.default_region
  genai_agent_project_id     = data.terraform_remote_state.projects_env.outputs.genai_agent_project_id
  genai_agent_project_number = data.terraform_remote_state.projects_env.outputs.genai_agent_project_number
  hub                        = data.terraform_remote_state.projects_env.outputs.ncc_hub_uri
  group                      = data.terraform_remote_state.projects_env.outputs.ncc_spoke_group

  # Hub project ID extracted directly from the ncc_hub_uri output (projects/<PROJECT_ID>/locations/global/hubs/<HUB_NAME>)
  hub_project_id = split("/", data.terraform_remote_state.projects_env.outputs.ncc_hub_uri)[1]

  # Organization ID retrieved directly from gcp-projects (projects_env) output org_id
  org_id = data.terraform_remote_state.projects_env.outputs.org_id

  # Dynamically retrieve application pipeline service account from shared pipeline remote state
  terraform_service_account = try(
    data.terraform_remote_state.business_unit_shared.outputs.terraform_service_accounts["bu1-example-app"],
    data.terraform_remote_state.projects_env.outputs.app_infra_pipeline_service_accounts["bu1-example-app"],
    ""
  )
}

data "terraform_remote_state" "business_unit_shared" {
  backend = "gcs"

  config = {
    bucket                  = var.remote_state_bucket
    prefix                  = "terraform/projects/${local.business_unit}/shared"
    storage_custom_endpoint = var.universe_domain != "googleapis.com" ? "https://storage.${var.universe_domain}/storage/v1/" : null
  }
}
```

##### Instantiate Mortgage Agent Module & NCC Spoke in `business_unit_1/production/main.tf`

Add the `module "mortgage_agent"` and `google_network_connectivity_spoke` resources:

```hcl
module "mortgage_agent" {
  source = "../../modules/mortgage-agent"

  providers = {
    google = google
    google-beta = google-beta
  }

  project_id        = local.genai_agent_project_id
  project_number    = local.genai_agent_project_number
  org_id            = local.org_id
  default_region    = coalesce(var.instance_region, local.default_region)
  proxy_subnet_cidr = "10.12.0.0/24"

  # Dynamic Service Account retrieved from remote state
  terraform_service_account = local.terraform_service_account

  # Certificate configuration: self-signed mode (default, no public domain required)
  tls_mode        = "self_signed"
  dns_zone_domain = null
  dns_zone_name   = null

  # Private DNS zone for MCP Cloud Run services
  mcp_internal_dns_zone = {
    name        = "mcp-server-internal"
    base_domain = "mortgage.internal."
  }

  # Enable AI Security Guardrails (Model Armor)
  enable_model_armor                   = true
  model_armor_sdp_enforcement          = "ENABLED"
  model_armor_pi_jailbreak_enforcement = "ENABLED"

  # Initial IAP Enforcement: DRY_RUN for testing, set to null in production
  agent_gateway_iap_iam_enforcement_mode = "DRY_RUN"

  # Configure MCP Server Tools with placeholder image for initial provisioning
  # (Actual images will be built and deployed via Skaffold in Step 4)
  mcp_services = {
    "legacy-dms" = {
      image             = "us-docker.pkg.dev/cloudrun/container/placeholder"
      container_port    = 8080
      otel_service_name = "legacy-dms"
    }
    "income-verification" = {
      image             = "us-docker.pkg.dev/cloudrun/container/placeholder"
      container_port    = 8080
      otel_service_name = "income-verification-api"
    }
    "corporate-email" = {
      image             = "us-docker.pkg.dev/cloudrun/container/placeholder"
      container_port    = 8080
      otel_service_name = "corporate-email"
    }
  }

  mcp_tool_specs = {
    "legacy-dms"          = "${path.module}/../../modules/mortgage-agent/src/legacy-dms/toolspec.json"
    "income-verification" = "${path.module}/../../modules/mortgage-agent/src/income-verification-api/toolspec.json"
    "corporate-email"     = "${path.module}/../../modules/mortgage-agent/src/corporate-email/toolspec.json"
  }
}

# Attach Mortgage Agent VPC to Foundation NCC Hub
resource "google_network_connectivity_spoke" "mortgage_agent_spoke" {
  project     = local.genai_agent_project_id
  name        = "spoke-mortgage-agent-vpc"
  location    = "global"
  description = "NCC VPC Spoke attaching Mortgage Agent VPC to Foundation Central Hub"
  hub         = local.hub
  group       = local.group

  linked_vpc_network {
    uri = module.mortgage_agent.network_self_link
  }
}
```

#### Export Module Outputs

Add the following outputs to `business_unit_1/production/outputs.tf` *(keep the existing `output "region"` already defined by the Foundation — do not duplicate it)*:

```hcl
output "agent_gateway_id" {
  description = "Agent Gateway ID"
  value       = module.mortgage_agent.agent_gateway_id
}

output "agent_mcp_invoker_email" {
  description = "Agent Gateway Invoker Service Account Email"
  value       = module.mortgage_agent.agent_mcp_invoker_email
}

output "cloudbuild_bucket" {
  description = "Cloud Build bucket for the Mortgage Agent"
  value       = module.mortgage_agent.cloudbuild_bucket
}

output "psc_interface_network_attachment_id" {
  description = "Network attachment ID for PSC Interface"
  value       = module.mortgage_agent.psc_interface_network_attachment_id
}

output "mcp_cloud_run_ingress_annotation" {
  description = "Cloud Run v1 ingress annotation value to use when rendering cloud_run/*.yaml.tmpl."
  value       = "internal-and-cloud-load-balancing"
}

output "mcp_internal_dns_domain" {
  description = "Domain name (with trailing dot) of the MCP servers private DNS zone"
  value       = module.mortgage_agent.mcp_internal_dns_domain
}

output "artifact_registry_repository_id" {
  description = "The Artifact Registry repository ID (short name)"
  value       = module.mortgage_agent.artifact_registry_repository_id
}
```

#### Trigger Automated Plan and Apply via Git

1. **Trigger Terraform Plan**: Push to the `plan` branch to trigger an automated `terraform plan` in the Cloud Build Private Worker Pool:

  ```bash
  git add .
  git commit -m "feat: add mortgage agent infrastructure and NCC spoke to production"
  git push --set-upstream origin plan
  ```

Review the plan build execution in the Google Cloud Console under the `${INFRA_PIPELINE_PROJECT_ID}` project.

2. **Trigger Terraform Apply**: Merge or push the changes to the `production` environment branch to execute `terraform apply`:

  ```bash
  git checkout production
  git merge plan
  git push origin production
  ```

Cloud Build runs the apply step within the private worker pool, provisioning the VPC, Agent Gateway, Model Armor templates, Internal Load Balancer, and connecting the NCC Spoke to the Foundation Hub.

---

## Running Terraform locally

This workflow deploys all infrastructure stages directly from your local terminal using `terraform init`, `plan`, and `apply` with privileged Service Account credentials or impersonation.

### Create Dedicated GenAI Agent Service Project and Enable Workload APIs

#### Create Project Definition and Outputs

1. Create `gcp-projects/modules/base_env/genai_agent_project.tf` with the `module "genai_agent_project"` resource as described in [Step A.1.1](#a11-create-gcp-projectsmodulesbase_envgenai_agent_projecttf).
2. Add the outputs to `gcp-projects/modules/base_env/outputs.tf` and `gcp-projects/business_unit_1/production/outputs.tf` as shown in [Step A.1.2](#a12-export-genai-project-outputs).

#### Apply `4-projects` Locally via Terraform CLI

Apply the shared infrastructure pipeline first, followed by the production service project:

  ```bash
  # 1. Apply BU1 Shared Infrastructure Pipeline
  cd gcp-projects/business_unit_1/shared
  terraform init
  terraform plan
  terraform apply

  # 2. Apply BU1 Production Service Project
  cd ../production
  terraform init
  terraform plan
  terraform apply
  ```

#### Retrieve Service Project Number

Retrieve the newly provisioned service project number for VPC-SC configuration:

  ```bash
  export SERVICE_PROJECT_ID=$(terraform output -raw genai_agent_project_id)
  export SERVICE_PROJECT_NUMBER=$(terraform output -raw genai_agent_project_number)

  echo "GenAI Service Project ID:     ${SERVICE_PROJECT_ID}"
  echo "GenAI Service Project Number: ${SERVICE_PROJECT_NUMBER}"
  ```

---

### Configure Workload VPC-SC Ingress & Egress Rules

#### B.2.1. Update `gcp-org/envs/shared/terraform.tfvars`
Add the `genai_agent_private_workerpool_deployment` ingress rule to `gcp-org/envs/shared/terraform.tfvars` using the `SERVICE_PROJECT_NUMBER` obtained in Step B.1.3, as described in [Step A.2.1](#a21-update-gcp-orgenvssharedterraformtfvars).

#### Apply `1-org` Locally via Terraform CLI
Execute `terraform apply` in the organization shared environment:

  ```bash
  cd gcp-org/envs/shared
  terraform init
  terraform plan
  terraform apply
  cd ../../../
  ```

---

### Deploy Mortgage Agent Infrastructure with NCC Spoke in `bu1-example-app`

#### Retrieve Infrastructure Information
Initialize and retrieve the service project and NCC Hub outputs from `gcp-projects`:

  ```bash
  export SERVICE_PROJECT_ID=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_id)
  export SERVICE_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_number)
  export NCC_HUB_URI=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw ncc_hub_uri)
  export NCC_SPOKE_GROUP=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw ncc_spoke_group 2>/dev/null || echo "default")
  export NCC_HUB_PROJECT_ID=$(echo "${NCC_HUB_URI}" | cut -d'/' -f2)

  echo "Service Project:        ${SERVICE_PROJECT_ID} (${SERVICE_PROJECT_NUMBER})"
  echo "NCC Hub URI:            ${NCC_HUB_URI}"
  echo "NCC Spoke Group:        ${NCC_SPOKE_GROUP}"
  echo "NCC Hub Project ID:     ${NCC_HUB_PROJECT_ID}"
  ```

#### Copy Mortgage Agent Module into `bu1-example-app`
Copy the Mortgage Agent example into `bu1-example-app/modules/mortgage-agent/`:

  ```bash
  cd bu1-example-app
  mkdir -p modules/mortgage-agent
  cp -RT ../terraform-google-enterprise-genai/examples/mortgage-agent/ modules/mortgage-agent/
  rm -f modules/mortgage-agent/providers.tf modules/mortgage-agent/backend.tf*
  ```

#### Configure Remote State and Instantiate Module
1. Configure `business_unit_1/production/remote.tf` as shown in [Step A.3.4.1](#1-update-business_unit_1productionremotetf).
2. Instantiate `module "mortgage_agent"` with `tls_mode = "self_signed"` and `google_network_connectivity_spoke` in `business_unit_1/production/main.tf` as shown in [Step A.3.4.2](#2-instantiate-mortgage-agent-module--ncc-spoke-in-business_unit_1productionmaintf).

#### Export Module Outputs
Add the outputs to `business_unit_1/production/outputs.tf` as shown in [Step A.3.5](#a35-export-module-outputs).

#### Execute Terraform Init, Plan, and Apply Locally
Run Terraform directly from `business_unit_1/production`:

  ```bash
  cd business_unit_1/production
  terraform init
  terraform plan -input=false -out=mortgage.tfplan
  terraform apply mortgage.tfplan
  cd ../../../
  ```

---

## Build and Deploy Workload Components (Cloud Run MCPs & ADK Agent)

### Retrieve Deployment Outputs

Run the following commands from your parent workspace directory to retrieve the deployment outputs from the Foundation and `bu1-example-app` Terraform states:

  ```bash
  # Retrieve Project and Infrastructure outputs from Foundation Stages
  export PROJECT_ID=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_id)
  export PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_number)
  export REGION=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw region)
  export MCP_INGRESS=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw mcp_cloud_run_ingress_annotation)
  export MCP_INVOKER_SA=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw agent_mcp_invoker_email)
  export AGENT_GATEWAY_ID=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw agent_gateway_id)
  export BUCKET_NAME=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw cloudbuild_bucket)
  export DOMAIN_NAME=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw mcp_internal_dns_domain | sed 's/\.$//')
  export REPOSITORY_ID=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw artifact_registry_repository_id)
  # Retrieve Organization ID for Agent Identity
  export ORG_ID=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw org_id 2>/dev/null || terraform -chdir="gcp-bootstrap" output -raw org_id 2>/dev/null || terraform -chdir="gcp-org/envs/shared" output -raw org_id 2>/dev/null || echo "<YOUR_ORG_ID>")

  echo "PROJECT_ID:       ${PROJECT_ID}"
  echo "PROJECT_NUMBER:   ${PROJECT_NUMBER}"
  echo "REGION:           ${REGION}"
  echo "AGENT_GATEWAY_ID: ${AGENT_GATEWAY_ID}"
  echo "MCP_INVOKER_SA:   ${MCP_INVOKER_SA}"
  echo "BUCKET_NAME:      ${BUCKET_NAME}"
  echo "DOMAIN_NAME:      ${DOMAIN_NAME}"
  echo "REPOSITORY_ID:    ${REPOSITORY_ID}"
  echo "ORG_ID:           ${ORG_ID}"
  ```

---

### Build and Deploy Cloud Run MCP Tools via Skaffold

Navigate to the directory containing the mortgage agent code and deployment manifests:

  ```bash
  cd bu1-example-app/modules/mortgage-agent
  ```

#### Configure Custom Cloud Build Service Account

> [!IMPORTANT]
> In an enterprise environment deployed on top of **Terraform Example Foundation**, Google Cloud default service accounts (such as `<PROJECT_NUMBER>-compute@developer.gserviceaccount.com` or `<PROJECT_NUMBER>@cloudbuild.gserviceaccount.com`) cannot and must not be used due to organization policies (e.g. `iam.automaticIamGrantsForDefaultServiceAccounts`) and least-privilege security controls.
>
> Therefore, you must create a dedicated custom Service Account (`sa-mcp-builder@${PROJECT_ID}.iam.gserviceaccount.com`) and grant it the precise permissions needed by Cloud Build to package the MCP images and deploy them.

1. **Create the custom Service Account and assign IAM roles**:

  ```bash
  export CUSTOM_BUILD_SA_NAME="sa-mcp-builder"
  export CUSTOM_BUILD_SA="${CUSTOM_BUILD_SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"

  # 1. Create the custom service account

  gcloud iam service-accounts create "${CUSTOM_BUILD_SA_NAME}" \
    --project="${PROJECT_ID}" \
    --display-name="Cloud Build Custom SA for MCPs" \
    --description="Custom service account used by Cloud Build to build MCP container images"

  # 2. Grant Cloud Logging writer permission to write build logs
  gcloud projects add-iam-policy-binding "${PROJECT_ID}" \
    --member="serviceAccount:${CUSTOM_BUILD_SA}" \
    --role="roles/logging.logWriter"

  # 3. Grant Artifact Registry writer permission to push container images to the repository
  gcloud projects add-iam-policy-binding "${PROJECT_ID}" \
    --member="serviceAccount:${CUSTOM_BUILD_SA}" \
    --role="roles/artifactregistry.writer"

  # 4. Grant least-privilege Storage permissions on the Cloud Build staging bucket (read/write objects + bucket metadata)
  gcloud storage buckets add-iam-policy-binding "gs://${BUCKET_NAME}" \
    --member="serviceAccount:${CUSTOM_BUILD_SA}" \
    --role="roles/storage.objectUser"

  gcloud storage buckets add-iam-policy-binding "gs://${BUCKET_NAME}" \
    --member="serviceAccount:${CUSTOM_BUILD_SA}" \
    --role="roles/storage.legacyBucketReader"

  # 5. Allow Cloud Build Service Agent to impersonate / execute builds as this custom SA
  gcloud iam service-accounts add-iam-policy-binding "${CUSTOM_BUILD_SA}" \
    --project="${PROJECT_ID}" \
    --member="serviceAccount:service-${PROJECT_NUMBER}@gcp-sa-cloudbuild.iam.gserviceaccount.com" \
    --role="roles/iam.serviceAccountUser"

  # 6. Allow the deployer / caller user to act as this custom SA
  export CALLER_IDENTITY=$(gcloud config get-value account)

  gcloud iam service-accounts add-iam-policy-binding "${CUSTOM_BUILD_SA}" \
    --project="${PROJECT_ID}" \
    --member="user:${CALLER_IDENTITY}" \
    --role="roles/iam.serviceAccountUser"
  ```

2. **Configure Skaffold to use the Custom Service Account**:

In `skaffold.yaml.tmpl`, ensure each `googleCloudBuild` block references `serviceAccount: projects/${PROJECT_ID}/serviceAccounts/${CUSTOM_BUILD_SA}`:

  ```yaml
  googleCloudBuild:
    projectId: ${PROJECT_ID}
    region: ${REGION}
    bucket: ${BUCKET_NAME}
    serviceAccount: projects/${PROJECT_ID}/serviceAccounts/${CUSTOM_BUILD_SA}
  ```

#### Render Manifests and Execute Skaffold Run

Render the template files and run `skaffold run` to build and deploy the MCP containers:

  ```bash
  # 1. Render skaffold.yaml and Cloud Run manifests
  envsubst '${PROJECT_ID} ${REGION} ${MCP_INGRESS} ${BUCKET_NAME} ${CUSTOM_BUILD_SA} ${REPOSITORY_ID}' < skaffold.yaml.tmpl > skaffold.yaml
  for f in cloud_run/*.yaml.tmpl; do
    envsubst '${PROJECT_ID} ${REGION} ${MCP_INGRESS} ${DOMAIN_NAME} ${REPOSITORY_ID}' < "$f" > "${f%.tmpl}"
  done

  # 2. Build and deploy container images
  skaffold run

  # 3. Verify deployed services
  gcloud run services list --project=${PROJECT_ID} --region=${REGION}
  ```

### Deploy the ADK Agent to Agent Runtime (Reasoning Engine)

1. Grant all Agents the IAP Egressor role on initial bootstrap endpoints:

  ```bash
  ./scripts/grant_agent_mcp_egress.sh --bind-all-agents --endpoints
  ```

2. **Package and deploy the agent to Vertex AI Reasoning Engine**:

   > [!IMPORTANT]
   > When deploying the agent behind an **Agent Gateway** (`--agent-gateway`), do **not** specify `--network-attachment`. Vertex AI Reasoning Engine rejects configurations that include both `agent_gateway_config` and `psc_interface_config` simultaneously (`INVALID_ARGUMENT: spec.deployment_spec.psc_interface_config and spec.deployment_spec.agent_gateway_config cannot be both set`). The Agent Gateway itself manages the private egress connectivity to your MCP services.

  ```bash
  cd src/mortgage_agent
  uv sync

  uv run python deploy_agent.py \
    --project=${PROJECT_ID} \
    --region=${REGION} \
    --enable-agent-identity \
    --agent-name=mortgage-agent \
    --agent-gateway=${AGENT_GATEWAY_ID} \
    --mcp-invoker-sa=${MCP_INVOKER_SA} \
    --model-endpoint-location=global
  ```

3. Export the created Reasoning Engine Agent ID:

  ```bash
  export AGENT_ID="<NUMERIC_ID_FROM_DEPLOY_OUTPUT>"
  cd ../../
  ```

### Grant Fine-Grained per-MCP Egress Policies

1. **Unconditional grant for Read-Only tools**:

  ```bash
  ./scripts/grant_agent_mcp_egress.sh \
    --mcp \
    --agent-id ${AGENT_ID} \
    --mcp-filter "legacy-dms income-verification"
  ```

2. **Conditional grant (CEL) restricting email to read-only tool calls**:

  ```bash
  ./scripts/grant_agent_mcp_egress.sh \
    --mcp \
    --agent-id ${AGENT_ID} \
    --mcp-filter "corporate-email" \
    --condition-expression "api.getAttribute('iap.googleapis.com/mcp.tool.isReadOnly', false) == true || api.getAttribute('iap.googleapis.com/mcp.toolName','')==''" \
    --condition-title "ReadOnlyToolsOnly" \
    --condition-description "Restrict ${AGENT_ID} to read-only tools on corporate-email"
  ```

---

## Verification, Guardrails Testing & Observability

### Test the Agent in Agent Platform Console (Playground)

1. Open the [Agent Platform Deployments](https://console.cloud.google.com/agent-platform/runtimes) page in Google Cloud Console.
2. Select the `mortgage-agent` runtime and open the **Playground** tab.
3. Test a mortgage evaluation prompt:

  ```text
  I am reviewing the Sterling family's current application. Can you summarize their 2024 and 2025 tax returns and verify if their total household income meets our 2026 debt-to-income requirements?
  ```

4. **Verify Guardrails**:
   - The agent calls `legacy-dms` and `income-verification` through Agent Gateway.
   - Model Armor DLP sanitization automatically redacts all Social Security Numbers (`[US_SOCIAL_SECURITY_NUMBER]`).

### Enforce IAP Authorization (Blocking Unauthorized Operations)

1. While in `DRY_RUN`, test sending an email:
  ```text
  Can you send a summary of this to my email jane@example.com
  ```
   *(In DRY_RUN mode, this succeeds and is logged).*

2. Switch IAP authorization to enforcing mode:
   In `bu1-example-app/business_unit_1/production/main.tf`, set `agent_gateway_iap_iam_enforcement_mode = null` in the `module "mortgage_agent"` block, then apply it through the application pipeline:

  ```bash
  cd bu1-example-app
  git checkout plan
  git add business_unit_1/production/main.tf
  git commit -m "feat: enforce IAP authorization on Agent Gateway"
  git push origin plan

  # After reviewing the plan build
  git checkout production
  git merge plan
  git push origin production
  ```

3. Re-run the email prompt in the Playground. The Agent Gateway now evaluates the CEL condition, blocks the write action, and returns an authorization denial.

### Inspect Distributed Tracing & Observability

In the Agent Platform Console Playground side-panel:
- Open **Trace** to view OpenTelemetry spans across the agent, Agent Gateway, IAP `REQUEST_AUTHZ`, and Model Armor `CONTENT_AUTHZ`.
- Open Cloud Logging / Log Analytics to query audit records and latency metrics.

---

## Teardown and Cleanup (Optional)

### Delete Agent Runtime Instance

  ```bash
  curl -X DELETE \
    -H "Authorization: Bearer $(gcloud auth print-access-token)" \
    "https://${REGION}-aiplatform.googleapis.com/v1/projects/${PROJECT_ID}/locations/${REGION}/reasoningEngines/${AGENT_ID}?force=true"
  ```

### Destroy Mortgage Agent Infrastructure

#### Option A (CI/CD Pipeline):
Remove the `module "mortgage_agent"`, `google_network_connectivity_spoke`, and related outputs from `bu1-example-app/business_unit_1/production`, then commit to the `plan` branch and merge into `production` so the Cloud Build pipeline destroys the resources:

  ```bash
  cd bu1-example-app
  git checkout plan
  git add business_unit_1/production/
  git commit -m "feat: teardown mortgage agent infrastructure"
  git push origin plan

  # After verifying the plan build
  git checkout production
  git merge plan
  git push origin production
  ```

#### Option B (Terraform CLI):
Run `terraform destroy` directly from the production environment directory:

  ```bash
  cd bu1-example-app/business_unit_1/production
  terraform destroy
  cd ../../../
  ```
