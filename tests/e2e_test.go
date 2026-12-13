package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/cgilbert61/G1-Estate-Factory/internal/gui"
	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/pkg/factory"
)

// Gate 1: Same seed + epoch rebuild produces a byte-identical truth.json.
func TestGate1_ByteIdenticalTruthRebuild(t *testing.T) {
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
}

// Gate 3: All 7 industries x all 3 sizes build cleanly to disk without error; fortune500 stays within live-cap.
func TestGate3_AllSevenIndustriesByThreeSizesBuild(t *testing.T) {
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
				// Verify all 6 required outputs exist
				for _, rel := range []string{"docker-compose.yml", "hosts", "artifacts", "scope.json", "truth.json", "ESTATE.md"} {
					if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
						t.Fatalf("missing required output %s: %v", rel, err)
					}
				}
			})
		}
	}
}

// Embedded GUI HTTP API smoke test (/healthz, /api/build, /api/estates, /api/estates/{name}/truth).
func TestGUIEndpoints(t *testing.T) {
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

	// POST /api/build
	body := `{"size":"small","industry":"tech","seed":"gui-test","epoch":"2026-06-15","base_port":18900,"estate_name":"gui-smoke"}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/build", bytes.NewBufferString(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/build returned %d: %s", rec.Code, rec.Body.String())
	}
	var buildResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &buildResp); err != nil {
		t.Fatalf("parse build resp: %v", err)
	}
	if buildResp["name"] != "gui-smoke" {
		t.Fatalf("unexpected estate name: %v", buildResp["name"])
	}

	// GET /api/estates
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/estates", nil))
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("gui-smoke")) {
		t.Fatalf("/api/estates missing gui-smoke: %d %s", rec.Code, rec.Body.String())
	}

	// GET /api/estates/gui-smoke/truth
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/estates/gui-smoke/truth", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/estates/gui-smoke/truth returned %d", rec.Code)
	}
}
