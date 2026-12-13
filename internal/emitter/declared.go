package emitter

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// DeclaredEmitter writes declared.json — the synthetic estate's claimed CMDB inventory
// containing seeded declaration errors (clearly labeled as claims, never authoritative evidence).
type DeclaredEmitter struct{}

func (e *DeclaredEmitter) Name() string { return "declared" }

func (e *DeclaredEmitter) Emit(ctx *Context) error {
	raw, err := json.MarshalIndent(ctx.Plan.Declared, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(filepath.Join(ctx.OutDir, "declared.json"), raw, 0o644)
}
