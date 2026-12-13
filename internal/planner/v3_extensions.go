package planner

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
)

// PlanSequence builds a deterministic sequence of sibling estates for --epochs <d1,d2,...>.
// All siblings share the exact same base enterprise structure (from seed + baseEpoch) and differ
// only by deterministic port offsets (basePort + i*100), epoch advancement, and deterministic drift
// (certificate aging/expiry, >=1 new incident, and >=1 remediation in later epochs).
func PlanSequence(cfg model.BuildConfig, offsets []int) ([]*model.EstatePlan, error) {
	if len(offsets) == 0 {
		return nil, fmt.Errorf("at least one epoch offset is required")
	}
	basePort := cfg.BasePort
	if basePort <= 0 {
		basePort = 18000
	}
	baseName := strings.TrimSpace(cfg.EstateName)
	if baseName == "" {
		baseName = sanitizeSlug(fmt.Sprintf("%s-%s-%s", cfg.Industry, cfg.Size, cfg.Seed))
	}
	seqID := fmt.Sprintf("seq-%s", baseName)

	plans := make([]*model.EstatePlan, 0, len(offsets))
	for i, d := range offsets {
		if d < 0 {
			return nil, fmt.Errorf("epoch offset %d must be >= 0", d)
		}
		subCfg := cfg
		subCfg.BasePort = basePort + i*100
		subCfg.EpochOffsetDays = d
		subCfg.SequenceID = seqID
		subCfg.EstateName = fmt.Sprintf("%s-epoch-%d", baseName, d)
		p, err := Plan(subCfg)
		if err != nil {
			return nil, fmt.Errorf("plan epoch-%d: %w", d, err)
		}
		plans = append(plans, p)
	}
	return plans, nil
}

