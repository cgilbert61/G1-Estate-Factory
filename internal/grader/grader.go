package grader

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// ItemStatus is the per-finding grading verdict.
type ItemStatus string

const (
	StatusFound         ItemStatus = "found"
	StatusMissed        ItemStatus = "missed"
	StatusMisclassified ItemStatus = "misclassified"
)

// ItemResult records the grading outcome for one ground-truth asset.
type ItemResult struct {
	AssetID          string            `json:"asset_id"`
	Tier             model.Tier        `json:"tier"`
	ScopeID          string            `json:"scope_id"`
	Target           string            `json:"target"`
	Category         string            `json:"category"`
	Status           ItemStatus        `json:"status"`
	ExpectedClass    string            `json:"expected_class"`
	ObservedClass    string            `json:"observed_class,omitempty"`
	ExpectedExposure string            `json:"expected_exposure,omitempty"`
	ObservedExposure string            `json:"observed_exposure,omitempty"`
	ExpectedExpiry   model.ExpiryClass `json:"expected_expiry,omitempty"`
	ObservedExpiry   model.ExpiryClass `json:"observed_expiry,omitempty"`
	ExpectedReach    bool              `json:"expected_reachable"`
	ObservedReach    bool              `json:"observed_reachable"`
	Divergent        bool              `json:"divergent,omitempty"`
	LinkedTo         string            `json:"linked_to,omitempty"`
	CampaignID       string            `json:"campaign_id,omitempty"`
	Reasons          []string          `json:"reasons,omitempty"`
}

// TierCounts summarizes found/missed/misclassified counts for one tier, class, or campaign.
type TierCounts struct {
	Total         int `json:"total"`
	Found         int `json:"found"`
	Missed        int `json:"missed"`
	Misclassified int `json:"misclassified"`
}

// Report is the complete output of `estate-factory grade`.
type Report struct {
	EstateName        string                `json:"estate_name"`
	RecordID          string                `json:"record_id"`
	ScanTimestamp     string                `json:"scan_timestamp"`
	Window            model.ScheduleWindow  `json:"window"`
	SignatureVerified *bool                 `json:"signature_verified,omitempty"`
	Passed            bool                  `json:"passed"`
	TotalExpected     int                   `json:"total_expected"`
	Found             int                   `json:"found"`
	Missed            int                   `json:"missed"`
	Misclassified     int                   `json:"misclassified"`
	ByTier            map[string]TierCounts `json:"by_tier"`
	ByClass           map[string]TierCounts `json:"by_class"`
	ByCampaign        map[string]TierCounts `json:"by_campaign,omitempty"`
	Items             []ItemResult          `json:"items"`
}

// Options configures a grading run.
type Options struct {
	Window        model.ScheduleWindow
	VerifyKeyPath string
}

// GradeFiles loads a DSSE posture record and truth.json from disk and grades them.
func GradeFiles(recordPath, truthPath string, opts Options) (*Report, error) {
	recBytes, err := os.ReadFile(recordPath)
	if err != nil {
		return nil, fmt.Errorf("read record %s: %w", recordPath, err)
	}
	truthBytes, err := os.ReadFile(truthPath)
	if err != nil {
		return nil, fmt.Errorf("read truth %s: %w", truthPath, err)
	}
	return GradeBytes(recBytes, truthBytes, opts)
}

