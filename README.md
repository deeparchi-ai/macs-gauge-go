# MACS §9 Gauge — Performance Metrics

> **IBM lineage:** RMF (Resource Measurement Facility) + NetView

Gauge measures MACS subsystem and agent performance, detects model vendor degradation, and feeds metric data to Warden for automated recovery.

## What Gauge Measures

| Metric | Description | Alert Threshold |
|--------|------------|:---:|
| Agent latency (p50/p95/p99) | Response time distribution | p95 > 3× baseline |
| Token consumption rate | Burn rate from Regulator | Trend > 1.5× projected |
| Model vendor health | API response codes + latency | >10% errors in 5min |
| Cross-vendor correlation | All three XVal models degrading together? | Correlation score > 0.7 |
| Agent success rate | Task completion tracking | <80% over 1h |
| Link quality | Nexus circuit events | Packet loss >1% |

## Key Feature: Cross-Vendor Correlation

Critical for tri-model XVal: if Anthropic + DeepSeek + Google all degrade simultaneously, the cause is likely external (network, cloud provider outage), not vendor-specific.

## Implementation

- `pkg/gauge/` — Go package, 15+ tests
- Metrics: recursive aggregation (p50/p95/p99 from histograms)
- Correlation: Pearson correlation coefficient between vendor metric streams
- Health polling: periodic callback with configurable interval

See [MACS Governance Spec v3.0](https://github.com/deeparchi-ai/MAEA-Framework/blob/main/specs/macs-governance-spec.md#9-gauge--performance-metrics) for full design.
