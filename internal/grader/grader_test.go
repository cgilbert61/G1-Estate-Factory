package grader_test

import (
	"testing"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/grader"
	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
)

func TestGradeDynamicExpiryAndReachability(t *testing.T) {
	scanTime := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	truth := model.TruthDocument{
		EstateName: "test-estate",
		Epoch:      "2026-06-15T00:00:00Z",
		Assets: []model.TruthAsset{
			{
				ID:               "cert-expiring-30d",
				Tier:             model.TierFixture,
				ScopeID:          "host-0001",
				Target:           "hosts/host-0001/etc/pki/host-0001.crt",
				Category:         "certificate",
				KeyType:          "RSA",
				KeySize:          2048,
				NotBefore:        "2025-07-01T00:00:00Z",
				NotAfter:         "2026-07-20T00:00:00Z", // 19 days after scanTime -> expiring-30d
				ExpectedClass:    "classical-only",
				ExpectedExposure: "forge-later",
			},
			{
				ID:               "live-overnight-1",
				Tier:             model.TierLive,
				ScopeID:          "live-endpoints",
				Target:           "127.0.0.1:18005",
				Category:         "tls-endpoint",
				Schedule:         model.ProfileWindowOvernight,
				ReachableIn:      []model.ScheduleWindow{model.WindowOvernight},
				ExpectedClass:    "hybrid",
				ExpectedExposure: "harvestable-now",
			},
		},
	}

	payload := model.MusterPosturePayload{
		RecordID: "rec-1",
		IssuedAt: scanTime.Format(time.RFC3339),
		Findings: []model.MusterFinding{
			{
				ScopeID:       "host-0001",
				Target:        `D:\estates\test\hosts\host-0001\etc\pki\host-0001.crt`,
				Category:      "certificate",
				Class:         "classical-only",
				ExposureClass: "forge-later",
				Evidence: struct {
					Source           string            `json:"source"`
					Observed         string            `json:"observed,omitempty"`
					Configured       string            `json:"configured,omitempty"`
					Algorithm        string            `json:"algorithm,omitempty"`
					KeyType          string            `json:"key_type,omitempty"`
					KeySize          int               `json:"key_size,omitempty"`
					KEXGroup         string            `json:"kex_group,omitempty"`
					HybridOffered    *bool             `json:"hybrid_offered,omitempty"`
					HybridNegotiated *bool             `json:"hybrid_negotiated,omitempty"`
					MinTLSVersion    string            `json:"min_tls_version,omitempty"`
					Issuer           string            `json:"issuer,omitempty"`
					ExpiresAt        string            `json:"expires_at,omitempty"`
					Attachment       string            `json:"attachment,omitempty"`
					StackCapability  string            `json:"stack_capability,omitempty"`
					PublicCA         bool              `json:"public_ca,omitempty"`
					Provider         string            `json:"provider,omitempty"`
					Details          map[string]string `json:"details,omitempty"`
				}{
					Source:    "host-cert",
					KeyType:   "RSA",
					KeySize:   2048,
					ExpiresAt: "2026-07-20T00:00:00Z",
				},
			},
		},
	}

	// At daytime: overnight endpoint is NOT expected to be reachable -> both pass!
	repDay := grader.Grade(payload, truth, model.WindowDaytime)
	if !repDay.Passed || repDay.Found != 2 {
		t.Fatalf("expected daytime grade to pass (found=2), got passed=%v found=%d missed=%d misclassified=%d",
			repDay.Passed, repDay.Found, repDay.Missed, repDay.Misclassified)
	}
	if repDay.Items[0].ExpectedExpiry != model.ExpiryExpiring30d {
		t.Fatalf("expected derived expiry expiring-30d, got %s", repDay.Items[0].ExpectedExpiry)
	}

	// At overnight: overnight endpoint IS expected -> should be marked missed!
	repNight := grader.Grade(payload, truth, model.WindowOvernight)
	if repNight.Passed || repNight.Missed != 1 {
		t.Fatalf("expected overnight grade to fail with missed=1, got passed=%v missed=%d", repNight.Passed, repNight.Missed)
	}

	// Fast-forward scanTime past notAfter -> derived expiry becomes 'expired'
	payload.IssuedAt = "2026-08-01T00:00:00Z"
	repLater := grader.Grade(payload, truth, model.WindowDaytime)
	if repLater.Items[0].ExpectedExpiry != model.ExpiryExpired || repLater.Items[0].ObservedExpiry != model.ExpiryExpired {
		t.Fatalf("expected dynamic expiry=expired when scanTime is after notAfter, got exp=%s obs=%s",
			repLater.Items[0].ExpectedExpiry, repLater.Items[0].ObservedExpiry)
	}
}