// GradeBytes decodes a DSSE posture envelope and truth.json bytes and grades them.
func GradeBytes(recordBytes, truthBytes []byte, opts Options) (*Report, error) {
	if opts.Window == "" {
		opts.Window = model.WindowDaytime
	}
	var env model.MusterDSSEEnvelope
	if err := json.Unmarshal(recordBytes, &env); err != nil {
		return nil, fmt.Errorf("parse DSSE envelope: %w", err)
	}
	if env.Payload == "" {
		return nil, fmt.Errorf("DSSE envelope has empty payload")
	}

	var sigVerified *bool
	if strings.TrimSpace(opts.VerifyKeyPath) != "" {
		ok, err := verifyDSSESignatures(env, opts.VerifyKeyPath)
		if err != nil {
			return nil, fmt.Errorf("verify DSSE signature: %w", err)
		}
		sigVerified = &ok
		if !ok {
			return nil, fmt.Errorf("DSSE signature verification failed against %s", opts.VerifyKeyPath)
		}
	}

	rawPayload, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		return nil, fmt.Errorf("base64 decode DSSE payload: %w", err)
	}
	var payload model.MusterPosturePayload
	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		return nil, fmt.Errorf("parse PosturePayload: %w", err)
	}

	var truth model.TruthDocument
	if err := json.Unmarshal(truthBytes, &truth); err != nil {
		return nil, fmt.Errorf("parse truth.json: %w", err)
	}

	rep := Grade(payload, truth, opts.Window)
	rep.SignatureVerified = sigVerified
	return rep, nil
}

