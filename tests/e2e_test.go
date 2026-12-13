package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cgilbert61/G1-Estate-Factory/internal/grader"
	"github.com/cgilbert61/G1-Estate-Factory/internal/gui"
	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/internal/runtime"
	"github.com/cgilbert61/G1-Estate-Factory/pkg/factory"
)

// Gate (a): Same seed + epoch rebuild produces a byte-identical truth.json (v2.0 contract).
func TestGateA_ByteIdenticalTruthRebuild(t *testing.T) {
	dir1 := filepath.Join(t.TempDir(), "estate-a")
	dir2 := filepath.Join(t.TempDir(), "estate-b")

	cfg := factory.BuildConfig{
		Size:     model.SizeMid,
		Industry: model.IndustryFinancial,
		Seed:     "gate1-seed",
		Epoch:    "2026-06-15",
		BasePort: 18500,
	}

	cfg.OutDir = dir1
	if _, err := factory.Build(cfg); err != nil {
		t.Fatalf("build 1: %v", err)
	}
	cfg.OutDir = dir2
	if _, err := factory.Build(cfg); err != nil {
		t.Fatalf("build 2: %v", err)
	}

	b1, err := os.ReadFile(filepath.Join(dir1, "truth.json"))
	if err != nil {
		t.Fatalf("read truth 1: %v", err)
	}
	b2, err := os.ReadFile(filepath.Join(dir2, "truth.json"))
	if err != nil {
		t.Fatalf("read truth 2: %v", err)
	}
	if !bytes.Equal(b1, b2) {
		t.Fatalf("truth.json differed between identical rebuilds")
	}

	var doc model.TruthDocument
	if err := json.Unmarshal(b1, &doc); err != nil {
		t.Fatalf("parse truth.json: %v", err)
	}
	if doc.SchemaVersion != model.TruthSchemaVersion {
		t.Fatalf("expected schema_version %s, got %s", model.TruthSchemaVersion, doc.SchemaVersion)
	}
	if len(doc.Campaigns) < 2 {
		t.Fatalf("mid estate must have >=2 fault campaigns, got %d", len(doc.Campaigns))
	}
}

// Gate (c): --epochs 0,30,90 builds 3 sibling estates whose truths differ only by deterministic drift.
func TestGateC_EpochSequenceDrift(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "seq-test")
	plans, err := factory.BuildSequence(factory.BuildConfig{
		Size:     model.SizeMid,
		Industry: model.IndustryFinancial,
		Seed:     "seq-seed-42",
		Epoch:    "2026-06-15",
		BasePort: 18600,
		OutDir:   outDir,
	}, []int{0, 30, 90})
	if err != nil {
		t.Fatalf("BuildSequence failed: %v", err)
	}
	if len(plans) != 3 {
		t.Fatalf("expected 3 sibling plans, got %d", len(plans))
	}

	// Verify deterministic port offsets (basePort + i*100) and output dirs
	expectedPorts := []int{18600, 18700, 18800}
	expectedDirs := []string{"epoch-0", "epoch-30", "epoch-90"}
	for i, p := range plans {
		if p.BasePort != expectedPorts[i] {
			t.Fatalf("sibling %d base_port=%d want %d", i, p.BasePort, expectedPorts[i])
		}
		epDir := filepath.Join(outDir, expectedDirs[i])
		for _, req := range []string{"truth.json", "scope.json", "declared.json", "software", "ESTATE.md"} {
			if _, err := os.Stat(filepath.Join(epDir, req)); err != nil {
				t.Fatalf("sibling %s missing %s: %v", expectedDirs[i], req, err)
			}
		}
	}

	// Verify same base enterprise structure (asset count & unit count identical)
	if len(plans[0].Truth.Assets) != len(plans[1].Truth.Assets) || len(plans[0].Truth.Assets) != len(plans[2].Truth.Assets) {
		t.Fatalf("sibling asset counts diverged: %d / %d / %d",
			len(plans[0].Truth.Assets), len(plans[1].Truth.Assets), len(plans[2].Truth.Assets))
	}
	if plans[0].Epoch == plans[1].Epoch || plans[1].Epoch == plans[2].Epoch {
		t.Fatalf("expected advancing epochs across siblings: %s / %s / %s",
			plans[0].Epoch, plans[1].Epoch, plans[2].Epoch)
	}

	// Verify later epochs contain cert-aging, >=1 incident, and >=1 remediation drift events
	for _, idx := range []int{1, 2} {
		hasAging, hasIncident, hasRemediation := false, false, false
		for _, ev := range plans[idx].DriftEvents {
			switch ev.Kind {
			case "cert-aging":
				hasAging = true
			case "incident":
				hasIncident = true
			case "remediation":
				hasRemediation = true
			}
		}
		if !hasAging || !hasIncident || !hasRemediation {
			t.Fatalf("sibling %d missing required drift events: aging=%v incident=%v remediation=%v",
				idx, hasAging, hasIncident, hasRemediation)
		}
	}
}

