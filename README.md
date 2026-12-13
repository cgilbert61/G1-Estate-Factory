# G1 Estate Factory (`estate-factory`)

**Synthetic Enterprise Cryptographic Estate Generator & Grader** — G1163RT Security Labs.

Generates a complete, deterministic, local-only synthetic enterprise — live TLS/SSH/OpenSSL containers, fixture host file trees, dormant cryptographic artifacts, CA hierarchies, planted cryptographic faults, G1 Muster `scope.json`, and ground-truth `truth.json` — so **G1 Muster** (and future G1 tools) can be scanned, tested, and graded against known ground truth on a single machine.

> **Safety Fence:** Local-only. No remote targets, no real credentials. Every key, certificate, and intentionally weak/broken cryptographic configuration is factory-generated and clearly labeled synthetic.

---

## Quickstart (CLI)

```bash
# Build binary
go build -mod=vendor -o estate-factory ./cmd/estate-factory

# 1. Generate a deterministic mid-size financial estate
./estate-factory build \
  --size mid \
  --industry financial \
  --seed meridian-01 \
  --epoch 2026-06-15 \
  --base-port 18000 \
  --out ./estates/meridian-fin

# 1b. Or generate a multi-epoch sequence (--epochs 0,30,90) with deterministic drift
./estate-factory build \
  --size mid \
  --industry financial \
  --seed meridian-01 \
  --epoch 2026-06-15 \
  --epochs 0,30,90 \
  --base-port 18000 \
  --out ./estates/meridian-seq

# 2. Bring up live-tier containers (daytime | overnight | dr) — also writes ~/.g1/estates/<id>.json
./estate-factory up --dir ./estates/meridian-fin --at daytime

# 3. Scan with G1 Muster (zero hand edits)
muster scan \
  --scope ./estates/meridian-fin/scope.json \
  --out ./estates/meridian-fin/posture.dsse.json

# 4. Grade Muster's posture record against ground truth (CI-gateable exit code)
./estate-factory grade \
  --record ./estates/meridian-fin/posture.dsse.json \
  --truth ./estates/meridian-fin/truth.json \
  --at daytime

# 5. Tear down all live containers, networks, and volumes
./estate-factory down --dir ./estates/meridian-fin
```

---

## Quickstart (Dockerized Web GUI)

Launch the embedded Light-Mode Web GUI on `http://localhost:8090` with full CLI parity across all 4 tabs (**Build Estate**, **Live Tier Control**, **Estate Explorer**, **Grade Record**):

- **Windows:** `install.bat`
- **Linux / macOS:** `./install.sh`
- **Or directly:** `docker compose up -d --build` (set `ESTATE_HOST_DIR` to the absolute path of your local `./estates` directory so Docker-out-of-Docker bind mounts resolve cleanly on the host Docker daemon).
- **Local native GUI:** `./estate-factory gui --listen :8090 --estates-dir ./estates`

---

## Architecture

```text
CLI / Embedded Web GUI (build / up / down / grade / gui)
  -> Planner (seeded PRNG + 7 industry profiles + 3 size geologies + hygiene model)
      -> EstatePlan (pure, deterministic IR — zero I/O, zero key bytes)
          -> PKI & Materializer (Root + Intermediate CAs, acquired subsidiary CA, leaf certs)
          -> Pluggable Emitters:
              live/      docker-compose.yml + live-configs/ (slim Go TLS, OpenSSH >= 9.9, stock OpenSSL/nginx)
              fixture/   hosts/<id>/etc/{ssl,pki,ssh,nginx,apache2,haproxy,...}
              dormant/   artifacts/ (.p12/.pfx, .kubeconfig, cert-store, orphan keys, expired certs, HSM refs)
              software/  software/<id>.sbom.json (synthetic PURL SBOM manifests + live container sbom.json)
              declared/  declared.json (synthetic CMDB claims with seeded declaration errors)
              scope      scope.json (exact G1-Muster ScopeDeclaration with linked_to)
              truth      truth.json (versioned v2.0 contract — see truth.schema.json & docs/TRUTH_SPEC.md)
              docs       ESTATE.md
          -> Local Discovery: ~/.g1/estates/<estate-id>.json written on `up` (paths only, no truth data) and removed on `down`
          -> [v2 hook] cloud/ emitter extension point (wired into Muster CloudScope.EndpointURL)
```

---

## License

Apache License 2.0 — Copyright 2026 G1163RT Security Labs. See [LICENSE](LICENSE).