// Grade evaluates a decoded Muster PosturePayload against a TruthDocument at a given schedule window.
func Grade(payload model.MusterPosturePayload, truth model.TruthDocument, window model.ScheduleWindow) *Report {
	if window == "" {
		window = model.WindowDaytime
	}

	scanTime, err := time.Parse(time.RFC3339, payload.IssuedAt)
	if err != nil {
		scanTime = time.Now().UTC()
	}

	rep := &Report{
		EstateName:    truth.EstateName,
		RecordID:      payload.RecordID,
		ScanTimestamp: scanTime.UTC().Format(time.RFC3339),
		Window:        window,
		ByTier: map[string]TierCounts{
			"live":    {},
			"fixture": {},
			"dormant": {},
		},
		ByClass: map[string]TierCounts{
			"pqc":            {},
			"hybrid":         {},
			"classical-only": {},
			"unknown":        {},
		},
		ByCampaign: map[string]TierCounts{},
	}

	// Index findings by scope_id + category for fast matching
	type scopeCatKey struct {
		scopeID  string
		category string
	}
	byScopeCat := make(map[scopeCatKey][]model.MusterFinding)
	byScope := make(map[string][]model.MusterFinding)
	for _, f := range payload.Findings {
		k := scopeCatKey{scopeID: f.ScopeID, category: f.Category}
		byScopeCat[k] = append(byScopeCat[k], f)
		byScope[f.ScopeID] = append(byScope[f.ScopeID], f)
	}

	// Index DeclaredButNotReached
	notReachedText := strings.Join(payload.Coverage.DeclaredButNotReached, "\n")

	// Index Disagreements by target
	disagreementsByTarget := make(map[string]bool)
	for _, d := range payload.Disagreements {
		disagreementsByTarget[d.Target] = true
	}

	for _, asset := range truth.Assets {
		expectedReach := isAssetReachable(asset, window)

		// Match by (scope_id, target, category)
		candidates := byScopeCat[scopeCatKey{scopeID: asset.ScopeID, category: asset.Category}]
		var matched *model.MusterFinding
		for i := range candidates {
			if targetMatches(candidates[i].Target, asset.Target) {
				matched = &candidates[i]
				break
			}
		}

		item := ItemResult{
			AssetID:          asset.ID,
			Tier:             asset.Tier,
			ScopeID:          asset.ScopeID,
			Target:           asset.Target,
			Category:         asset.Category,
			ExpectedClass:    asset.ExpectedClass,
			ExpectedExposure: asset.ExpectedExposure,
			ExpectedReach:    expectedReach,
			ObservedReach:    matched != nil,
			Divergent:        asset.Divergent,
			LinkedTo:         asset.LinkedTo,
			CampaignID:       asset.CampaignID,
		}

		// Derive expected expiry class dynamically from cert notAfter vs scan timestamp
		if asset.NotAfter != "" {
			if expCls, eErr := model.DeriveExpiryClass(asset.NotAfter, scanTime); eErr == nil {
				item.ExpectedExpiry = expCls
			}
		}

		if !expectedReach {
			// Expected unreachable in this window (or closed OT port)
			if matched != nil {
				item.Status = StatusMisclassified
				item.ObservedClass = string(matched.Class)
				item.Reasons = append(item.Reasons, fmt.Sprintf("expected unreachable in window %q, but endpoint responded", window))
			} else {
				// Confirm it was not reached (bonus check: appears in DeclaredButNotReached for live endpoints)
				_ = notReachedText
				item.Status = StatusFound
				item.ObservedClass = "unreachable"
			}
		} else if matched == nil {
			item.Status = StatusMissed
			item.Reasons = append(item.Reasons, fmt.Sprintf("expected (%s, %s, %s) not found in posture findings", asset.ScopeID, asset.Target, asset.Category))
		} else {
			item.ObservedClass = string(matched.Class)
			item.ObservedExposure = string(matched.ExposureClass)

			var reasons []string
			if string(matched.Class) != asset.ExpectedClass {
				reasons = append(reasons, fmt.Sprintf("class mismatch: expected %q, got %q", asset.ExpectedClass, matched.Class))
			}
			if asset.ExpectedExposure != "" && string(matched.ExposureClass) != asset.ExpectedExposure {
				reasons = append(reasons, fmt.Sprintf("exposure mismatch: expected %q, got %q", asset.ExpectedExposure, matched.ExposureClass))
			}

			// Key properties check
			if asset.KeyType != "" && matched.Evidence.KeyType != "" {
				if !strings.EqualFold(asset.KeyType, matched.Evidence.KeyType) {
					reasons = append(reasons, fmt.Sprintf("key_type mismatch: expected %q, got %q", asset.KeyType, matched.Evidence.KeyType))
				}
			}
			if asset.KeySize > 0 && matched.Evidence.KeySize > 0 {
				if asset.KeySize != matched.Evidence.KeySize {
					reasons = append(reasons, fmt.Sprintf("key_size mismatch: expected %d, got %d", asset.KeySize, matched.Evidence.KeySize))
				}
			}

			// Derived expiry class check against posture record's scan timestamp
			if item.ExpectedExpiry != "" && matched.Evidence.ExpiresAt != "" {
				if obsExp, eErr := model.DeriveExpiryClass(matched.Evidence.ExpiresAt, scanTime); eErr == nil {
					item.ObservedExpiry = obsExp
					if obsExp != item.ExpectedExpiry {
						reasons = append(reasons, fmt.Sprintf("expiry class mismatch at scan_time %s: expected %q, got %q",
							scanTime.Format(time.RFC3339), item.ExpectedExpiry, obsExp))
					}
				}
			}

			// Divergence check on live endpoints with linked_to
			if asset.Divergent && asset.Tier == model.TierLive && asset.LinkedTo != "" {
				divOK := disagreementsByTarget[asset.LinkedTo]
				if !divOK {
					// Check linked fixture config finding vs live observed finding
					for _, lf := range byScope[asset.LinkedTo] {
						if (lf.Category == "tls-config" || lf.Category == "sshd-config") &&
							string(lf.Class) == asset.ConfiguredClass &&
							string(matched.Class) == asset.ObservedClass &&
							asset.ConfiguredClass != asset.ObservedClass {
							divOK = true
							break
						}
					}
				}
				if !divOK {
					reasons = append(reasons, fmt.Sprintf("expected configured-vs-observed divergence for linked_to=%q (configured=%q vs observed=%q) not confirmed",
						asset.LinkedTo, asset.ConfiguredClass, asset.ObservedClass))
				}
			}

			if len(reasons) > 0 {
				item.Status = StatusMisclassified
				item.Reasons = reasons
			} else {
				item.Status = StatusFound
			}
		}

		rep.Items = append(rep.Items, item)
		rep.TotalExpected++
		tcTier := rep.ByTier[string(asset.Tier)]
		tcClass := rep.ByClass[asset.ExpectedClass]
		tcTier.Total++
		tcClass.Total++
		switch item.Status {
		case StatusFound:
			rep.Found++
			tcTier.Found++
			tcClass.Found++
		case StatusMissed:
			rep.Missed++
			tcTier.Missed++
			tcClass.Missed++
		case StatusMisclassified:
			rep.Misclassified++
			tcTier.Misclassified++
			tcClass.Misclassified++
		}
		rep.ByTier[string(asset.Tier)] = tcTier
		rep.ByClass[asset.ExpectedClass] = tcClass
		if asset.CampaignID != "" {
			tcCamp := rep.ByCampaign[asset.CampaignID]
			tcCamp.Total++
			switch item.Status {
			case StatusFound:
				tcCamp.Found++
			case StatusMissed:
				tcCamp.Missed++
			case StatusMisclassified:
				tcCamp.Misclassified++
			}
			rep.ByCampaign[asset.CampaignID] = tcCamp
		}
	}

	rep.Passed = rep.Missed == 0 && rep.Misclassified == 0
	return rep
}

