package pki

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/cgilbert61/G1-Estate-Factory/internal/model"
)

// MaterializedCA holds a freshly generated synthetic CA certificate and signing key.
type MaterializedCA struct {
	Plan    model.CAPlan
	Cert    *x509.Certificate
	CertDER []byte
	CertPEM []byte
	Key     crypto.Signer
}

// IssuedCert holds a freshly generated leaf certificate, chain, and key PEM.
type IssuedCert struct {
	Cert     *x509.Certificate
	CertDER  []byte
	CertPEM  []byte
	ChainPEM []byte
	KeyPEM   []byte
}

// Store holds all materialized CAs and a per-build fresh RSA key pool so fortune500 builds stay fast.
type Store struct {
	CAs     map[string]*MaterializedCA
	RootIDs []string

	mu        sync.Mutex
	serialSeq int64
	rsa1024   []*rsa.PrivateKey
	rsa2048   []*rsa.PrivateKey
	rsaIdx    int
}

// Materialize creates the estate's complete synthetic CA hierarchy from an EstatePlan.
func Materialize(plan *model.EstatePlan) (*Store, error) {
	st := &Store{
		CAs:       make(map[string]*MaterializedCA, len(plan.CAs)),
		serialSeq: 1000,
	}

	// Pre-generate small fresh pools of RSA leaf keys for this build
	for i := 0; i < 4; i++ {
		k1, err := rsa.GenerateKey(rand.Reader, 1024)
		if err != nil {
			return nil, fmt.Errorf("generate synthetic rsa-1024 pool: %w", err)
		}
		st.rsa1024 = append(st.rsa1024, k1)

		k2, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, fmt.Errorf("generate synthetic rsa-2048 pool: %w", err)
		}
		st.rsa2048 = append(st.rsa2048, k2)
	}

	// Pass 1: Root CAs
	for _, ca := range plan.CAs {
		if !ca.IsRoot {
			continue
		}
		m, err := st.createCA(ca, nil)
		if err != nil {
			return nil, fmt.Errorf("create root CA %s: %w", ca.ID, err)
		}
		st.CAs[ca.ID] = m
		st.RootIDs = append(st.RootIDs, ca.ID)
	}

	// Pass 2: Intermediate CAs
	for _, ca := range plan.CAs {
		if ca.IsRoot {
			continue
		}
		parent := st.CAs[ca.ParentID]
		if parent == nil {
			return nil, fmt.Errorf("intermediate CA %s references unknown parent %s", ca.ID, ca.ParentID)
		}
		m, err := st.createCA(ca, parent)
		if err != nil {
			return nil, fmt.Errorf("create intermediate CA %s: %w", ca.ID, err)
		}
		st.CAs[ca.ID] = m
	}

	return st, nil
}

func (s *Store) nextSerial() *big.Int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.serialSeq++
	return big.NewInt(s.serialSeq)
}

