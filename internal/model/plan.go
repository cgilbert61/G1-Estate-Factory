package model

import (
	"fmt"
	"strings"
	"time"
)

// TruthSchemaVersion is the versioned contract for truth.json (documented in truth.schema.json & docs/TRUTH_SPEC.md).
const TruthSchemaVersion = "2.0"

// Size controls the scale of a generated synthetic enterprise estate.
type Size string

const (
	SizeSmall      Size = "small"
	SizeMid        Size = "mid"
	SizeFortune500 Size = "fortune500"
)

// Industry controls role mix, naming conventions, and characteristic faults.
type Industry string

const (
	IndustryFinancial     Industry = "financial"
	IndustryHealthcare    Industry = "healthcare"
	IndustryFederal       Industry = "federal"
	IndustryRetail        Industry = "retail"
	IndustryManufacturing Industry = "manufacturing"
	IndustryTech          Industry = "tech"
	IndustryGeneric       Industry = "generic"
)

// Hygiene controls fault rates and cryptographic modernization baselines.
type Hygiene string

const (
	HygieneWellRun   Hygiene = "well-run"
	HygieneTypical   Hygiene = "typical"
	HygieneNeglected Hygiene = "neglected"
)

// Tier identifies how an asset is realized on disk / in Docker.
type Tier string

const (
	TierLive    Tier = "live"
	TierFixture Tier = "fixture"
	TierDormant Tier = "dormant"
)

// ScheduleProfile maps to Docker Compose profiles for live-tier endpoints.
type ScheduleProfile string

const (
	ProfileAlways          ScheduleProfile = "always"
	ProfileWindowOvernight ScheduleProfile = "window-overnight"
	ProfileWindowDR        ScheduleProfile = "window-dr"
)

// ScheduleWindow is the operator-facing --at window for up and grade.
type ScheduleWindow string

const (
	WindowDaytime   ScheduleWindow = "daytime"
	WindowOvernight ScheduleWindow = "overnight"
	WindowDR        ScheduleWindow = "dr"
)

// ExpiryClass is derived dynamically by the grader from cert notAfter vs scan timestamp.
type ExpiryClass string

const (
	ExpiryExpired     ExpiryClass = "expired"
	ExpiryExpiring30d ExpiryClass = "expiring-30d"
	ExpiryExpiring90d ExpiryClass = "expiring-90d"
	ExpiryHealthy     ExpiryClass = "healthy"
)

// LiveKind distinguishes live-tier runtime implementations.
type LiveKind string

const (
	LiveKindGoTLS        LiveKind = "go-tls"
	LiveKindOpenSSH      LiveKind = "openssh"
	LiveKindNginxOpenSSL LiveKind = "nginx-openssl"
	LiveKindOTClosed     LiveKind = "ot-closed"
)

// DormantKind distinguishes standalone dormant artifacts.
type DormantKind string

const (
	DormantPKCS12          DormantKind = "pkcs12"
	DormantPKCS12Encrypted DormantKind = "pkcs12-encrypted"
	DormantKubeconfig      DormantKind = "kubeconfig"
	DormantCertStore       DormantKind = "cert-store"
	DormantOrphanKey       DormantKind = "orphan-key"
	DormantExpiredCert     DormantKind = "expired-cert"
	DormantHSMRef          DormantKind = "hsm-ref"
)

// CampaignKind identifies a correlated fault campaign pattern.
type CampaignKind string

const (
	CampaignReplicatedMisconfig   CampaignKind = "replicated-misconfig"
	CampaignExpiredIntermediateCA CampaignKind = "expired-intermediate-ca"
	CampaignWeakKeygenBatch       CampaignKind = "weak-keygen-batch"
)

// DeclarationErrorKind classifies seeded CMDB declaration inaccuracies in declared.json.
type DeclarationErrorKind string

const (
	DeclErrWrongVersion  DeclarationErrorKind = "wrong-version"
	DeclErrPhantomHost   DeclarationErrorKind = "phantom-host"
	DeclErrFalseRenewal  DeclarationErrorKind = "false-renewal"
	DeclErrOmittedAsset  DeclarationErrorKind = "omitted-asset"
)

