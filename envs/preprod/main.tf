terraform { required_version = ">= 1.6.0" }
locals { common_tags = { project = "consent", component = "consent-platform", env = "preprod", owner = "consent-squad" } }
module "consent_namespace" { source = "git::https://github.com/COPUR/EV_PNC_infra-modules.git//terraform/modules/k8s-namespace?ref=main"
  namespace_name = "ev-pnc-consent-preprod"
  tags = local.common_tags }
module "consent_postgres_ha" { source = "git::https://github.com/COPUR/EV_PNC_infra-modules.git//terraform/modules/postgres-ha?ref=main"
  instance_name = "consent-registry-pg-preprod"
  standby_region = var.standby_region
  kms_key_ref = var.kms_consent_partition_ref
  backup_retention_days = 30
  tags = merge(local.common_tags, { component = "consent-registry-db" }) }
module "consent_pdp_cache" { source = "git::https://github.com/COPUR/EV_PNC_infra-modules.git//terraform/modules/redis-cache?ref=main"
  cluster_name = "consent-decision-cache-preprod"
  auth_secret_ref = var.redis_auth_secret_ref
  tags = merge(local.common_tags, { component = "consent-decision-cache" }) }
module "consent_kafka_topics" { source = "git::https://github.com/COPUR/EV_PNC_infra-modules.git//terraform/modules/kafka-strimzi-topics?ref=main"
  cluster_name = "consent-kraft-preprod"
  topics = { "ev.consent.grant-changed.v1" = { partitions = 6, cleanup_policy = "compact", retention_ms = -1, writer_service = "consent-registry", reader_groups = ["consent-decision", "ocpi-emsp", "hub-gateway"] }, "ev.consent.grant-event-logged.v1" = { partitions = 6, cleanup_policy = "delete", retention_ms = 2592000000, writer_service = "consent-registry", reader_groups = ["consent-audit"] }, "ev.consent.decision-logged.v1" = { partitions = 6, cleanup_policy = "delete", retention_ms = 2592000000, writer_service = "consent-decision", reader_groups = ["consent-audit"] } }
  tags = merge(local.common_tags, { component = "consent-kafka" }) }
module "consent_worm_audit" { source = "git::https://github.com/COPUR/EV_PNC_infra-modules.git//terraform/modules/worm-object-storage?ref=main"
  bucket_name = "ev-pnc-consent-worm-audit-preprod"
  kms_key_ref = var.kms_consent_partition_ref
  retention_days = 400
  lock_mode = "COMPLIANCE"
  tags = merge(local.common_tags, { component = "consent-audit-worm" }) }
module "consent_mtls_gateway" { source = "git::https://github.com/COPUR/EV_PNC_infra-modules.git//terraform/modules/mtls-gateway?ref=main"
  gateway_name = "consent-api-gw-preprod"
  truststore_secret_ref = var.gateway_truststore_ref
  allowed_ingress_cidrs = var.allowed_partner_cidrs
  tags = merge(local.common_tags, { component = "consent-gateway" }) }
