package security

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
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
	"time"

	"GOST-Manager/backend/utils"
)

// CertGenerateOptions specifies parameters for generating a self-signed CA or Server/Client certificate.
type CertGenerateOptions struct {
	CommonName   string   `json:"commonName"`
	Organization string   `json:"organization"`
	DNSNames     []string `json:"dnsNames"`
	IPAddresses  []string `json:"ipAddresses"`
	ValidDays    int      `json:"validDays"`
	IsCA         bool     `json:"isCa"`
	KeyType      string   `json:"keyType"` // "ecdsa" (default P-256) | "rsa" (2048)
}

// GeneratedCertPair holds PEM contents, file paths, and parsed metadata for a certificate.
type GeneratedCertPair struct {
	CertPEM     string
	KeyPEM      string
	CertFile    string
	KeyFile     string
	CommonName  string
	SANs        string
	Fingerprint string
	IsCA        bool
	NotBefore   time.Time
	NotAfter    time.Time
}

// GenerateSelfSignedCert creates an X.509 certificate + private key in pure Go and writes them into %APPDATA%\GOST-Manager\config\certs.
func GenerateSelfSignedCert(filePrefix string, opts CertGenerateOptions) (*GeneratedCertPair, error) {
	cn := strings.TrimSpace(opts.CommonName)
	if cn == "" {
		cn = "gost.local"
	}
	org := strings.TrimSpace(opts.Organization)
	if org == "" {
		org = "GOST Manager Studio"
	}
	days := opts.ValidDays
	if days <= 0 {
		days = 3650 // 10 years default for hassle-free local/private tunnels
	}

	var priv any
	var pub any
	var keyDER []byte
	var keyPEMBlockType string

	if strings.EqualFold(opts.KeyType, "rsa") {
		rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, fmt.Errorf("生成 RSA 私钥失败: %w", err)
		}
		priv = rsaKey
		pub = &rsaKey.PublicKey
		keyDER = x509.MarshalPKCS1PrivateKey(rsaKey)
		keyPEMBlockType = "RSA PRIVATE KEY"
	} else {
		ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("生成 ECDSA 私钥失败: %w", err)
		}
		priv = ecKey
		pub = &ecKey.PublicKey
		b, err := x509.MarshalECPrivateKey(ecKey)
		if err != nil {
			return nil, err
		}
		keyDER = b
		keyPEMBlockType = "EC PRIVATE KEY"
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, err
	}

	now := time.Now().Add(-5 * time.Minute)
	notAfter := now.Add(time.Duration(days) * 24 * time.Hour)

	var dnsNames []string
	var ipAddrs []net.IP
	seenDNS := make(map[string]bool)
	seenIP := make(map[string]bool)

	addHostOrIP := func(raw string) {
		v := strings.TrimSpace(raw)
		if v == "" {
			return
		}
		if ip := net.ParseIP(v); ip != nil {
			s := ip.String()
			if !seenIP[s] {
				seenIP[s] = true
				ipAddrs = append(ipAddrs, ip)
			}
		} else {
			if !seenDNS[v] {
				seenDNS[v] = true
				dnsNames = append(dnsNames, v)
			}
		}
	}

	addHostOrIP(cn)
	addHostOrIP("localhost")
	addHostOrIP("127.0.0.1")
	addHostOrIP("::1")
	for _, d := range opts.DNSNames {
		for _, part := range strings.Split(d, ",") {
			addHostOrIP(part)
		}
	}
	for _, ipStr := range opts.IPAddresses {
		for _, part := range strings.Split(ipStr, ",") {
			addHostOrIP(part)
		}
	}

	keyUsage := x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
	if opts.IsCA {
		keyUsage |= x509.KeyUsageCertSign | x509.KeyUsageCRLSign
	}

	tmpl := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   cn,
			Organization: []string{org},
		},
		NotBefore:             now,
		NotAfter:              notAfter,
		KeyUsage:              keyUsage,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  opts.IsCA,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddrs,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, pub, priv)
	if err != nil {
		return nil, fmt.Errorf("签发 X.509 证书失败: %w", err)
	}

	certPEMBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyPEMBytes := pem.EncodeToMemory(&pem.Block{Type: keyPEMBlockType, Bytes: keyDER})

	return WriteCertPairFiles(filePrefix, string(certPEMBytes), string(keyPEMBytes))
}

// WriteCertPairFiles validates a PEM certificate + private key pair, extracts metadata, and writes them to CertsDir.
func WriteCertPairFiles(filePrefix string, certPEM string, keyPEM string) (*GeneratedCertPair, error) {
	certPEM = strings.TrimSpace(certPEM)
	keyPEM = strings.TrimSpace(keyPEM)
	if certPEM == "" || keyPEM == "" {
		return nil, errors.New("证书内容 (PEM) 与私钥内容 (KEY) 均不能为空")
	}

	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil, errors.New("无效的 PEM 证书格式")
	}
	parsedCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析 X.509 证书失败: %w", err)
	}

	paths, err := utils.GetAppPaths()
	if err != nil {
		return nil, err
	}

	safePrefix := sanitizeCertFileName(filePrefix)
	var suffix [4]byte
	_, _ = rand.Read(suffix[:])
	baseName := fmt.Sprintf("%s_%s", safePrefix, hex.EncodeToString(suffix[:]))

	certFile := filepath.Join(paths.CertsDir, baseName+".crt")
	keyFile := filepath.Join(paths.CertsDir, baseName+".key")

	if err := os.WriteFile(certFile, []byte(certPEM+"\n"), 0600); err != nil {
		return nil, fmt.Errorf("写入证书文件失败: %w", err)
	}
	if err := os.WriteFile(keyFile, []byte(keyPEM+"\n"), 0600); err != nil {
		_ = os.Remove(certFile)
		return nil, fmt.Errorf("写入私钥文件失败: %w", err)
	}

	sum := sha256.Sum256(block.Bytes)
	fp := strings.ToUpper(hex.EncodeToString(sum[:8]))

	var sans []string
	sans = append(sans, parsedCert.DNSNames...)
	for _, ip := range parsedCert.IPAddresses {
		sans = append(sans, ip.String())
	}

	return &GeneratedCertPair{
		CertPEM:     certPEM,
		KeyPEM:      keyPEM,
		CertFile:    certFile,
		KeyFile:     keyFile,
		CommonName:  parsedCert.Subject.CommonName,
		SANs:        strings.Join(sans, ", "),
		Fingerprint: fp,
		IsCA:        parsedCert.IsCA,
		NotBefore:   parsedCert.NotBefore,
		NotAfter:    parsedCert.NotAfter,
	}, nil
}

func sanitizeCertFileName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "cert"
	}
	return out
}