// BuildConfig captures all CLI / GUI parameters for building a synthetic estate.
type BuildConfig struct {
	Size            Size     `json:"size"`
	Industry        Industry `json:"industry"`
	Seed            string   `json:"seed"`
	Hygiene         Hygiene  `json:"hygiene,omitempty"`
	LiveCap         int      `json:"live_cap,omitempty"`
	Epoch           string   `json:"epoch,omitempty"` // YYYY-MM-DD; defaults to build date 00:00:00Z
	EpochOffsetDays int      `json:"epoch_offset_days,omitempty"`
	SequenceID      string   `json:"sequence_id,omitempty"`
	BasePort        int      `json:"base_port,omitempty"`
	OutDir          string   `json:"out_dir"`
	EstateName      string   `json:"estate_name,omitempty"`
}

// UnitPlan describes a business unit / geographic division in the synthetic enterprise.
type UnitPlan struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Geography  string  `json:"geography"`
	Hygiene    Hygiene `json:"hygiene"`
	IsAcquired bool    `json:"is_acquired,omitempty"`
	CAID       string  `json:"ca_id"`
}

// CAPlan describes a synthetic Root or Intermediate CA in the estate PKI hierarchy.
type CAPlan struct {
	ID         string `json:"id"`
	CommonName string `json:"common_name"`
	Org        string `json:"org"`
	Unit       string `json:"unit,omitempty"`
	ParentID   string `json:"parent_id,omitempty"`
	IsRoot     bool   `json:"is_root"`
	IsAcquired bool   `json:"is_acquired,omitempty"`
	KeyType    string `json:"key_type"`
	KeySize    int    `json:"key_size"`
	NotBefore  string `json:"not_before"` // RFC3339
	NotAfter   string `json:"not_after"`  // RFC3339
	CampaignID string `json:"campaign_id,omitempty"`
}

// CampaignPlan describes a correlated fault campaign planted across multiple assets.
type CampaignPlan struct {
	ID            string       `json:"id"`
	Kind          CampaignKind `json:"kind"`
	Title         string       `json:"title"`
	Description   string       `json:"description"`
	Unit          string       `json:"unit"`
	AffectedCount int          `json:"affected_count"`
}

// DriftEvent records a deterministic change applied between sibling epochs in --epochs sequences.
type DriftEvent struct {
	Kind            string `json:"kind"` // "cert-aging", "incident", "remediation"
	EpochOffsetDays int    `json:"epoch_offset_days"`
	AssetID         string `json:"asset_id,omitempty"`
	Description     string `json:"description"`
}

// PackageEntry represents a single synthetic PURL software package in software/<host-id>.sbom.json.
type PackageEntry struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	PURL       string `json:"purl"`
	Ecosystem  string `json:"ecosystem"`
	Vulnerable bool   `json:"vulnerable"`
	VulnID     string `json:"vuln_id,omitempty"`
	KEV        bool   `json:"kev,omitempty"`
	Severity   string `json:"severity,omitempty"`
}

// HostSoftwarePlan records the planted software manifest for one host or live container.
type HostSoftwarePlan struct {
	ScopeID       string         `json:"scope_id"`
	Tier          Tier           `json:"tier"`
	RelPath       string         `json:"rel_path"` // e.g. software/host-0001-hsm-broker.sbom.json
	ContainerName string         `json:"container_name,omitempty"`
	Packages      []PackageEntry `json:"packages"`
}

// DeclaredAsset is one CMDB claim entry in declared.json (claims only — never authoritative evidence).
type DeclaredAsset struct {
	ID                  string   `json:"id"`
	ScopeID             string   `json:"scope_id"`
	Tier                Tier     `json:"tier"`
	Role                string   `json:"role"`
	Unit                string   `json:"unit"`
	Env                 string   `json:"env"`
	ClaimedClass        string   `json:"claimed_class,omitempty"`
	ClaimedTLSVersion   string   `json:"claimed_tls_version,omitempty"`
	ClaimedCertNotAfter string   `json:"claimed_cert_not_after,omitempty"`
	ClaimedPackages     []string `json:"claimed_packages,omitempty"`
}

// DeclaredDocument is the top-level structure written to declared.json.
type DeclaredDocument struct {
	SchemaVersion string          `json:"schema_version"`
	ClaimNotice   string          `json:"claim_notice"`
	EstateName    string          `json:"estate_name"`
	Epoch         string          `json:"epoch"`
	Assets        []DeclaredAsset `json:"assets"`
}

