package planner_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/internal/planner"
)

func TestPlanDeterminism(t *testing.T) {
	cfg := model.BuildConfig{
		Size:     model.SizeMid,
		Industry: model.IndustryFinancial,
		Seed:     "determinism-42",
		Epoch:    "2026-06-15",
		BasePort: 18000,
	}

	p1, err := planner.Plan(cfg)
	if err != nil {
		t.Fatalf("Plan 1 failed: %v", err)
	}
	p2, err := planner.Plan(cfg)
	if err != nil {
		t.Fatalf("Plan 2 failed: %v", err)
	}

	b1, err := json.MarshalIndent(p1.Truth, "", "  ")
	if err != nil {
		t.Fatalf("marshal 1: %v", err)
	}
	b2, err := json.MarshalIndent(p2.Truth, "", "  ")
	if err != nil {
		t.Fatalf("marshal 2: %v", err)
	}
	if !bytes.Equal(b1, b2) {
		t.Fatalf("truth.json is not byte-identical across identical builds")
	}
}

func TestAllSevenIndustriesByThreeSizes(t *testing.T) {
	epoch := "2026-06-15"
	epochTime, _ := time.Parse("2006-01-02", epoch)

	for _, ind := range model.ValidIndustries() {
		for _, sz := range model.ValidSizes() {
			t.Run(string(ind)+"_"+string(sz), func(t *testing.T) {
				p, err := planner.Plan(model.BuildConfig{
					Size:     sz,
					Industry: ind,
					Seed:     "matrix-seed",
					Epoch:    epoch,
					BasePort: 19000,
				})
				if err != nil {
					t.Fatalf("Plan(%s, %s) error: %v", ind, sz, err)
				}

				if len(p.CAs) < 2 {
					t.Fatalf("expected at least 2 CAs, got %d", len(p.CAs))
				}
				if len(p.LiveNodes) > p.LiveCap {
					t.Fatalf("live nodes %d exceeded live cap %d", len(p.LiveNodes), p.LiveCap)
				}

				// Verify stock OpenSSL/nginx diversity (2-3 endpoints)
				nginxCnt := 0
				goTLSCnt := 0
				sshCnt := 0
				otClosedCnt := 0
				divergentCnt := 0
				for _, n := range p.LiveNodes {
					switch n.Kind {
					case model.LiveKindNginxOpenSSL:
						nginxCnt++
					case model.LiveKindGoTLS:
						goTLSCnt++
					case model.LiveKindOpenSSH:
						sshCnt++
					case model.LiveKindOTClosed:
						otClosedCnt++
					}
					if n.Divergent {
						divergentCnt++
					}
				}
				if nginxCnt < 2 || nginxCnt > 3 {
					t.Fatalf("expected 2-3 stock OpenSSL/nginx endpoints, got %d", nginxCnt)
				}
				if goTLSCnt < 1 || sshCnt < 1 {
					t.Fatalf("expected >=1 Go TLS (%d) and >=1 OpenSSH (%d)", goTLSCnt, sshCnt)
				}
				if divergentCnt < 1 {
					t.Fatalf("expected >=1 divergent live endpoint with linked_to")
				}
				if ind == model.IndustryManufacturing && otClosedCnt < 1 {
					t.Fatalf("manufacturing must include >=1 OT closed-port endpoint")
				}

				// Verify acquired subsidiary on mid and fortune500
				if sz != model.SizeSmall {
					hasAcq := false
					for _, u := range p.Units {
						if u.IsAcquired {
							hasAcq = true
						}
					}
					if !hasAcq {
						t.Fatalf("expected acquired subsidiary unit for size %s", sz)
					}
				}

				// Verify all 4 expiry classes exist across certs relative to epoch
				seenExp := map[model.ExpiryClass]bool{}
				for _, a := range p.Truth.Assets {
					if a.NotAfter != "" {
						cls, err := model.DeriveExpiryClass(a.NotAfter, epochTime)
						if err != nil {
							t.Fatalf("DeriveExpiryClass(%s): %v", a.NotAfter, err)
						}
						seenExp[cls] = true
					}
				}
				for _, req := range []model.ExpiryClass{
					model.ExpiryExpired,
					model.ExpiryExpiring30d,
					model.ExpiryExpiring90d,
					model.ExpiryHealthy,
				} {
					if !seenExp[req] {
						t.Fatalf("missing expiry class %s in %s/%s", req, ind, sz)
					}
				}

				// Federal industry: hybrid PQC ONLY in pqc-pilot enclave
				if ind == model.IndustryFederal {
					for _, n := range p.LiveNodes {
						if n.HybridEnabled && n.Unit != "pqc-pilot" {
							t.Fatalf("federal hybrid enabled outside pqc-pilot: %s (%s)", n.ID, n.Unit)
						}
					}
				}
			})
		}
	}
}
