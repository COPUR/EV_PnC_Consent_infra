# EV_PnC_Consent_infra

Public infrastructure-as-code for the regulator-sponsored Plug & Charge consent authority. Environment-specific secrets stay out of this repository; modules are reused from `EV_PNC_infra-modules`.

License: [Apache License 2.0](LICENSE).

Consent Authority IaC implementing `ADR-0020` (`P1-02`) and `RC-NFR-002` dual Türkiye DC (`tr-istanbul-1` + `tr-ankara-1`, `RPO <= 5m`, `RTO <= 1h`; see [dr-failover-turkiye-dual-dc.md](runbooks/dr-failover-turkiye-dual-dc.md)), `RC-RCP-002` 400-day `COMPLIANCE` WORM storage, and `TR-18` isolated KMS/HSM partition, wired to `EV_PNC_infra-modules`.

## How to Run

```bash
go run ./cmd/consent-infra-check
./deploy/start-con-mvp.sh   # starts con-mvp stack after mac_guard.sh
./deploy/stop-con-mvp.sh    # stops con-mvp keeping volumes (-f overrides supported)
```

## How to Test

```bash
go vet ./... && go test -race -v ./...
gitleaks detect --source . --verbose
```

## Ownership

Owning squad: **CON Consent** (`consent-agent`, Kaneo board `CON`, MCP port `7102`) · Visibility: public · Wave 1.

## DORA Baseline

- First merged PR: `#3` (`2026-10-28T11:30:43Z`, `ci: add the CI review agent caller`)
- Latest merged PR recorded at baseline: `#7` (`2026-12-16T03:12:16Z`, `CON-39`)
- Merged PR count: `5` over `48.65` days (`0.72` merges/week; first PR lead time `0.17h`, median lead time `0.45h`)