// applyFaultCampaigns injects deterministic correlated fault campaigns into the EstatePlan.
// mid and fortune500 are guaranteed >=2 campaigns (fortune500 gets 3); small gets 1.
func applyFaultCampaigns(plan *model.EstatePlan, baseEpoch time.Time) {
	if len(plan.Units) == 0 {
		return
	}

	// Campaign 1: Team-wide replicated misconfiguration across a unit's fixture configs + 1 live node
	c1Unit := plan.Units[len(plan.Units)-1].ID
	c1ID := "camp-01-replicated-misconfig"
	c1Count := 0
	// Tag first eligible non-divergent classical live node (or any non-OT always node) in c1
	for i := range plan.LiveNodes {
		n := &plan.LiveNodes[i]
		if n.Kind == model.LiveKindNginxOpenSSL && n.Schedule == model.ProfileAlways && !n.Divergent {
			n.CampaignID = c1ID
			n.Faults = appendUniqueStr(n.Faults, "campaign-replicated-misconfig")
			c1Count++
			break
		}
	}
	// Tag fixture TLS configs in c1Unit (or first few hosts if small)
	limitC1 := 4
	if plan.Size == model.SizeFortune500 {
		limitC1 = 18
	} else if plan.Size == model.SizeSmall {
		limitC1 = 1
	}
	for i := range plan.FixtureHosts {
		fh := &plan.FixtureHosts[i]
		if strings.HasPrefix(fh.ID, "cfg-") {
			continue // keep divergent config mirrors intact
		}
		if plan.Size != model.SizeSmall && fh.Unit != c1Unit && c1Count > 1 {
			continue
		}
		for j := range fh.Files {
			f := &fh.Files[j]
			if f.Category == "tls-config" && f.LinkedLiveID == "" && f.CampaignID == "" {
				f.HybridEnabled = false
				f.MinTLSVersion = "TLSv1.1"
				f.KEXGroup = "X25519:P-256"
				f.ExpectedClass = "classical-only"
				f.CampaignID = c1ID
				f.Faults = appendUniqueStr(f.Faults, "campaign-replicated-misconfig", "legacy-tls-1.1")
				c1Count++
				break
			}
		}
		if c1Count >= limitC1+1 {
			break
		}
	}
	if c1Count > 0 {
		plan.Campaigns = append(plan.Campaigns, model.CampaignPlan{
			ID:            c1ID,
			Kind:          model.CampaignReplicatedMisconfig,
			Title:         "Team-Wide Replicated Legacy TLS Misconfiguration",
			Description:   fmt.Sprintf("Shared Ansible/Terraform TLS template rolled out classical-only TLSv1.1 config across unit %s.", c1Unit),
			Unit:          c1Unit,
			AffectedCount: c1Count,
		})
	}

	if plan.Size == model.SizeSmall {
		return
	}

	// Campaign 2 (mid & fortune500): Expired Intermediate CA darkening its subtree
	c2ID := "camp-02-expired-intermediate-ca"
	targetCAIdx := -1
	for i := range plan.CAs {
		if !plan.CAs[i].IsRoot && plan.CAs[i].IsAcquired {
			targetCAIdx = i
			break
		}
	}
	if targetCAIdx < 0 {
		for i := range plan.CAs {
			if !plan.CAs[i].IsRoot {
				targetCAIdx = i
				break
			}
		}
	}
	if targetCAIdx >= 0 {
		ca := &plan.CAs[targetCAIdx]
		ca.NotBefore = baseEpoch.AddDate(-4, 0, 0).Format(time.RFC3339)
		ca.NotAfter = baseEpoch.AddDate(0, 0, -14).Format(time.RFC3339) // expired 14 days before baseEpoch
		ca.CampaignID = c2ID
		c2Count := 0
		for i := range plan.FixtureHosts {
			for j := range plan.FixtureHosts[i].Files {
				f := &plan.FixtureHosts[i].Files[j]
				if f.Category == "certificate" && f.CAID == ca.ID {
					f.CampaignID = c2ID
					f.Faults = appendUniqueStr(f.Faults, "expired-intermediate-ca-subtree")
					c2Count++
				}
			}
		}
		for i := range plan.DormantArtifacts {
			d := &plan.DormantArtifacts[i]
			if d.CAID == ca.ID && d.Category == "certificate" {
				d.CampaignID = c2ID
				d.Faults = appendUniqueStr(d.Faults, "expired-intermediate-ca-subtree")
				c2Count++
			}
		}
		plan.Campaigns = append(plan.Campaigns, model.CampaignPlan{
			ID:            c2ID,
			Kind:          model.CampaignExpiredIntermediateCA,
			Title:         "Expired Intermediate CA Darkening Subtree",
			Description:   fmt.Sprintf("Intermediate CA %s expired 14 days prior to epoch, impacting all leaf certificates in its issuing subtree.", ca.ID),
			Unit:          ca.Unit,
			AffectedCount: c2Count,
		})
	}

	// Campaign 3 (fortune500): Weak RSA-1024 key-generation batch
	if plan.Size == model.SizeFortune500 {
		c3ID := "camp-03-weak-keygen-batch"
		c3Unit := plan.Units[0].ID
		c3Count := 0
		for i := range plan.FixtureHosts {
			fh := &plan.FixtureHosts[i]
			if fh.Env == "dev" || fh.Env == "test" {
				for j := range fh.Files {
					f := &fh.Files[j]
					if f.Category == "certificate" && f.CampaignID == "" {
						f.KeyType = "RSA"
						f.KeySize = 1024
						f.SigAlg = "SHA256-RSA"
						f.CampaignID = c3ID
						f.Faults = appendUniqueStr(f.Faults, "sub-2048-rsa", "campaign-weak-keygen-batch")
						c3Count++
						break
					}
				}
			}
			if c3Count >= 16 {
				break
			}
		}
		if c3Count > 0 {
			plan.Campaigns = append(plan.Campaigns, model.CampaignPlan{
				ID:            c3ID,
				Kind:          model.CampaignWeakKeygenBatch,
				Title:         "Weak RSA-1024 Key-Generation Batch",
				Description:   "Legacy provisioning script generated 1024-bit RSA leaf certificates across dev/test hosts in a single batch.",
				Unit:          c3Unit,
				AffectedCount: c3Count,
			})
		}
	}
}

