# Runbook: Dual-DC Türkiye Failover (`RC-NFR-002`: RPO <= 5m, RTO <= 1h)

Promote `tr-ankara-1` warm standby, verify MirrorMaker 2 offsets, scale PDP HPA, cut over GSLB.