func (s *Store) createCA(plan model.CAPlan, parent *MaterializedCA) (*MaterializedCA, error) {
	var signer crypto.Signer
	var err error
	switch plan.KeyType {
	case "RSA":
		bits := plan.KeySize
		if bits < 2048 {
			bits = 2048
		}
		signer, err = rsa.GenerateKey(rand.Reader, bits)
	case "Ed25519":
		_, priv, e := ed25519.GenerateKey(rand.Reader)
		signer, err = priv, e
	default:
		signer, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	}
	if err != nil {
		return nil, err
	}

	nb, err := time.Parse(time.RFC3339, plan.NotBefore)
	if err != nil {
		return nil, err
	}
	na, err := time.Parse(time.RFC3339, plan.NotAfter)
	if err != nil {
		return nil, err
	}

	tmpl := &x509.Certificate{
		SerialNumber: s.nextSerial(),
		Subject: pkix.Name{
			CommonName:   plan.CommonName,
			Organization: []string{"SYNTHETIC - G1 Estate Factory - " + plan.Org},
		},
		NotBefore:             nb,
		NotAfter:              na,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	var parentCert *x509.Certificate
	var parentKey crypto.Signer
	if parent == nil {
		parentCert = tmpl
		parentKey = signer
		tmpl.MaxPathLen = 2
	} else {
		parentCert = parent.Cert
		parentKey = parent.Key
		tmpl.MaxPathLenZero = true
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, parentCert, signer.Public(), parentKey)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return &MaterializedCA{
		Plan:    plan,
		Cert:    cert,
		CertDER: der,
		CertPEM: certPEM,
		Key:     signer,
	}, nil
}

// IssueCert generates a synthetic leaf certificate signed by the named CA.
func (s *Store) IssueCert(caID, cn, keyType string, keySize int, sigAlg, notBefore, notAfter string, dnsNames []string) (*IssuedCert, error) {
	issuer := s.CAs[caID]
	if issuer == nil {
		for _, ca := range s.CAs {
			issuer = ca
			break
		}
	}
	if issuer == nil {
		return nil, fmt.Errorf("no CA available to issue cert for %s", cn)
	}

	signer, keyPEM, err := s.generateLeafKey(keyType, keySize)
	if err != nil {
		return nil, err
	}

	nb, err := time.Parse(time.RFC3339, notBefore)
	if err != nil {
		return nil, fmt.Errorf("parse notBefore %q: %w", notBefore, err)
	}
	na, err := time.Parse(time.RFC3339, notAfter)
	if err != nil {
		return nil, fmt.Errorf("parse notAfter %q: %w", notAfter, err)
	}

	tmpl := &x509.Certificate{
		SerialNumber: s.nextSerial(),
		Subject: pkix.Name{
			CommonName:   cn,
			Organization: []string{"SYNTHETIC - G1 Estate Factory - " + issuer.Plan.Org},
		},
		NotBefore:             nb,
		NotAfter:              na,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
	}

	// Apply requested signature algorithm if compatible with issuer key
	if sigAlg == "SHA1-RSA" {
		if _, ok := issuer.Key.(*rsa.PrivateKey); ok {
			tmpl.SignatureAlgorithm = x509.SHA1WithRSA
		}
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, issuer.Cert, signer.Public(), issuer.Key)
	if err != nil {
		// Fallback to default signature algorithm if SHA1WithRSA is incompatible with ECDSA issuer
		tmpl.SignatureAlgorithm = x509.UnknownSignatureAlgorithm
		der, err = x509.CreateCertificate(rand.Reader, tmpl, issuer.Cert, signer.Public(), issuer.Key)
		if err != nil {
			return nil, err
		}
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	chainPEM := append([]byte(nil), certPEM...)
	chainPEM = append(chainPEM, issuer.CertPEM...)
	if issuer.Plan.ParentID != "" {
		if root := s.CAs[issuer.Plan.ParentID]; root != nil {
			chainPEM = append(chainPEM, root.CertPEM...)
		}
	}
	return &IssuedCert{
		Cert:     cert,
		CertDER:  der,
		CertPEM:  certPEM,
		ChainPEM: chainPEM,
		KeyPEM:   keyPEM,
	}, nil
}

func (s *Store) generateLeafKey(keyType string, keySize int) (crypto.Signer, []byte, error) {
	switch keyType {
	case "RSA":
		var k *rsa.PrivateKey
		s.mu.Lock()
		idx := s.rsaIdx
		s.rsaIdx++
		if keySize > 0 && keySize < 2048 {
			k = s.rsa1024[idx%len(s.rsa1024)]
		} else {
			k = s.rsa2048[idx%len(s.rsa2048)]
		}
		s.mu.Unlock()
		der := x509.MarshalPKCS1PrivateKey(k)
		return k, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: der}), nil
	case "Ed25519":
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, nil, err
		}
		der, err := x509.MarshalPKCS8PrivateKey(priv)
		if err != nil {
			return nil, nil, err
		}
		return priv, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
	default: // ECDSA P-256
		curve := elliptic.P256()
		if keySize == 384 {
			curve = elliptic.P384()
		}
		k, err := ecdsa.GenerateKey(curve, rand.Reader)
		if err != nil {
			return nil, nil, err
		}
		der, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			return nil, nil, err
		}
		return k, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), nil
	}
}

