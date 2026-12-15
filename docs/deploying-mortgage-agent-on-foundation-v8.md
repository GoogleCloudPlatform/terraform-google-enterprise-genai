# Deploying the Mortgage Agent on top of Terraform Example Foundation v8.0.0

These instructions explain how to deploy the **Mortgage Agent** (`examples/mortgage-agent`), a reference implementation of the
[Gemini Enterprise Agent Platform](https://cloud.google.com/blog/products/ai-machine-learning/introducing-gemini-enterprise-agent-platform), on top of the
[Terraform Example Foundation](https://cloud.google.com/architecture/security-foundations/using-example-terraform) version
[v8.0.0](https://github.com/terraform-google-modules/terraform-example-foundation) (current `main` branch, compatible with `v7.0.0` or later).
The deployment uses the `production` environment of Business Unit 1. The following table lists the parts of this deployment, in order.

<table>
<tbody>
<tr>
<td><a href="https://github.com/terraform-google-modules/terraform-example-foundation/tree/main/4-projects">4-projects</a></td>
<td>Creates the GenAI Agent service project, enables the workload APIs, and grants the IAM roles used by the application infrastructure pipeline.</td>
</tr>
<tr>
<td><a href="https://github.com/terraform-google-modules/terraform-example-foundation/tree/main/1-org">1-org</a></td>
<td>Adds the ingress rule for the service project to the VPC Service Controls perimeter.</td>
</tr>
<tr>
<td><span style="white-space: nowrap;">bu1-example-app</span></td>
<td>Deploys the Mortgage Agent infrastructure and attaches its VPC to the Foundation Network Connectivity Center (NCC) Hub.</td>
</tr>
<tr>
<td>Workload components</td>
<td>Builds and deploys the Model Context Protocol (MCP) servers on Cloud Run and the Agent Development Kit (ADK) agent on Agent Runtime.</td>
</tr>
</tbody>
</table>

For an overview of the Foundation architecture and its stages, see the
[terraform-example-foundation README](https://github.com/terraform-google-modules/terraform-example-foundation)
file.

## Purpose

The purpose of this deployment is to run an enterprise-grade AI agent on an existing Foundation. It creates the following components:

- **NCC VPC Spoke**: connects the workload VPC (`gateway-vpc`) to the centralized Hub network, giving the agent access to on-premises resources, databases, and core enterprise services without the non-transitive limitations of VPC peering.
- **Agent Gateway**: runs in egress mode. Agents cannot call MCP tools directly; Identity-Aware Proxy (IAP) authorizes each tool call through a `REQUEST_AUTHZ` Service Extension with IAM and CEL conditions.
- **Model Armor**: a `CONTENT_AUTHZ` Service Extension that filters prompt injection, jailbreaks, and Responsible AI (RAI) violations, and uses Sensitive Data Protection (DLP) to redact SSNs and other PII.
- **MCP servers**: `legacy-dms`, `income-verification-api`, and `corporate-email`, running on Cloud Run behind an Internal Application Load Balancer with Serverless NEGs.
- **Agent Runtime** (Vertex AI Reasoning Engine): runs the Python agent built with the open-source [ADK](https://google.github.io/adk-docs/), using Agent Identity.
- **Agent Registry**: catalogs the approved tools and Google APIs.
- **Agent Observability**: provides distributed OpenTelemetry tracing and auditing, backed by Log Analytics and Cloud Monitoring.

It reuses the following Foundation infrastructure:

- The VPC Service Controls (VPC-SC) perimeter and the Hub network created in steps `1-org`, `2-environments`, and `3-networks-hub-and-spoke` (or `3-networks-svpc`).
- The NCC Hub (`projects/<INTERCONNECT_PROJECT_ID>/locations/global/hubs/ncc-hub-...`) hosted in the centralized Interconnect project.
- The Business Unit 1 application infrastructure pipeline (`prj-c-bu1-infra-pipeline-xxxx`) with Cloud Build Private Worker Pools, created in step `4-projects`.

Foundation-level APIs, pipeline service account roles, and VPC-SC rules are managed declaratively in the Foundation steps.

### Architecture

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
        VPC["Mortgage Agent VPC (gateway-vpc)\nPrimary: 10.0.0.0/20 | Proxy: 10.12.0.0/24\nPSC-I: 10.11.0.0/28 | Gateway: 10.20.0.0/28"]

        AGW["Agent Gateway\n(Egress Mode + mTLS)"]
        IAP["IAP Service Extension\n(REQUEST_AUTHZ + CEL)"]
        MA["Model Armor Guardrails\n(CONTENT_AUTHZ + DLP)"]

        ILB["Internal Application Load Balancer\n(Serverless NEGs + TLS Certificate)"]
        MCP["Cloud Run MCP Servers\n(legacy-dms, income-verification, corporate-email)"]

        RE["Agent Runtime (Vertex AI Reasoning Engine)\n(ADK Agent + Agent Identity)"]

        SPOKE --> VPC
        VPC --> AGW
        AGW --> IAP
        AGW --> MA
        AGW --> ILB
        ILB --> MCP
        RE -->|"Private egress"| AGW
    end

    subgraph Pipeline["Application CI/CD Pipeline (prj-c-bu1-infra-pipeline-xxxx)"]
        WP["Cloud Build\nPrivate Worker Pool"]
        CSR["Infrastructure Repository\n(bu1-example-app)"]
        CSR --> WP
    end

    SPOKE -.->|"NCC Spoke Attachment\n(Route Exchange)"| HUB
    ServiceProject -.->|"Protected by"| VPCSC
    WP -.->|"Deploys"| ServiceProject
```

## Prerequisites

To run the commands described in this document, install the following:

- [Google Cloud SDK](https://cloud.google.com/sdk/install) version 487.0.0 or later
- [Terraform](https://www.terraform.io/downloads.html) version 1.6 or later
- [Docker](https://docs.docker.com/engine/install/)
- [Python](https://www.python.org/downloads/) version 3.12 or later
- [uv](https://docs.astral.sh/uv/) for Python dependency management
- [Skaffold](https://skaffold.dev/docs/install/) version 2.0 or later
- [gettext-base](https://www.gnu.org/software/gettext/) (for `envsubst`)
- [jq](https://jqlang.github.io/jq/download/) version 1.6 or later

**Note:** Make sure that you use the same version of Terraform throughout the Foundation and this deployment. If your Foundation is pinned to a version earlier than 1.6, update it first, as described in the [0-bootstrap prerequisites](https://github.com/terraform-google-modules/terraform-example-foundation/tree/main/0-bootstrap#prerequisites).

Also make sure that you've done the following:

1. Deployed [terraform-example-foundation](https://github.com/terraform-google-modules/terraform-example-foundation) version `v8.0.0` (or `v7.0.0` or later) through at least step `4-projects`, with either `3-networks-hub-and-spoke` or `3-networks-svpc`. Both network topologies provision the NCC Hub.

   **Note:** You can use the [foundation-deployer](https://github.com/terraform-google-modules/terraform-example-foundation/blob/main/helpers/foundation-deployer/README.md) helper to deploy the Foundation stages automatically. To deploy only the `production` environment, set `production_only_deploy = true` in `global.tfvars`.

  ```bash
  cd terraform-example-foundation/helpers/foundation-deployer
  go run main.go -tfvars_file=global.tfvars -disable_prompt
  ```

2. Granted your user the `roles/iam.serviceAccountUser` role on the following [Terraform service accounts](https://github.com/terraform-google-modules/terraform-example-foundation/blob/main/docs/GLOSSARY.md#terraform-service-account) in the Foundation [seed project](https://github.com/terraform-google-modules/terraform-example-foundation/blob/main/docs/GLOSSARY.md#seed-project):
   - `sa-terraform-bootstrap@<SEED_PROJECT_ID>.iam.gserviceaccount.com`
   - `sa-terraform-env@<SEED_PROJECT_ID>.iam.gserviceaccount.com`
   - `sa-terraform-net@<SEED_PROJECT_ID>.iam.gserviceaccount.com`
   - `sa-terraform-proj@<SEED_PROJECT_ID>.iam.gserviceaccount.com`

3. Authenticated the Google Cloud SDK and configured Application Default Credentials (ADC):

  ```bash
  gcloud auth login
  gcloud auth application-default login
  ```

4. Checked out the `production` branch and run `terraform init` in each Foundation repository.

### Directory layout

Unless stated otherwise, run the commands in this document from the parent directory of the following layout:

  ```text
  terraform-example-foundation/
  terraform-google-enterprise-genai/
  gcp-bootstrap/
  gcp-org/
  gcp-environments/
  gcp-networks/
  gcp-projects/
  bu1-example-app/          # Contains the 5-app-infra code; cloned later if you use Cloud Build
  ```

### TLS certificates and DNS

By default, this deployment uses self-signed certificates (`tls_mode = "self_signed"`), so no public domain or public Cloud DNS zone is required. Terraform creates a private Certificate Authority (CA), issues the certificate for the private domain (`mcp.mortgage.internal`), and configures a Certificate Manager `TrustConfig` so that Agent Gateway trusts the Internal Load Balancer.

To use Google-managed public certificates validated with DNS-01 instead, set `tls_mode = "public_ca"` and provide a public `dns_zone_domain` and `dns_zone_name`.

## Terraform configuration

This section describes the configuration changes used by both deployment methods. Don't make all the changes at once: the steps in [Deploying with Cloud Build](#deploying-with-cloud-build) and [Running Terraform locally](#running-terraform-locally) indicate when to make each one.

### 4-projects: Create the GenAI Agent service project

1. Create the file `gcp-projects/modules/base_env/genai_agent_project.tf` with the following content. It defines the service project, the workload APIs, the roles granted to the application pipeline service account, and the NCC roles on the Hub project.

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
    "cloudquotas.googleapis.com",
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

2. Add the following outputs to `gcp-projects/modules/base_env/outputs.tf`:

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

3. Add the following outputs to `outputs.tf` in `gcp-projects/business_unit_1/production`, `gcp-projects/business_unit_1/nonproduction`, and `gcp-projects/business_unit_1/development`:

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

4. (Cloud Build only) Set `activate_apis` in `gcp-projects/business_unit_1/shared/shared.auto.tfvars` to enable the required APIs on the CI/CD project:

```hcl
  activate_apis = [
    "dlp.googleapis.com",
    "serviceusage.googleapis.com",
    "monitoring.googleapis.com",
  ]
```

### 1-org: Configure the VPC Service Controls ingress rule

1. Retrieve the number of the service project created in `4-projects`:

  ```bash
  terraform -chdir="gcp-projects/business_unit_1/production" init
  export SERVICE_PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_number)
  echo "service project number = ${SERVICE_PROJECT_NUMBER}"
  ```

2. Add the `genai_agent_private_workerpool_deployment` rule to both `ingress_policies_map` and `ingress_policies_dry_run_map` in `gcp-org/envs/shared/terraform.tfvars`. Replace `SERVICE_PROJECT_NUMBER` with the value from the previous step, for example `123456789012`.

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
        "storage.googleapis.com"            = { methods = ["*"] }
        "logging.googleapis.com"            = { methods = ["*"] }
        "artifactregistry.googleapis.com"   = { methods = ["*"] }
        "aiplatform.googleapis.com"         = { methods = ["*"] }
        "modelarmor.googleapis.com"         = { methods = ["*"] }
        "agentregistry.googleapis.com"      = { methods = ["*"] }
        "run.googleapis.com"                = { methods = ["*"] }
        "compute.googleapis.com"            = { methods = ["*"] }
        "dns.googleapis.com"                = { methods = ["*"] }
        "certificatemanager.googleapis.com" = { methods = ["*"] }
        "iap.googleapis.com"                = { methods = ["*"] }
        "dlp.googleapis.com"                = { methods = ["*"] }
        "cloudkms.googleapis.com"           = { methods = ["*"] }
        "secretmanager.googleapis.com"      = { methods = ["*"] }
        "iamcredentials.googleapis.com"     = { methods = ["*"] }
      }
    }
  }
}
```

### Organization policy exception for Agent Gateway

The Foundation enforces Domain Restricted Sharing (`constraints/iam.allowedPolicyMemberDomains`). The `agent_gateway` module grants the following roles to the Service Extensions service agent (`service-<TENANT_PROJECT_NUMBER>@gcp-sa-dep.iam.gserviceaccount.com`), which belongs to a Google-managed organization:

- `roles/modelarmor.user`
- `roles/modelarmor.calloutUser`
- `roles/serviceusage.serviceUsageConsumer`

Configure a project-level override of this constraint for the GenAI Agent service project (`genai_agent_project_id`) after the project is created and before you deploy `bu1-example-app`.

### bu1-example-app: Add the Mortgage Agent module

1. Copy the Mortgage Agent example into the `bu1-example-app` repository:

  ```bash
  mkdir -p bu1-example-app/modules/mortgage-agent
  cp -RT terraform-google-enterprise-genai/examples/mortgage-agent/ bu1-example-app/modules/mortgage-agent/
  rm -f bu1-example-app/modules/mortgage-agent/providers.tf bu1-example-app/modules/mortgage-agent/backend.tf*
  ```

2. In `bu1-example-app/modules/mortgage-agent/main.tf`, replace the relative source paths of the submodules with the published module registry:

```hcl
source  = "GoogleCloudPlatform/enterprise-genai/google//modules/<module_name>"
version = ">= 0.13.0"
```

   This applies to the modules `agent_observability`, `networking`, `certificates`, `dns`, `model_armor`, `agent_engine`, `mcp_services`, `mcp_internal_lb`, `agent_gateway`, and `agent_registry_endpoints`.

   **Note:** Version `0.13.0` removes the `local-exec` `gcloud` provisioners, which are incompatible with the Foundation Cloud Build `tf-runners` image. Until it is published, set `source` to `git::https://...//modules/<module_name>?ref=refactor/rm-local-exec` and omit `version`.

3. Update `bu1-example-app/business_unit_1/production/remote.tf` with the following locals and data source. Keep the existing `projects_env` remote state data source, which the locals use to read the outputs of `gcp-projects/business_unit_1/production`.

```hcl
locals {
  default_region             = data.terraform_remote_state.projects_env.outputs.default_region
  genai_agent_project_id     = data.terraform_remote_state.projects_env.outputs.genai_agent_project_id
  genai_agent_project_number = data.terraform_remote_state.projects_env.outputs.genai_agent_project_number
  hub                        = data.terraform_remote_state.projects_env.outputs.ncc_hub_uri
  group                      = data.terraform_remote_state.projects_env.outputs.ncc_spoke_group
  org_id                     = data.terraform_remote_state.projects_env.outputs.org_id

  # Extracted from ncc_hub_uri (projects/<PROJECT_ID>/locations/global/hubs/<HUB_NAME>)
  hub_project_id = split("/", data.terraform_remote_state.projects_env.outputs.ncc_hub_uri)[1]

  # Application pipeline service account, read from the shared pipeline remote state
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

4. Add the Mortgage Agent module and the NCC spoke to `bu1-example-app/business_unit_1/production/main.tf`:

```hcl
module "mortgage_agent" {
  source = "../../modules/mortgage-agent"

  providers = {
    google      = google
    google-beta = google-beta
  }

  project_id        = local.genai_agent_project_id
  project_number    = local.genai_agent_project_number
  org_id            = local.org_id
  default_region    = coalesce(var.instance_region, local.default_region)
  proxy_subnet_cidr = "10.12.0.0/24"

  terraform_service_account = local.terraform_service_account

  # Self-signed certificates: no public domain required
  tls_mode        = "self_signed"
  dns_zone_domain = null
  dns_zone_name   = null

  # Private DNS zone for the MCP Cloud Run services
  mcp_internal_dns_zone = {
    name        = "mcp-server-internal"
    base_domain = "mortgage.internal."
  }

  # Model Armor guardrails
  enable_model_armor                   = true
  model_armor_sdp_enforcement          = "ENABLED"
  model_armor_pi_jailbreak_enforcement = "ENABLED"

  # DRY_RUN for testing; set to null to enforce IAP authorization
  agent_gateway_iap_iam_enforcement_mode = "DRY_RUN"

  # Placeholder images for initial provisioning; Skaffold deploys the actual images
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

# Attach the Mortgage Agent VPC to the Foundation NCC Hub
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

5. Add the following outputs to `bu1-example-app/business_unit_1/production/outputs.tf`. Keep the existing `region` output and don't duplicate it.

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

## Deploying with Cloud Build

*Warning: This method has a dependency on Cloud Source Repositories, which is [no longer available to new customers](https://cloud.google.com/source-repositories/docs). If your organization cannot use Cloud Source Repositories, follow [Running Terraform locally](#running-terraform-locally) instead.*

The following steps deploy the infrastructure through the Foundation CI/CD pipelines. In each repository, a push to the `plan` branch runs `terraform plan`, and a push to the `production` branch runs `terraform apply`. Review the plan build before you merge to `production`, and wait for the apply build to finish before you continue to the next step.

1. Make the changes described in [4-projects: Create the GenAI Agent service project](#4-projects-create-the-genai-agent-service-project).

2. Commit the changes and push the `plan` branch of `gcp-projects`:

  ```bash
  cd gcp-projects
  git checkout plan || git checkout -b plan

  git add modules/base_env/genai_agent_project.tf modules/base_env/outputs.tf
  git add business_unit_1/shared/shared.auto.tfvars business_unit_1/*/outputs.tf
  git commit -m "feat: add dedicated genai agent service project with workload APIs and NCC roles"
  git push origin plan
  ```

3. Merge the changes to the `production` branch:

  ```bash
  git checkout production
  git merge plan
  git push origin production
  cd ..
  ```

4. Make the changes described in [1-org: Configure the VPC Service Controls ingress rule](#1-org-configure-the-vpc-service-controls-ingress-rule).

5. Commit the changes and push the `plan` branch of `gcp-org`:

  ```bash
  cd gcp-org
  git checkout plan || git checkout -b plan

  git add envs/shared/terraform.tfvars
  git commit -m "feat: add VPC-SC ingress rule for GenAI project"
  git push origin plan
  ```

6. Merge the changes to the `production` branch:

  ```bash
  git checkout production
  git merge plan
  git push origin production
  cd ..
  ```

7. Configure the [organization policy exception for Agent Gateway](#organization-policy-exception-for-agent-gateway).

8. Retrieve the ID of the application infrastructure pipeline project:

  ```bash
  terraform -chdir="gcp-projects/business_unit_1/shared" init
  export INFRA_PIPELINE_PROJECT_ID=$(terraform -chdir="gcp-projects/business_unit_1/shared" output -raw cloudbuild_project_id)
  echo "infra pipeline project ID = ${INFRA_PIPELINE_PROJECT_ID}"
  ```

9. (Optional) If the policy library of the application infrastructure pipeline is not initialized yet, initialize it:

  ```bash
  gcloud source repos clone gcp-policies gcp-policies-app-infra --project=${INFRA_PIPELINE_PROJECT_ID}

  cd gcp-policies-app-infra
  git checkout main || git checkout -b main
  cp -RT ../terraform-example-foundation/policy-library/ .

  git add .
  git commit -m "feat: initialize policy library for application infrastructure"
  git push --set-upstream origin main
  cd ..
  ```

10. Clone the `bu1-example-app` repository and check out the `plan` branch:

  ```bash
  gcloud source repos clone bu1-example-app --project=${INFRA_PIPELINE_PROJECT_ID}

  cd bu1-example-app
  git checkout plan || git checkout -b plan
  cd ..
  ```

11. Make the changes described in [bu1-example-app: Add the Mortgage Agent module](#bu1-example-app-add-the-mortgage-agent-module).

12. Commit the changes and push the `plan` branch. You can review the plan build in the Google Cloud Console, under the `${INFRA_PIPELINE_PROJECT_ID}` project.

  ```bash
  cd bu1-example-app
  git add .
  git commit -m "feat: add mortgage agent infrastructure and NCC spoke to production"
  git push --set-upstream origin plan
  ```

13. Merge the changes to the `production` branch:

  ```bash
  git checkout production || git checkout -b production
  git merge plan
  git push origin production
  cd ..
  ```

14. Continue with the instructions in [Deploying the workload components](#deploying-the-workload-components).

## Running Terraform locally

The following steps deploy the infrastructure without using Cloud Build. Run them with privileged service account credentials or service account impersonation.

1. Make the changes described in [4-projects: Create the GenAI Agent service project](#4-projects-create-the-genai-agent-service-project).

2. Apply the `shared` environment of `gcp-projects`, and then the `production` environment:

  ```bash
  cd gcp-projects/business_unit_1/shared
  terraform init
  terraform plan
  terraform apply

  cd ../production
  terraform init
  terraform plan
  terraform apply
  cd ../../../
  ```

3. Make the changes described in [1-org: Configure the VPC Service Controls ingress rule](#1-org-configure-the-vpc-service-controls-ingress-rule).

4. Apply the `shared` environment of `gcp-org`:

  ```bash
  cd gcp-org/envs/shared
  terraform init
  terraform plan
  terraform apply
  cd ../../../
  ```

5. Configure the [organization policy exception for Agent Gateway](#organization-policy-exception-for-agent-gateway).

6. Make the changes described in [bu1-example-app: Add the Mortgage Agent module](#bu1-example-app-add-the-mortgage-agent-module).

7. Apply the `production` environment of `bu1-example-app`:

  ```bash
  cd bu1-example-app/business_unit_1/production
  terraform init
  terraform plan -input=false -out=mortgage.tfplan
  terraform apply mortgage.tfplan
  cd ../../../
  ```

8. Continue with the instructions in [Deploying the workload components](#deploying-the-workload-components).

## Deploying the workload components

The following steps apply to both deployment methods. Run all of them in the same shell session, because later steps use the variables exported in earlier ones.

### Retrieve the deployment outputs

1. Run `terraform output` to get the values used by the workload deployment:

  ```bash
  terraform -chdir="gcp-projects/business_unit_1/production" init
  export PROJECT_ID=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_id)
  export PROJECT_NUMBER=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw genai_agent_project_number)
  export ORG_ID=$(terraform -chdir="gcp-projects/business_unit_1/production" output -raw org_id)

  terraform -chdir="bu1-example-app/business_unit_1/production" init
  export REGION=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw region)
  export MCP_INGRESS=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw mcp_cloud_run_ingress_annotation)
  export MCP_INVOKER_SA=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw agent_mcp_invoker_email)
  export AGENT_GATEWAY_ID=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw agent_gateway_id)
  export BUCKET_NAME=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw cloudbuild_bucket)
  export DOMAIN_NAME=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw mcp_internal_dns_domain | sed 's/\.$//')
  export REPOSITORY_ID=$(terraform -chdir="bu1-example-app/business_unit_1/production" output -raw artifact_registry_repository_id)

  echo "project ID = ${PROJECT_ID}"
  echo "project number = ${PROJECT_NUMBER}"
  echo "organization ID = ${ORG_ID}"
  echo "region = ${REGION}"
  echo "MCP ingress = ${MCP_INGRESS}"
  echo "MCP invoker service account = ${MCP_INVOKER_SA}"
  echo "agent gateway ID = ${AGENT_GATEWAY_ID}"
  echo "bucket name = ${BUCKET_NAME}"
  echo "domain name = ${DOMAIN_NAME}"
  echo "repository ID = ${REPOSITORY_ID}"
  ```

2. Navigate to the Mortgage Agent directory. Run the remaining steps of this section from there.

  ```bash
  cd bu1-example-app/modules/mortgage-agent
  ```

### Build and deploy the MCP servers

Foundation organization policies, such as `iam.automaticIamGrantsForDefaultServiceAccounts`, and least-privilege controls prevent the use of the default Compute Engine and Cloud Build service accounts. The following steps create a dedicated service account to build the MCP images.

1. Create the service account:

  ```bash
  export CUSTOM_BUILD_SA_NAME="sa-mcp-builder"
  export CUSTOM_BUILD_SA="${CUSTOM_BUILD_SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"

  gcloud iam service-accounts create "${CUSTOM_BUILD_SA_NAME}" \
    --project="${PROJECT_ID}" \
    --display-name="Cloud Build Custom SA for MCPs" \
    --description="Custom service account used by Cloud Build to build MCP container images"
  ```

2. Grant the service account permission to write build logs, push container images, and use the staging bucket:

  ```bash
  for role in roles/logging.logWriter roles/artifactregistry.writer; do
    gcloud projects add-iam-policy-binding "${PROJECT_ID}" \
      --member="serviceAccount:${CUSTOM_BUILD_SA}" \
      --role="${role}"
  done

  for role in roles/storage.objectUser roles/storage.legacyBucketReader; do
    gcloud storage buckets add-iam-policy-binding "gs://${BUCKET_NAME}" \
      --member="serviceAccount:${CUSTOM_BUILD_SA}" \
      --role="${role}"
  done
  ```

3. Allow the Cloud Build service agent and your user to act as the service account:

  ```bash
  export CALLER_IDENTITY=$(gcloud config get-value account)

  for member in "serviceAccount:service-${PROJECT_NUMBER}@gcp-sa-cloudbuild.iam.gserviceaccount.com" "user:${CALLER_IDENTITY}"; do
    gcloud iam service-accounts add-iam-policy-binding "${CUSTOM_BUILD_SA}" \
      --project="${PROJECT_ID}" \
      --member="${member}" \
      --role="roles/iam.serviceAccountUser"
  done
  ```

4. In `skaffold.yaml.tmpl`, make sure that each `googleCloudBuild` block references the service account:

  ```yaml
  googleCloudBuild:
    projectId: ${PROJECT_ID}
    region: ${REGION}
    bucket: ${BUCKET_NAME}
    serviceAccount: projects/${PROJECT_ID}/serviceAccounts/${CUSTOM_BUILD_SA}
  ```

5. Render the Skaffold and Cloud Run manifests:

  ```bash
  envsubst '${PROJECT_ID} ${REGION} ${MCP_INGRESS} ${BUCKET_NAME} ${CUSTOM_BUILD_SA} ${REPOSITORY_ID}' < skaffold.yaml.tmpl > skaffold.yaml

  for f in cloud_run/*.yaml.tmpl; do
    envsubst '${PROJECT_ID} ${REGION} ${MCP_INGRESS} ${DOMAIN_NAME} ${REPOSITORY_ID}' < "$f" > "${f%.tmpl}"
  done
  ```

6. Build and deploy the MCP servers, and verify the deployed services:

  ```bash
  skaffold run
  gcloud run services list --project=${PROJECT_ID} --region=${REGION}
  ```

### Deploy the ADK agent to Agent Runtime

1. Grant all agents the IAP Egressor role on the initial bootstrap endpoints:

  ```bash
  ./scripts/grant_agent_mcp_egress.sh --bind-all-agents --endpoints
  ```

2. Package and deploy the agent:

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

  cd ../../
  ```

   **Note:** Do not specify `--network-attachment` together with `--agent-gateway`. Agent Runtime rejects configurations that set both `psc_interface_config` and `agent_gateway_config` (`INVALID_ARGUMENT`). Agent Gateway manages the private egress connectivity to the MCP servers.

3. Export the numeric agent ID shown in the output of the previous step:

  ```bash
  export AGENT_ID="<NUMERIC_ID_FROM_DEPLOY_OUTPUT>"
  ```

### Grant egress policies per MCP server

1. Grant unconditional access to the read-only MCP servers:

  ```bash
  ./scripts/grant_agent_mcp_egress.sh \
    --mcp \
    --agent-id ${AGENT_ID} \
    --mcp-filter "legacy-dms income-verification"
  ```

2. Grant conditional access to `corporate-email`, restricted to read-only tool calls by a CEL expression:

  ```bash
  ./scripts/grant_agent_mcp_egress.sh \
    --mcp \
    --agent-id ${AGENT_ID} \
    --mcp-filter "corporate-email" \
    --condition-expression "api.getAttribute('iap.googleapis.com/mcp.tool.isReadOnly', false) == true || api.getAttribute('iap.googleapis.com/mcp.toolName','')==''" \
    --condition-title "ReadOnlyToolsOnly" \
    --condition-description "Restrict ${AGENT_ID} to read-only tools on corporate-email"
  ```

3. Navigate back to the parent directory.

  ```bash
  cd ../../../
  ```

## Verifying the deployment

### Test the agent and the guardrails

1. Open the [Agent Platform Deployments](https://console.cloud.google.com/agent-platform/runtimes) page in the Google Cloud Console.
2. Select the `mortgage-agent` runtime and open the **Playground** tab.
3. Send a mortgage evaluation prompt:

  ```text
  I am reviewing the Sterling family's current application. Can you summarize their 2024 and 2025 tax returns and verify if their total household income meets our 2026 debt-to-income requirements?
  ```

4. Verify that the agent calls `legacy-dms` and `income-verification` through Agent Gateway, and that Social Security Numbers are redacted (`[US_SOCIAL_SECURITY_NUMBER]`).

### Enforce IAP authorization

1. While IAP authorization is in `DRY_RUN` mode, send the following prompt. The request succeeds and is logged.

  ```text
  Can you send a summary of this to my email jane@example.com
  ```

2. In `bu1-example-app/business_unit_1/production/main.tf`, set the enforcement mode in the `mortgage_agent` module to `null`:

```hcl
agent_gateway_iap_iam_enforcement_mode = null
```

3. Apply the change as described in [Updating the infrastructure](#updating-the-infrastructure).
4. Send the prompt again. Agent Gateway evaluates the CEL condition, blocks the write action, and returns an authorization denial.

### Inspect traces and logs

- In the **Playground** side panel, open **Trace** to view the OpenTelemetry spans across the agent, Agent Gateway, IAP (`REQUEST_AUTHZ`), and Model Armor (`CONTENT_AUTHZ`).
- Open Cloud Logging or Log Analytics to query audit records and latency metrics.

## Updating the infrastructure

After you change the configuration in `bu1-example-app/business_unit_1/production`, apply it with the same method that you used for the initial deployment.

- If you deployed with Cloud Build, commit the change to the `plan` branch:

  ```bash
  cd bu1-example-app
  git checkout plan
  git add business_unit_1/production/
  git commit -m "<COMMIT_MESSAGE>"
  git push origin plan
  ```

   After you review the plan build, merge the change to the `production` branch:

  ```bash
  git checkout production
  git merge plan
  git push origin production
  cd ..
  ```

- If you deployed locally, run Terraform in the `production` environment:

  ```bash
  cd bu1-example-app/business_unit_1/production
  terraform plan -input=false -out=mortgage.tfplan
  terraform apply mortgage.tfplan
  cd ../../../
  ```

## Destroying the Mortgage Agent

1. Delete the Agent Runtime instance:

  ```bash
  curl -X DELETE \
    -H "Authorization: Bearer $(gcloud auth print-access-token)" \
    "https://${REGION}-aiplatform.googleapis.com/v1/projects/${PROJECT_ID}/locations/${REGION}/reasoningEngines/${AGENT_ID}?force=true"
  ```

2. Destroy the infrastructure with the method that you used to deploy it:

   - If you deployed with Cloud Build, remove the `mortgage_agent` module, the `google_network_connectivity_spoke` resource, and the related outputs from `bu1-example-app/business_unit_1/production`. Then, apply the change as described in [Updating the infrastructure](#updating-the-infrastructure).
   - If you deployed locally, run `terraform destroy`:

  ```bash
  cd bu1-example-app/business_unit_1/production
  terraform destroy
  cd ../../../
  ```