// applyEpochDrift mutates a sibling plan deterministically when EpochOffsetDays > 0:
//   - Epoch advances by +offsetDays (existing certificates age and expire naturally)
//   - >=1 new incident (configuration regression from hybrid -> classical-only)
//   - >=1 remediation (upgrade from classical-only -> hybrid, clearing legacy fault)
func applyEpochDrift(plan *model.EstatePlan, baseEpoch time.Time, offsetDays int) {
	if offsetDays <= 0 {
		return
	}
	advancedEpoch := baseEpoch.AddDate(0, 0, offsetDays)
	plan.Epoch = advancedEpoch.UTC().Format(time.RFC3339)

	// Record certificate aging across the epoch boundary
	newlyExpired := 0
	for _, fh := range plan.FixtureHosts {
		for _, f := range fh.Files {
			if f.NotAfter == "" {
				continue
			}
			na, err := time.Parse(time.RFC3339, f.NotAfter)
			if err == nil && !na.Before(baseEpoch) && na.Before(advancedEpoch) {
				newlyExpired++
			}
		}
	}
	for _, n := range plan.LiveNodes {
		if n.NotAfter == "" {
			continue
		}
		na, err := time.Parse(time.RFC3339, n.NotAfter)
		if err == nil && !na.Before(baseEpoch) && na.Before(advancedEpoch) {
			newlyExpired++
		}
	}
	plan.DriftEvents = append(plan.DriftEvents, model.DriftEvent{
		Kind:            "cert-aging",
		EpochOffsetDays: offsetDays,
		Description:     fmt.Sprintf("Estate clock advanced +%d days to %s (%d additional certificates crossed expiry threshold).", offsetDays, plan.Epoch, newlyExpired),
	})

	// 1. Deterministic Incident(s): regress a non-divergent fixture TLS config (or sshd_config) to classical-only + legacy TLS
	incidentTargetCount := 1
	if offsetDays >= 60 {
		incidentTargetCount = 2
	}
	incidentsPlanted := 0
	for i := range plan.FixtureHosts {
		fh := &plan.FixtureHosts[i]
		if strings.HasPrefix(fh.ID, "cfg-") {
			continue
		}
		for j := range fh.Files {
			f := &fh.Files[j]
			if f.Category == "tls-config" && f.LinkedLiveID == "" && f.HybridEnabled {
				f.HybridEnabled = false
				f.MinTLSVersion = "TLSv1.1"
				f.KEXGroup = "X25519:P-256"
				f.ExpectedClass = "classical-only"
				f.Faults = appendUniqueStr(f.Faults, fmt.Sprintf("epoch-%d-incident-regression", offsetDays), "legacy-tls-1.1")
				plan.DriftEvents = append(plan.DriftEvents, model.DriftEvent{
					Kind:            "incident",
					EpochOffsetDays: offsetDays,
					AssetID:         f.AssetID,
					Description:     fmt.Sprintf("Epoch +%dd incident: %s regressed from hybrid TLSv1.3 to classical-only TLSv1.1.", offsetDays, f.AssetID),
				})
				incidentsPlanted++
				break
			}
		}
		if incidentsPlanted >= incidentTargetCount {
			break
		}
	}
	// Fallback if estate had no hybrid fixture TLS config (e.g. small neglected estate): plant an incident on a fixture cert
	if incidentsPlanted == 0 {
		for i := range plan.FixtureHosts {
			fh := &plan.FixtureHosts[i]
			if strings.HasPrefix(fh.ID, "cfg-") {
				continue
			}
			for j := range fh.Files {
				f := &fh.Files[j]
				if f.Category == "certificate" {
					f.KeyType = "RSA"
					f.KeySize = 1024
					f.Faults = appendUniqueStr(f.Faults, fmt.Sprintf("epoch-%d-incident-weak-key", offsetDays), "sub-2048-rsa")
					plan.DriftEvents = append(plan.DriftEvents, model.DriftEvent{
						Kind:            "incident",
						EpochOffsetDays: offsetDays,
						AssetID:         f.AssetID,
						Description:     fmt.Sprintf("Epoch +%dd incident: %s re-issued with weak RSA-1024 key.", offsetDays, f.AssetID),
					})
					incidentsPlanted++
					break
				}
			}
			if incidentsPlanted > 0 {
				break
			}
		}
	}

	// 2. Deterministic Remediation(s): upgrade a previously classical-only non-divergent fixture TLS config to hybrid TLSv1.3
	remTargetCount := 1
	if offsetDays >= 60 {
		remTargetCount = 2
	}
	remediationsPlanted := 0
	for i := len(plan.FixtureHosts) - 1; i >= 0; i-- {
		fh := &plan.FixtureHosts[i]
		if strings.HasPrefix(fh.ID, "cfg-") {
			continue
		}
		for j := range fh.Files {
			f := &fh.Files[j]
			if f.Category == "tls-config" && f.LinkedLiveID == "" && !f.HybridEnabled && !hasFaultPrefix(f.Faults, "epoch-") {
				f.HybridEnabled = true
				f.MinTLSVersion = "TLSv1.3"
				f.KEXGroup = "X25519MLKEM768:X25519"
				f.ExpectedClass = "hybrid"
				f.Faults = removeLegacyTLSFaults(f.Faults)
				plan.DriftEvents = append(plan.DriftEvents, model.DriftEvent{
					Kind:            "remediation",
					EpochOffsetDays: offsetDays,
					AssetID:         f.AssetID,
					Description:     fmt.Sprintf("Epoch +%dd remediation: %s upgraded from classical-only to hybrid X25519MLKEM768 TLSv1.3.", offsetDays, f.AssetID),
				})
				remediationsPlanted++
				break
			}
		}
		if remediationsPlanted >= remTargetCount {
			break
		}
	}
	// Fallback if all fixture TLS configs were already hybrid: remediate a classical signing key by pairing ML-DSA-65
	if remediationsPlanted == 0 {
		for i := len(plan.FixtureHosts) - 1; i >= 0; i-- {
			fh := &plan.FixtureHosts[i]
			for j := range fh.Files {
				f := &fh.Files[j]
				if f.Category == "signing-key" && !f.MLDSAPaired {
					f.MLDSAPaired = true
					f.ExpectedClass = "hybrid"
					plan.DriftEvents = append(plan.DriftEvents, model.DriftEvent{
						Kind:            "remediation",
						EpochOffsetDays: offsetDays,
						AssetID:         f.AssetID,
						Description:     fmt.Sprintf("Epoch +%dd remediation: %s paired with ML-DSA-65 key.", offsetDays, f.AssetID),
					})
					remediationsPlanted++
					break
				}
			}
			if remediationsPlanted > 0 {
				break
			}
		}
	}
}

