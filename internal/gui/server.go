package gui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/cgilbert61/G1-Estate-Factory/internal/grader"
	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/internal/runtime"
	"github.com/cgilbert61/G1-Estate-Factory/pkg/factory"
)

//go:embed assets/*
var embeddedAssets embed.FS

// Config configures the embedded Web GUI server.
type Config struct {
	EstatesDir string
	Version    string
}

// NewHandler creates the HTTP handler for the embedded Web GUI, /healthz, and JSON APIs.
func NewHandler(cfg Config) (http.Handler, error) {
	if cfg.EstatesDir == "" {
		cfg.EstatesDir = "./estates"
	}
	if err := os.MkdirAll(cfg.EstatesDir, 0o755); err != nil {
		return nil, err
	}
	sub, err := fs.Sub(embeddedAssets, "assets")
	if err != nil {
		return nil, err
	}
	fileSrv := http.FileServer(http.FS(sub))

	mux := http.NewServeMux()
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fileSrv.ServeHTTP(w, r)
	}))

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":      "ok",
			"service":     "g1-estate-factory",
			"version":     cfg.Version,
			"estates_dir": cfg.EstatesDir,
			"host_dir":    os.Getenv("ESTATE_HOST_DIR"),
		})
	})

	mux.HandleFunc("/api/estates", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "GET required")
			return
		}
		list, err := listEstates(cfg.EstatesDir)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"estates": list})
	})

	mux.HandleFunc("/api/build", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "POST required")
			return
		}
		var req struct {
			Size       string `json:"size"`
			Industry   string `json:"industry"`
			Seed       string `json:"seed"`
			Hygiene    string `json:"hygiene"`
			LiveCap    int    `json:"live_cap"`
			Epoch      string `json:"epoch"`
			Epochs     string `json:"epochs"`
			BasePort   int    `json:"base_port"`
			EstateName string `json:"estate_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}
		slug := sanitizeDirName(req.EstateName)
		if slug == "" {
			slug = sanitizeDirName(fmt.Sprintf("%s-%s-%s", req.Industry, req.Size, req.Seed))
		}
		outDir := filepath.Join(cfg.EstatesDir, slug)

		buildCfg := factory.BuildConfig{
			Size:       model.Size(req.Size),
			Industry:   model.Industry(req.Industry),
			Seed:       req.Seed,
			Hygiene:    model.Hygiene(req.Hygiene),
			LiveCap:    req.LiveCap,
			Epoch:      req.Epoch,
			BasePort:   req.BasePort,
			OutDir:     outDir,
			EstateName: slug,
		}

		if strings.TrimSpace(req.Epochs) != "" {
			var offsets []int
			for _, part := range strings.Split(req.Epochs, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				n, err := strconv.Atoi(part)
				if err != nil || n < 0 {
					writeErr(w, http.StatusBadRequest, "invalid epochs list (use comma-separated non-negative days like 0,30,90)")
					return
				}
				offsets = append(offsets, n)
			}
			plans, err := factory.BuildSequence(buildCfg, offsets)
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			firstDir := filepath.Join(outDir, fmt.Sprintf("epoch-%d", offsets[0]))
			mdBytes, _ := os.ReadFile(filepath.Join(firstDir, "ESTATE.md"))
			displayFirst := strings.ReplaceAll(runtime.ResolveVolumeRoot(firstDir), "\\", "/")
			musterCmd := fmt.Sprintf(`muster scan --scope "%s/scope.json" --out "%s/posture.dsse.json"`, displayFirst, displayFirst)
			siblings := make([]map[string]any, 0, len(plans))
			for i, p := range plans {
				siblings = append(siblings, map[string]any{
					"id":           fmt.Sprintf("%s__epoch-%d", slug, offsets[i]),
					"offset_days":  offsets[i],
					"epoch":        p.Epoch,
					"base_port":    p.BasePort,
					"drift_events": p.DriftEvents,
					"summary":      p.Truth.Summary,
				})
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"name":       fmt.Sprintf("%s__epoch-%d", slug, offsets[0]),
				"out_dir":    displayFirst,
				"estate_md":  string(mdBytes),
				"summary":    plans[0].Truth.Summary,
				"muster_cmd": musterCmd,
				"truth":      plans[0].Truth,
				"siblings":   siblings,
			})
			return
		}

		plan, err := factory.Build(buildCfg)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}

		mdBytes, _ := os.ReadFile(filepath.Join(outDir, "ESTATE.md"))
		displayOut := runtime.ResolveVolumeRoot(outDir)
		displayOut = strings.ReplaceAll(displayOut, "\\", "/")
		musterCmd := fmt.Sprintf(`muster scan --scope "%s/scope.json" --out "%s/posture.dsse.json"`, displayOut, displayOut)

		writeJSON(w, http.StatusOK, map[string]any{
			"name":       slug,
			"out_dir":    displayOut,
			"estate_md":  string(mdBytes),
			"summary":    plan.Truth.Summary,
			"muster_cmd": musterCmd,
			"truth":      plan.Truth,
		})
	})

	mux.HandleFunc("/api/estates/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/estates/")
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) != 2 || parts[0] == "" {
			writeErr(w, http.StatusNotFound, "invalid estate endpoint")
			return
		}
		name := sanitizeDirName(parts[0])
		action := parts[1]
		estateDir := resolveEstateDir(cfg.EstatesDir, name)
		if _, err := os.Stat(filepath.Join(estateDir, "truth.json")); err != nil {
			writeErr(w, http.StatusNotFound, fmt.Sprintf("estate %q not found", name))
			return
		}

		switch action {
		case "delete":
			if r.Method != http.MethodPost && r.Method != http.MethodDelete {
				writeErr(w, http.StatusMethodNotAllowed, "POST or DELETE required")
				return
			}
			_, _ = factory.Down(r.Context(), estateDir)
			if err := os.RemoveAll(estateDir); err != nil {
				writeErr(w, http.StatusInternalServerError, "remove estate dir: "+err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": "deleted", "name": name})

		case "postures":
			files := findPostureFiles(estateDir)
			writeJSON(w, http.StatusOK, map[string]any{"files": files})

		case "truth":
			raw, err := os.ReadFile(filepath.Join(estateDir, "truth.json"))
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(raw)

		case "docs":
			raw, err := os.ReadFile(filepath.Join(estateDir, "ESTATE.md"))
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"markdown": string(raw)})

		case "status":
			truth, err := loadTruth(estateDir)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			containers, statusErr := factory.Status(r.Context(), estateDir)
			errMsg := ""
			if statusErr != nil {
				errMsg = statusErr.Error()
			}
			// Build port map from live assets
			type portEntry struct {
				ID       string                `json:"id"`
				Address  string                `json:"address"`
				Protocol string                `json:"protocol"`
				Kind     model.LiveKind        `json:"kind"`
				Role     string                `json:"role"`
				Schedule model.ScheduleProfile `json:"schedule"`
				Class    string                `json:"expected_class"`
				LinkedTo string                `json:"linked_to,omitempty"`
			}
			seenAddr := map[string]bool{}
			var ports []portEntry
			for _, a := range truth.Assets {
				if a.Tier != model.TierLive || a.Category == "certificate" || seenAddr[a.Target] {
					continue
				}
				seenAddr[a.Target] = true
				ports = append(ports, portEntry{
					ID:       a.ID,
					Address:  a.Target,
					Protocol: a.Protocol,
					Kind:     a.LiveKind,
					Role:     a.Role,
					Schedule: a.Schedule,
					Class:    a.ExpectedClass,
					LinkedTo: a.LinkedTo,
				})
			}
			disc, discPath, _ := runtime.ReadDiscovery(estateDir)
			writeJSON(w, http.StatusOK, map[string]any{
				"name":           name,
				"containers":     containers,
				"docker_err":     errMsg,
				"ports":          ports,
				"schedules":      truth.Summary.ScheduledCounts,
				"discovery":      disc,
				"discovery_path": discPath,
			})

		case "up":
			if r.Method != http.MethodPost {
				writeErr(w, http.StatusMethodNotAllowed, "POST required")
				return
			}
			var req struct {
				At string `json:"at"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			win, err := model.ParseWindow(req.At)
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			out, err := factory.Up(r.Context(), estateDir, win)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status": "started",
				"window": win,
				"output": out,
			})

		case "down":
			if r.Method != http.MethodPost {
				writeErr(w, http.StatusMethodNotAllowed, "POST required")
				return
			}
			out, err := factory.Down(r.Context(), estateDir)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status": "stopped",
				"output": out,
			})

		case "grade":
			if r.Method != http.MethodPost {
				writeErr(w, http.StatusMethodNotAllowed, "POST required")
				return
			}
			var req struct {
				Record     string `json:"record"`
				RecordFile string `json:"record_file"`
				At         string `json:"at"`
				VerifyKey  string `json:"verify_key"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeErr(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
				return
			}
			recBytes := []byte(strings.TrimSpace(req.Record))
			if len(recBytes) == 0 {
				// Auto-load from estate directory (explicit record_file or default posture.dsse.json)
				fname := filepath.Base(strings.TrimSpace(req.RecordFile))
				if fname == "" || fname == "." || fname == "/" {
					fname = "posture.dsse.json"
				}
				loaded, err := os.ReadFile(filepath.Join(estateDir, fname))
				if err != nil {
					writeErr(w, http.StatusBadRequest, fmt.Sprintf("no posture JSON provided and %s not found in estate directory (run muster scan first or upload a file)", fname))
					return
				}
				recBytes = loaded
			}
			win, err := model.ParseWindow(req.At)
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			truthBytes, err := os.ReadFile(filepath.Join(estateDir, "truth.json"))
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			rep, err := grader.GradeBytes(recBytes, truthBytes, grader.Options{
				Window:        win,
				VerifyKeyPath: req.VerifyKey,
			})
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, rep)

		default:
			writeErr(w, http.StatusNotFound, "unknown estate action: "+action)
		}
	})

	return mux, nil
}

type estateListItem struct {
	Name        string             `json:"name"`
	CompanyName string             `json:"company_name"`
	Size        model.Size         `json:"size"`
	Industry    model.Industry     `json:"industry"`
	Seed        string             `json:"seed"`
	Hygiene     model.Hygiene      `json:"hygiene"`
	Epoch       string             `json:"epoch"`
	BasePort    int                `json:"base_port"`
	Summary     model.TruthSummary `json:"summary"`
	MusterCmd   string             `json:"muster_cmd"`
}

func listEstates(estatesDir string) ([]estateListItem, error) {
	entries, err := os.ReadDir(estatesDir)
	if err != nil {
		return nil, err
	}
	var out []estateListItem
	addEstate := func(id, dir string) {
		truth, err := loadTruth(dir)
		if err != nil {
			return
		}
		displayOut := strings.ReplaceAll(runtime.ResolveVolumeRoot(dir), "\\", "/")
		out = append(out, estateListItem{
			Name:        id,
			CompanyName: truth.CompanyName,
			Size:        truth.Size,
			Industry:    truth.Industry,
			Seed:        truth.Seed,
			Hygiene:     truth.DefaultHygiene,
			Epoch:       truth.Epoch,
			BasePort:    truth.BasePort,
			Summary:     truth.Summary,
			MusterCmd:   fmt.Sprintf(`muster scan --scope "%s/scope.json" --out "%s/posture.dsse.json"`, displayOut, displayOut),
		})
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(estatesDir, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "truth.json")); err == nil {
			addEstate(e.Name(), dir)
			continue
		}
		// Check for --epochs sibling directories (<seq>/epoch-<d>)
		if subs, err := os.ReadDir(dir); err == nil {
			for _, sub := range subs {
				if sub.IsDir() && strings.HasPrefix(sub.Name(), "epoch-") {
					subDir := filepath.Join(dir, sub.Name())
					addEstate(e.Name()+"__"+sub.Name(), subDir)
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func findPostureFiles(estateDir string) []string {
	entries, err := os.ReadDir(estateDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".dsse.json") {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

func resolveEstateDir(estatesDir, id string) string {
	direct := filepath.Join(estatesDir, id)
	if _, err := os.Stat(filepath.Join(direct, "truth.json")); err == nil {
		return direct
	}
	if strings.Contains(id, "__") {
		parts := strings.SplitN(id, "__", 2)
		nested := filepath.Join(estatesDir, parts[0], parts[1])
		if _, err := os.Stat(filepath.Join(nested, "truth.json")); err == nil {
			return nested
		}
	}
	return direct
}

func loadTruth(estateDir string) (model.TruthDocument, error) {
	raw, err := os.ReadFile(filepath.Join(estateDir, "truth.json"))
	if err != nil {
		return model.TruthDocument{}, err
	}
	var t model.TruthDocument
	err = json.Unmarshal(raw, &t)
	return t, err
}

func sanitizeDirName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-_")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