// DeclarationError records a seeded discrepancy between declared.json and ground truth.
type DeclarationError struct {
	ID          string               `json:"id"`
	Kind        DeclarationErrorKind `json:"kind"`
	AssetID     string               `json:"asset_id"`
	ScopeID     string               `json:"scope_id"`
	Claimed     string               `json:"claimed"`
	Actual      string               `json:"actual"`
	Description string               `json:"description"`
}

// LiveNodePlan describes a single live-tier container or closed OT endpoint.
type LiveNodePlan struct {
	ID              string          `json:"id"`
	ServiceName     string          `json:"service_name"`
	ContainerName   string          `json:"container_name"`
	Kind            LiveKind        `json:"kind"`
	Protocol        string          `json:"protocol"` // "tls" or "ssh"
	Port            int             `json:"port"`
	SNI             string          `json:"sni,omitempty"`
	Role            string          `json:"role"`
	Unit            string          `json:"unit"`
	Env             string          `json:"env"`
	IsAcquired      bool            `json:"is_acquired,omitempty"`
	Hygiene         Hygiene         `json:"hygiene"`
	Schedule        ScheduleProfile `json:"schedule"`
	CAID            string          `json:"ca_id,omitempty"`
	HybridEnabled   bool            `json:"hybrid_enabled"`
	MinTLSVersion   string          `json:"min_tls_version,omitempty"`
	KEXGroup        string          `json:"kex_group,omitempty"`
	KeyType         string          `json:"key_type"`
	KeySize         int             `json:"key_size"`
	SigAlg          string          `json:"sig_alg,omitempty"`
	NotBefore       string          `json:"not_before,omitempty"`
	NotAfter        string          `json:"not_after,omitempty"`
	Divergent       bool            `json:"divergent,omitempty"`
	LinkedTo        string          `json:"linked_to,omitempty"`
	ConfiguredClass string          `json:"configured_class,omitempty"`
	ObservedClass   string          `json:"observed_class,omitempty"`
	CampaignID      string          `json:"campaign_id,omitempty"`
	Faults          []string        `json:"faults,omitempty"`
}

// FixtureFilePlan describes a single cryptographic config, cert, or key on a fixture host.
type FixtureFilePlan struct {
	AssetID        string   `json:"asset_id"`
	RelPath        string   `json:"rel_path"` // relative to estate dir (e.g. hosts/<id>/etc/nginx/nginx.conf)
	Category       string   `json:"category"` // tls-config, sshd-config, certificate, signing-key
	ServerStack    string   `json:"server_stack,omitempty"`
	CAID           string   `json:"ca_id,omitempty"`
	CommonName     string   `json:"common_name,omitempty"`
	HybridEnabled  bool     `json:"hybrid_enabled"`
	MinTLSVersion  string   `json:"min_tls_version,omitempty"`
	KEXGroup       string   `json:"kex_group,omitempty"`
	KeyType        string   `json:"key_type,omitempty"`
	KeySize        int      `json:"key_size,omitempty"`
	SigAlg         string   `json:"sig_alg,omitempty"`
	MLDSAPaired    bool     `json:"mldsa_paired,omitempty"`
	DualRooted     bool     `json:"dual_rooted,omitempty"`
	NotBefore      string   `json:"not_before,omitempty"`
	NotAfter       string   `json:"not_after,omitempty"`
	CampaignID     string   `json:"campaign_id,omitempty"`
	Faults         []string `json:"faults,omitempty"`
	LinkedLiveID   string   `json:"linked_live_id,omitempty"`
	ExpectedClass  string   `json:"expected_class"`
	ExpectedExpose string   `json:"expected_exposure"`
}

// FixtureHostPlan describes a synthetic host directory tree under hosts/<id>/.
type FixtureHostPlan struct {
	ID              string            `json:"id"`
	Hostname        string            `json:"hostname"`
	Role            string            `json:"role"`
	Unit            string            `json:"unit"`
	Env             string            `json:"env"`
	IsAcquired      bool              `json:"is_acquired,omitempty"`
	Hygiene         Hygiene           `json:"hygiene"`
	OpenSSLHasMLKEM bool              `json:"openssl_has_mlkem"`
	OpenSSHHasHyb   bool              `json:"openssh_has_hybrid"`
	Files           []FixtureFilePlan `json:"files"`
}