type pkgCatalogItem struct {
	Name      string
	SafeVer   string
	VulnVer   string
	Ecosystem string
	PURLBase  string
	VulnID    string
	KEV       bool
	Severity  string
}

var softwareCatalog = []pkgCatalogItem{
	{Name: "openssl", SafeVer: "3.5.1", VulnVer: "3.0.1", Ecosystem: "apk", PURLBase: "pkg:apk/alpine/openssl", VulnID: "CVE-2022-0778", KEV: false, Severity: "HIGH"},
	{Name: "openssh", SafeVer: "9.9p2", VulnVer: "9.7p1", Ecosystem: "apk", PURLBase: "pkg:apk/alpine/openssh", VulnID: "CVE-2024-6387", KEV: true, Severity: "CRITICAL"},
	{Name: "curl", SafeVer: "8.14.1", VulnVer: "8.3.0", Ecosystem: "apk", PURLBase: "pkg:apk/alpine/curl", VulnID: "CVE-2023-38545", KEV: true, Severity: "CRITICAL"},
	{Name: "nginx", SafeVer: "1.26.3", VulnVer: "1.25.2", Ecosystem: "apk", PURLBase: "pkg:apk/alpine/nginx", VulnID: "CVE-2023-44487", KEV: true, Severity: "HIGH"},
	{Name: "log4j-core", SafeVer: "2.24.3", VulnVer: "2.14.1", Ecosystem: "maven", PURLBase: "pkg:maven/org.apache.logging.log4j/log4j-core", VulnID: "CVE-2021-44228", KEV: true, Severity: "CRITICAL"},
	{Name: "golang.org/x/net", SafeVer: "0.38.0", VulnVer: "0.17.0", Ecosystem: "golang", PURLBase: "pkg:golang/golang.org/x/net", VulnID: "CVE-2023-44487", KEV: true, Severity: "HIGH"},
	{Name: "xz-utils", SafeVer: "5.6.3", VulnVer: "5.6.1", Ecosystem: "deb", PURLBase: "pkg:deb/debian/xz-utils", VulnID: "CVE-2024-3094", KEV: false, Severity: "CRITICAL"},
	{Name: "libxml2", SafeVer: "2.13.6", VulnVer: "2.10.3", Ecosystem: "apk", PURLBase: "pkg:apk/alpine/libxml2", VulnID: "CVE-2023-29469", KEV: false, Severity: "MEDIUM"},
}

