package emitter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
)

// ScopeEmitter writes scope.json conforming strictly to G1-Muster's ScopeDeclaration contract.
type ScopeEmitter struct{}

func (e *ScopeEmitter) Name() string { return "scope" }

func (e *ScopeEmitter) Emit(ctx *Context) error {
	absOut, err := filepath.Abs(ctx.OutDir)
	if err != nil {
		return err
	}
	scopeRoot := absOut
	if ctx.HostOutDir != "" {
		scopeRoot = ctx.HostOutDir
	}
	joinScope := func(parts ...string) string {
		if ctx.HostOutDir != "" {
			base := strings.TrimRight(strings.ReplaceAll(scopeRoot, "\\", "/"), "/")
			return base + "/" + strings.Join(parts, "/")
		}
		all := append([]string{scopeRoot}, parts...)
		return filepath.Join(all...)
	}

	p := ctx.Plan
	scope := model.MusterScopeDeclaration{
		EstateName: p.EstateName,
		DeclaredBy: "g1-estate-factory",
		DeclaredAt: p.Epoch,
		Unscoped:   []string{"pki/cas (reference CA certs)", "live-configs (mounted container configs)"},
	}

	// 1. Fixture hosts (scan_mode: "targeted")
	for _, fh := range p.FixtureHosts {
		scope.Hosts = append(scope.Hosts, model.MusterHostScope{
			ID:        fh.ID,
			LocalRoot: joinScope("hosts", fh.ID),
			ScanMode:  "targeted",
		})
	}

	// 2. Dormant artifacts (scan_mode: "full")
	scope.Hosts = append(scope.Hosts, model.MusterHostScope{
		ID:        "dormant-artifacts",
		LocalRoot: joinScope("artifacts"),
		ScanMode:  "full",
	})

	// 3. Live network endpoints (TLS + SSH + Manufacturing OT closed ports)
	var endpoints []model.MusterEndpointTarget
	var containers []model.ContainerTarget
	for _, n := range p.LiveNodes {
		endpoints = append(endpoints, model.MusterEndpointTarget{
			ID:       n.ID,
			Address:  fmt.Sprintf("127.0.0.1:%d", n.Port),
			Protocol: n.Protocol,
			SNI:      n.SNI,
			LinkedTo: n.LinkedTo,
		})
		// Register always-on stock OpenSSL/nginx containers in ScopeDeclaration.Containers
		if n.Kind == model.LiveKindNginxOpenSSL && n.Schedule == model.ProfileAlways {
			containers = append(containers, model.ContainerTarget{
				ID:    "ctr-" + n.ID,
				Name:  n.ContainerName,
				Paths: []string{"/etc/nginx/custom/nginx.conf"},
			})
		}
	}
	if len(endpoints) > 0 {
		scope.Networks = append(scope.Networks, model.MusterNetworkScope{
			ID:        "live-endpoints",
			Endpoints: endpoints,
		})
	}
	if err := model.AttachContainers(&scope, containers); err != nil {
		return fmt.Errorf("attach containers to scope: %w", err)
	}

	data, err := json.MarshalIndent(scope, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(ctx.OutDir, "scope.json"), data, 0o644)
}
