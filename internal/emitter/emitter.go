package emitter

import (
	"fmt"
	"os"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/internal/pki"
)

// Context carries shared build state for all pluggable emitters.
// v2 cloud/ emitters implement the same Emitter interface without touching the planner core.
type Context struct {
	Plan       *model.EstatePlan
	PKI        *pki.Store
	OutDir     string
	HostOutDir string // Optional host-side path when running inside a DooD container (ESTATE_HOST_DIR)
}

// Emitter is the pluggable interface implemented by live/, fixture/, dormant/, scope, truth, docs,
// and future v2 cloud/ emitters.
type Emitter interface {
	Name() string
	Emit(ctx *Context) error
}

// RunAll executes an ordered pipeline of emitters against an EstatePlan.
func RunAll(ctx *Context, emitters ...Emitter) error {
	if err := os.MkdirAll(ctx.OutDir, 0o755); err != nil {
		return fmt.Errorf("create output directory %s: %w", ctx.OutDir, err)
	}
	for _, e := range emitters {
		if err := e.Emit(ctx); err != nil {
			return fmt.Errorf("emitter %s: %w", e.Name(), err)
		}
	}
	return nil
}

// DefaultEmitters returns the full v1 emitter pipeline.
// To add v2 cloud/ mock endpoints, append a CloudEmitter here without modifying the planner.
func DefaultEmitters() []Emitter {
	return []Emitter{
		&LiveEmitter{},
		&FixtureEmitter{},
		&DormantEmitter{},
		&SoftwareEmitter{},
		&DeclaredEmitter{},
		&ScopeEmitter{},
		&TruthEmitter{},
		&DocsEmitter{},
	}
}