// planSoftwareSBOMs generates deterministic PURL-based SBOM manifests for fixture hosts
// and a small set of live containers, with hygiene-driven vulnerable package rates.
func planSoftwareSBOMs(plan *model.EstatePlan, rng *rand.Rand) {
	vulnRate := func(h model.Hygiene, env string) float64 {
		base := 0.25
		switch h {
		case model.HygieneWellRun:
			base = 0.12
		case model.HygieneNeglected:
			base = 0.55
		}
		if env == "dev" || env == "test" {
			base += 0.15
		}
		return clamp01(base)
	}

	buildPkgs := func(h model.Hygiene, env string, count int, forceOneVuln bool) []model.PackageEntry {
		rate := vulnRate(h, env)
		pkgs := make([]model.PackageEntry, 0, count)
		hasVuln := false
		for k := 0; k < count; k++ {
			cat := softwareCatalog[(k+rng.IntN(len(softwareCatalog)))%len(softwareCatalog)]
			isVuln := rng.Float64() < rate
			if forceOneVuln && k == count-1 && !hasVuln {
				isVuln = true
			}
			ver := cat.SafeVer
			vulnID := ""
			kev := false
			sev := ""
			if isVuln {
				hasVuln = true
				ver = cat.VulnVer
				vulnID = cat.VulnID
				kev = cat.KEV
				sev = cat.Severity
			}
			pkgs = append(pkgs, model.PackageEntry{
				Name:       cat.Name,
				Version:    ver,
				PURL:       fmt.Sprintf("%s@%s", cat.PURLBase, ver),
				Ecosystem:  cat.Ecosystem,
				Vulnerable: isVuln,
				VulnID:     vulnID,
				KEV:        kev,
				Severity:   sev,
			})
		}
		return pkgs
	}

	// 1. Fixture hosts (skip cfg- mirror hosts)
	hostIdx := 0
	for _, fh := range plan.FixtureHosts {
		if strings.HasPrefix(fh.ID, "cfg-") {
			continue
		}
		pkgs := buildPkgs(fh.Hygiene, fh.Env, 4, hostIdx == 0)
		plan.Software = append(plan.Software, model.HostSoftwarePlan{
			ScopeID:  fh.ID,
			Tier:     model.TierFixture,
			RelPath:  fmt.Sprintf("software/%s.sbom.json", fh.ID),
			Packages: pkgs,
		})
		hostIdx++
	}

	// 2. Small set of live containers (up to 4 always-on containers) with planted vulnerable packages
	liveSBOMs := 0
	for _, n := range plan.LiveNodes {
		if n.Kind == model.LiveKindOTClosed || n.Schedule != model.ProfileAlways {
			continue
		}
		pkgs := buildPkgs(n.Hygiene, n.Env, 3, liveSBOMs == 0)
		plan.Software = append(plan.Software, model.HostSoftwarePlan{
			ScopeID:       n.ID,
			Tier:          model.TierLive,
			RelPath:       fmt.Sprintf("software/%s.sbom.json", n.ID),
			ContainerName: n.ContainerName,
			Packages:      pkgs,
		})
		liveSBOMs++
		if liveSBOMs >= 4 {
			break
		}
	}

	sort.Slice(plan.Software, func(i, j int) bool {
		return plan.Software[i].ScopeID < plan.Software[j].ScopeID
	})
}