// GenerateEd25519KeyPEM generates a fresh synthetic Ed25519 private key in PKCS#8 PEM format.
func GenerateEd25519KeyPEM() ([]byte, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// --- Pure Go ASN.1 PKCS#12 builders matching G1-Muster's parsePKCS12Certs ---

var (
	oidPKCS7Data         = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}
	oidPKCS7Encrypted    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 6}
	oidPKCS12CertBag     = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 12, 10, 1, 3}
	oidPKCS12X509CertBag = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 22, 1}
)

type pkcs12PFX struct {
	Version  int
	AuthSafe pkcs12ContentInfo
}

type pkcs12ContentInfo struct {
	ContentType asn1.ObjectIdentifier
	Content     asn1.RawValue `asn1:"explicit,optional,tag:0"`
}

type pkcs12SafeBag struct {
	BagID    asn1.ObjectIdentifier
	BagValue asn1.RawValue `asn1:"explicit,tag:0"`
}

type pkcs12CertBag struct {
	CertID    asn1.ObjectIdentifier
	CertValue []byte `asn1:"explicit,tag:0"`
}

// BuildUnencryptedPKCS12 encodes an X.509 certificate into a passwordless PKCS#12 PFX bundle.
func BuildUnencryptedPKCS12(certDER []byte) ([]byte, error) {
	cbBytes, err := asn1.Marshal(pkcs12CertBag{
		CertID:    oidPKCS12X509CertBag,
		CertValue: certDER,
	})
	if err != nil {
		return nil, err
	}
	bag := pkcs12SafeBag{
		BagID:    oidPKCS12CertBag,
		BagValue: asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: cbBytes},
	}
	safeContentsBytes, err := asn1.Marshal([]pkcs12SafeBag{bag})
	if err != nil {
		return nil, err
	}
	scOctet, err := asn1.Marshal(safeContentsBytes)
	if err != nil {
		return nil, err
	}
	ci := pkcs12ContentInfo{
		ContentType: oidPKCS7Data,
		Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: scOctet},
	}
	authSafeBytes, err := asn1.Marshal([]pkcs12ContentInfo{ci})
	if err != nil {
		return nil, err
	}
	asOctet, err := asn1.Marshal(authSafeBytes)
	if err != nil {
		return nil, err
	}
	pfx := pkcs12PFX{
		Version: 3,
		AuthSafe: pkcs12ContentInfo{
			ContentType: oidPKCS7Data,
			Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: asOctet},
		},
	}
	return asn1.Marshal(pfx)
}

// BuildEncryptedPKCS12Marker produces a valid ASN.1 PFX v3 structure whose content is
// marked encrypted (no plaintext cert bag) so Muster honestly classifies it as unknown.
func BuildEncryptedPKCS12Marker() ([]byte, error) {
	encPayload, err := asn1.Marshal([]byte("synthetic-encrypted-pkcs12-placeholder"))
	if err != nil {
		return nil, err
	}
	pfx := pkcs12PFX{
		Version: 3,
		AuthSafe: pkcs12ContentInfo{
			ContentType: oidPKCS7Encrypted,
			Content:     asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: encPayload},
		},
	}
	return asn1.Marshal(pfx)
}

// BuildKubeconfig renders a synthetic YAML kubeconfig with embedded base64 client cert.
func BuildKubeconfig(clusterName, userName string, clientCertPEM []byte) []byte {
	b64Cert := base64.StdEncoding.EncodeToString(clientCertPEM)
	return []byte(fmt.Sprintf(`# SYNTHETIC — Generated by G1 Estate Factory (local testing only)
apiVersion: v1
kind: Config
clusters:
- name: %s
  cluster:
    server: https://127.0.0.1:6443
users:
- name: %s
  user:
    client-certificate-data: %s
contexts:
- name: %s-ctx
  context:
    cluster: %s
    user: %s
current-context: %s-ctx
`, clusterName, userName, b64Cert, clusterName, clusterName, userName, clusterName))
}
