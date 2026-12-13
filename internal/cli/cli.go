package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/grader"
	"github.com/cgilbert61/G1-Estate-Factory/internal/gui"
	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/pkg/factory"
)

const Version = "1.0.0"

// Main is the entrypoint invoked by cmd/estate-factory/main.go.
func Main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
}

// Run dispatches estate-factory CLI subcommands.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	switch args[0] {
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "G1 Estate Factory %s (G1163RT Security Labs)\n", Version)
		return 0
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "up":
		return runUp(args[1:], stdout, stderr)
	case "down":
		return runDown(args[1:], stdout, stderr)
	case "grade":
		return runGrade(args[1:], stdout, stderr)
	case "gui":
		return runGUI(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `G1 Estate Factory %s — Synthetic Enterprise Cryptographic Estate Generator & Grader

Usage:
  estate-factory build  --size <small|mid|fortune500> --industry <financial|healthcare|federal|retail|manufacturing|tech|generic> --seed <name-or-number> [--hygiene <well-run|typical|neglected>] [--live-cap <n>] [--epoch <YYYY-MM-DD>] [--epochs <d1,d2,...>] [--base-port <n>] --out <dir>
  estate-factory up     --dir <estate-dir> [--at <daytime|overnight|dr>]
  estate-factory down   --dir <estate-dir>
  estate-factory grade  --record <posture.dsse.json> --truth <truth.json> [--at <daytime|overnight|dr>] [--verify-key <path>] [--format <human|json>]
  estate-factory gui    [--listen :8090] [--estates-dir ./estates]
  estate-factory version
`, Version)
}

func runBuild(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sizeStr := fs.String("size", "", "estate size: small | mid | fortune500 (required)")
	indStr := fs.String("industry", "", "industry: financial | healthcare | federal | retail | manufacturing | tech | generic (required)")
	seed := fs.String("seed", "", "deterministic seed name or number (required)")
	hygieneStr := fs.String("hygiene", "", "optional hygiene override: well-run | typical | neglected")
	liveCap := fs.Int("live-cap", 0, "optional live container cap override")
	epoch := fs.String("epoch", "", "optional fixed epoch date YYYY-MM-DD (defaults to today 00:00:00Z)")
	epochsStr := fs.String("epochs", "", "optional comma-separated epoch offsets in days (e.g. 0,30,90) to build sibling estates with drift")
	basePort := fs.Int("base-port", 18000, "base localhost port for live tier")
	outDir := fs.String("out", "", "output directory for generated estate (required)")
	estateName := fs.String("name", "", "optional custom estate name")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *sizeStr == "" || *indStr == "" || *seed == "" || *outDir == "" {
		fmt.Fprintf(stderr, "error: --size, --industry, --seed, and --out are required\n")
		return 2
	}

	buildCfg := factory.BuildConfig{
		Size:       model.Size(*sizeStr),
		Industry:   model.Industry(*indStr),
		Seed:       *seed,
		Hygiene:    model.Hygiene(*hygieneStr),
		LiveCap:    *liveCap,
		Epoch:      *epoch,
		BasePort:   *basePort,
		OutDir:     *outDir,
		EstateName: *estateName,
	}

	if strings.TrimSpace(*epochsStr) != "" {
		offsets, err := parseEpochOffsets(*epochsStr)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		plans, err := factory.BuildSequence(buildCfg, offsets)
		if err != nil {
			fmt.Fprintf(stderr, "build sequence failed: %v\n", err)
			return 1
		}
		absOut, _ := filepath.Abs(*outDir)
		fmt.Fprintf(stdout, "Built %d sibling epoch estates under %s:\n", len(plans), absOut)
		for i, p := range plans {
			fmt.Fprintf(stdout, "  epoch-%d (%s): epoch=%s ports=%d-%d assets=%d campaigns=%d drift_events=%d\n",
				offsets[i], p.EstateName, p.Epoch, p.BasePort, p.BasePort+len(p.LiveNodes)-1,
				p.Truth.Summary.TotalAssets, p.Truth.Summary.CampaignCount, len(p.DriftEvents))
		}
		return 0
	}

	plan, err := factory.Build(buildCfg)
	if err != nil {
		fmt.Fprintf(stderr, "build failed: %v\n", err)
		return 1
	}

	absOut, _ := filepath.Abs(*outDir)
	sum := plan.Truth.Summary
	fmt.Fprintf(stdout, "Built synthetic estate: %s (%s)\n", plan.CompanyName, plan.EstateName)
	fmt.Fprintf(stdout, "  Output:      %s\n", absOut)
	fmt.Fprintf(stdout, "  Epoch:       %s\n", plan.Epoch)
	fmt.Fprintf(stdout, "  Hygiene:     %s\n", plan.DefaultHygiene)
	fmt.Fprintf(stdout, "  Assets:      %d total (live=%d, fixture=%d, dormant=%d)\n",
		sum.TotalAssets, sum.ByTier["live"], sum.ByTier["fixture"], sum.ByTier["dormant"])
	fmt.Fprintf(stdout, "  Classes:     hybrid=%d classical-only=%d unknown=%d pqc=%d\n",
		sum.ByClass["hybrid"], sum.ByClass["classical-only"], sum.ByClass["unknown"], sum.ByClass["pqc"])
	fmt.Fprintf(stdout, "  Campaigns:   %d | Divergences: %d | Software SBOMs: %d (%d vuln pkgs) | CMDB Errors: %d\n",
		sum.CampaignCount, sum.DivergentCount, sum.SoftwareHosts, sum.VulnerablePackages, sum.DeclarationErrors)
	fmt.Fprintf(stdout, "  Port pool:   127.0.0.1:%d-%d\n", plan.BasePort, plan.BasePort+len(plan.LiveNodes)-1)
	return 0
}