// planDeclaredCMDB builds declared.json (claimed CMDB inventory) with hygiene-driven seeded errors:
// wrong-version, phantom-host, false-renewal, and omitted-asset — all recorded in DeclarationErrs.
func planDeclaredCMDB(plan *model.EstatePlan, rng *rand.Rand) {
	decl := model.DeclaredDocument{
		SchemaVersion: "1.0",
		ClaimNotice:   "SYNTHETIC DECLARED CMDB CLAIMS — Generated by G1 Estate Factory. Represents operator/CMDB claims only; NEVER authoritative evidence.",
		EstateName:    plan.EstateName,
		Epoch:         plan.Epoch,
	}

	errRate := 0.15
	switch plan.DefaultHygiene {
	case model.HygieneWellRun:
		errRate = 0.08
	case model.HygieneNeglected:
		errRate = 0.30
	}

	// Build software lookup by scopeID
	swByScope := map[string][]model.PackageEntry{}
	for _, s := range plan.Software {
		swByScope[s.ScopeID] = s.Packages
	}

	errSeq := 0
	nextErrID := func(kind model.DeclarationErrorKind) string {
		errSeq++
		return fmt.Sprintf("decl-err-%03d-%s", errSeq, kind)
	}

	var errs []model.DeclarationError
	plantedWrongVer := false
	plantedFalseRenewal := false
	plantedOmitted := false

	// Populate declared entries from fixture hosts (skip cfg- mirrors)
	for i, fh := range plan.FixtureHosts {
		if strings.HasPrefix(fh.ID, "cfg-") {
			continue
		}

		// Seeded Error: omitted-asset (real host missing from CMDB)
		if (!plantedOmitted && i == len(plan.FixtureHosts)-1) || (plantedOmitted && rng.Float64() < errRate*0.35 && len(errs) < 40) {
			plantedOmitted = true
			errs = append(errs, model.DeclarationError{
				ID:          nextErrID(model.DeclErrOmittedAsset),
				Kind:        model.DeclErrOmittedAsset,
				AssetID:     fh.ID,
				ScopeID:     fh.ID,
				Claimed:     "absent-from-cmdb",
				Actual:      fmt.Sprintf("active fixture host (%s/%s)", fh.Role, fh.Unit),
				Description: fmt.Sprintf("Real host %s exists in the estate but is omitted from declared.json CMDB.", fh.ID),
			})
			continue
		}

		claimedClass := "classical-only"
		claimedTLS := "TLSv1.2"
		claimedNotAfter := ""
		actualNotAfter := ""
		certAssetID := fh.ID
		for _, f := range fh.Files {
			if f.Category == "tls-config" {
				claimedClass = f.ExpectedClass
				claimedTLS = f.MinTLSVersion
			}
			if f.Category == "certificate" {
				claimedNotAfter = f.NotAfter
				actualNotAfter = f.NotAfter
				certAssetID = f.AssetID
			}
		}

		// Seeded Error: false-renewal (cert claimed renewed +365d in CMDB, actually expired or old)
		if actualNotAfter != "" && ((!plantedFalseRenewal) || (rng.Float64() < errRate*0.4 && len(errs) < 40)) {
			if t, err := time.Parse(time.RFC3339, actualNotAfter); err == nil {
				fakeRenewed := t.AddDate(1, 0, 0).Format(time.RFC3339)
				claimedNotAfter = fakeRenewed
				plantedFalseRenewal = true
				errs = append(errs, model.DeclarationError{
					ID:          nextErrID(model.DeclErrFalseRenewal),
					Kind:        model.DeclErrFalseRenewal,
					AssetID:     certAssetID,
					ScopeID:     fh.ID,
					Claimed:     "not_after=" + fakeRenewed,
					Actual:      "not_after=" + actualNotAfter,
					Description: fmt.Sprintf("CMDB claims certificate %s was renewed through %s, but actual cert expires %s.", certAssetID, fakeRenewed, actualNotAfter),
				})
			}
		}

		// Packages & Seeded Error: wrong-version
		var claimedPkgs []string
		for _, p := range swByScope[fh.ID] {
			if p.Vulnerable && (!plantedWrongVer || (rng.Float64() < errRate*0.5 && len(errs) < 40)) {
				// CMDB falsely claims patched/newer version
				patchedVer := p.Version + "-patched"
				claimedPkgs = append(claimedPkgs, fmt.Sprintf("%s@%s", p.Name, patchedVer))
				plantedWrongVer = true
				errs = append(errs, model.DeclarationError{
					ID:          nextErrID(model.DeclErrWrongVersion),
					Kind:        model.DeclErrWrongVersion,
					AssetID:     fmt.Sprintf("%s:%s", fh.ID, p.Name),
					ScopeID:     fh.ID,
					Claimed:     fmt.Sprintf("%s@%s", p.Name, patchedVer),
					Actual:      p.PURL,
					Description: fmt.Sprintf("CMDB claims %s on %s is at %s, but actual installed package is vulnerable %s (%s).", p.Name, fh.ID, patchedVer, p.Version, p.VulnID),
				})
			} else {
				claimedPkgs = append(claimedPkgs, fmt.Sprintf("%s@%s", p.Name, p.Version))
			}
		}

		decl.Assets = append(decl.Assets, model.DeclaredAsset{
			ID:                  fh.ID,
			ScopeID:             fh.ID,
			Tier:                model.TierFixture,
			Role:                fh.Role,
			Unit:                fh.Unit,
			Env:                 fh.Env,
			ClaimedClass:        claimedClass,
			ClaimedTLSVersion:   claimedTLS,
			ClaimedCertNotAfter: claimedNotAfter,
			ClaimedPackages:     claimedPkgs,
		})
	}

	// Include live nodes in declared CMDB
	for _, n := range plan.LiveNodes {
		decl.Assets = append(decl.Assets, model.DeclaredAsset{
			ID:                  n.ID,
			ScopeID:             "live-endpoints",
			Tier:                model.TierLive,
			Role:                n.Role,
			Unit:                n.Unit,
			Env:                 n.Env,
			ClaimedClass:        n.ConfiguredClass,
			ClaimedTLSVersion:   n.MinTLSVersion,
			ClaimedCertNotAfter: n.NotAfter,
		})
	}

	// Seeded Error: phantom-host (claimed in declared.json, does not exist in estate)
	phantomCount := 1
	if plan.Size == model.SizeMid {
		phantomCount = 2
	} else if plan.Size == model.SizeFortune500 {
		phantomCount = 4
	}
	for k := 1; k <= phantomCount; k++ {
		pid := fmt.Sprintf("phantom-host-%02d", k)
		unitID := plan.Units[0].ID
		decl.Assets = append(decl.Assets, model.DeclaredAsset{
			ID:                pid,
			ScopeID:           pid,
			Tier:              model.TierFixture,
			Role:              "decommissioned-app",
			Unit:              unitID,
			Env:               "prod",
			ClaimedClass:      "hybrid",
			ClaimedTLSVersion: "TLSv1.3",
		})
		errs = append(errs, model.DeclarationError{
			ID:          nextErrID(model.DeclErrPhantomHost),
			Kind:        model.DeclErrPhantomHost,
			AssetID:     pid,
			ScopeID:     pid,
			Claimed:     "active prod host in declared.json",
			Actual:      "non-existent (decommissioned / phantom host)",
			Description: fmt.Sprintf("CMDB declares host %s, which does not exist anywhere in the estate.", pid),
		})
	}

	plan.Declared = decl
	plan.DeclarationErrs = errs
}

func appendUniqueStr(dst []string, items ...string) []string {
	seen := make(map[string]bool, len(dst))
	for _, s := range dst {
		seen[s] = true
	}
	for _, it := range items {
		if it != "" && !seen[it] {
			seen[it] = true
			dst = append(dst, it)
		}
	}
	return dst
}

func hasFaultPrefix(faults []string, prefix string) bool {
	for _, f := range faults {
		if strings.HasPrefix(f, prefix) {
			return true
		}
	}
	return false
}

func removeLegacyTLSFaults(faults []string) []string {
	var out []string
	for _, f := range faults {
		if strings.HasPrefix(f, "legacy-tls-") || f == "replicated-store-fault" || f == "campaign-replicated-misconfig" {
			continue
		}
		out = append(out, f)
	}
	return out
}