// DormantArtifactPlan describes a standalone artifact under artifacts/.
type DormantArtifactPlan struct {
	AssetID        string      `json:"asset_id"`
	Kind           DormantKind `json:"kind"`
	RelPath        string      `json:"rel_path"` // relative to estate dir (e.g. artifacts/bundles/foo.p12)
	TargetFragment string      `json:"target_fragment,omitempty"`
	Role           string      `json:"role"`
	Unit           string      `json:"unit"`
	Env            string      `json:"env"`
	IsAcquired     bool        `json:"is_acquired,omitempty"`
	Hygiene        Hygiene     `json:"hygiene"`
	CAID           string      `json:"ca_id,omitempty"`
	CommonName     string      `json:"common_name,omitempty"`
	Category       string      `json:"category"` // certificate or signing-key
	KeyType        string      `json:"key_type,omitempty"`
	KeySize        int         `json:"key_size,omitempty"`
	SigAlg         string      `json:"sig_alg,omitempty"`
	MLDSAPaired    bool        `json:"mldsa_paired,omitempty"`
	NotBefore      string      `json:"not_before,omitempty"`
	NotAfter       string      `json:"not_after,omitempty"`
	CampaignID     string      `json:"campaign_id,omitempty"`
	ExpectedClass  string      `json:"expected_class"`
	ExpectedExpose string      `json:"expected_exposure"`
	Faults         []string    `json:"faults,omitempty"`
}

// TruthAsset is a single ground-truth expectation in truth.json.
// Never contains private key bytes — only deterministic properties.
type TruthAsset struct {
	ID               string           `json:"id"`
	Tier             Tier             `json:"tier"`
	ScopeID          string           `json:"scope_id"`
	Target           string           `json:"target"`
	Category         string           `json:"category"`
	Role             string           `json:"role"`
	Unit             string           `json:"unit"`
	Env              string           `json:"env"`
	IsAcquired       bool             `json:"is_acquired,omitempty"`
	Hygiene          Hygiene          `json:"hygiene"`
	Schedule         ScheduleProfile  `json:"schedule,omitempty"`
	ReachableIn      []ScheduleWindow `json:"reachable_in,omitempty"`
	LiveKind         LiveKind         `json:"live_kind,omitempty"`
	Port             int              `json:"port,omitempty"`
	Protocol         string           `json:"protocol,omitempty"`
	MinTLSVersion    string           `json:"min_tls_version,omitempty"`
	KEXGroup         string           `json:"kex_group,omitempty"`
	KeyType          string           `json:"key_type,omitempty"`
	KeySize          int              `json:"key_size,omitempty"`
	SigAlg           string           `json:"sig_alg,omitempty"`
	NotBefore        string           `json:"not_before,omitempty"`
	NotAfter         string           `json:"not_after,omitempty"`
	ExpectedClass    string           `json:"expected_class"`
	ExpectedExposure string           `json:"expected_exposure,omitempty"`
	Divergent        bool             `json:"divergent,omitempty"`
	LinkedTo         string           `json:"linked_to,omitempty"`
	ConfiguredClass  string           `json:"configured_class,omitempty"`
	ObservedClass    string           `json:"observed_class,omitempty"`
	CampaignID       string           `json:"campaign_id,omitempty"`
	Faults           []string         `json:"faults,omitempty"`
}

// TruthSummary provides deterministic aggregate counts in truth.json.
type TruthSummary struct {
	TotalAssets        int            `json:"total_assets"`
	ByTier             map[string]int `json:"by_tier"`
	ByClass            map[string]int `json:"by_class"`
	ByCategory         map[string]int `json:"by_category"`
	ByCampaign         map[string]int `json:"by_campaign,omitempty"`
	DivergentCount     int            `json:"divergent_count"`
	LiveNodes          int            `json:"live_nodes"`
	FixtureHosts       int            `json:"fixture_hosts"`
	DormantItems       int            `json:"dormant_items"`
	CACount            int            `json:"ca_count"`
	CampaignCount      int            `json:"campaign_count"`
	SoftwareHosts      int            `json:"software_hosts"`
	TotalPackages      int            `json:"total_packages"`
	VulnerablePackages int            `json:"vulnerable_packages"`
	DeclarationErrors  int            `json:"declaration_errors"`
	ScheduledCounts    map[string]int `json:"scheduled_counts"`
}