func isAssetReachable(a model.TruthAsset, window model.ScheduleWindow) bool {
	if a.Tier != model.TierLive {
		return true
	}
	if a.LiveKind == model.LiveKindOTClosed {
		return false
	}
	for _, w := range a.ReachableIn {
		if w == window {
			return true
		}
	}
	return false
}

func targetMatches(findingTarget, truthTarget string) bool {
	ft := normalizeTarget(findingTarget)
	tt := normalizeTarget(truthTarget)
	if ft == tt {
		return true
	}
	// Handle absolute host paths vs estate-relative truth targets (including #fragment for kubeconfigs)
	if strings.HasSuffix(ft, "/"+tt) {
		return true
	}
	return false
}

func normalizeTarget(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\\", "/")
	return strings.ToLower(s)
}

// verifyDSSESignatures verifies Ed25519 and ML-DSA-65 signatures in a Muster DSSE envelope
// against a Muster public key bundle or full key file JSON.
func verifyDSSESignatures(env model.MusterDSSEEnvelope, keyPath string) (bool, error) {
	raw, err := os.ReadFile(keyPath)
	if err != nil {
		return false, err
	}
	var kf struct {
		Ed25519PubB64 string `json:"ed25519_pub_b64"`
		MLDSA65PubB64 string `json:"mldsa65_pub_b64"`
		Ed25519Public string `json:"ed25519_public"`
		MLDSA65Public string `json:"mldsa65_public"`
	}
	if err := json.Unmarshal(raw, &kf); err != nil {
		return false, err
	}
	edB64 := kf.Ed25519PubB64
	if edB64 == "" {
		edB64 = kf.Ed25519Public
	}
	mlB64 := kf.MLDSA65PubB64
	if mlB64 == "" {
		mlB64 = kf.MLDSA65Public
	}
	if edB64 == "" || mlB64 == "" {
		return false, fmt.Errorf("key file missing ed25519_pub_b64/mldsa65_pub_b64")
	}
	edPubBytes, err := base64.StdEncoding.DecodeString(edB64)
	if err != nil {
		return false, err
	}
	mlPubBytes, err := base64.StdEncoding.DecodeString(mlB64)
	if err != nil {
		return false, err
	}
	var mlPub mldsa65.PublicKey
	if err := mlPub.UnmarshalBinary(mlPubBytes); err != nil {
		return false, err
	}

	payloadBytes, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		return false, err
	}
	pae := dssePAE(env.PayloadType, payloadBytes)

	edOK := false
	mlOK := false
	for _, s := range env.Signatures {
		sigBytes, err := base64.StdEncoding.DecodeString(s.Sig)
		if err != nil {
			continue
		}
		if len(sigBytes) == ed25519.SignatureSize && ed25519.Verify(ed25519.PublicKey(edPubBytes), pae, sigBytes) {
			edOK = true
		}
		if len(sigBytes) == mldsa65.SignatureSize && mldsa65.Verify(&mlPub, pae, nil, sigBytes) {
			mlOK = true
		}
	}
	return edOK && mlOK, nil
}

func dssePAE(payloadType string, payload []byte) []byte {
	return []byte(fmt.Sprintf("DSSEv1 %d %s %d %s", len(payloadType), payloadType, len(payload), string(payload)))
}
