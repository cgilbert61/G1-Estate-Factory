package emitter

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// TruthEmitter writes the deterministic ground-truth truth.json from EstatePlan.
type TruthEmitter struct{}

func (e *TruthEmitter) Name() string { return "truth" }

func (e *TruthEmitter) Emit(ctx *Context) error {
	data, err := json.MarshalIndent(ctx.Plan.Truth, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(ctx.OutDir, "truth.json"), data, 0o644)
}
