package emitter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
	"github.com/cgilbert61/G1-Estate-Factory/internal/pki"
)

// DormantEmitter materializes standalone cryptographic artifacts under artifacts/.
type DormantEmitter struct{}

func (e *DormantEmitter) Name() string { return "dormant" }

func (e *DormantEmitter) Emit(ctx *Context) error {
	artRoot := filepath.Join(ctx.OutDir, "artifacts")
	if err := os.MkdirAll(artRoot, 0o755); err != nil {
		return err
	}

	for _, d := range ctx.Plan.DormantArtifacts {
		fullPath := filepath.Join(ctx.OutDir, filepath.FromSlash(d.RelPath))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return err
		}

		switch d.Kind {
		case model.DormantPKCS12:
			issued, err := ctx.PKI.IssueCert(d.CAID, d.CommonName, d.KeyType, d.KeySize, d.SigAlg, d.NotBefore, d.NotAfter, []string{d.CommonName})
			if err != nil {
				return fmt.Errorf("issue pkcs12 cert %s: %w", d.AssetID, err)
			}
			pfx, err := pki.BuildUnencryptedPKCS12(issued.CertDER)
			if err != nil {
				return fmt.Errorf("build pkcs12 %s: %w", d.AssetID, err)
			}
			if err := os.WriteFile(fullPath, pfx, 0o644); err != nil {
				return err
			}

		case model.DormantPKCS12Encrypted:
			pfx, err := pki.BuildEncryptedPKCS12Marker()
			if err != nil {
				return fmt.Errorf("build encrypted pkcs12 marker %s: %w", d.AssetID, err)
			}
			if err := os.WriteFile(fullPath, pfx, 0o644); err != nil {
				return err
			}

		case model.DormantKubeconfig:
			issued, err := ctx.PKI.IssueCert(d.CAID, d.CommonName, d.KeyType, d.KeySize, d.SigAlg, d.NotBefore, d.NotAfter, []string{d.CommonName})
			if err != nil {
				return fmt.Errorf("issue kubeconfig cert %s: %w", d.AssetID, err)
			}
			clusterName := d.Unit + "-cluster"
			userName := d.AssetID[len("asset-"):] + "-user"
			raw := pki.BuildKubeconfig(clusterName, userName, issued.CertPEM)
			if err := os.WriteFile(fullPath, raw, 0o644); err != nil {
				return err
			}

		case model.DormantCertStore, model.DormantExpiredCert:
			issued, err := ctx.PKI.IssueCert(d.CAID, d.CommonName, d.KeyType, d.KeySize, d.SigAlg, d.NotBefore, d.NotAfter, []string{d.CommonName})
			if err != nil {
				return fmt.Errorf("issue dormant cert %s: %w", d.AssetID, err)
			}
			if err := os.WriteFile(fullPath, issued.CertPEM, 0o644); err != nil {
				return err
			}

		case model.DormantOrphanKey:
			keyPEM, err := pki.GenerateEd25519KeyPEM()
			if err != nil {
				return fmt.Errorf("generate orphan key %s: %w", d.AssetID, err)
			}
			if err := os.WriteFile(fullPath, keyPEM, 0o600); err != nil {
				return err
			}

		case model.DormantHSMRef:
			issued, err := ctx.PKI.IssueCert(d.CAID, d.CommonName, d.KeyType, d.KeySize, d.SigAlg, d.NotBefore, d.NotAfter, []string{d.CommonName})
			if err != nil {
				return fmt.Errorf("issue hsm-ref cert %s: %w", d.AssetID, err)
			}
			if err := os.WriteFile(fullPath, issued.CertPEM, 0o644); err != nil {
				return err
			}
			meta := map[string]any{
				"synthetic":  true,
				"hsm_slot":   "pkcs11:token=meridian-hsm-01;object=" + d.AssetID,
				"exportable": false,
				"unit":       d.Unit,
				"note":       "HSM-backed key reference (non-exportable private key represented as store entry)",
			}
			rawMeta, _ := json.MarshalIndent(meta, "", "  ")
			if err := os.WriteFile(fullPath+".hsm-ref.json", rawMeta, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}