// TruthDocument is the top-level versioned JSON structure written to truth.json.
type TruthDocument struct {
	SchemaVersion     string             `json:"schema_version"`
	SyntheticLabel    string             `json:"synthetic_label"`
	EstateName        string             `json:"estate_name"`
	CompanyName       string             `json:"company_name"`
	Domain            string             `json:"domain"`
	Size              Size               `json:"size"`
	Industry          Industry           `json:"industry"`
	Seed              string             `json:"seed"`
	DefaultHygiene    Hygiene            `json:"default_hygiene"`
	Epoch             string             `json:"epoch"` // RFC3339 at 00:00:00Z
	EpochOffsetDays   int                `json:"epoch_offset_days,omitempty"`
	SequenceID        string             `json:"sequence_id,omitempty"`
	BasePort          int                `json:"base_port"`
	LiveCap           int                `json:"live_cap"`
	Units             []UnitPlan         `json:"units"`
	CAs               []CAPlan           `json:"cas"`
	Campaigns         []CampaignPlan     `json:"campaigns,omitempty"`
	DriftEvents       []DriftEvent       `json:"drift_events,omitempty"`
	Summary           TruthSummary       `json:"summary"`
	Assets            []TruthAsset       `json:"assets"`
	Software          []HostSoftwarePlan `json:"software,omitempty"`
	DeclarationErrors []DeclarationError `json:"declaration_errors,omitempty"`
}

// EstatePlan is the pure, deterministic Intermediate Representation (zero I/O, zero key bytes).
type EstatePlan struct {
	SchemaVersion    string                `json:"schema_version"`
	EstateName       string                `json:"estate_name"`
	CompanyName      string                `json:"company_name"`
	Domain           string                `json:"domain"`
	Size             Size                  `json:"size"`
	Industry         Industry              `json:"industry"`
	Seed             string                `json:"seed"`
	DefaultHygiene   Hygiene               `json:"default_hygiene"`
	Epoch            string                `json:"epoch"`
	EpochOffsetDays  int                   `json:"epoch_offset_days,omitempty"`
	SequenceID       string                `json:"sequence_id,omitempty"`
	BasePort         int                   `json:"base_port"`
	LiveCap          int                   `json:"live_cap"`
	Units            []UnitPlan            `json:"units"`
	CAs              []CAPlan              `json:"cas"`
	Campaigns        []CampaignPlan        `json:"campaigns,omitempty"`
	DriftEvents      []DriftEvent          `json:"drift_events,omitempty"`
	LiveNodes        []LiveNodePlan        `json:"live_nodes"`
	FixtureHosts     []FixtureHostPlan     `json:"fixture_hosts"`
	DormantArtifacts []DormantArtifactPlan `json:"dormant_artifacts"`
	Software         []HostSoftwarePlan    `json:"software,omitempty"`
	Declared         DeclaredDocument      `json:"declared"`
	DeclarationErrs  []DeclarationError    `json:"declaration_errors,omitempty"`
	Truth            TruthDocument         `json:"truth"`
}

// DiscoveryDescriptor is written to ~/.g1/estates/<estate-id>.json on `up` and removed on `down`.
// Contains paths only — NEVER embedded truth data.
type DiscoveryDescriptor struct {
	SchemaVersion string            `json:"schema_version"`
	EstateID      string            `json:"estate_id"`
	EstateName    string            `json:"estate_name"`
	Size          Size              `json:"size"`
	Industry      Industry          `json:"industry"`
	Seed          string            `json:"seed"`
	Epoch         string            `json:"epoch"`
	EstateDir     string            `json:"estate_dir"`
	ScopePath     string            `json:"scope_path"`
	DeclaredPath  string            `json:"declared_path"`
	SoftwareDir   string            `json:"software_dir"`
	TruthPath     string            `json:"truth_path"`
	Window        ScheduleWindow    `json:"window"`
	Profiles      []ScheduleProfile `json:"profiles"`
	UpAt          string            `json:"up_at"`
}

// ValidSizes returns all supported estate sizes.
func ValidSizes() []Size {
	return []Size{SizeSmall, SizeMid, SizeFortune500}
}

// ValidIndustries returns all supported industries.
func ValidIndustries() []Industry {
	return []Industry{
		IndustryFinancial,
		IndustryHealthcare,
		IndustryFederal,
		IndustryRetail,
		IndustryManufacturing,
		IndustryTech,
		IndustryGeneric,
	}
}

