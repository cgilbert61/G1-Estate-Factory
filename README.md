<p align="center">
  <img src="docs/assets/g1_logo.jpg" alt="G1163RT Security Labs Logo" width="110" />
</p>

<h1 align="center">G1 Estate Factory — by G1163RT Security Labs</h1>

<p align="center">
  <a href="https://github.com/cgilbert61/G1-Estate-Factory/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/cgilbert61/G1-Estate-Factory/ci.yml?branch=main&label=CI" alt="CI" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-blue.svg" alt="License: Apache-2.0" /></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26-00ADD8.svg?logo=go" alt="Go 1.26" /></a>
  <a href="truth.schema.json"><img src="https://img.shields.io/badge/Truth%20Contract-v2.0%20JSON%20Schema-7c3aed.svg" alt="Truth Contract v2.0" /></a>
  <img src="https://img.shields.io/badge/SBOM-CycloneDX%201.6%20PURL-0284c7.svg" alt="CycloneDX 1.6 PURL SBOM" />
  <img src="https://img.shields.io/badge/PQC%20Live%20Tier-X25519MLKEM768%20%2B%20OpenSSH%209.9-15803d.svg" alt="Hybrid PQC Live Tier" />
  <img src="https://img.shields.io/badge/Safety%20Fence-Local--Only%20Synthetic-0f766e.svg" alt="Local-Only Synthetic" />
  <a href="CODE_OF_CONDUCT.md"><img src="https://img.shields.io/badge/Community-Contributor%20Covenant%20v2.1-475569.svg" alt="Community Profile" /></a>
</p>

**Deterministic, local-only Synthetic Enterprise Cryptographic Estate Generator, Multi-Epoch Simulator, and CI-Gateable Grader.**

G1 Estate Factory (`estate-factory`) builds a complete, reproducible synthetic enterprise — live Docker TLS/SSH/OpenSSL containers, fixture host file trees, dormant cryptographic artifacts, PURL SBOMs, flawed CMDB claims, and deliberately planted cryptographic faults — on a single local machine so **G1 Muster** and other G1 security tools can be scanned, tested, and graded against known ground truth without renting cloud estates.

