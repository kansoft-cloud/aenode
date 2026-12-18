package pki

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"os"
	"testing"
	"time"
)

func TestPKI_GenerateAndSign(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "pki_test_*")
	if err != nil {
		t.Fatalf("temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	ca, err := NewCA(tempDir)
	if err != nil {
		t.Fatalf("NewCA failed: %v", err)
	}
	if ca.CACertPEM() == "" {
		t.Fatal("CACertPEM is empty")
	}

	// Generate client key and CSR
	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("client key: %v", err)
	}
	csrTemplate := &x509.CertificateRequest{
		Subject: pkix.Name{CommonName: "controller"},
	}
	csrDER, err := x509.CreateCertificateRequest(rand.Reader, csrTemplate, clientKey)
	if err != nil {
		t.Fatalf("create csr: %v", err)
	}
	csrPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE REQUEST",
		Bytes: csrDER,
	}))

	// Sign CSR
	signed, err := ca.SignCSR(csrPEM, "ctrl-123", 24*time.Hour)
	if err != nil {
		t.Fatalf("SignCSR failed: %v", err)
	}

	if signed.ClientCertPEM == "" {
		t.Fatal("ClientCertPEM is empty")
	}
	if signed.Fingerprint == "" {
		t.Fatal("Fingerprint is empty")
	}
	if signed.Serial == "" {
		t.Fatal("Serial is empty")
	}

	// Verify the signed cert parses and validates against CA
	block, _ := pem.Decode([]byte(signed.ClientCertPEM))
	if block == nil {
		t.Fatal("failed to decode signed cert pem")
	}
	leafCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse leaf: %v", err)
	}

	roots := x509.NewCertPool()
	roots.AddCert(ca.caCert)

	opts := x509.VerifyOptions{
		Roots:     roots,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	if _, err := leafCert.Verify(opts); err != nil {
		t.Fatalf("verify signed cert against ca failed: %v", err)
	}

	// Test EnsureServerCert and ServerTLSConfig
	tlsCfg, err := ca.ServerTLSConfig("srv-node-1")
	if err != nil {
		t.Fatalf("ServerTLSConfig failed: %v", err)
	}
	if len(tlsCfg.Certificates) == 0 {
		t.Fatal("no certificates in TLS config")
	}
	if tlsCfg.ClientCAs == nil {
		t.Fatal("ClientCAs is nil in TLS config")
	}
}
