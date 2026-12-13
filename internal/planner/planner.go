package planner

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
)

type industryProfile struct {
	CompanyPrefix string
	DomainSuffix  string
	Units         []unitSpec
	LiveRoles     []string
	FixtureRoles  []string
	SSHShare      float64
	HybridBonus   float64
	KubeWeight    int
	HasHSM        bool
	HasOTClosed   bool
	HasStoreFault bool
	HasFedPilot   bool
	LongTailTLS   bool
}

type unitSpec struct {
	ID        string
	Name      string
	Geography string
	Hygiene   model.Hygiene
}

type hygieneRates struct {
	HybridRate       float64
	ExpiredRate      float64
	Expiring30Rate   float64
	Expiring90Rate   float64
	Sub2048RSARate   float64
	SHA1Rate         float64
	LegacyTLSRate    float64
	DivergenceRate   float64
	MLDSAPairedRate  float64
}

func ratesForHygiene(h model.Hygiene, env string) hygieneRates {
	var r hygieneRates
	switch h {
	case model.HygieneWellRun:
		r = hygieneRates{
			HybridRate:      0.65,
			ExpiredRate:     0.03,
			Expiring30Rate:  0.07,
			Expiring90Rate:  0.12,
			Sub2048RSARate:  0.01,
			SHA1Rate:        0.01,
			LegacyTLSRate:   0.04,
			DivergenceRate:  0.08,
			MLDSAPairedRate: 0.45,
		}
	case model.HygieneNeglected:
		r = hygieneRates{
			HybridRate:      0.08,
			ExpiredRate:     0.24,
			Expiring30Rate:  0.18,
			Expiring90Rate:  0.18,
			Sub2048RSARate:  0.22,
			SHA1Rate:        0.20,
			LegacyTLSRate:   0.38,
			DivergenceRate:  0.28,
			MLDSAPairedRate: 0.05,
		}
	default: // typical
		r = hygieneRates{
			HybridRate:      0.32,
			ExpiredRate:     0.10,
			Expiring30Rate:  0.12,
			Expiring90Rate:  0.16,
			Sub2048RSARate:  0.08,
			SHA1Rate:        0.07,
			LegacyTLSRate:   0.16,
			DivergenceRate:  0.15,
			MLDSAPairedRate: 0.20,
		}
	}
	// Environment geology: prod cleanest, dr lags prod, dev/test weakest
	switch env {
	case "dr":
		r.HybridRate *= 0.70
		r.ExpiredRate *= 1.35
		r.DivergenceRate *= 1.25
	case "dev", "test":
		r.HybridRate *= 0.50
		r.ExpiredRate *= 1.80
		r.Sub2048RSARate *= 1.60
		r.DivergenceRate *= 1.50
	}
	return r
}

func profileForIndustry(ind model.Industry) industryProfile {
	switch ind {
	case model.IndustryFinancial:
		return industryProfile{
			CompanyPrefix: "Meridian Clearing",
			DomainSuffix:  "meridian-fin.synth.local",
			Units: []unitSpec{
				{ID: "core-banking", Name: "Core Settlement & Payments", Geography: "us-east", Hygiene: model.HygieneWellRun},
				{ID: "markets-fix", Name: "Capital Markets & FIX", Geography: "eu-west", Hygiene: model.HygieneTypical},
				{ID: "wealth-ops", Name: "Wealth & Custody Ops", Geography: "us-central", Hygiene: model.HygieneTypical},
			},
			LiveRoles:    []string{"payment-gateway", "settlement-api", "fix-engine", "market-data-feed", "custody-vault-proxy", "swift-relay"},
			FixtureRoles: []string{"hsm-broker", "ledger-node", "settlement-batch", "fix-dropcopy", "treasury-portal", "wire-reconciler"},
			SSHShare:     0.22,
			HasHSM:       true,
		}
	case model.IndustryHealthcare:
		return industryProfile{
			CompanyPrefix: "Northstar Health",
			DomainSuffix:  "northstar-med.synth.local",
			Units: []unitSpec{
				{ID: "clinical-core", Name: "Clinical EHR Core", Geography: "us-midwest", Hygiene: model.HygieneTypical},
				{ID: "imaging-pacs", Name: "Radiology PACS & DICOM", Geography: "us-east", Hygiene: model.HygieneNeglected},
				{ID: "lab-integration", Name: "Diagnostics & HL7 Gateways", Geography: "us-west", Hygiene: model.HygieneNeglected},
			},
			LiveRoles:    []string{"hl7-gateway", "pacs-imaging", "dicom-archive", "ehr-portal", "lab-lims-api", "pharmacy-bridge"},
			FixtureRoles: []string{"pacs-workstation", "dicom-router", "hl7-interface", "lab-analyzer-gw", "ehr-app", "biomed-telemetry"},
			SSHShare:     0.20,
			LongTailTLS:  true,
		}
	case model.IndustryFederal:
		return industryProfile{
			CompanyPrefix: "Federal Directorate",
			DomainSuffix:  "fed-dir.synth.local",
			Units: []unitSpec{
				{ID: "fips-core", Name: "FIPS Core Operations", Geography: "us-gov-east", Hygiene: model.HygieneWellRun},
				{ID: "pqc-pilot", Name: "CNSA 2.0 PQC Pilot Enclave", Geography: "us-gov-east", Hygiene: model.HygieneWellRun},
				{ID: "mission-admin", Name: "Mission Administration", Geography: "us-gov-west", Hygiene: model.HygieneTypical},
			},
			LiveRoles:    []string{"fips-bastion", "sec-jump-ssh", "mission-gateway", "pki-ocsp-responder", "enclave-ingress", "ansible-control"},
			FixtureRoles: []string{"fips-admin-host", "sec-bastion", "audit-collector", "mission-app", "enclave-relay", "crypto-officer-node"},
			SSHShare:     0.52,
			HasFedPilot:  true,
		}
	case model.IndustryRetail:
		return industryProfile{
			CompanyPrefix: "Harbor Retail Group",
			DomainSuffix:  "harbor-retail.synth.local",
			Units: []unitSpec{
				{ID: "hq-commerce", Name: "HQ eCommerce Core", Geography: "us-central", Hygiene: model.HygieneTypical},
				{ID: "store-edge-east", Name: "East Region Store Edge", Geography: "us-east", Hygiene: model.HygieneNeglected},
				{ID: "store-edge-west", Name: "West Region Store Edge", Geography: "us-west", Hygiene: model.HygieneNeglected},
			},
			LiveRoles:     []string{"checkout-api", "store-pos-edge", "loyalty-gateway", "inventory-sync", "kiosk-proxy", "promo-cdn-origin"},
			FixtureRoles:  []string{"store-pos-edge", "store-backoffice", "store-kiosk", "warehouse-scanner-gw", "hq-order-api", "payment-switch"},
			SSHShare:      0.18,
			HasStoreFault: true,
		}
	case model.IndustryManufacturing:
		return industryProfile{
			CompanyPrefix: "Ironworks Industrial",
			DomainSuffix:  "ironworks-mfg.synth.local",
			Units: []unitSpec{
				{ID: "enterprise-it", Name: "Enterprise ERP & IT", Geography: "us-midwest", Hygiene: model.HygieneTypical},
				{ID: "plant-floor-a", Name: "Plant A MES & SCADA", Geography: "us-south", Hygiene: model.HygieneNeglected},
				{ID: "ot-perimeter", Name: "OT Edge & PLC Gateways", Geography: "eu-central", Hygiene: model.HygieneNeglected},
			},
			LiveRoles:    []string{"erp-gateway", "mes-controller", "scada-historian", "ot-plc-gateway", "plant-jump-ssh", "quality-telemetry"},
			FixtureRoles: []string{"mes-node", "scada-bridge", "plant-hmi-proxy", "plc-engineering-ws", "erp-batch", "supply-chain-edi"},
			SSHShare:     0.28,
			HasOTClosed:  true,
		}
	case model.IndustryTech:
		return industryProfile{
			CompanyPrefix: "Stratos Cloud Systems",
			DomainSuffix:  "stratos-tech.synth.local",
			Units: []unitSpec{
				{ID: "platform-mesh", Name: "Core Platform & K8s Mesh", Geography: "us-west", Hygiene: model.HygieneWellRun},
				{ID: "edge-api", Name: "Global API Edge", Geography: "eu-west", Hygiene: model.HygieneWellRun},
				{ID: "dev-sandbox", Name: "Developer Sandboxes", Geography: "us-east", Hygiene: model.HygieneTypical},
			},
			LiveRoles:    []string{"k8s-ingress", "grpc-edge-gw", "service-mesh-envoy", "ci-runner-ssh", "artifact-registry", "auth-oidc-idp"},
			FixtureRoles: []string{"k8s-control-plane", "k8s-worker", "ci-builder", "bastion-ssh", "edge-proxy", "telemetry-collector"},
			SSHShare:     0.25,
			HybridBonus:  0.25,
			KubeWeight:   3,
		}
	default: // generic
		return industryProfile{
			CompanyPrefix: "Acme Enterprise",
			DomainSuffix:  "acme-corp.synth.local",
			Units: []unitSpec{
				{ID: "corp-core", Name: "Corporate Core Services", Geography: "us-east", Hygiene: model.HygieneTypical},
				{ID: "regional-ops", Name: "Regional Operations", Geography: "eu-west", Hygiene: model.HygieneTypical},
			},
			LiveRoles:    []string{"web-gateway", "api-frontend", "admin-ssh", "internal-portal", "partner-relay", "identity-idp"},
			FixtureRoles: []string{"app-server", "web-proxy", "db-node", "batch-worker", "admin-host", "file-gateway"},
			SSHShare:     0.25,
		}
	}
}