1. **Pure Deterministic `EstatePlan` IR, 7 Industries × 3 Sizes & Correlated Fault Campaigns:** Seeded PRNG planner (`internal/planner/`) modeling `small` (~15 assets), `mid` (~120 assets), and `fortune500` (~1,500+ assets) across `financial`, `healthcare`, `federal` (single CNSA 2.0 hybrid PQC pilot enclave), `retail` (replicated store-edge fault), `manufacturing` (closed-port OT edge), `tech`, and `generic` — complete with `prod`/`dr`/`dev`/`test` geology, acquired-subsidiary Root CA clusters, `linked_to` configured-vs-observed divergences, and correlated fault campaigns (`replicated-misconfig`, `expired-intermediate-ca`, `weak-keygen-batch`).
2. **Three Real Tiers + Multi-Stack Live Diversity:** Realizes every estate across **Live** Docker containers (`FROM scratch` slim Go 1.26 TLS server with `X25519MLKEM768`, Alpine OpenSSH 9.9p2 with `mlkem768x25519-sha256`, and stock OpenSSL 3.3.7 / nginx 1.26.3 for legacy TLS 1.0/1.1 floors, bounded under ~1 GB RAM on a deterministic `127.0.0.1:<base-port>` pool with `always`/`window-overnight`/`window-dr` Compose profiles), **Fixture** host trees (`hosts/<id>/etc/{ssl,pki,ssh,nginx,apache2,haproxy}`), and **Dormant** standalone artifacts (`artifacts/` — PKCS#12 `.p12`/`.pfx`, `.kubeconfig`, cert stores, orphan keys, expired certs, HSM store refs).
3. **Epoch Sequences (`--epochs 0,30,90`) & Family-Fit Emitters (`software/`, `declared.json`):** Generates sibling estates (`epoch-0`, `epoch-30`, `epoch-90`) from the same seed with deterministic port offsets (`basePort + i*100`) and deterministic temporal drift (certificate aging/expiry, ≥1 new incident, and ≥1 remediation per later epoch), plus synthetic CycloneDX 1.6 PURL SBOMs (`software/<id>.sbom.json`) with OSV/KEV-class vulnerable packages and a claimed CMDB inventory (`declared.json`) containing seeded `wrong-version`, `phantom-host`, `false-renewal`, and `omitted-asset` errors.
4. **CI-Gateable Grader & Versioned Truth Contract (`truth.json` v2.0):** Decodes G1 Muster dual-signed (`Ed25519 + ML-DSA-65`) DSSE posture envelopes (with optional `--verify-key` verification), matches findings by `(scope_id, target, category)`, dynamically derives expected expiry classes from certificate `notAfter` vs. the posture record's own scan timestamp, verifies `linked_to` divergence and `--at` schedule reachability, and reports `found / missed / misclassified` by tier, class, and fault campaign (exiting non-zero on any miss or misclassification).
5. **Embedded Light-Mode Web GUI (DooD) & Local Discovery Convention:** Zero-Node-dependency Web GUI (`//go:embed`) with full 4-tab CLI parity (**Build Estate**, **Live Tier Control**, **Estate Explorer**, **Grade Record** with automatic `posture.dsse.json` detection), Docker-out-of-Docker `ESTATE_HOST_DIR` volume translation, and automatic `~/.g1/estates/<estate-id>.json` local discovery registration on `up` (paths only — never embedded truth data) with clean removal on `down`.

---

## Repository Layout

```text
G1-Estate-Factory/
├── cmd/
│   ├── estate-factory/        # Single-binary CLI & embedded Web GUI entrypoint
│   └── tls-probe-server/      # Slim static Go 1.26 TLS server for live-tier containers
├── pkg/factory/               # Public Go SDK (Build, BuildSequence, Up, Down, Status, Grade)
├── internal/
│   ├── cli/                   # CLI subcommands (build, up, down, grade, gui, version)
│   ├── model/                 # Pure EstatePlan IR, TruthDocument v2.0, G1-Muster type contract
│   ├── planner/               # Seeded PRNG, 7x3 industry/size geology, fault campaigns, --epochs drift, SBOM & CMDB planning
│   ├── pki/                   # Synthetic Root/Intermediate CA hierarchy, leaf certs, ASN.1 PKCS#12 & kubeconfig builders
│   ├── emitter/               # Pluggable Emitter pipeline (live, fixture, dormant, software, declared, scope, truth, docs; v2 cloud/ hook)
│   ├── runtime/               # Docker Compose up/down/status, DooD ESTATE_HOST_DIR resolver, ~/.g1/estates discovery
│   ├── grader/                # DSSE decoder + Ed25519/ML-DSA-65 verifier + tier/class/campaign grader
│   └── gui/                   # Embedded Light-Mode Web GUI server, JSON API, /healthz, and static assets
├── images/
│   ├── tls-server/            # FROM scratch slim Go TLS image (X25519MLKEM768 + classical)
│   ├── ssh-server/            # Alpine 3.21 OpenSSH 9.9p2 image (mlkem768x25519-sha256 + classical)
│   └── nginx-openssl/         # Alpine 3.21 stock OpenSSL 3.3.7 / nginx 1.26.3 image
├── docs/
│   ├── TRUTH_SPEC.md          # Human-readable specification for truth.json v2.0
│   └── assets/                # Institutional G1 logo
├── tests/                     # End-to-end acceptance tests (Gates a–f, determinism, 7x3 matrix, epochs, GUI)
├── truth.schema.json          # JSON Schema (Draft 2020-12) for truth.json v2.0
├── .github/
│   ├── workflows/ci.yml       # Automated CI (vet, race tests, binary build, determinism & --epochs smoke checks)
│   ├── ISSUE_TEMPLATE/        # Bug report & feature request templates
│   └── pull_request_template.md
├── Dockerfile                 # Root DooD GUI image (estate-factory + docker-cli + docker-cli-compose)
├── docker-compose.yml         # Dockerized Web GUI on :8090 with /var/run/docker.sock + ESTATE_HOST_DIR + ~/.g1/estates
├── install.bat / install.sh   # One-click Windows and Linux/macOS Docker launchers with /healthz polling
├── CONTRIBUTING.md            # Development setup, architectural invariants, and PR checklist
├── CODE_OF_CONDUCT.md         # Contributor Covenant v2.1
├── SECURITY.md                # Vulnerability disclosure policy & local-only safety guarantees
├── .gitleaks.toml / trivy.yaml# Secrets & container/SCA scanning configurations
├── LICENSE                    # Apache License 2.0
└── vendor/                    # Vendored Go dependencies (including G1-Muster v2.1.1+incompatible) for offline builds
```

---

## Core Domain Contracts & Schemas

### `truth.json` (`schema_version: "2.0"` — [truth.schema.json](truth.schema.json) & [docs/TRUTH_SPEC.md](docs/TRUTH_SPEC.md))

| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | Versioned contract (`"2.0"`). |
| `epoch`, `epoch_offset_days`, `sequence_id` | `RFC 3339`, `int`, `string` | Reference clock (`YYYY-MM-DDT00:00:00Z`) and `--epochs` sibling lineage. |
| `units[]` / `cas[]` | `UnitPlan[]`, `CAPlan[]` | Business units, acquired-subsidiary cluster, and Root/Intermediate CA hierarchy. |
| `campaigns[]` | `CampaignPlan[]` | Correlated fault campaigns (`replicated-misconfig`, `expired-intermediate-ca`, `weak-keygen-batch`). |
| `drift_events[]` | `DriftEvent[]` | Deterministic drift between `--epochs` siblings (`cert-aging`, `incident`, `remediation`). |
| `assets[]` | `TruthAsset[]` | Every expected finding indexed by `(scope_id, target, category)` across `live`, `fixture`, `dormant` with absolute `not_before`/`not_after`, `linked_to`, and `campaign_id` (never key bytes). |
| `software[]` | `HostSoftwarePlan[]` | Per-host and selected live-container CycloneDX PURL packages (`software/<id>.sbom.json`) with `vulnerable`, `vuln_id`, `kev`, `severity`. |
| `declaration_errors[]` | `DeclarationError[]` | Every seeded CMDB error in `declared.json` (`wrong-version`, `phantom-host`, `false-renewal`, `omitted-asset`). |

### Local Discovery Descriptor (`~/.g1/estates/<estate-id>.json`)

| Field | Type | Description |
|---|---|---|
| `estate_id`, `size`, `industry`, `seed`, `epoch` | `string` | Estate identity metadata (written on `up`, removed on `down`). |
| `estate_dir`, `scope_path`, `declared_path`, `software_dir`, `truth_path` | `string` | Host-resolved filesystem paths ONLY — **never embeds truth data**. |
| `window`, `profiles[]`, `up_at` | `string`, `[]string`, `RFC 3339` | Active `--at` schedule window (`daytime`, `overnight`, `dr`), Compose profiles, and start timestamp. |

---

## Quickstart (CLI, Epoch Sequences & G1 Muster Grading)

### 0. Build the Single Binary

```bash
go build -mod=vendor -buildvcs=false -trimpath -ldflags="-s -w" -o dist/estate-factory ./cmd/estate-factory
```

### 1. Generate a Deterministic Synthetic Enterprise

```bash
./dist/estate-factory build \
  --size mid \
  --industry financial \
  --seed meridian-01 \
  --epoch 2026-06-15 \
  --base-port 18000 \
  --out ./estates/meridian-fin
```

Or generate a **3-epoch temporal drift sequence** (`epoch-0`, `epoch-30`, `epoch-90` with port pools `18000`, `18100`, `18200`):

```bash
./dist/estate-factory build \
  --size mid \
  --industry financial \
  --seed meridian-01 \
  --epoch 2026-06-15 \
  --epochs 0,30,90 \
  --base-port 18000 \
  --out ./estates/meridian-seq
```

### 2. Bring Up the Live Tier, Scan with G1 Muster & Grade

```bash
# Start live tier (daytime | overnight | dr) — writes ~/.g1/estates/<id>.json
./dist/estate-factory up --dir ./estates/meridian-fin --at daytime

# Scan directly with G1 Muster (zero hand edits to scope.json)
muster scan \
  --scope ./estates/meridian-fin/scope.json \
  --key   ./estates/meridian-fin/muster-keys.json \
  --out   ./estates/meridian-fin/posture.dsse.json

# Grade against ground truth with DSSE dual-signature verification (CI-gateable exit code)
./dist/estate-factory grade \
  --record ./estates/meridian-fin/posture.dsse.json \
  --truth  ./estates/meridian-fin/truth.json \
  --at daytime \
  --verify-key ./estates/meridian-fin/muster-keys.json

# Tear down all containers, networks, volumes, and ~/.g1/estates/<id>.json
./dist/estate-factory down --dir ./estates/meridian-fin
```

### 3. Run the Full Verification Suite

```bash
go vet -mod=vendor ./...
go test -mod=vendor -v -count=1 ./...
```

---

## Testing Across the G1 Product Suite (Muster, Warrant & Manifest)

Every generated estate is designed to exercise multiple G1 security products against a single shared ground truth (`truth.json` v2.0) without renting cloud infrastructure. When an estate is brought up via `estate-factory up`, it writes a lightweight discovery descriptor to `~/.g1/estates/<estate-id>.json` (paths only — never embedded truth data) so G1 tools can detect running local estates automatically.

| G1 Product | Estate Artifacts Consumed | Ground Truth Section (`truth.json`) | Primary Test Scenarios |
|---|---|---|---|
| **[G1 Muster](https://github.com/cgilbert61/G1-Muster)** | `scope.json`, live TLS/SSH/OpenSSL containers (`127.0.0.1:18000+`), `hosts/`, `artifacts/`, `~/.g1/estates/<id>.json` | `assets[]`, `campaigns[]`, `cas[]`, `drift_events[]` | Post-quantum TLS (`X25519MLKEM768`) & SSH (`mlkem768x25519-sha256`) probing, legacy TLS 1.0/1.1 floors, cert expiry spread, `linked_to` config-vs-observed divergence, schedule windows (`--at`), fault campaigns, and CI-gateable grading via `estate-factory grade` |
| **[G1 Warrant](https://github.com/cgilbert61/G1-Warrant)** | `software/<host-id>.sbom.json` (CycloneDX 1.6 PURL SBOMs), live-container mounted `sbom.json`, `--epochs 0,30,90` siblings | `software[]` (packages, PURLs, `vuln_id`, `kev`, `severity`), `drift_events[]` | Deterministic CVE/KEV detection across hygiene profiles (`well-run` / `typical` / `neglected`), vulnerable package triage across `small` → `fortune500` fleets, and multi-epoch remediation/regression drift |
| **[G1 Manifest](https://github.com/cgilbert61/G1-Manifest)** | `declared.json` (claimed CMDB inventory), `scope.json`, `software/*.sbom.json`, `hosts/`, `--epochs 0,30,90` siblings | `declaration_errors[]`, `units[]`, `campaigns[]`, `drift_events[]` | Estate dependency graph construction, declared-vs-observed CMDB reconciliation (`wrong-version`, `phantom-host`, `false-renewal`, `omitted-asset`), acquired-subsidiary topology, and temporal graph drift across epochs |

### 1. Testing with G1 Muster (Post-Quantum Cryptography Scanner & Grader)
- **Auto-Discovery (G1 Muster v2.1.2+):** Run `estate-factory up --dir <estate-dir> --at daytime`. G1 Muster automatically detects `~/.g1/estates/<estate-id>.json` via `muster scan --estate <estate-id>` or the **Estate Selector** dropdown in the Muster Web GUI (including automatic `/pc-home` + `host.docker.internal` remapping in Docker).
- **Direct Scope Scan & Grading:** Point `muster scan --scope <estate-dir>/scope.json --out <estate-dir>/posture.dsse.json` (zero hand edits), then run `estate-factory grade --record <estate-dir>/posture.dsse.json --truth <estate-dir>/truth.json --at daytime --verify-key <muster-keys.json>` (or click **Run Grade** in Estate Factory Tab 4, which auto-loads `posture.dsse.json` from the estate folder).

### 2. Testing with G1 Warrant (Vulnerability, KEV & Containment Control Plane)
- **SBOM & KEV Ingestion:** Feed the generated CycloneDX 1.6 PURL manifests in `<estate-dir>/software/*.sbom.json` (and the companion `sbom.json` mounted inside live containers) into G1 Warrant's extractor/ingestion pipeline to exercise OSV/KEV-class findings (`CVE-2024-6387`, `CVE-2023-38545`, `CVE-2021-44228`, `CVE-2023-44487`, `CVE-2024-3094`).
- **Ground-Truth Verification & Multi-Epoch Drift:** Compare Warrant's detected vulnerable packages and containment decisions against `truth.json` (`software[]`), and use `--epochs 0,30,90` to test how Warrant handles newly introduced incidents and remediations over time.

### 3. Testing with G1 Manifest (Estate Dependency Graph & CMDB Witness)
- **Declared-vs-Observed Reconciliation:** Feed `<estate-dir>/declared.json` (explicitly labeled as synthetic CMDB claims — never evidence) alongside observed estate inputs (`scope.json`, `hosts/`, `software/*.sbom.json`) into G1 Manifest to verify that it surfaces all four seeded CMDB error classes: `wrong-version`, `phantom-host`, `false-renewal`, and `omitted-asset`.
- **Ground-Truth Verification & Temporal Drift:** Validate Manifest's reconciliation findings against `truth.json` (`declaration_errors[]`), verify correlated fault campaigns (`campaigns[]`), and use `--epochs 0,30,90` to test graph diffing across aging certificates, new incidents, and remediations.

---

## One-Click Automated Docker Installers (`install.bat` & `install.sh`)

Launch the embedded Light-Mode Web GUI on **http://localhost:8090** with Docker-out-of-Docker (`ESTATE_HOST_DIR` + `~/.g1/estates` discovery mount) and automated `/healthz` polling:

- **Windows (PowerShell / CMD):** `.\install.bat`
- **Linux / macOS:** `./install.sh`
- **Native local GUI (without Docker):** `./dist/estate-factory gui --listen :8090 --estates-dir ./estates`

### Troubleshooting & Automated Health Polling (PowerShell)

```powershell
# Verify GUI container and /healthz
docker ps --filter "name=g1-estate-factory-gui"
Invoke-RestMethod -Uri "http://127.0.0.1:8090/healthz"

# Inspect active local discovery descriptors
Get-ChildItem "$env:USERPROFILE\.g1\estates\*.json"
```

---

## Web GUI & JSON API Directory

| Port | Service Component | Web UI / Health | Key Role & Scope |
|---|---|---|---|
| `8090` | `g1-estate-factory-gui` | `http://localhost:8090` / `GET /healthz` | 4-tab Light-Mode Web GUI & CLI-parity JSON API |
| `18000+` | Live-Tier Estate Containers | `127.0.0.1:<base-port + i>` | Slim Go TLS (`X25519MLKEM768`), OpenSSH 9.9p2 (`mlkem768x25519-sha256`), Stock OpenSSL/nginx |

```text
g1-estate-factory-gui (:8090)
├── GET  /healthz                       # Liveness & workspace/DooD status
├── GET  /api/estates                   # List built estates & --epochs siblings
├── POST /api/build                     # Build single estate or --epochs sequence
├── GET  /api/estates/{name}/truth      # Ground-truth JSON (truth.json v2.0)
├── GET  /api/estates/{name}/docs       # Generated ESTATE.md summary
├── GET  /api/estates/{name}/status     # Live container states, port map & ~/.g1/estates discovery status
├── GET  /api/estates/{name}/postures   # Auto-discover saved *.dsse.json files in estate folder
├── POST /api/estates/{name}/up         # Start live tier (--at daytime|overnight|dr) & register discovery
├── POST /api/estates/{name}/down       # Tear down containers/networks/volumes & remove discovery
├── POST /api/estates/{name}/delete     # Tear down and delete estate directory from disk
└── POST /api/estates/{name}/grade      # Grade posture.dsse.json (auto-loaded, uploaded, or pasted)
```

---

## Ecosystem Integrations & Third-Party Open Source Licenses

| Package / Tool | Version | Upstream License | URL | Primary Role |
|---|---|---|---|---|
| `github.com/cgilbert61/G1-Muster` | `v2.1.1+incompatible` | Apache-2.0 | https://github.com/cgilbert61/G1-Muster | Canonical `ScopeDeclaration`, `PosturePayload`, and DSSE type contract |
| `github.com/cloudflare/circl` | `v1.6.5` | BSD-3-Clause | https://github.com/cloudflare/circl | NIST FIPS 204 `ML-DSA-65` DSSE signature verification |
| `gopkg.in/yaml.v3` | `v3.0.1` | MIT / Apache-2.0 | https://github.com/go-yaml/yaml | YAML support for scope & kubeconfig structures |
| `golang.org/x/crypto` | `v0.59.0` | BSD-3-Clause | https://pkg.go.dev/golang.org/x/crypto | Transitive cryptographic primitives (via G1-Muster) |
| Alpine Linux / OpenSSH / nginx | `3.21` / `9.9p2` / `1.26.3` | MIT / BSD / 2-Clause BSD | https://alpinelinux.org | Slim live-tier SSH & stock OpenSSL/nginx diversity containers |

---

## Community & Security Standards

- **License:** [Apache License 2.0](LICENSE) — Copyright 2026 G1163RT Security Labs
- **Security Policy:** [SECURITY.md](SECURITY.md) — Report vulnerabilities to `security@g1163rt.ai`
- **Contributing:** [CONTRIBUTING.md](CONTRIBUTING.md)
- **Code of Conduct:** [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) (Contributor Covenant v2.1)
