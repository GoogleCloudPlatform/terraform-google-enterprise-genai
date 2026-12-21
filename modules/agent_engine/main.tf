# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     https://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# =============================================================================
# Agent Identity IAM bindings
# Grants permissions to all Agent Engine agents in this project.
# See: https://docs.cloud.google.com/agent-builder/agent-engine/agent-identity
# =============================================================================
locals {
  agent_identity_principal = "principalSet://agents.global.org-${var.org_id}.system.id.goog/attribute.platformContainer/aiplatform/projects/${var.project_number}"
}

resource "google_project_iam_member" "dataflow_sa" {
  for_each = toset(var.agent_identity_roles)
  project  = var.project_id
  role     = each.key
  member   = local.agent_identity_principal
}

# =============================================================================
# Agent MCP invoker service account
# Agents impersonate this SA at runtime to mint OIDC ID tokens for invoking
# MCP Cloud Run services. The SA itself is granted
# `roles/run.invoker` on each MCP service in modules/mcp-cloud-run, so Cloud
# Run sees the impersonated SA as the caller (the agent identity is not
# propagated; Cloud Run does not accept agents.global principalSet members
# directly today, May 2026).
# =============================================================================

resource "google_service_account" "agent_mcp_invoker" {
  project      = var.project_id
  account_id   = "agent-mcp-invoker"
  display_name = "Agent MCP invoker SA"
  description  = "OIDC token target for agents calling MCP Cloud Run services. Agent identity has project-level Token Creator allowing impersonation of this and other project SAs."
}

resource "google_service_account_iam_member" "agent_identity_token_creator" {
  role               = "roles/iam.serviceAccountTokenCreator"
  service_account_id = google_service_account.agent_mcp_invoker.name
  member             = local.agent_identity_principal
}