// DefaultHygiene returns the specification's default estate hygiene from size + industry.
func DefaultHygiene(size model.Size, ind model.Industry) model.Hygiene {
	if size == model.SizeSmall || ind == model.IndustryGeneric {
		return model.HygieneTypical
	}
	switch ind {
	case model.IndustryFinancial, model.IndustryFederal, model.IndustryTech:
		return model.HygieneWellRun
	case model.IndustryHealthcare, model.IndustryManufacturing, model.IndustryRetail:
		return model.HygieneTypical
	default:
		return model.HygieneTypical
	}
}

// DefaultLiveCap returns the default live-tier node count for each estate size.
func DefaultLiveCap(size model.Size) int {
	switch size {
	case model.SizeSmall:
		return 7
	case model.SizeMid:
		return 24
	case model.SizeFortune500:
		return 40
	default:
		return 7
	}
}

// Plan generates a complete, pure, deterministic EstatePlan with zero I/O and zero key bytes.
func Plan(cfg model.BuildConfig) (*model.EstatePlan, error) {
	size, err := model.ParseSize(string(cfg.Size))
	if err != nil {
		return nil, err
	}
	ind, err := model.ParseIndustry(string(cfg.Industry))
	if err != nil {
		return nil, err
	}
	seed := strings.TrimSpace(cfg.Seed)
	if seed == "" {
		return nil, fmt.Errorf("--seed is required")
	}
	hygieneOverride, err := model.ParseHygiene(string(cfg.Hygiene))
	if err != nil {
		return nil, err
	}

	epochTime, err := resolveEpoch(cfg.Epoch)
	if err != nil {
		return nil, err
	}
	epochStr := epochTime.UTC().Format(time.RFC3339)

	basePort := cfg.BasePort
	if basePort <= 0 {
		basePort = 18000
	}
	liveCap := cfg.LiveCap
	if liveCap <= 0 {
		liveCap = DefaultLiveCap(size)
	}
	if liveCap < 4 {
		liveCap = 4 // Minimum to hold Go TLS + OpenSSH + 2 stock nginx/OpenSSL endpoints
	}
	if liveCap > 60 {
		liveCap = 60 // Keep within RAM budget
	}

	defHygiene := DefaultHygiene(size, ind)
	if hygieneOverride != "" {
		defHygiene = hygieneOverride
	}

	prof := profileForIndustry(ind)

	// Deterministic PRNG seeded from all structural parameters.
	// When part of an --epochs sequence (SequenceID != ""), seed from the base epoch without
	// port offset so sibling epochs start from the exact same enterprise and differ only by drift.
	seedKey := fmt.Sprintf("g1-estate-factory|v2|%s|%s|%s|%s|%d|%s|%d",
		size, ind, seed, hygieneOverride, liveCap, epochStr, basePort)
	if cfg.SequenceID != "" {
		seedKey = fmt.Sprintf("g1-estate-factory|v2-seq|%s|%s|%s|%s|%d|%s",
			size, ind, seed, hygieneOverride, liveCap, epochStr)
	}
	h := sha256.Sum256([]byte(seedKey))
	rng := rand.New(rand.NewPCG(binary.BigEndian.Uint64(h[0:8]), binary.BigEndian.Uint64(h[8:16])))

	estateName := strings.TrimSpace(cfg.EstateName)
	if estateName == "" {
		estateName = sanitizeSlug(fmt.Sprintf("%s-%s-%s", ind, size, seed))
	}
	companyName := fmt.Sprintf("%s (%s)", prof.CompanyPrefix, strings.ToUpper(sanitizeSlug(seed)))

	plan := &model.EstatePlan{
		SchemaVersion:   model.TruthSchemaVersion,
		EstateName:      estateName,
		CompanyName:     companyName,
		Domain:          prof.DomainSuffix,
		Size:            size,
		Industry:        ind,
		Seed:            seed,
		DefaultHygiene:  defHygiene,
		Epoch:           epochStr,
		EpochOffsetDays: cfg.EpochOffsetDays,
		SequenceID:      cfg.SequenceID,
		BasePort:        basePort,
		LiveCap:         liveCap,
	}

	// 1. Build Business Units & CA Hierarchy
	rootCA := model.CAPlan{
		ID:         "ca-root-primary",
		CommonName: fmt.Sprintf("%s Synthetic Root CA", prof.CompanyPrefix),
		Org:        prof.CompanyPrefix,
		IsRoot:     true,
		KeyType:    "RSA",
		KeySize:    4096,
		NotBefore:  epochTime.AddDate(-4, 0, 0).Format(time.RFC3339),
		NotAfter:   epochTime.AddDate(10, 0, 0).Format(time.RFC3339),
	}
	plan.CAs = append(plan.CAs, rootCA)

	unitSpecs := prof.Units
	if size == model.SizeSmall && len(unitSpecs) > 2 {
		if ind == model.IndustryFederal {
			// Keep FIPS Core + PQC Pilot even in small federal estates
			unitSpecs = unitSpecs[:2]
		} else {
			unitSpecs = unitSpecs[:2]
		}
	}

	for _, u := range unitSpecs {
		uh := u.Hygiene
		if size == model.SizeSmall || ind == model.IndustryGeneric {
			uh = model.HygieneTypical
		}
		if hygieneOverride != "" {
			uh = hygieneOverride
		}
		caID := "ca-int-" + u.ID
		plan.CAs = append(plan.CAs, model.CAPlan{
			ID:         caID,
			CommonName: fmt.Sprintf("%s %s Intermediate CA", prof.CompanyPrefix, u.Name),
			Org:        prof.CompanyPrefix,
			Unit:       u.ID,
			ParentID:   rootCA.ID,
			IsRoot:     false,
			KeyType:    "ECDSA",
			KeySize:    256,
			NotBefore:  epochTime.AddDate(-2, 0, 0).Format(time.RFC3339),
			NotAfter:   epochTime.AddDate(5, 0, 0).Format(time.RFC3339),
		})
		plan.Units = append(plan.Units, model.UnitPlan{
			ID:        u.ID,
			Name:      u.Name,
			Geography: u.Geography,
			Hygiene:   uh,
			CAID:      caID,
		})
	}

	// Acquired-company cluster for mid and fortune500
	if size == model.SizeMid || size == model.SizeFortune500 {
		acqHygiene := model.HygieneNeglected
		if hygieneOverride != "" {
			acqHygiene = hygieneOverride
		}
		acqRoot := model.CAPlan{
			ID:         "ca-root-acquired",
			CommonName: "Legacy Acquired Subsidiary Synthetic Root CA",
			Org:        "Vanguard Legacy Corp (Acquired)",
			Unit:       "acquired-vanguard",
			IsRoot:     true,
			IsAcquired: true,
			KeyType:    "RSA",
			KeySize:    2048,
			NotBefore:  epochTime.AddDate(-6, 0, 0).Format(time.RFC3339),
			NotAfter:   epochTime.AddDate(3, 0, 0).Format(time.RFC3339),
		}
		acqInt := model.CAPlan{
			ID:         "ca-int-acquired",
			CommonName: "Vanguard Legacy Issuing CA",
			Org:        "Vanguard Legacy Corp (Acquired)",
			Unit:       "acquired-vanguard",
			ParentID:   acqRoot.ID,
			IsRoot:     false,
			IsAcquired: true,
			KeyType:    "RSA",
			KeySize:    2048,
			NotBefore:  epochTime.AddDate(-4, 0, 0).Format(time.RFC3339),
			NotAfter:   epochTime.AddDate(2, 0, 0).Format(time.RFC3339),
		}
		plan.CAs = append(plan.CAs, acqRoot, acqInt)
		plan.Units = append(plan.Units, model.UnitPlan{
			ID:         "acquired-vanguard",
			Name:       "Acquired Subsidiary (Vanguard Legacy)",
			Geography:  "us-legacy",
			Hygiene:    acqHygiene,
			IsAcquired: true,
			CAID:       acqInt.ID,
		})
	}

	// 2. Plan Live Tier Nodes
	// Determine target counts for fixture hosts and dormant items by size
	fixtureHostCount, dormantCount := tierTargetCounts(size)

	// Always include:
	// - 2-3 stock OpenSSL/nginx endpoints (index 0..2 or 0..1)
	// - At least 1 Go TLS hybrid endpoint & 1 classical endpoint
	// - At least 1 OpenSSH endpoint
	// - At least 1 window-overnight and 1 window-dr scheduled endpoint
	// - At least 1 divergent endpoint with linked_to
	// - For manufacturing: 1-3 OT closed-port endpoints
	// - For federal: hybrid PQC ONLY in pqc-pilot enclave
	nginxCount := 2
	if liveCap >= 10 {
		nginxCount = 3
	}
	otClosedCount := 0
	if prof.HasOTClosed {
		otClosedCount = 1
		if size == model.SizeMid {
			otClosedCount = 2
		} else if size == model.SizeFortune500 {
			otClosedCount = 3
		}
	}

	portCursor := basePort
	// Track expiry coverage so every estate has all 4 expiry classes across certs
	expiryBuckets := []model.ExpiryClass{
		model.ExpiryExpired,
		model.ExpiryExpiring30d,
		model.ExpiryExpiring90d,
		model.ExpiryHealthy,
	}
	expiryBucketIdx := 0

	pickExpiry := func(rates hygieneRates, forceNext bool) (time.Time, time.Time, model.ExpiryClass) {
		var cls model.ExpiryClass
		if forceNext && expiryBucketIdx < len(expiryBuckets) {
			cls = expiryBuckets[expiryBucketIdx]
			expiryBucketIdx++
		} else {
			x := rng.Float64()
			switch {
			case x < rates.ExpiredRate:
				cls = model.ExpiryExpired
			case x < rates.ExpiredRate+rates.Expiring30Rate:
				cls = model.ExpiryExpiring30d
			case x < rates.ExpiredRate+rates.Expiring30Rate+rates.Expiring90Rate:
				cls = model.ExpiryExpiring90d
			default:
				cls = model.ExpiryHealthy
			}
		}
		switch cls {
		case model.ExpiryExpired:
			daysAgo := 10 + rng.IntN(180)
			nb := epochTime.AddDate(-1, 0, -daysAgo)
			na := epochTime.AddDate(0, 0, -daysAgo)
			return nb, na, cls
		case model.ExpiryExpiring30d:
			daysLeft := 5 + rng.IntN(20) // comfortably inside 30d
			nb := epochTime.AddDate(-1, 0, 0)
			na := epochTime.AddDate(0, 0, daysLeft)
			return nb, na, cls
		case model.ExpiryExpiring90d:
			daysLeft := 40 + rng.IntN(40) // comfortably between 31d and 90d
			nb := epochTime.AddDate(-1, 0, 0)
			na := epochTime.AddDate(0, 0, daysLeft)
			return nb, na, cls
		default:
			daysLeft := 180 + rng.IntN(365)
			if ind == model.IndustryFinancial {
				daysLeft = 365 + rng.IntN(730) // long-lived certs in financial
			}
			nb := epochTime.AddDate(0, -2, 0)
			na := epochTime.AddDate(0, 0, daysLeft)
			return nb, na, model.ExpiryHealthy
		}
	}

	pickEnv := func(i int, u model.UnitPlan) string {
		if u.IsAcquired {
			if i%2 == 0 {
				return "prod"
			}
			return "dev"
		}
		switch i % 6 {
		case 0, 1, 2:
			return "prod"
		case 3:
			return "dr"
		case 4:
			return "dev"
		default:
			return "test"
		}
	}

	// Build live nodes
	divergentPlanted := 0
	for i := 0; i < liveCap; i++ {
		u := plan.Units[i%len(plan.Units)]
		env := pickEnv(i, u)
		role := prof.LiveRoles[i%len(prof.LiveRoles)]
		rates := ratesForHygiene(u.Hygiene, env)
		rates.HybridRate = clamp01(rates.HybridRate + prof.HybridBonus)

		var kind model.LiveKind
		protocol := "tls"
		switch {
		case i >= liveCap-otClosedCount:
			kind = model.LiveKindOTClosed
			role = "ot-plc-gateway"
			protocol = "tls"
		case i < nginxCount:
			kind = model.LiveKindNginxOpenSSL
		case i == nginxCount:
			kind = model.LiveKindOpenSSH
			protocol = "ssh"
		case i == nginxCount+1:
			kind = model.LiveKindGoTLS
		default:
			if rng.Float64() < prof.SSHShare {
				kind = model.LiveKindOpenSSH
				protocol = "ssh"
			} else {
				kind = model.LiveKindGoTLS
			}
		}

		// Schedule profile assignment
		sched := model.ProfileAlways
		if kind != model.LiveKindOTClosed {
			switch {
			case i == liveCap-otClosedCount-2 && liveCap-otClosedCount >= 5:
				sched = model.ProfileWindowOvernight
			case i == liveCap-otClosedCount-1 && liveCap-otClosedCount >= 5:
				sched = model.ProfileWindowDR
			case i > nginxCount+2 && i%9 == 7:
				sched = model.ProfileWindowOvernight
			case i > nginxCount+2 && i%11 == 9:
				sched = model.ProfileWindowDR
			}
		}

		// Federal industry rule: ONLY pqc-pilot enclave runs hybrid PQC
		hybrid := rng.Float64() < rates.HybridRate
		if prof.HasFedPilot {
			hybrid = (u.ID == "pqc-pilot")
		}
		// Stock OpenSSL/nginx endpoints run classical / legacy TLS floors for diversity
		if kind == model.LiveKindNginxOpenSSL {
			hybrid = false
		}
		// Ensure at least one Go TLS endpoint is hybrid (unless federal outside pilot)
		if i == nginxCount+1 && (!prof.HasFedPilot || u.ID == "pqc-pilot") {
			hybrid = true
		}

		var faults []string
		minTLS := ""
		kex := ""
		keyType := "ECDSA"
		keySize := 256
		sigAlg := "ECDSA-SHA256"

		if protocol == "tls" {
			if kind == model.LiveKindOTClosed {
				minTLS = "TLSv1.2"
				kex = "X25519"
				hybrid = false
				faults = append(faults, "unreachable-ot-edge")
			} else if kind == model.LiveKindNginxOpenSSL {
				// Legacy TLS floors (TLS 1.0/1.1 or 1.2 classical)
				if i == 0 || prof.LongTailTLS {
					minTLS = "TLSv1.0"
					faults = append(faults, "legacy-tls-1.0")
				} else if i == 1 {
					minTLS = "TLSv1.1"
					faults = append(faults, "legacy-tls-1.1")
				} else {
					minTLS = "TLSv1.2"
				}
				kex = "X25519"
			} else {
				if hybrid {
					minTLS = "TLSv1.3"
					kex = "X25519MLKEM768"
				} else {
					minTLS = "TLSv1.2"
					kex = "X25519"
				}
			}

			// Key & signature selection for TLS certs
			if kind != model.LiveKindOTClosed {
				if rng.Float64() < rates.Sub2048RSARate {
					keyType = "RSA"
					keySize = 1024
					sigAlg = "SHA256-RSA"
					faults = append(faults, "sub-2048-rsa")
				} else if rng.Float64() < 0.55 {
					keyType = "RSA"
					keySize = 2048
					if rng.Float64() < rates.SHA1Rate {
						sigAlg = "SHA1-RSA"
						faults = append(faults, "sha1-signature")
					} else {
						sigAlg = "SHA256-RSA"
					}
				} else {
					keyType = "ECDSA"
					keySize = 256
					sigAlg = "ECDSA-SHA256"
				}
			}
		} else {
			// SSH
			keyType = "Ed25519"
			keySize = 256
			if hybrid {
				kex = "mlkem768x25519-sha256"
			} else {
				kex = "curve25519-sha256"
			}
			if rng.Float64() < rates.Sub2048RSARate {
				keyType = "RSA"
				keySize = 1024
				faults = append(faults, "weak-ssh-host-key")
			}
		}

		// Cert dates for TLS live endpoints
		var nbStr, naStr string
		if protocol == "tls" && kind != model.LiveKindOTClosed {
			nb, na, expCls := pickExpiry(rates, true)
			nbStr = nb.Format(time.RFC3339)
			naStr = na.Format(time.RFC3339)
			if expCls == model.ExpiryExpired {
				faults = append(faults, "expired-cert")
			}
		}

		// Plant intentional divergence on live TLS/SSH nodes (at least 1 per estate on an 'always' node)
		divergent := false
		if kind != model.LiveKindOTClosed && sched == model.ProfileAlways {
			if divergentPlanted == 0 && (kind == model.LiveKindGoTLS || kind == model.LiveKindOpenSSH) {
				divergent = true
			} else if rng.Float64() < rates.DivergenceRate && divergentPlanted < maxInt(2, liveCap/5) {
				divergent = true
			}
		}

		nodeID := fmt.Sprintf("live-%03d-%s", i+1, sanitizeSlug(role))
		if u.IsAcquired {
			nodeID = fmt.Sprintf("acq-live-%03d-%s", i+1, sanitizeSlug(role))
		}
		svcName := sanitizeComposeName(nodeID)
		ctrName := sanitizeComposeName(fmt.Sprintf("%s-%s", estateName, nodeID))

		obsClass := "classical-only"
		if kind == model.LiveKindOTClosed {
			obsClass = "unknown"
		} else if hybrid {
			obsClass = "hybrid"
		}

		cfgClass := obsClass
		linkedTo := ""
		if divergent {
			divergentPlanted++
			if obsClass == "hybrid" {
				cfgClass = "classical-only"
			} else {
				cfgClass = "hybrid"
			}
			linkedTo = fmt.Sprintf("cfg-%s", nodeID)
			faults = append(faults, "config-divergence")
		}

		node := model.LiveNodePlan{
			ID:              nodeID,
			ServiceName:     svcName,
			ContainerName:   ctrName,
			Kind:            kind,
			Protocol:        protocol,
			Port:            portCursor,
			SNI:             fmt.Sprintf("%s.%s", nodeID, prof.DomainSuffix),
			Role:            role,
			Unit:            u.ID,
			Env:             env,
			IsAcquired:      u.IsAcquired,
			Hygiene:         u.Hygiene,
			Schedule:        sched,
			CAID:            u.CAID,
			HybridEnabled:   hybrid,
			MinTLSVersion:   minTLS,
			KEXGroup:        kex,
			KeyType:         keyType,
			KeySize:         keySize,
			SigAlg:          sigAlg,
			NotBefore:       nbStr,
			NotAfter:        naStr,
			Divergent:       divergent,
			LinkedTo:        linkedTo,
			ConfiguredClass: cfgClass,
			ObservedClass:   obsClass,
			Faults:          faults,
		}
		plan.LiveNodes = append(plan.LiveNodes, node)
		portCursor++

		// If divergent, create a linked fixture host config declaring cfgClass so Muster scans both
		// the declared config and the live endpoint (with linked_to connecting them).
		if divergent {
			cfgHostID := linkedTo
			cfgHybrid := (cfgClass == "hybrid")
			var cfgFile model.FixtureFilePlan
			if protocol == "ssh" {
				cfgKex := "curve25519-sha256"
				if cfgHybrid {
					cfgKex = "mlkem768x25519-sha256,curve25519-sha256"
				}
				cfgFile = model.FixtureFilePlan{
					AssetID:        fmt.Sprintf("asset-%s-sshd-cfg", cfgHostID),
					RelPath:        fmt.Sprintf("hosts/%s/etc/ssh/sshd_config", cfgHostID),
					Category:       "sshd-config",
					HybridEnabled:  cfgHybrid,
					KEXGroup:       cfgKex,
					LinkedLiveID:   nodeID,
					Faults:         []string{"config-divergence"},
					ExpectedClass:  cfgClass,
					ExpectedExpose: "harvestable-now",
				}
			} else {
				cfgKex := "X25519:P-256"
				if cfgHybrid {
					cfgKex = "X25519MLKEM768:X25519"
				}
				cfgFile = model.FixtureFilePlan{
					AssetID:        fmt.Sprintf("asset-%s-tls-cfg", cfgHostID),
					RelPath:        fmt.Sprintf("hosts/%s/etc/nginx/nginx.conf", cfgHostID),
					Category:       "tls-config",
					ServerStack:    "nginx",
					HybridEnabled:  cfgHybrid,
					MinTLSVersion:  "TLSv1.3",
					KEXGroup:       cfgKex,
					LinkedLiveID:   nodeID,
					Faults:         []string{"config-divergence"},
					ExpectedClass:  cfgClass,
					ExpectedExpose: "harvestable-now",
				}
			}
			plan.FixtureHosts = append(plan.FixtureHosts, model.FixtureHostPlan{
				ID:              cfgHostID,
				Hostname:        fmt.Sprintf("%s.%s", cfgHostID, prof.DomainSuffix),
				Role:            role + "-config-mirror",
				Unit:            u.ID,
				Env:             env,
				IsAcquired:      u.IsAcquired,
				Hygiene:         u.Hygiene,
				OpenSSLHasMLKEM: cfgHybrid,
				OpenSSHHasHyb:   cfgHybrid,
				Files:           []model.FixtureFilePlan{cfgFile},
			})
		}
	}

	// 3. Plan Fixture Hosts (hosts/<id>/etc/{ssl,pki,ssh,nginx,...})
	for i := 0; i < fixtureHostCount; i++ {
		u := plan.Units[i%len(plan.Units)]
		env := pickEnv(i, u)
		role := prof.FixtureRoles[i%len(prof.FixtureRoles)]
		rates := ratesForHygiene(u.Hygiene, env)
		rates.HybridRate = clamp01(rates.HybridRate + prof.HybridBonus)

		hostID := fmt.Sprintf("host-%04d-%s", i+1, sanitizeSlug(role))
		if u.IsAcquired {
			hostID = fmt.Sprintf("acq-%04d-%s", i+1, sanitizeSlug(role))
		}
		if prof.HasStoreFault && (u.ID == "store-edge-east" || u.ID == "store-edge-west") {
			role = "store-pos-edge"
			hostID = fmt.Sprintf("store-%04d-pos", i+1)
		}

		isReplicatedStoreFault := prof.HasStoreFault && role == "store-pos-edge" && (i%2 == 0)

		tlsHybrid := rng.Float64() < rates.HybridRate
		sshHybrid := rng.Float64() < rates.HybridRate
		if prof.HasFedPilot {
			tlsHybrid = (u.ID == "pqc-pilot")
			sshHybrid = (u.ID == "pqc-pilot")
		}
		if isReplicatedStoreFault {
			tlsHybrid = false
			sshHybrid = false
		}

		fh := model.FixtureHostPlan{
			ID:              hostID,
			Hostname:        fmt.Sprintf("%s.%s", hostID, prof.DomainSuffix),
			Role:            role,
			Unit:            u.ID,
			Env:             env,
			IsAcquired:      u.IsAcquired,
			Hygiene:         u.Hygiene,
			OpenSSLHasMLKEM: tlsHybrid,
			OpenSSHHasHyb:   sshHybrid,
		}

		// (a) TLS server config (nginx / apache / haproxy)
		var tlsFaults []string
		minTLS := "TLSv1.3"
		tlsKex := "X25519MLKEM768:X25519"
		tlsClass := "hybrid"
		if !tlsHybrid {
			tlsClass = "classical-only"
			tlsKex = "X25519:P-256"
			if isReplicatedStoreFault {
				minTLS = "TLSv1.1"
				tlsFaults = append(tlsFaults, "replicated-store-fault", "legacy-tls-1.1")
			} else if rng.Float64() < rates.LegacyTLSRate || (prof.LongTailTLS && u.Hygiene == model.HygieneNeglected) {
				minTLS = "TLSv1.0"
				tlsFaults = append(tlsFaults, "legacy-tls-1.0")
			} else {
				minTLS = "TLSv1.2"
			}
		}
		stack := "nginx"
		cfgRel := fmt.Sprintf("hosts/%s/etc/nginx/nginx.conf", hostID)
		if i%5 == 3 {
			stack = "apache"
			cfgRel = fmt.Sprintf("hosts/%s/etc/apache2/apache2.conf", hostID)
		} else if i%5 == 4 {
			stack = "haproxy"
			cfgRel = fmt.Sprintf("hosts/%s/etc/haproxy/haproxy.cfg", hostID)
		}
		fh.Files = append(fh.Files, model.FixtureFilePlan{
			AssetID:        fmt.Sprintf("asset-%s-tls-cfg", hostID),
			RelPath:        cfgRel,
			Category:       "tls-config",
			ServerStack:    stack,
			HybridEnabled:  tlsHybrid,
			MinTLSVersion:  minTLS,
			KEXGroup:       tlsKex,
			Faults:         tlsFaults,
			ExpectedClass:  tlsClass,
			ExpectedExpose: "harvestable-now",
		})

		// (b) sshd_config on ~60% of hosts (higher for federal)
		if prof.HasFedPilot || i%5 != 2 {
			sshClass := "classical-only"
			sshKex := "curve25519-sha256,ecdh-sha2-nistp256"
			if sshHybrid {
				sshClass = "hybrid"
				sshKex = "mlkem768x25519-sha256,curve25519-sha256"
			}
			fh.Files = append(fh.Files, model.FixtureFilePlan{
				AssetID:        fmt.Sprintf("asset-%s-sshd-cfg", hostID),
				RelPath:        fmt.Sprintf("hosts/%s/etc/ssh/sshd_config", hostID),
				Category:       "sshd-config",
				HybridEnabled:  sshHybrid,
				KEXGroup:       sshKex,
				ExpectedClass:  sshClass,
				ExpectedExpose: "harvestable-now",
			})
		}

		// (c) Host leaf certificate in etc/ssl/private/service.crt (avoid /etc/ssl/certs/ which Muster marks public-ca)
		nb, na, expCls := pickExpiry(rates, true)
		var certFaults []string
		if expCls == model.ExpiryExpired {
			certFaults = append(certFaults, "expired-cert")
		}
		keyType := "ECDSA"
		keySize := 256
		sigAlg := "ECDSA-SHA256"
		if isReplicatedStoreFault {
			keyType = "RSA"
			keySize = 1024
			sigAlg = "SHA256-RSA"
			certFaults = append(certFaults, "replicated-store-fault", "sub-2048-rsa")
		} else if rng.Float64() < rates.Sub2048RSARate {
			keyType = "RSA"
			keySize = 1024
			sigAlg = "SHA256-RSA"
			certFaults = append(certFaults, "sub-2048-rsa")
		} else if rng.Float64() < 0.50 {
			keyType = "RSA"
			keySize = 2048
			if rng.Float64() < rates.SHA1Rate {
				sigAlg = "SHA1-RSA"
				certFaults = append(certFaults, "sha1-signature")
			} else {
				sigAlg = "SHA256-RSA"
			}
		}
		fh.Files = append(fh.Files, model.FixtureFilePlan{
			AssetID:        fmt.Sprintf("asset-%s-cert", hostID),
			RelPath:        fmt.Sprintf("hosts/%s/etc/pki/%s.crt", hostID, hostID),
			Category:       "certificate",
			CAID:           u.CAID,
			CommonName:     fh.Hostname,
			KeyType:        keyType,
			KeySize:        keySize,
			SigAlg:         sigAlg,
			NotBefore:      nb.Format(time.RFC3339),
			NotAfter:       na.Format(time.RFC3339),
			Faults:         certFaults,
			ExpectedClass:  "classical-only",
			ExpectedExpose: "forge-later",
		})

		// (d) Signing key on ~50% of hosts (some paired with .mldsa65 -> hybrid!)
		if i%2 == 0 {
			paired := rng.Float64() < rates.MLDSAPairedRate
			if prof.HasFedPilot {
				paired = (u.ID == "pqc-pilot")
			}
			keyClass := "classical-only"
			if paired {
				keyClass = "hybrid"
			}
			fh.Files = append(fh.Files, model.FixtureFilePlan{
				AssetID:        fmt.Sprintf("asset-%s-signkey", hostID),
				RelPath:        fmt.Sprintf("hosts/%s/etc/ssh/id_ed25519", hostID),
				Category:       "signing-key",
				KeyType:        "Ed25519",
				KeySize:        256,
				MLDSAPaired:    paired,
				ExpectedClass:  keyClass,
				ExpectedExpose: "forge-later",
			})
		}

		plan.FixtureHosts = append(plan.FixtureHosts, fh)
	}

	// 4. Plan Dormant Artifacts (artifacts/)
	dormantKinds := []model.DormantKind{
		model.DormantPKCS12,
		model.DormantPKCS12Encrypted,
		model.DormantKubeconfig,
		model.DormantCertStore,
		model.DormantOrphanKey,
		model.DormantExpiredCert,
	}
	if prof.HasHSM {
		dormantKinds = append(dormantKinds, model.DormantHSMRef)
	}
	if prof.KubeWeight > 0 {
		for k := 0; k < prof.KubeWeight; k++ {
			dormantKinds = append(dormantKinds, model.DormantKubeconfig)
		}
	}

	for i := 0; i < dormantCount; i++ {
		u := plan.Units[i%len(plan.Units)]
		env := pickEnv(i, u)
		rates := ratesForHygiene(u.Hygiene, env)
		dk := dormantKinds[i%len(dormantKinds)]

		nb, na, expCls := pickExpiry(rates, true)
		var faults []string
		if dk == model.DormantExpiredCert {
			nb = epochTime.AddDate(-2, 0, -45)
			na = epochTime.AddDate(0, 0, -45)
			expCls = model.ExpiryExpired
		}
		if expCls == model.ExpiryExpired {
			faults = append(faults, "expired-cert")
		}

		artID := fmt.Sprintf("dormant-%04d-%s", i+1, dk)
		art := model.DormantArtifactPlan{
			AssetID:        "asset-" + artID,
			Kind:           dk,
			Role:           string(dk),
			Unit:           u.ID,
			Env:            env,
			IsAcquired:     u.IsAcquired,
			Hygiene:        u.Hygiene,
			CAID:           u.CAID,
			CommonName:     fmt.Sprintf("%s.%s", artID, prof.DomainSuffix),
			KeyType:        "RSA",
			KeySize:        2048,
			SigAlg:         "SHA256-RSA",
			NotBefore:      nb.Format(time.RFC3339),
			NotAfter:       na.Format(time.RFC3339),
			Category:       "certificate",
			ExpectedClass:  "classical-only",
			ExpectedExpose: "forge-later",
			Faults:         faults,
		}

		switch dk {
		case model.DormantPKCS12:
			art.RelPath = fmt.Sprintf("artifacts/bundles/%s.p12", artID)
		case model.DormantPKCS12Encrypted:
			art.RelPath = fmt.Sprintf("artifacts/bundles/%s-locked.pfx", artID)
			art.ExpectedClass = "unknown"
			art.KeyType = ""
			art.KeySize = 0
			art.SigAlg = ""
			art.NotBefore = ""
			art.NotAfter = ""
			art.Faults = append(art.Faults, "encrypted-pkcs12")
		case model.DormantKubeconfig:
			art.RelPath = fmt.Sprintf("artifacts/kubeconfigs/%s.kubeconfig", artID)
			art.TargetFragment = fmt.Sprintf("#client-cert:%s-user", artID)
		case model.DormantCertStore:
			art.RelPath = fmt.Sprintf("artifacts/cert-store/%s.pem", artID)
		case model.DormantOrphanKey:
			art.RelPath = fmt.Sprintf("artifacts/orphans/%s.key", artID)
			art.Category = "signing-key"
			art.KeyType = "Ed25519"
			art.KeySize = 256
			art.SigAlg = ""
			art.NotBefore = ""
			art.NotAfter = ""
			art.Faults = []string{"orphan-key"}
		case model.DormantExpiredCert:
			art.RelPath = fmt.Sprintf("artifacts/expired/%s.crt", artID)
		case model.DormantHSMRef:
			art.RelPath = fmt.Sprintf("artifacts/hsm-store/%s-hsm.crt", artID)
			art.Role = "hsm-store-entry"
			art.Faults = append(art.Faults, "hsm-non-exportable-ref")
		}
		plan.DormantArtifacts = append(plan.DormantArtifacts, art)
	}

	// 4b. Apply v3 Fault Campaigns, Epoch Drift (when --epochs offset > 0), Software SBOMs, and Declared CMDB
	applyFaultCampaigns(plan, epochTime)
	applyEpochDrift(plan, epochTime, cfg.EpochOffsetDays)
	planSoftwareSBOMs(plan, rng)
	planDeclaredCMDB(plan, rng)

	// 5. Compile TruthDocument deterministically from EstatePlan
	plan.Truth = buildTruthDocument(plan)
	return plan, nil
}

