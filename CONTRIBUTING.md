# Contributing to G1 Estate Factory

Thank you for contributing to **G1 Estate Factory** (`estate-factory`).

## Development Setup

- Go 1.26+ (`CGO_ENABLED=0`)
- Docker Desktop / Docker Engine with Docker Compose v2 (for live-tier container verification and DooD GUI testing)

Run the full test suite and acceptance checks:

```bash
go vet -mod=vendor ./...
go test -mod=vendor -v -count=1 ./...
```

## Non-Negotiable Architectural Invariants

1. **Pure Deterministic `EstatePlan` IR:** The planner (`internal/planner/`) MUST remain zero-I/O, deterministic, and free of private key bytes. Same `size + industry + seed + epoch + base-port` MUST produce a byte-identical `truth.json`.
2. **Dynamic Expiry Derivation:** `truth.json` stores absolute RFC 3339 `not_before`/`not_after` dates. `grade` MUST derive expected expiry classes dynamically against the posture record's own scan timestamp — never from a frozen build-time class string.
3. **Muster Type Contract Fidelity:** Import `github.com/cgilbert61/G1-Muster/pkg/muster` for `ScopeDeclaration` and `PosturePayload` types so scope and grading contracts cannot drift from `G1-Muster`. Keep `go.mod` CI-clean (never commit local-only `replace` directives).
4. **Local-Only Safety Fence:** Never target remote hosts or include real credentials. All keys, certificates, SBOMs, CMDB claims, and weak/broken crypto are factory-generated and clearly labeled synthetic.
5. **No Truth Leakage in Discovery:** `~/.g1/estates/<estate-id>.json` records metadata and filesystem paths only — NEVER embedded ground-truth data.
6. **CLI / Web GUI Parity:** Every Web GUI operation must invoke the same Go service layer (`pkg/factory`, `internal/grader`, `internal/runtime`) as the CLI.
7. **Clean Teardown:** `estate-factory down` must remove all live containers, networks, volumes (`docker compose down -v --remove-orphans`), and the `~/.g1/estates/<estate-id>.json` discovery descriptor.

## Pull Request Checklist

- [ ] `go vet -mod=vendor ./...` passes with zero warnings
- [ ] `go test -mod=vendor ./...` passes (including determinism, 7×3 matrix, `--epochs`, `software/`, `declared.json`, and discovery tests)
- [ ] Any schema changes to `truth.json` are reflected in `truth.schema.json` and `docs/TRUTH_SPEC.md`
- [ ] No private keys, generated estates, or local `replace` directives are committed
