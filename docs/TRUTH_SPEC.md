# G1 Estate Factory — Ground Truth Specification (`truth.json` v2.0)

This specification defines the versioned ground-truth contract (`schema_version: "2.0"`) emitted by **G1 Estate Factory** alongside every generated synthetic enterprise estate. Its machine-readable JSON Schema lives at [truth.schema.json](../truth.schema.json).

## Design Principles

1. **Deterministic & Byte-Identical:** Rebuilding with the same `size`, `industry`, `seed`, `epoch`, and `base_port` produces a byte-identical `truth.json`. Private key material is never stored in `truth.json` — only key properties (`key_type`, `key_size`, `sig_alg`, `not_before`, `not_after`).
2. **Dynamic Expiry Evaluation:** Certificates store absolute RFC3339 `not_before` and `not_after` timestamps relative to `epoch`. Graders MUST derive expiry classes (`expired`, `expiring-30d`, `expiring-90d`, `healthy`) dynamically against the posture record's own scan timestamp, never from a frozen build-time label.
3. **Multi-Tool Ready:** Every asset is indexed by `(scope_id, target, category)` for cryptographic graders (`G1 Muster`), while `software` and `declaration_errors` provide deterministic ground truth for SBOM/vulnerability scanners and CMDB reconciliation tools.
4. **No Truth Leakage in Discovery:** `~/.g1/estates/<estate-id>.json` records only the filesystem path to `truth.json` — never embedded ground truth.

---

## Top-Level Sections

| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | Contract version (`"2.0"`). |
| `synthetic_label` | `string` | Explicit non-production synthetic estate notice. |
| `estate_name`, `company_name`, `domain` | `string` | Estate identity and synthetic internal DNS suffix. |
| `size`, `industry`, `seed`, `default_hygiene` | `string` | Planner inputs that uniquely determine the estate structure. |
| `epoch` | `RFC3339` | Estate reference clock (`YYYY-MM-DDT00:00:00Z`). |
| `epoch_offset_days`, `sequence_id` | `int`, `string` | Present when built via `--epochs <d1,d2,...>` sequences. |
| `base_port`, `live_cap` | `int` | Deterministic localhost port pool start and live-container cap. |
| `units` | `UnitPlan[]` | Business units / geographies (including acquired subsidiary on `mid`/`fortune500`). |
| `cas` | `CAPlan[]` | Synthetic Root & Intermediate CA hierarchy (with optional `campaign_id`). |
| `campaigns` | `CampaignPlan[]` | Correlated fault campaigns (`replicated-misconfig`, `expired-intermediate-ca`, `weak-keygen-batch`). |
| `drift_events` | `DriftEvent[]` | Deterministic drift between sibling epochs (`cert-aging`, `incident`, `remediation`). |
| `summary` | `TruthSummary` | Deterministic aggregate counts by tier, class, category, campaign, software, and CMDB errors. |
| `assets` | `TruthAsset[]` | Every expected cryptographic finding across `live`, `fixture`, and `dormant` tiers. |
| `software` | `HostSoftwarePlan[]` | Per-host and selected live-container PURL software packages emitted under `software/`. |
| `declaration_errors` | `DeclarationError[]` | Every seeded CMDB inaccuracy planted in `declared.json`. |

---

## Fault Campaigns (`campaigns[]` & `assets[].campaign_id`)

`mid` and `fortune500` estates always contain at least two correlated fault campaigns:
- **`replicated-misconfig`:** Shared legacy TLS configuration rolled out across a business unit's fixture hosts and a live endpoint.
- **`expired-intermediate-ca`:** An intermediate CA whose `not_after` precedes `epoch`, darkening all leaf certificates in its issuing subtree.
- **`weak-keygen-batch`:** A batch of sub-2048-bit (`RSA-1024`) leaf certificates provisioned across dev/test hosts (`fortune500`).

Graders aggregate `found / missed / misclassified` counts by `campaign_id` alongside tier and class summaries.

---

## Epoch Sequences (`--epochs <d1,d2,...>`)

Sibling estates (`<out>/epoch-<d>`) share the exact same base enterprise structure and seed, shifted by:
- Deterministic port offsets (`base_port + i * 100`) so siblings can run concurrently.
- Clock advancement (`epoch = base_epoch + d days`), causing existing certificates to age and cross expiry thresholds.
- Deterministic `drift_events`: at least one `incident` (regression) and at least one `remediation` in each later epoch (`d > 0`).

---

## Family-Fit Truth (`software[]` & `declaration_errors[]`)

- **`software[]`:** Lists every PURL package (`pkg:<ecosystem>/<name>@<version>`) emitted into `software/<scope-id>.sbom.json` (and mounted into selected live containers), including `vulnerable`, `vuln_id` (OSV/CVE), `kev`, and `severity`.
- **`declaration_errors[]`:** Lists every seeded discrepancy between `declared.json` (claimed CMDB state — never evidence) and actual estate ground truth across four classes: `wrong-version`, `phantom-host`, `false-renewal`, and `omitted-asset`.
