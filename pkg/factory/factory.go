// Package factory provides the public Go SDK for G1 Estate Factory.
package factory

import (
	"context"
	"fmt"

	"github.com/cgilbert61/G1-Estate-Factory/internal/emitter"
	"github.com/cgilbert61/G1-Estate-Factory/internal/grader"
	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/internal/pki"
	"github.com/cgilbert61/G1-Estate-Factory/internal/planner"
	"github.com/cgilbert61/G1-Estate-Factory/internal/runtime"
)

// Re-export core types for external callers.
type (
	BuildConfig     = model.BuildConfig
	EstatePlan      = model.EstatePlan
	TruthDocument   = model.TruthDocument
	ScheduleWindow  = model.ScheduleWindow
	GradeReport     = grader.Report
	GradeOptions    = grader.Options
	ContainerStatus = runtime.ContainerStatus
)

// Build plans, materializes PKI, and emits all estate artifacts into cfg.OutDir.
func Build(cfg BuildConfig) (*EstatePlan, error) {
	if cfg.OutDir == "" {
		return nil, fmt.Errorf("--out directory is required")
	}
	plan, err := planner.Plan(cfg)
	if err != nil {
		return nil, err
	}
	store, err := pki.Materialize(plan)
	if err != nil {
		return nil, fmt.Errorf("materialize PKI: %w", err)
	}
	ectx := &emitter.Context{
		Plan:       plan,
		PKI:        store,
		OutDir:     cfg.OutDir,
		HostOutDir: runtime.ResolveVolumeRoot(cfg.OutDir),
	}
	if err := emitter.RunAll(ectx, emitter.DefaultEmitters()...); err != nil {
		return nil, err
	}
	return plan, nil
}

// Up starts the live-tier containers for a built estate in the given schedule window.
func Up(ctx context.Context, estateDir string, window ScheduleWindow) (string, error) {
	return runtime.Up(ctx, estateDir, window)
}

// Down tears down all live-tier containers, networks, and volumes for an estate.
func Down(ctx context.Context, estateDir string) (string, error) {
	return runtime.Down(ctx, estateDir)
}

// Status lists live-tier container states for an estate.
func Status(ctx context.Context, estateDir string) ([]ContainerStatus, error) {
	return runtime.Status(ctx, estateDir)
}

// Grade evaluates a G1 Muster DSSE posture record against an estate truth.json.
func Grade(recordPath, truthPath string, opts GradeOptions) (*GradeReport, error) {
	return grader.GradeFiles(recordPath, truthPath, opts)
}
