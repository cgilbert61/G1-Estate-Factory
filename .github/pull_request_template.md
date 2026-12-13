## Summary
- What changed and why?

## Verification Checklist
- [ ] `go vet -mod=vendor ./...` passes
- [ ] `go test -mod=vendor ./...` passes (including determinism, 7×3 matrix, `--epochs`, `software/`, `declared.json`, and discovery tests)
- [ ] `go.mod` contains no local `replace` directives
- [ ] `truth.schema.json` and `docs/TRUTH_SPEC.md` updated if `truth.json` changed
- [ ] No private keys or generated estates committed