func buildTruthDocument(plan *model.EstatePlan) model.TruthDocument {
	doc := model.TruthDocument{
		SchemaVersion:     model.TruthSchemaVersion,
		SyntheticLabel:    "SYNTHETIC — Generated by G1 Estate Factory for local testing only. Not real enterprise credentials.",
		EstateName:        plan.EstateName,
		CompanyName:       plan.CompanyName,
		Domain:            plan.Domain,
		Size:              plan.Size,
		Industry:          plan.Industry,
		Seed:              plan.Seed,
		DefaultHygiene:    plan.DefaultHygiene,
		Epoch:             plan.Epoch,
		EpochOffsetDays:   plan.EpochOffsetDays,
		SequenceID:        plan.SequenceID,
		BasePort:          plan.BasePort,
		LiveCap:           plan.LiveCap,
		Units:             plan.Units,
		CAs:               plan.CAs,
		Campaigns:         plan.Campaigns,
		DriftEvents:       plan.DriftEvents,
		Software:          plan.Software,
		DeclarationErrors: plan.DeclarationErrs,
	}

	// Live nodes -> truth entries matching Muster's probeTLS / probeSSH output
	for _, n := range plan.LiveNodes {
		addr := fmt.Sprintf("127.0.0.1:%d", n.Port)
		reach := reachableWindows(n.Kind, n.Schedule)

		if n.Protocol == "tls" {
			doc.Assets = append(doc.Assets, model.TruthAsset{
				ID:               n.ID + "-kex",
				Tier:             model.TierLive,
				ScopeID:          "live-endpoints",
				Target:           addr,
				Category:         "tls-endpoint",
				Role:             n.Role,
				Unit:             n.Unit,
				Env:              n.Env,
				IsAcquired:       n.IsAcquired,
				Hygiene:          n.Hygiene,
				Schedule:         n.Schedule,
				ReachableIn:      reach,
				LiveKind:         n.Kind,
				Port:             n.Port,
				Protocol:         "tls",
				MinTLSVersion:    n.MinTLSVersion,
				KEXGroup:         n.KEXGroup,
				ExpectedClass:    n.ObservedClass,
				ExpectedExposure: "harvestable-now",
				Divergent:        n.Divergent,
				LinkedTo:         n.LinkedTo,
				ConfiguredClass:  n.ConfiguredClass,
				ObservedClass:    n.ObservedClass,
				CampaignID:       n.CampaignID,
				Faults:           n.Faults,
			})
			if n.Kind != model.LiveKindOTClosed {
				doc.Assets = append(doc.Assets, model.TruthAsset{
					ID:               n.ID + "-cert",
					Tier:             model.TierLive,
					ScopeID:          "live-endpoints",
					Target:           addr,
					Category:         "certificate",
					Role:             n.Role,
					Unit:             n.Unit,
					Env:              n.Env,
					IsAcquired:       n.IsAcquired,
					Hygiene:          n.Hygiene,
					Schedule:         n.Schedule,
					ReachableIn:      reach,
					LiveKind:         n.Kind,
					Port:             n.Port,
					Protocol:         "tls",
					KeyType:          n.KeyType,
					KeySize:          n.KeySize,
					SigAlg:           n.SigAlg,
					NotBefore:        n.NotBefore,
					NotAfter:         n.NotAfter,
					ExpectedClass:    "classical-only",
					ExpectedExposure: "forge-later",
					CampaignID:       n.CampaignID,
					Faults:           n.Faults,
				})
			}
		} else {
			doc.Assets = append(doc.Assets, model.TruthAsset{
				ID:               n.ID + "-ssh",
				Tier:             model.TierLive,
				ScopeID:          "live-endpoints",
				Target:           addr,
				Category:         "ssh-endpoint",
				Role:             n.Role,
				Unit:             n.Unit,
				Env:              n.Env,
				IsAcquired:       n.IsAcquired,
				Hygiene:          n.Hygiene,
				Schedule:         n.Schedule,
				ReachableIn:      reach,
				LiveKind:         n.Kind,
				Port:             n.Port,
				Protocol:         "ssh",
				KEXGroup:         n.KEXGroup,
				KeyType:          n.KeyType,
				KeySize:          n.KeySize,
				ExpectedClass:    n.ObservedClass,
				ExpectedExposure: "harvestable-now",
				Divergent:        n.Divergent,
				LinkedTo:         n.LinkedTo,
				ConfiguredClass:  n.ConfiguredClass,
				ObservedClass:    n.ObservedClass,
				CampaignID:       n.CampaignID,
				Faults:           n.Faults,
			})
		}
	}

	// Fixture hosts -> truth entries matching Muster's scanLocalHost
	for _, fh := range plan.FixtureHosts {
		for _, f := range fh.Files {
			doc.Assets = append(doc.Assets, model.TruthAsset{
				ID:               f.AssetID,
				Tier:             model.TierFixture,
				ScopeID:          fh.ID,
				Target:           f.RelPath,
				Category:         f.Category,
				Role:             fh.Role,
				Unit:             fh.Unit,
				Env:              fh.Env,
				IsAcquired:       fh.IsAcquired,
				Hygiene:          fh.Hygiene,
				MinTLSVersion:    f.MinTLSVersion,
				KEXGroup:         f.KEXGroup,
				KeyType:          f.KeyType,
				KeySize:          f.KeySize,
				SigAlg:           f.SigAlg,
				NotBefore:        f.NotBefore,
				NotAfter:         f.NotAfter,
				ExpectedClass:    f.ExpectedClass,
				ExpectedExposure: f.ExpectedExpose,
				Divergent:        f.LinkedLiveID != "",
				LinkedTo:         f.LinkedLiveID,
				CampaignID:       f.CampaignID,
				Faults:           f.Faults,
			})
		}
	}

	// Dormant artifacts -> truth entries matching Muster's full scan of artifacts/
	for _, d := range plan.DormantArtifacts {
		target := d.RelPath
		if d.TargetFragment != "" {
			target = d.RelPath + d.TargetFragment
		}
		doc.Assets = append(doc.Assets, model.TruthAsset{
			ID:               d.AssetID,
			Tier:             model.TierDormant,
			ScopeID:          "dormant-artifacts",
			Target:           target,
			Category:         d.Category,
			Role:             d.Role,
			Unit:             d.Unit,
			Env:              d.Env,
			IsAcquired:       d.IsAcquired,
			Hygiene:          d.Hygiene,
			KeyType:          d.KeyType,
			KeySize:          d.KeySize,
			SigAlg:           d.SigAlg,
			NotBefore:        d.NotBefore,
			NotAfter:         d.NotAfter,
			ExpectedClass:    d.ExpectedClass,
			ExpectedExposure: d.ExpectedExpose,
			CampaignID:       d.CampaignID,
			Faults:           d.Faults,
		})
	}

	// Sort assets deterministically by ID
	sort.Slice(doc.Assets, func(i, j int) bool {
		return doc.Assets[i].ID < doc.Assets[j].ID
	})

	// Build summary counts
	totalPkgs := 0
	vulnPkgs := 0
	for _, sw := range plan.Software {
		totalPkgs += len(sw.Packages)
		for _, p := range sw.Packages {
			if p.Vulnerable {
				vulnPkgs++
			}
		}
	}
	sum := model.TruthSummary{
		TotalAssets:        len(doc.Assets),
		ByTier:             map[string]int{"live": 0, "fixture": 0, "dormant": 0},
		ByClass:            map[string]int{"pqc": 0, "hybrid": 0, "classical-only": 0, "unknown": 0},
		ByCategory:         map[string]int{},
		ByCampaign:         map[string]int{},
		LiveNodes:          len(plan.LiveNodes),
		FixtureHosts:       len(plan.FixtureHosts),
		DormantItems:       len(plan.DormantArtifacts),
		CACount:            len(plan.CAs),
		CampaignCount:      len(plan.Campaigns),
		SoftwareHosts:      len(plan.Software),
		TotalPackages:      totalPkgs,
		VulnerablePackages: vulnPkgs,
		DeclarationErrors:  len(plan.DeclarationErrs),
		ScheduledCounts:    map[string]int{"always": 0, "window-overnight": 0, "window-dr": 0},
	}
	for _, a := range doc.Assets {
		sum.ByTier[string(a.Tier)]++
		sum.ByClass[a.ExpectedClass]++
		sum.ByCategory[a.Category]++
		if a.CampaignID != "" {
			sum.ByCampaign[a.CampaignID]++
		}
		if a.Divergent && a.Tier == model.TierLive {
			sum.DivergentCount++
		}
	}
	for _, n := range plan.LiveNodes {
		if n.Kind != model.LiveKindOTClosed {
			sum.ScheduledCounts[string(n.Schedule)]++
		}
	}
	doc.Summary = sum
	return doc
}

func reachableWindows(kind model.LiveKind, sched model.ScheduleProfile) []model.ScheduleWindow {
	if kind == model.LiveKindOTClosed {
		return []model.ScheduleWindow{}
	}
	switch sched {
	case model.ProfileWindowOvernight:
		return []model.ScheduleWindow{model.WindowOvernight}
	case model.ProfileWindowDR:
		return []model.ScheduleWindow{model.WindowDR}
	default:
		return []model.ScheduleWindow{model.WindowDaytime, model.WindowOvernight, model.WindowDR}
	}
}

func tierTargetCounts(size model.Size) (fixtureHosts int, dormantItems int) {
	switch size {
	case model.SizeSmall:
		return 1, 3
	case model.SizeMid:
		return 24, 18
	case model.SizeFortune500:
		return 440, 120
	default:
		return 1, 3
	}
}

func resolveEpoch(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		now := time.Now().UTC()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid --epoch %q (expected YYYY-MM-DD)", raw)
}

func sanitizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	if out == "" {
		return "estate"
	}
	return out
}

func sanitizeComposeName(s string) string {
	out := sanitizeSlug(s)
	if len(out) > 60 {
		out = strings.TrimRight(out[:60], "-")
	}
	return out
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
