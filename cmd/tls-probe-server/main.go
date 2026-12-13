package main

import (
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

type serverConfig struct {
	Listen           string   `json:"listen"`
	CertFile         string   `json:"cert_file"`
	KeyFile          string   `json:"key_file"`
	MinTLSVersion    string   `json:"min_tls_version"`
	CurvePreferences []string `json:"curve_preferences"`
	Role             string   `json:"role"`
}

func main() {
	cfgPath := flag.String("config", "/config/tls.json", "path to TLS server JSON config")
	flag.Parse()

	raw, err := os.ReadFile(*cfgPath)
	if err != nil {
		log.Fatalf("read config %s: %v", *cfgPath, err)
	}
	var cfg serverConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Fatalf("parse config: %v", err)
	}
	if cfg.Listen == "" {
		cfg.Listen = ":8443"
	}

	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		log.Fatalf("load keypair: %v", err)
	}

	minVer := parseTLSVersion(cfg.MinTLSVersion)
	curves := parseCurves(cfg.CurvePreferences)
	maxVer := uint16(tls.VersionTLS13)

	tlsCfg := &tls.Config{
		Certificates:     []tls.Certificate{cert},
		MinVersion:       minVer,
		MaxVersion:       maxVer,
		CurvePreferences: curves,
	}

	ln, err := tls.Listen("tcp", cfg.Listen, tlsCfg)
	if err != nil {
		log.Fatalf("listen %s: %v", cfg.Listen, err)
	}
	log.Printf("SYNTHETIC G1 Estate Factory TLS server (%s) listening on %s (min=%s, curves=%v)",
		cfg.Role, cfg.Listen, cfg.MinTLSVersion, cfg.CurvePreferences)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleConn(conn, cfg.Role)
	}
}

func handleConn(conn net.Conn, role string) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	tc, ok := conn.(*tls.Conn)
	if ok {
		if err := tc.Handshake(); err != nil {
			return
		}
	}
	// Drain a small request if sent and return a minimal synthetic HTTP 200 response
	buf := make([]byte, 512)
	_, _ = conn.Read(buf)
	body := fmt.Sprintf("SYNTHETIC G1 Estate Factory endpoint (%s)\n", role)
	_, _ = io.WriteString(conn, fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body))
}

func parseTLSVersion(s string) uint16 {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "TLSV1.0", "TLS1.0", "1.0":
		return tls.VersionTLS10
	case "TLSV1.1", "TLS1.1", "1.1":
		return tls.VersionTLS11
	case "TLSV1.3", "TLS1.3", "1.3":
		return tls.VersionTLS13
	default:
		return tls.VersionTLS12
	}
}

func parseCurves(names []string) []tls.CurveID {
	var out []tls.CurveID
	for _, n := range names {
		switch strings.ToUpper(strings.TrimSpace(n)) {
		case "X25519MLKEM768":
			out = append(out, tls.X25519MLKEM768)
		case "X25519":
			out = append(out, tls.X25519)
		case "P-256", "P256", "PRIME256V1":
			out = append(out, tls.CurveP256)
		case "P-384", "P384", "SECP384R1":
			out = append(out, tls.CurveP384)
		case "P-521", "P521":
			out = append(out, tls.CurveP521)
		}
	}
	if len(out) == 0 {
		return []tls.CurveID{tls.X25519, tls.CurveP256}
	}
	return out
}
