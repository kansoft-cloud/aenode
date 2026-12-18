package pki

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidCSR    = errors.New("invalid certificate signing request")
	ErrNotECDSAP256  = errors.New("public key must be ECDSA P-256")
	ErrNotInitialized = errors.New("ca is not initialized")
)

type SignedCert struct {
	ClientCertPEM string
	CACertPEM     string
	Serial        string
	Fingerprint   string
	NotBefore     time.Time
	NotAfter      time.Time
}

type CA struct {
	mu        sync.RWMutex
	dir       string
	caCert    *x509.Certificate
	caKey     *ecdsa.PrivateKey
	caCertPEM string
}

func NewCA(dir string) (*CA, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create pki directory %s: %w", dir, err)
	}

	ca := &CA{dir: dir}
	certPath := filepath.Join(dir, "ca.crt")
	keyPath := filepath.Join(dir, "ca.key")

	if fileExists(certPath) && fileExists(keyPath) {
		if err := ca.load(certPath, keyPath); err != nil {
			return nil, fmt.Errorf("load ca: %w", err)
		}
	} else {
		if err := ca.generate(certPath, keyPath); err != nil {
			return nil, fmt.Errorf("generate ca: %w", err)
		}
	}

	return ca, nil
}

func (c *CA) CACertPEM() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.caCertPEM
}

func (c *CA) EnsureServerCert(serverID string) (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.caCert == nil || c.caKey == nil {
		return nil, ErrNotInitialized
	}

	certPath := filepath.Join(c.dir, "server.crt")
	keyPath := filepath.Join(c.dir, "server.key")

	if fileExists(certPath) && fileExists(keyPath) {
		pair, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err == nil {
			return &pair, nil
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate server key: %w", err)
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, fmt.Errorf("generate server serial: %w", err)
	}

	commonName := serverID
	if strings.TrimSpace(commonName) == "" {
		commonName = "node.local"
	}

	dnsNames := []string{"localhost", "node.local", "*.local"}
	if strings.TrimSpace(serverID) != "" {
		dnsNames = append(dnsNames, serverID)
	}

	ipAddresses := []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("::1"),
	}

	now := time.Now().UTC()
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   commonName,
			Organization: []string{"Automation Engine"},
		},
		DNSNames:              dnsNames,
		IPAddresses:           ipAddresses,
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  false,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, c.caCert, &key.PublicKey, c.caKey)
	if err != nil {
		return nil, fmt.Errorf("create server cert: %w", err)
	}

	certPEMBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	})

	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("marshal server key: %w", err)
	}
	keyPEMBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: keyDER,
	})

	if err := os.WriteFile(certPath, certPEMBytes, 0644); err != nil {
		return nil, fmt.Errorf("write server.crt: %w", err)
	}
	if err := os.WriteFile(keyPath, keyPEMBytes, 0600); err != nil {
		return nil, fmt.Errorf("write server.key: %w", err)
	}

	pair, err := tls.X509KeyPair(certPEMBytes, keyPEMBytes)
	if err != nil {
		return nil, fmt.Errorf("load created server key pair: %w", err)
	}

	return &pair, nil
}

func (c *CA) ServerTLSConfig(serverID string) (*tls.Config, error) {
	serverCert, err := c.EnsureServerCert(serverID)
	if err != nil {
		return nil, err
	}

	c.mu.RLock()
	caPEM := c.caCertPEM
	c.mu.RUnlock()

	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM([]byte(caPEM)) {
		return nil, errors.New("failed to append CA cert to client CA pool")
	}

	return &tls.Config{
		Certificates: []tls.Certificate{*serverCert},
		ClientAuth:   tls.VerifyClientCertIfGiven,
		ClientCAs:    caPool,
		MinVersion:   tls.VersionTLS12,
	}, nil
}

func (c *CA) SignCSR(csrPEM string, controllerID string, ttl time.Duration) (*SignedCert, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.caCert == nil || c.caKey == nil {
		return nil, ErrNotInitialized
	}

	block, _ := pem.Decode([]byte(csrPEM))
	if block == nil || (block.Type != "CERTIFICATE REQUEST" && block.Type != "NEW CERTIFICATE REQUEST") {
		return nil, ErrInvalidCSR
	}

	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCSR, err)
	}

	if err := csr.CheckSignature(); err != nil {
		return nil, fmt.Errorf("csr signature invalid: %w", err)
	}

	pubKey, ok := csr.PublicKey.(*ecdsa.PublicKey)
	if !ok || pubKey.Curve != elliptic.P256() {
		return nil, ErrNotECDSAP256
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}

	now := time.Now().UTC()
	if ttl <= 0 {
		ttl = 365 * 24 * time.Hour // 1 year
	}
	notBefore := now.Add(-5 * time.Minute)
	notAfter := now.Add(ttl)

	subjectCommonName := "controller"
	if strings.TrimSpace(controllerID) != "" {
		subjectCommonName = controllerID
	}

	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   subjectCommonName,
			Organization: []string{"Automation Engine"},
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  false,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, c.caCert, csr.PublicKey, c.caKey)
	if err != nil {
		return nil, fmt.Errorf("sign certificate: %w", err)
	}

	clientCertPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	}))

	fingerprintBytes := sha256.Sum256(certDER)
	fingerprintHex := strings.ToLower(hex.EncodeToString(fingerprintBytes[:]))

	return &SignedCert{
		ClientCertPEM: clientCertPEM,
		CACertPEM:     c.caCertPEM,
		Serial:        strings.ToLower(serial.Text(16)),
		Fingerprint:   fingerprintHex,
		NotBefore:     notBefore,
		NotAfter:      notAfter,
	}, nil
}

func (c *CA) load(certPath, keyPath string) error {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return err
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}

	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		return errors.New("invalid ca cert pem")
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return err
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return errors.New("invalid ca key pem")
	}
	key, err := x509.ParseECPrivateKey(keyBlock.Bytes)
	if err != nil {
		return err
	}

	c.caCert = cert
	c.caKey = key
	c.caCertPEM = string(certPEM)
	return nil
}

func (c *CA) generate(certPath, keyPath string) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("generate ca key: %w", err)
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return fmt.Errorf("generate ca serial: %w", err)
	}

	now := time.Now().UTC()
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   "Automation Engine Root CA",
			Organization: []string{"Automation Engine"},
		},
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(10 * 365 * 24 * time.Hour), // 10 years
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("create ca cert: %w", err)
	}

	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return fmt.Errorf("parse generated ca cert: %w", err)
	}

	certPEMBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	})

	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return fmt.Errorf("marshal ca key: %w", err)
	}
	keyPEMBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: keyDER,
	})

	if err := os.WriteFile(certPath, certPEMBytes, 0644); err != nil {
		return fmt.Errorf("write ca.crt: %w", err)
	}
	if err := os.WriteFile(keyPath, keyPEMBytes, 0600); err != nil {
		return fmt.Errorf("write ca.key: %w", err)
	}

	c.caCert = cert
	c.caKey = key
	c.caCertPEM = string(certPEMBytes)
	return nil
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