// ValidHygienes returns all supported hygiene levels.
func ValidHygienes() []Hygiene {
	return []Hygiene{HygieneWellRun, HygieneTypical, HygieneNeglected}
}

// ValidWindows returns all supported schedule windows.
func ValidWindows() []ScheduleWindow {
	return []ScheduleWindow{WindowDaytime, WindowOvernight, WindowDR}
}

// ParseSize validates and normalizes a size string.
func ParseSize(s string) (Size, error) {
	switch Size(strings.ToLower(strings.TrimSpace(s))) {
	case SizeSmall:
		return SizeSmall, nil
	case SizeMid:
		return SizeMid, nil
	case SizeFortune500:
		return SizeFortune500, nil
	default:
		return "", fmt.Errorf("invalid --size %q (expected small, mid, or fortune500)", s)
	}
}

// ParseIndustry validates and normalizes an industry string.
func ParseIndustry(s string) (Industry, error) {
	switch Industry(strings.ToLower(strings.TrimSpace(s))) {
	case IndustryFinancial:
		return IndustryFinancial, nil
	case IndustryHealthcare:
		return IndustryHealthcare, nil
	case IndustryFederal:
		return IndustryFederal, nil
	case IndustryRetail:
		return IndustryRetail, nil
	case IndustryManufacturing:
		return IndustryManufacturing, nil
	case IndustryTech:
		return IndustryTech, nil
	case IndustryGeneric:
		return IndustryGeneric, nil
	default:
		return "", fmt.Errorf("invalid --industry %q (expected financial, healthcare, federal, retail, manufacturing, tech, or generic)", s)
	}
}

// ParseHygiene validates and normalizes a hygiene string.
func ParseHygiene(s string) (Hygiene, error) {
	if strings.TrimSpace(s) == "" {
		return "", nil
	}
	switch Hygiene(strings.ToLower(strings.TrimSpace(s))) {
	case HygieneWellRun:
		return HygieneWellRun, nil
	case HygieneTypical:
		return HygieneTypical, nil
	case HygieneNeglected:
		return HygieneNeglected, nil
	default:
		return "", fmt.Errorf("invalid --hygiene %q (expected well-run, typical, or neglected)", s)
	}
}

// ParseWindow validates and normalizes a schedule window string.
func ParseWindow(s string) (ScheduleWindow, error) {
	if strings.TrimSpace(s) == "" {
		return WindowDaytime, nil
	}
	switch ScheduleWindow(strings.ToLower(strings.TrimSpace(s))) {
	case WindowDaytime:
		return WindowDaytime, nil
	case WindowOvernight:
		return WindowOvernight, nil
	case WindowDR:
		return WindowDR, nil
	default:
		return "", fmt.Errorf("invalid --at %q (expected daytime, overnight, or dr)", s)
	}
}

// ProfilesForWindow returns the Docker Compose profiles active in a given --at window.
func ProfilesForWindow(w ScheduleWindow) []ScheduleProfile {
	switch w {
	case WindowOvernight:
		return []ScheduleProfile{ProfileAlways, ProfileWindowOvernight}
	case WindowDR:
		return []ScheduleProfile{ProfileAlways, ProfileWindowDR}
	default:
		return []ScheduleProfile{ProfileAlways}
	}
}

// IsProfileActiveInWindow reports whether a schedule profile is active in the given window.
func IsProfileActiveInWindow(p ScheduleProfile, w ScheduleWindow) bool {
	for _, active := range ProfilesForWindow(w) {
		if active == p {
			return true
		}
	}
	return false
}

// DeriveExpiryClass computes the Muster expiry class of a certificate at a given scan time.
func DeriveExpiryClass(notAfterRFC3339 string, scanTime time.Time) (ExpiryClass, error) {
	if strings.TrimSpace(notAfterRFC3339) == "" {
		return "", nil
	}
	notAfter, err := time.Parse(time.RFC3339, notAfterRFC3339)
	if err != nil {
		return "", fmt.Errorf("parse notAfter %q: %w", notAfterRFC3339, err)
	}
	if notAfter.Before(scanTime) {
		return ExpiryExpired, nil
	}
	days := int(notAfter.Sub(scanTime).Hours() / 24)
	switch {
	case days <= 30:
		return ExpiryExpiring30d, nil
	case days <= 90:
		return ExpiryExpiring90d, nil
	default:
		return ExpiryHealthy, nil
	}
}
