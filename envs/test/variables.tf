variable "primary_region" { default = "tr-istanbul-1" }
variable "standby_region" { default = "tr-ankara-1" }
variable "kms_consent_partition_ref" { type = string }
variable "redis_auth_secret_ref" { type = string }
variable "gateway_truststore_ref" { type = string }
variable "allowed_partner_cidrs" { type = list(string) }