// Gate (d): declared.json seeded errors match truth.json; software/ PURL SBOMs match truth.json.
func TestGateD_DeclaredAndSoftwareEmitters(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "family-fit")
	plan, err := factory.Build(factory.BuildConfig{
		Size:     model.SizeMid,
		Industry: model.IndustryHealthcare,
		Seed:     "family-fit-seed",
		Epoch:    "2026-06-15",
		BasePort: 18900,
		OutDir:   outDir,
	})
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// 1. Validate declared.json & declaration_errors
	declBytes, err := os.ReadFile(filepath.Join(outDir, "declared.json"))
	if err != nil {
		t.Fatalf("read declared.json: %v", err)
	}
	var decl model.DeclaredDocument
	if err := json.Unmarshal(declBytes, &decl); err != nil {
		t.Fatalf("parse declared.json: %v", err)
	}
	if !strings.Contains(strings.ToLower(decl.ClaimNotice), "claim") {
		t.Fatalf("declared.json missing explicit claim notice: %q", decl.ClaimNotice)
	}
	if len(plan.Truth.DeclarationErrors) < 4 {
		t.Fatalf("expected >=4 seeded declaration errors, got %d", len(plan.Truth.DeclarationErrors))
	}
	seenKinds := map[model.DeclarationErrorKind]bool{}
	for _, de := range plan.Truth.DeclarationErrors {
		seenKinds[de.Kind] = true
	}
	for _, reqKind := range []model.DeclarationErrorKind{
		model.DeclErrWrongVersion,
		model.DeclErrPhantomHost,
		model.DeclErrFalseRenewal,
		model.DeclErrOmittedAsset,
	} {
		if !seenKinds[reqKind] {
			t.Fatalf("missing declaration error kind %s", reqKind)
		}
	}

	// 2. Validate software/*.sbom.json PURL manifests match truth.json.software
	if len(plan.Truth.Software) == 0 {
		t.Fatalf("expected software SBOM entries in truth.json")
	}
	liveSBOMs := 0
	vulnCount := 0
	for _, sw := range plan.Truth.Software {
		sbomPath := filepath.Join(outDir, filepath.FromSlash(sw.RelPath))
		raw, err := os.ReadFile(sbomPath)
		if err != nil {
			t.Fatalf("missing software SBOM %s: %v", sw.RelPath, err)
		}
		var parsed struct {
			BOMFormat  string `json:"bomFormat"`
			Components []struct {
				PURL       string `json:"purl"`
				Vulnerable bool   `json:"vulnerable"`
			} `json:"components"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("parse SBOM %s: %v", sw.RelPath, err)
		}
		if parsed.BOMFormat != "CycloneDX" || len(parsed.Components) != len(sw.Packages) {
			t.Fatalf("SBOM %s mismatch: format=%s comps=%d want %d", sw.RelPath, parsed.BOMFormat, len(parsed.Components), len(sw.Packages))
		}
		for i, c := range parsed.Components {
			if !strings.HasPrefix(c.PURL, "pkg:") || c.PURL != sw.Packages[i].PURL {
				t.Fatalf("SBOM %s pkg[%d] PURL mismatch: got %q want %q", sw.RelPath, i, c.PURL, sw.Packages[i].PURL)
			}
			if c.Vulnerable {
				vulnCount++
			}
		}
		if sw.Tier == model.TierLive {
			liveSBOMs++
			if _, err := os.Stat(filepath.Join(outDir, "live-configs", sw.ScopeID, "sbom.json")); err != nil {
				t.Fatalf("live container %s missing mounted sbom.json: %v", sw.ScopeID, err)
			}
		}
	}
	if liveSBOMs == 0 || vulnCount == 0 {
		t.Fatalf("expected >0 live SBOMs (%d) and >0 vulnerable packages (%d)", liveSBOMs, vulnCount)
	}
}

// Gate (e): Discovery descriptor write/read/remove lifecycle with NO embedded truth data.
func TestGateE_DiscoveryDescriptorLifecycle(t *testing.T) {
	discDir := filepath.Join(t.TempDir(), "g1-estates")
	t.Setenv("G1_ESTATES_DISCOVERY_DIR", discDir)

	estateDir := filepath.Join(t.TempDir(), "disc-estate")
	plan, err := factory.Build(factory.BuildConfig{
		Size:     model.SizeSmall,
		Industry: model.IndustryTech,
		Seed:     "disc-seed",
		Epoch:    "2026-06-15",
		BasePort: 18950,
		OutDir:   estateDir,
	})
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	desc, err := runtime.WriteDiscovery(estateDir, model.WindowDaytime)
	if err != nil {
		t.Fatalf("WriteDiscovery: %v", err)
	}
	descPath := filepath.Join(discDir, plan.EstateName+".json")
	raw, err := os.ReadFile(descPath)
	if err != nil {
		t.Fatalf("descriptor file missing at %s: %v", descPath, err)
	}
	// Verify NO embedded truth data (paths only!)
	for _, forbidden := range []string{`"assets"`, `"campaigns"`, `"declaration_errors"`, `"software": [`} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("discovery descriptor leaked truth field %s", forbidden)
		}
	}
	if desc.TruthPath == "" || desc.ScopePath == "" || desc.DeclaredPath == "" || desc.SoftwareDir == "" {
		t.Fatalf("discovery descriptor missing required paths: %+v", desc)
	}

	readBack, _, err := runtime.ReadDiscovery(estateDir)
	if err != nil || readBack == nil || readBack.EstateID != plan.EstateName {
		t.Fatalf("ReadDiscovery failed: %+v err=%v", readBack, err)
	}

	if err := runtime.RemoveDiscovery(estateDir); err != nil {
		t.Fatalf("RemoveDiscovery: %v", err)
	}
	if _, err := os.Stat(descPath); !os.IsNotExist(err) {
		t.Fatalf("descriptor file should be removed after down, still exists at %s", descPath)
	}
}

// Gate (f): All 7 industries x all 3 sizes build cleanly; mid & fortune500 have >=2 campaigns.
func TestGateF_AllSevenIndustriesByThreeSizesBuild(t *testing.T) {
	baseTmp := t.TempDir()
	for _, ind := range model.ValidIndustries() {
		for _, sz := range model.ValidSizes() {
			t.Run(string(ind)+"_"+string(sz), func(t *testing.T) {
				outDir := filepath.Join(baseTmp, string(ind)+"-"+string(sz))
				plan, err := factory.Build(factory.BuildConfig{
					Size:     sz,
					Industry: ind,
					Seed:     "gate3-seed",
					Epoch:    "2026-06-15",
					BasePort: 19000,
					OutDir:   outDir,
				})
				if err != nil {
					t.Fatalf("Build(%s, %s) failed: %v", ind, sz, err)
				}
				if len(plan.LiveNodes) > plan.LiveCap {
					t.Fatalf("live nodes %d > live_cap %d", len(plan.LiveNodes), plan.LiveCap)
				}
				if (sz == model.SizeMid || sz == model.SizeFortune500) && len(plan.Truth.Campaigns) < 2 {
					t.Fatalf("%s/%s must have >=2 fault campaigns, got %d", ind, sz, len(plan.Truth.Campaigns))
				}
				// Verify all required v3 outputs exist
				for _, rel := range []string{"docker-compose.yml", "hosts", "artifacts", "software", "declared.json", "scope.json", "truth.json", "ESTATE.md"} {
					if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
						t.Fatalf("missing required output %s: %v", rel, err)
					}
				}
			})
		}
	}
}

// Verify grader reports summary counts by campaign alongside tier and class.
func TestGraderByCampaignSummary(t *testing.T) {
	truth := model.TruthDocument{
		EstateName: "camp-test",
		Epoch:      "2026-06-15T00:00:00Z",
		Assets: []model.TruthAsset{
			{
				ID:               "a1",
				Tier:             model.TierFixture,
				ScopeID:          "host-0001",
				Target:           "hosts/host-0001/etc/nginx/nginx.conf",
				Category:         "tls-config",
				ExpectedClass:    "classical-only",
				ExpectedExposure: "harvestable-now",
				CampaignID:       "camp-01-replicated-misconfig",
			},
		},
	}
	payload := model.MusterPosturePayload{
		RecordID: "rec-camp",
		IssuedAt: "2026-06-15T12:00:00Z",
		Findings: []model.MusterFinding{
			{
				ScopeID:       "host-0001",
				Target:        "/estates/camp-test/hosts/host-0001/etc/nginx/nginx.conf",
				Category:      "tls-config",
				Class:         "classical-only",
				ExposureClass: "harvestable-now",
			},
		},
	}
	rep := grader.Grade(payload, truth, model.WindowDaytime)
	if !rep.Passed {
		t.Fatalf("expected grade pass, got missed=%d misclassified=%d", rep.Missed, rep.Misclassified)
	}
	cc, ok := rep.ByCampaign["camp-01-replicated-misconfig"]
	if !ok || cc.Total != 1 || cc.Found != 1 {
		t.Fatalf("unexpected ByCampaign summary: %+v", rep.ByCampaign)
	}
}

// Embedded GUI HTTP API smoke test including --epochs sequence build.
func TestGUIEndpointsV3(t *testing.T) {
	estatesDir := t.TempDir()
	h, err := gui.NewHandler(gui.Config{
		EstatesDir: estatesDir,
		Version:    "test",
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	// /healthz
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz returned %d", rec.Code)
	}

	// POST /api/build with epochs sequence
	body := `{"size":"small","industry":"tech","seed":"gui-seq","epoch":"2026-06-15","epochs":"0,30","base_port":18900,"estate_name":"gui-seq"}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/build", bytes.NewBufferString(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/build sequence returned %d: %s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("gui-seq__epoch-30")) {
		t.Fatalf("expected sibling epoch-30 in response: %s", rec.Body.String())
	}

	// GET /api/estates lists both siblings
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/estates", nil))
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("gui-seq__epoch-0")) || !bytes.Contains(rec.Body.Bytes(), []byte("gui-seq__epoch-30")) {
		t.Fatalf("/api/estates missing sequence siblings: %d %s", rec.Code, rec.Body.String())
	}
}
