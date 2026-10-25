# EV_PnC_Consent_infra

Consent-specific infrastructure as code per BOM; reuses EV_PNC_infra modules.

Part of the **EV Owners Roaming Consent** project: a central, neutral consent registry and decision point for EV owners' roaming data (which hub may receive which data, for which purpose, under which KVKK safeguard). Repo family plan: `repo-plan/consent/README.md` in the project files.

## Scope

- Terraform stacks: K8s namespace/cluster, PostgreSQL HA, Kafka topics and ACLs, Redis, object storage with WORM lock, API gateway + WAF + mTLS, HSM/KMS
- Helm charts and Argo CD apps per environment (dev, test, preprod, prod)
- Two Türkiye data centres: active + warm standby, RPO ≤ 5 min, RTO ≤ 1 h
- Mandatory cost tags: project=consent, component, env, owner

## Requirements

RC-NFR-002 (see `EV_PnC_Consent_docs`, specs from `roaming-consent/spec.md`)

## Tech stack

Terraform, Helm, Argo CD

## Infrastructure (BOM)

All BOM items

## Scaling

Environments as code; preprod can scale to zero outside test windows

## Ownership

Platform/SRE · Visibility: private · Wave 1: now (Phase 0–1, Nov 2026 – Feb 2027)

## Status

Scaffold only. Not production ready.

## License

Proprietary (private repository)