func parseEpochOffsets(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	var out []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("invalid --epochs value %q (expected non-negative comma-separated days, e.g. 0,30,90)", raw)
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("--epochs requires at least one offset")
	}
	return out, nil
}

func runUp(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("up", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "built estate directory (required)")
	atStr := fs.String("at", "daytime", "schedule window: daytime | overnight | dr")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *dir == "" {
		fmt.Fprintf(stderr, "error: --dir is required\n")
		return 2
	}
	win, err := model.ParseWindow(*atStr)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	out, err := factory.Up(context.Background(), *dir, win)
	if err != nil {
		fmt.Fprintf(stderr, "up failed: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Live tier started for %s (window=%s)\n%s", *dir, win, out)
	return 0
}

func runDown(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("down", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "built estate directory (required)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *dir == "" {
		fmt.Fprintf(stderr, "error: --dir is required\n")
		return 2
	}
	out, err := factory.Down(context.Background(), *dir)
	if err != nil {
		fmt.Fprintf(stderr, "down failed: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Live tier torn down cleanly for %s\n%s", *dir, out)
	return 0
}

func runGrade(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("grade", flag.ContinueOnError)
	fs.SetOutput(stderr)
	recordPath := fs.String("record", "", "path to Muster posture.dsse.json (required)")
	truthPath := fs.String("truth", "", "path to estate truth.json (required)")
	atStr := fs.String("at", "daytime", "schedule window: daytime | overnight | dr")
	verifyKey := fs.String("verify-key", "", "optional Muster public/key JSON path to verify DSSE signatures")
	format := fs.String("format", "human", "output format: human | json")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *recordPath == "" || *truthPath == "" {
		fmt.Fprintf(stderr, "error: --record and --truth are required\n")
		return 2
	}
	win, err := model.ParseWindow(*atStr)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	rep, err := factory.Grade(*recordPath, *truthPath, grader.Options{
		Window:        win,
		VerifyKeyPath: *verifyKey,
	})
	if err != nil {
		fmt.Fprintf(stderr, "grade failed: %v\n", err)
		return 1
	}

	if *format == "json" {
		raw, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Fprintln(stdout, string(raw))
	} else {
		printHumanGrade(stdout, rep)
	}
	if !rep.Passed {
		return 1
	}
	return 0
}

func printHumanGrade(w io.Writer, rep *grader.Report) {
	verdict := "PASS"
	if !rep.Passed {
		verdict = "FAIL"
	}
	fmt.Fprintf(w, "G1 Estate Factory Grade: %s\n", verdict)
	fmt.Fprintf(w, "  Estate:         %s\n", rep.EstateName)
	fmt.Fprintf(w, "  Record ID:      %s\n", rep.RecordID)
	fmt.Fprintf(w, "  Scan Timestamp: %s\n", rep.ScanTimestamp)
	fmt.Fprintf(w, "  Window (--at):  %s\n", rep.Window)
	if rep.SignatureVerified != nil {
		fmt.Fprintf(w, "  DSSE Signature: verified=%t\n", *rep.SignatureVerified)
	}
	fmt.Fprintf(w, "  Totals:         expected=%d found=%d missed=%d misclassified=%d\n",
		rep.TotalExpected, rep.Found, rep.Missed, rep.Misclassified)
	fmt.Fprintf(w, "\nBy Tier:\n")
	for _, tier := range []string{"live", "fixture", "dormant"} {
		tc := rep.ByTier[tier]
		fmt.Fprintf(w, "  %-8s total=%-4d found=%-4d missed=%-4d misclassified=%-4d\n",
			tier, tc.Total, tc.Found, tc.Missed, tc.Misclassified)
	}
	fmt.Fprintf(w, "\nBy Expected Class:\n")
	for _, cls := range []string{"hybrid", "classical-only", "unknown", "pqc"} {
		tc := rep.ByClass[cls]
		fmt.Fprintf(w, "  %-15s total=%-4d found=%-4d missed=%-4d misclassified=%-4d\n",
			cls, tc.Total, tc.Found, tc.Missed, tc.Misclassified)
	}
	if len(rep.ByCampaign) > 0 {
		fmt.Fprintf(w, "\nBy Campaign:\n")
		var campIDs []string
		for id := range rep.ByCampaign {
			campIDs = append(campIDs, id)
		}
		sort.Strings(campIDs)
		for _, id := range campIDs {
			tc := rep.ByCampaign[id]
			fmt.Fprintf(w, "  %-32s total=%-4d found=%-4d missed=%-4d misclassified=%-4d\n",
				id, tc.Total, tc.Found, tc.Missed, tc.Misclassified)
		}
	}
	if !rep.Passed {
		fmt.Fprintf(w, "\nMismatches / Missed Findings:\n")
		shown := 0
		for _, it := range rep.Items {
			if it.Status == grader.StatusFound {
				continue
			}
			shown++
			if shown > 30 {
				fmt.Fprintf(w, "  ... (use --format json to inspect all mismatches)\n")
				break
			}
			fmt.Fprintf(w, "  [%s] %s (%s | %s | %s): %v\n",
				it.Status, it.AssetID, it.ScopeID, it.Target, it.Category, it.Reasons)
		}
	}
}

func runGUI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gui", flag.ContinueOnError)
	fs.SetOutput(stderr)
	listen := fs.String("listen", ":8090", "HTTP listen address")
	estatesDir := fs.String("estates-dir", "./estates", "workspace directory for built estates")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := os.MkdirAll(*estatesDir, 0o755); err != nil {
		fmt.Fprintf(stderr, "create estates dir %s: %v\n", *estatesDir, err)
		return 1
	}
	handler, err := gui.NewHandler(gui.Config{
		EstatesDir: *estatesDir,
		Version:    Version,
	})
	if err != nil {
		fmt.Fprintf(stderr, "init gui: %v\n", err)
		return 1
	}
	srv := &http.Server{
		Addr:              *listen,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Fprintf(stdout, "G1 Estate Factory Web GUI listening on http://localhost%s (estates-dir=%s)\n", *listen, *estatesDir)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(stderr, "gui server error: %v\n", err)
		return 1
	}
	return 0
}
