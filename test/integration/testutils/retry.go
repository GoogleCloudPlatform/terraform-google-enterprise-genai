// Copyright 2022-2024 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package testutils

var (
	RetryableTransientErrors = map[string]string{

		// Error 400: There is a peering operation in progress on the local or peer network.
		".*Error 400.*There is a peering operation in progress on the local or peer network.*": "Peering operation in progress.",

		// Error code 409 for concurrent policy changes.
		".*Error 409.*There were concurrent policy changes.*": "Concurrent policy changes.",

		// API Rate limit exceeded errors can be retried.
		".*rateLimitExceeded.*": "Rate limit exceeded.",

		// Project deletion is eventually consistent. Even if google_project resources inside the folder are deleted there may be a deletion error.
		".*FOLDER_TO_DELETE_NON_EMPTY_VIOLATION.*": "Failed to delete non empty folder.",

		// Granting IAM Roles is eventually consistent.
		".*Error 403.*Permission.*denied on resource.*": "Permission denied on resource.",

		// Editing VPC Service Controls is eventually consistent.
		".*Error 403.*Request is prohibited by organization's policy.*vpcServiceControlsUniqueIdentifier.*": "Request is prohibited by organization's policy.",

		// Error code 13 during the creation of a Resource Manager Tag Value.
		".*Error getting operation for committing purpose for TagValue.*": "Failed creating TagValue.",

		// Error 403: Compute Engine API has not been used in project {} before or it is disabled.
		".*Error 403.*Compute Engine API has not been used in project.*": "Compute Engine API not enabled.",

		// Error 403: Cloud DNS API has not been used in project {} before or it is disabled.
		".*Error 403.*Cloud DNS API has not been used in project.*": "Cloud DNS API not enabled.",

		// Error 400: Service account {} does not exist.
		".*Error 400.*Service account.*does not exist*": "Error setting IAM policy",

		// Error waiting for creating service network connection. This happens randomly for development, production and nonproduction environments
		".*Error waiting for Create Service Networking Connection.*Error code 16.*Expected OAuth 2 access token.*": "Request had invalid authentication credentials.",

		// Error 400: The eTag provided {} does not match the eTag of the current version of the Access Policy, which is {}.
		".*Error 400: The eTag provided.*does not match the eTag of the current version of the Access Policy, which is.*": "Conflict during Access Policy configuration.",

		// Error code 10, message: There is another ongoing operation for the same AgentGateway
		".*There is another ongoing operation for the same AgentGateway.*": "Concurrent operation in progress for AgentGateway.",

		// Error code 10, message: Failed to update tenant configuration for AgentGateway: generic::aborted: The resource is being created and therefore can not be updated yet
		".*Failed to update tenant configuration for AgentGateway.*The resource is being created and therefore can not be updated yet.*": "AgentGateway tenant configuration is still being created.",

		// Error code 13: Transient internal error during AgentGateway creation.
		".*Error waiting for Creating AgentGateway: Error code 13, message: an internal error has occurred.*": "Transient internal error creating AgentGateway.",

		// Error 400: Buckets must be in an ACTIVE state to be modified (Cloud Logging _Default bucket updating).
		".*Error 400: Buckets must be in an ACTIVE state to be modified.*": "Logging bucket is not yet ACTIVE.",
	}
)
