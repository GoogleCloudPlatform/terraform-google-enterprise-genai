// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mortgage_agent

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/GoogleCloudPlatform/cloud-foundation-toolkit/infra/blueprint-test/pkg/gcloud"
	"github.com/GoogleCloudPlatform/cloud-foundation-toolkit/infra/blueprint-test/pkg/tft"
	"github.com/GoogleCloudPlatform/terraform-google-enterprise-genai/test/integration/testutils"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestMortgageAgentMCPs(t *testing.T) {
	setupOutput := tft.NewTFBlueprintTest(t, tft.WithTFDir("../../setup"))
	serviceAccount := setupOutput.GetStringOutput("terraform_service_account")

	err := os.Setenv("GOOGLE_IMPERSONATE_SERVICE_ACCOUNT", serviceAccount)
	if err != nil {
		t.Fatalf("failed to set GOOGLE_IMPERSONATE_SERVICE_ACCOUNT: %v", err)
	}

	exampleDir, err := filepath.Abs("../../../examples/mortgage-agent")
	if err != nil {
		t.Fatalf("failed to get absolute path for example dir: %v", err)
	}

	standalone := tft.NewTFBlueprintTest(t,
		tft.WithTFDir(exampleDir),
		tft.WithRetryableTerraformErrors(testutils.RetryableTransientErrors, 3, 2*time.Minute),
	)

	services := []struct {
		imageName   string
		serviceName string
	}{
		{"legacy-dms", "legacy-dms"},
		{"income-verification-api", "income-verification"},
		{"corporate-email", "corporate-email"},
	}

	standalone.DefineVerify(func(a *assert.Assertions) {
		projectID := standalone.GetStringOutput("project_id")
		region := standalone.GetStringOutput("region")
		cloudbuildBucket := standalone.GetStringOutput("cloudbuild_bucket")
		repositoryID := standalone.GetStringOutput("artifact_registry_repository_id")
		mcpBuilderSAName := standalone.GetStringOutput("mcp_builder_service_account_name")

		// Build and push all MCP images in a single Cloud Build run using cloudbuild.yaml
		cloudbuildConfig := filepath.Join(exampleDir, "cloudbuild.yaml")
		t.Logf("Building and pushing MCP images using %s with SA %s...", cloudbuildConfig, mcpBuilderSAName)

		buildCmd := fmt.Sprintf(
			"builds submit %s --config=%s --region=%s --project=%s --gcs-source-staging-dir=gs://%s/source --gcs-log-dir=gs://%s/logs --service-account=%s --substitutions=_REGION=%s,_REPOSITORY_ID=%s --impersonate-service-account=%s",
			exampleDir, cloudbuildConfig, region, projectID, cloudbuildBucket, cloudbuildBucket, mcpBuilderSAName, region, repositoryID, serviceAccount,
		)
		gcloud.RunCmd(t, buildCmd)

		for _, svc := range services {
			image := fmt.Sprintf("%s-docker.pkg.dev/%s/%s/%s:latest", region, projectID, repositoryID, svc.imageName)

			// Update Cloud Run Service with the newly built image
			t.Logf("Updating Cloud Run service %s with image %s...", svc.serviceName, image)
			updateCmd := fmt.Sprintf(
				"run services update %s --image=%s --region=%s --project=%s --impersonate-service-account=%s",
				svc.serviceName, image, region, projectID, serviceAccount,
			)
			gcloud.RunCmd(t, updateCmd)
		}

		// Grant all agents the IAP Egressor role on registered endpoints
		t.Log("Granting IAP Egressor role to all agents on registered endpoints...")
		scriptPath := filepath.Join(exampleDir, "scripts", "grant_agent_mcp_egress.sh")
		projectNumber := standalone.GetStringOutput("project_number")
		orgID := setupOutput.GetStringOutput("org_id")

		grantCmd := exec.Command(scriptPath, "--bind-all-agents", "--endpoints")
		grantCmd.Env = append(os.Environ(),
			fmt.Sprintf("PROJECT_ID=%s", projectID),
			fmt.Sprintf("PROJECT_NUMBER=%s", projectNumber),
			fmt.Sprintf("REGION=%s", region),
			fmt.Sprintf("ORG_ID=%s", orgID),
			fmt.Sprintf("GOOGLE_IMPERSONATE_SERVICE_ACCOUNT=%s", serviceAccount),
		)

		out, err := grantCmd.CombinedOutput()
		t.Logf("grant_agent_mcp_egress output:\n%s", string(out))
		a.NoError(err, fmt.Sprintf("failed to run grant_agent_mcp_egress.sh: %s", string(out)))

		// Validation Phase
		t.Log("Validating deployed MCP servers...")

		gcloudJsonOpts := gcloud.WithCommonArgs([]string{
			"--project", projectID,
			"--impersonate-service-account", serviceAccount,
			"--format", "json",
		})

		agentRegistryServiceIDs := terraform.OutputMap(t, standalone.GetTFOptions(), "agent_registry_service_ids")

		for _, svc := range services {
			t.Logf("Checking if Cloud Run service %s is Ready...", svc.serviceName)
			svcOp := gcloud.Run(t, fmt.Sprintf("run services describe %s --region %s", svc.serviceName, region), gcloudJsonOpts)
			readyCond := svcOp.Get("status.conditions.#(type==\"Ready\").status").String()
			a.Equal("True", readyCond, fmt.Sprintf("Cloud Run service %s should be in Ready status", svc.serviceName))

			url := svcOp.Get("status.url").String()
			a.NotEmpty(url, "Cloud Run URL should not be empty")

			t.Logf("Checking Agent Registry entry for %s...", svc.serviceName)
			svcID, exists := agentRegistryServiceIDs[svc.serviceName]
			a.True(exists, fmt.Sprintf("Agent Registry Service ID for '%s' was expected but not found", svc.serviceName))
			if exists {
				a.NotEmpty(svcID, "Agent Registry Service ID should not be empty")
			}
		}
	})
	standalone.Test()
}
