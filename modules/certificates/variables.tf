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

variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "region" {
  description = "GCP region for regional certificates"
  type        = string
}

variable "name_prefix" {
  description = "Prefix for certificate resource names"
  type        = string
  default     = "mcp"
}

variable "tls_mode" {
  description = "TLS certificate provisioning mode: 'self_signed' (default, uses private CA + TrustConfig) or 'public_ca' (uses Certificate Manager + DNS-01 authorizations with public domain)."
  type        = string
  default     = "self_signed"
  validation {
    condition     = contains(["self_signed", "public_ca"], var.tls_mode)
    error_message = "tls_mode must be either 'self_signed' or 'public_ca'."
  }
}

# ------------------------------------------------------------------------------
# Self-Signed Mode Configurations
# ------------------------------------------------------------------------------
variable "ca_common_name" {
  description = "Common Name (CN) for the self-signed Root CA"
  type        = string
  default     = "Enterprise MCP Root CA"
}

variable "mcp_dns_names" {
  description = "List of DNS Subject Alternative Names (SANs) for the self-signed MCP server certificate"
  type        = list(string)
  default     = []
}

variable "ca_validity_period_hours" {
  description = "Validity period in hours for the self-signed Root CA (default 10 years)"
  type        = number
  default     = 87600
}

variable "validity_period_hours" {
  description = "Validity period in hours for the MCP server certificate (default ~397 days, max 398 days)"
  type        = number
  default     = 9528
  validation {
    condition     = var.validity_period_hours > 0 && var.validity_period_hours <= 9552
    error_message = "validity_period_hours must be greater than 0 and cannot exceed 9552 hours (398 days) as required by modern TLS/Envoy clients in Agent Gateway."
  }
}

variable "ca_private_key_algorithm" {
  description = "Cryptographic algorithm for the self-signed Root CA private key ('RSA' or 'ECDSA')."
  type        = string
  default     = "RSA"
  validation {
    condition     = contains(["RSA", "ECDSA"], var.ca_private_key_algorithm)
    error_message = "ca_private_key_algorithm must be either 'RSA' or 'ECDSA'."
  }
}

variable "ca_rsa_bits" {
  description = "Size of the RSA key in bits for the self-signed Root CA (minimum 2048)."
  type        = number
  default     = 4096
  validation {
    condition     = var.ca_rsa_bits >= 2048
    error_message = "ca_rsa_bits must be at least 2048 to comply with Google Cloud and Agent Gateway TLS security standards."
  }
}

variable "ca_ecdsa_curve" {
  description = "ECDSA curve for the self-signed Root CA if ca_private_key_algorithm is 'ECDSA'."
  type        = string
  default     = "P384"
  validation {
    condition     = contains(["P224", "P256", "P384", "P521"], var.ca_ecdsa_curve)
    error_message = "ca_ecdsa_curve must be one of: 'P224', 'P256', 'P384', 'P521'."
  }
}

variable "cert_private_key_algorithm" {
  description = "Cryptographic algorithm for the MCP server certificate private key ('ECDSA' or 'RSA')."
  type        = string
  default     = "ECDSA"
  validation {
    condition     = contains(["ECDSA", "RSA"], var.cert_private_key_algorithm)
    error_message = "cert_private_key_algorithm must be either 'ECDSA' or 'RSA'."
  }
}

variable "cert_ecdsa_curve" {
  description = "ECDSA curve to use for the MCP server certificate private key if cert_private_key_algorithm is 'ECDSA'."
  type        = string
  default     = "P256"
  validation {
    condition     = contains(["P224", "P256", "P384", "P521"], var.cert_ecdsa_curve)
    error_message = "cert_ecdsa_curve must be one of: 'P224', 'P256', 'P384', 'P521'."
  }
}

variable "cert_rsa_bits" {
  description = "Size of the RSA key in bits for the MCP server certificate if cert_private_key_algorithm is 'RSA'."
  type        = number
  default     = 2048
  validation {
    condition     = var.cert_rsa_bits >= 2048
    error_message = "cert_rsa_bits must be at least 2048 to comply with Google Cloud and Agent Gateway TLS security standards."
  }
}

variable "ca_early_renewal_hours" {
  description = "Hours before expiration to trigger early renewal of the self-signed Root CA."
  type        = number
  default     = 8760 # 1 year before expiry
}

variable "cert_early_renewal_hours" {
  description = "Hours before expiration to trigger early renewal of the MCP server certificate."
  type        = number
  default     = 720 # 30 days before expiry
}

variable "trust_config_name" {
  description = "Optional custom name for the Certificate Manager TrustConfig. If null, derived as '${var.name_prefix}-mcp-trust'."
  type        = string
  default     = null
}

# ------------------------------------------------------------------------------
# Public CA (Certificate Manager) Configurations
# ------------------------------------------------------------------------------
variable "dns_zone_domain" {
  description = "DNS zone domain (must end with dot, e.g., 'example.com.'). Required when tls_mode = 'public_ca'."
  type        = string
  default     = null
  validation {
    condition     = var.dns_zone_domain == null || can(regex("[.]$", var.dns_zone_domain))
    error_message = "dns_zone_domain must end with a dot (e.g., 'example.com.') or be null"
  }
}

variable "public_ca_internal_subdomain" {
  description = "Subdomain prefix for internal regional endpoints in public_ca mode."
  type        = string
  default     = "internal"
}

variable "public_ca_mcp_subdomain" {
  description = "Subdomain prefix for MCP endpoints in public_ca mode."
  type        = string
  default     = "mcp"
}

variable "labels" {
  description = "Labels to apply to certificate resources"
  type        = map(string)
  default     = {}
}

variable "regional_certificate_name" {
  description = "Name for the regional certificate (public domain)"
  type        = string
  default     = "main-certificate-regional"
}

variable "internal_certificate_name" {
  description = "Name for the internal certificate covering base domain and wildcard (private endpoints)"
  type        = string
  default     = "internal-certificate-regional"
}
