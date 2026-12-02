# EV_PnC_Consent_infra (Private)

Consent Authority IaC implementing `ADR-0020` (`P1-02`) and `RC-NFR-002` dual Türkiye DC (`tr-istanbul-1` + `tr-ankara-1`, `RPO <= 5m`, `RTO <= 1h`; see [dr-failover-turkiye-dual-dc.md](runbooks/dr-failover-turkiye-dual-dc.md)), `RC-RCP-002` 400-day `COMPLIANCE` WORM storage, and `TR-18` isolated KMS/HSM partition, wired to `EV_PNC_infra-modules`.

## Verification
```bash
go vet ./... && go test -race -v ./...
go run ./cmd/consent-infra-check
```
