package engine_test

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"GOST-Manager/backend/engine"
	"GOST-Manager/backend/models"
	"GOST-Manager/backend/network"
	"GOST-Manager/backend/security"
	"GOST-Manager/backend/utils"

	"golang.org/x/crypto/ssh"
)

type hopTracker struct {
	mu   sync.Mutex
	hops []string
}

func (ht *hopTracker) Record(name string) {
	ht.mu.Lock()
	defer ht.mu.Unlock()
	ht.hops = append(ht.hops, name)
}

func (ht *hopTracker) Reset() {
	ht.mu.Lock()
	defer ht.mu.Unlock()
	ht.hops = nil
}

func (ht *hopTracker) Snapshot() []string {
	ht.mu.Lock()
	defer ht.mu.Unlock()
	out := make([]string, len(ht.hops))
	copy(out, ht.hops)
	return out
}

// startMockSOCKS5Server starts a real RFC1928 + RFC1929 SOCKS5 proxy server.
func startMockSOCKS5Server(t *testing.T, wantUser, wantPass string, tracker *hopTracker, tag string) (string, int, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen socks5: %v", err)
	}

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				var hdr [2]byte
				if _, err := io.ReadFull(c, hdr[:]); err != nil || hdr[0] != 0x05 {
					return
				}
				methods := make([]byte, int(hdr[1]))
				if _, err := io.ReadFull(c, methods); err != nil {
					return
				}

				if wantUser != "" {
					_, _ = c.Write([]byte{0x05, 0x02})
					var ver [1]byte
					if _, err := io.ReadFull(c, ver[:]); err != nil || ver[0] != 0x01 {
						return
					}
					var ulen [1]byte
					_, _ = io.ReadFull(c, ulen[:])
					u := make([]byte, int(ulen[0]))
					_, _ = io.ReadFull(c, u)
					var plen [1]byte
					_, _ = io.ReadFull(c, plen[:])
					p := make([]byte, int(plen[0]))
					_, _ = io.ReadFull(c, p)
					if string(u) != wantUser || string(p) != wantPass {
						_, _ = c.Write([]byte{0x01, 0x01})
						return
					}
					_, _ = c.Write([]byte{0x01, 0x00})
				} else {
					_, _ = c.Write([]byte{0x05, 0x00})
				}

				// Read SOCKS5 request
				var reqHdr [4]byte
				if _, err := io.ReadFull(c, reqHdr[:]); err != nil {
					return
				}
				if reqHdr[1] != 0x01 { // CONNECT
					_, _ = c.Write([]byte{0x05, 0x07, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
					return
				}
				var dstHost string
				switch reqHdr[3] {
				case 0x01:
					var ip4 [4]byte
					_, _ = io.ReadFull(c, ip4[:])
					dstHost = net.IP(ip4[:]).String()
				case 0x03:
					var dlen [1]byte
					_, _ = io.ReadFull(c, dlen[:])
					dom := make([]byte, int(dlen[0]))
					_, _ = io.ReadFull(c, dom)
					dstHost = string(dom)
				case 0x04:
					var ip6 [16]byte
					_, _ = io.ReadFull(c, ip6[:])
					dstHost = net.IP(ip6[:]).String()
				default:
					return
				}
				var portBuf [2]byte
				_, _ = io.ReadFull(c, portBuf[:])
				dstPort := int(binary.BigEndian.Uint16(portBuf[:]))

				targetAddr := net.JoinHostPort(dstHost, strconv.Itoa(dstPort))
				up, err := net.DialTimeout("tcp", targetAddr, 5*time.Second)
				if err != nil {
					_, _ = c.Write([]byte{0x05, 0x04, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
					return
				}
				defer up.Close()

				if tracker != nil {
					tracker.Record(tag)
				}
				_, _ = c.Write([]byte{0x05, 0x00, 0x00, 0x01, 127, 0, 0, 1, 0, 0})

				done := make(chan struct{}, 2)
				go func() { _, _ = io.Copy(up, c); done <- struct{}{} }()
				go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
				<-done
			}(conn)
		}
	}()

	tcpAddr := ln.Addr().(*net.TCPAddr)
	return "127.0.0.1", tcpAddr.Port, func() { _ = ln.Close() }
}

// startMockHTTPConnectServer starts an HTTP or HTTPS CONNECT proxy server.
func startMockHTTPConnectServer(t *testing.T, useTLS bool, wantUser, wantPass string, tracker *hopTracker, tag string) (string, int, func()) {
	t.Helper()
	var ln net.Listener
	var err error
	if useTLS {
		cert := generateSelfSignedCert(t)
		ln, err = tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
			Certificates: []tls.Certificate{cert},
		})
	} else {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		t.Fatalf("listen http connect: %v", err)
	}

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				br := bufio.NewReader(c)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				if wantUser != "" {
					expected := "Basic " + base64.StdEncoding.EncodeToString([]byte(wantUser+":"+wantPass))
					if req.Header.Get("Proxy-Authorization") != expected {
						_, _ = c.Write([]byte("HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic realm=\"proxy\"\r\nContent-Length: 0\r\n\r\n"))
						return
					}
				}
				if req.Method != http.MethodConnect {
					_, _ = c.Write([]byte("HTTP/1.1 405 Method Not Allowed\r\nContent-Length: 0\r\n\r\n"))
					return
				}
				up, err := net.DialTimeout("tcp", req.Host, 5*time.Second)
				if err != nil {
					_, _ = c.Write([]byte("HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\n\r\n"))
					return
				}
				defer up.Close()

				if tracker != nil {
					tracker.Record(tag)
				}
				_, _ = c.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

				// Flush any buffered bytes already read by bufio.Reader
				if br.Buffered() > 0 {
					buf := make([]byte, br.Buffered())
					n, _ := br.Read(buf)
					_, _ = up.Write(buf[:n])
				}

				done := make(chan struct{}, 2)
				go func() { _, _ = io.Copy(up, c); done <- struct{}{} }()
				go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
				<-done
			}(conn)
		}
	}()

	port := ln.Addr().(*net.TCPAddr).Port
	return "127.0.0.1", port, func() { _ = ln.Close() }
}

type directTCPIP PayloadSSHForward

type PayloadSSHForward struct {
	DestHost   string
	DestPort   uint32
	OriginHost string
	OriginPort uint32
}

// startMockOpenSSHServer starts a standard OpenSSH-compatible server supporting password & Ed25519 key auth + direct-tcpip forwarding.
func startMockOpenSSHServer(t *testing.T, wantUser, wantPass string, allowedPubKey ssh.PublicKey, allowForward bool, tracker *hopTracker, tag string) (string, int, string, func()) {
	t.Helper()
	_, hostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen host key: %v", err)
	}
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}

	sshCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == wantUser && wantPass != "" && string(pass) == wantPass {
				return nil, nil
			}
			return nil, fmt.Errorf("password rejected")
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if c.User() == wantUser && allowedPubKey != nil && string(key.Marshal()) == string(allowedPubKey.Marshal()) {
				return nil, nil
			}
			return nil, fmt.Errorf("pubkey rejected")
		},
	}
	sshCfg.AddHostKey(hostSigner)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh: %v", err)
	}

	go func() {
		for {
			rawConn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(nc net.Conn) {
				defer nc.Close()
				_, chans, reqs, err := ssh.NewServerConn(nc, sshCfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)

				for newCh := range chans {
					if newCh.ChannelType() != "direct-tcpip" {
						_ = newCh.Reject(ssh.UnknownChannelType, "unknown channel type")
						continue
					}
					if !allowForward {
						_ = newCh.Reject(ssh.Prohibited, "open failed: administratively prohibited: AllowTcpForwarding is disabled")
						continue
					}
					var fwd PayloadSSHForward
					if err := ssh.Unmarshal(newCh.ExtraData(), &fwd); err != nil {
						_ = newCh.Reject(ssh.ConnectionFailed, err.Error())
						continue
					}
					targetAddr := net.JoinHostPort(fwd.DestHost, strconv.Itoa(int(fwd.DestPort)))
					up, err := net.DialTimeout("tcp", targetAddr, 5*time.Second)
					if err != nil {
						_ = newCh.Reject(ssh.ConnectionFailed, err.Error())
						continue
					}
					ch, chReqs, err := newCh.Accept()
					if err != nil {
						_ = up.Close()
						continue
					}
					go ssh.DiscardRequests(chReqs)

					if tracker != nil {
						tracker.Record(tag)
					}

					go func(sshCh ssh.Channel, tcpUp net.Conn) {
						defer sshCh.Close()
						defer tcpUp.Close()
						done := make(chan struct{}, 2)
						go func() { _, _ = io.Copy(tcpUp, sshCh); done <- struct{}{} }()
						go func() { _, _ = io.Copy(sshCh, tcpUp); done <- struct{}{} }()
						<-done
					}(ch, up)
				}
			}(rawConn)
		}
	}()

	port := ln.Addr().(*net.TCPAddr).Port
	fp := ssh.FingerprintSHA256(hostSigner.PublicKey())
	return "127.0.0.1", port, fp, func() { _ = ln.Close() }
}

func generateEd25519PEM(t *testing.T) (string, ssh.PublicKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519 gen: %v", err)
	}
	pemBlock, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatalf("marshal ssh priv: %v", err)
	}
	pemBytes := pem.EncodeToMemory(pemBlock)
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatalf("new pub: %v", err)
	}
	return string(pemBytes), sshPub
}

func generateSelfSignedCert(t *testing.T) tls.Certificate {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa gen: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1001),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-1 * time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("x509 keypair: %v", err)
	}
	return cert
}

func startMockTargetWebsite(t *testing.T, simulatedExitIP string) (string, string, func()) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":      true,
			"message": "reached target website via GOST v3 chain",
		})
	})
	mux.HandleFunc("/ip", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"query":      simulatedExitIP,
			"country":    "Singapore",
			"regionName": "Central Singapore",
			"city":       "Singapore",
			"isp":        "Simulated Multi-Hop Exit ISP",
		})
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen target web: %v", err)
	}
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", ln.Addr().(*net.TCPAddr).Port)
	return baseURL + "/ok", baseURL + "/ip", func() { _ = srv.Close() }
}

func TestPriority1_RealGostV3MultiHopChainsAndSecurity(t *testing.T) {
	tempDir := t.TempDir()
	utils.SetBaseDirOverride(tempDir)
	defer func() {
		utils.GetLogger().Close()
		utils.SetBaseDirOverride("")
	}()

	// 1. Verify DPAPI encryption & log credential scrubbing
	t.Run("DPAPI_And_Log_Sanitization", func(t *testing.T) {
		secretPass := "Sup3rS3cretP@ssw0rd!2026"
		enc, err := security.EncryptString(secretPass)
		if err != nil {
			t.Fatalf("DPAPI encrypt failed: %v", err)
		}
		if strings.Contains(enc, secretPass) {
			t.Fatalf("encrypted output leaked plaintext!")
		}
		dec, err := security.DecryptString(enc)
		if err != nil {
			t.Fatalf("DPAPI decrypt failed: %v", err)
		}
		if dec != secretPass {
			t.Fatalf("decrypted mismatch: got %q want %q", dec, secretPass)
		}
		sanitized := utils.GetLogger().Sanitize("connecting with secret " + secretPass + " now")
		if strings.Contains(sanitized, secretPass) {
			t.Fatalf("logger failed to redact secret: %s", sanitized)
		}
	})

	// 2. Extract embedded gost.exe v3 binary
	gostPath, err := engine.EnsureGostBinary("")
	if err != nil {
		t.Fatalf("EnsureGostBinary failed: %v", err)
	}
	ver := engine.GetGostVersion(gostPath)
	t.Logf("Verified embedded GOST v3 binary: %s (%s)", gostPath, ver)

	// 3. Spin up real protocol servers & target website
	tracker := &hopTracker{}
	targetURL, ipLookupURL, closeWeb := startMockTargetWebsite(t, "203.0.113.88")
	defer closeWeb()

	socksHost, socksPort, closeSocks := startMockSOCKS5Server(t, "alice", "socks-pass-123", tracker, "VPS-A:SOCKS5")
	defer closeSocks()

	privKeyPEM, pubKey := generateEd25519PEM(t)
	sshHost, sshPort, sshFP, closeSSH := startMockOpenSSHServer(t, "ubuntu", "ssh-pass-456", pubKey, true, tracker, "VPS-B:SSH")
	defer closeSSH()

	_, sshNoFwdPort, _, closeSSHNoFwd := startMockOpenSSHServer(t, "ubuntu", "ssh-pass-456", pubKey, false, nil, "VPS-NOFWD")
	defer closeSSHNoFwd()

	httpHost, httpPort, closeHTTP := startMockHTTPConnectServer(t, false, "bob", "http-pass-789", tracker, "VPS-C:HTTP_CONNECT")
	defer closeHTTP()

	httpsHost, httpsPort, closeHTTPS := startMockHTTPConnectServer(t, true, "carol", "https-pass-999", tracker, "VPS-D:HTTPS_CONNECT")
	defer closeHTTPS()

	nodeSocks5 := &models.DecryptedNode{
		Node: models.Node{
			ID:       1,
			Name:     "VPS-A-SOCKS5",
			Protocol: models.ProtocolSOCKS5,
			Host:     socksHost,
			Port:     socksPort,
			Username: "alice",
		},
		PlainPassword: "socks-pass-123",
	}

	nodeSSHPass := &models.DecryptedNode{
		Node: models.Node{
			ID:       2,
			Name:     "VPS-B-SSH-Pass",
			Protocol: models.ProtocolSSH,
			SSHMode:  models.SSHModeOpenSSH,
			Host:     sshHost,
			Port:     sshPort,
			Username: "ubuntu",
			HostKey:  sshFP, // Also tests SHA256 hostKey pinning!
		},
		PlainPassword: "ssh-pass-456",
	}

	nodeSSHKey := &models.DecryptedNode{
		Node: models.Node{
			ID:       3,
			Name:     "VPS-B-SSH-Key",
			Protocol: models.ProtocolSSH,
			SSHMode:  models.SSHModeOpenSSH,
			Host:     sshHost,
			Port:     sshPort,
			Username: "ubuntu",
		},
		PlainPrivateKey: privKeyPEM,
	}

	nodeHTTP := &models.DecryptedNode{
		Node: models.Node{
			ID:       4,
			Name:     "VPS-C-HTTP",
			Protocol: models.ProtocolHTTP,
			Host:     httpHost,
			Port:     httpPort,
			Username: "bob",
		},
		PlainPassword: "http-pass-789",
	}

	nodeHTTPS := &models.DecryptedNode{
		Node: models.Node{
			ID:         5,
			Name:       "VPS-D-HTTPS",
			Protocol:   models.ProtocolHTTPS,
			Host:       httpsHost,
			Port:       httpsPort,
			Username:   "carol",
			SkipVerify: true,
		},
		PlainPassword: "https-pass-999",
	}

	ctx := context.Background()

	// Section 8.4 Case 1: SOCKS5 Single Node
	t.Run("SingleNode_SOCKS5", func(t *testing.T) {
		tracker.Reset()
		res := network.TestSingleNode(ctx, nodeSocks5, targetURL, ipLookupURL, gostPath)
		if !res.Success || res.ExitIP != "203.0.113.88" {
			t.Fatalf("SOCKS5 single node failed: %+v", res)
		}
		t.Logf("SOCKS5 single node OK: latency=%dms exitIP=%s", res.LatencyMs, res.ExitIP)
	})

	// Section 8.4 Case 2: HTTP & HTTPS CONNECT Single Nodes
	t.Run("SingleNode_HTTP_And_HTTPS_Connect", func(t *testing.T) {
		resHTTP := network.TestSingleNode(ctx, nodeHTTP, targetURL, ipLookupURL, gostPath)
		if !resHTTP.Success || resHTTP.ExitIP != "203.0.113.88" {
			t.Fatalf("HTTP single node failed: %+v", resHTTP)
		}
		resHTTPS := network.TestSingleNode(ctx, nodeHTTPS, targetURL, ipLookupURL, gostPath)
		if !resHTTPS.Success || resHTTPS.ExitIP != "203.0.113.88" {
			t.Fatalf("HTTPS CONNECT single node failed: %+v", resHTTPS)
		}
	})

	// Section 8.4 Case 3: SSH Single Node (both Password + HostKey Pinning AND Ed25519 Private Key)
	t.Run("SingleNode_SSH_Password_And_PrivateKey", func(t *testing.T) {
		resPass := network.TestSingleNode(ctx, nodeSSHPass, targetURL, ipLookupURL, gostPath)
		if !resPass.Success || resPass.ExitIP != "203.0.113.88" {
			t.Fatalf("SSH password node failed: %+v", resPass)
		}
		resKey := network.TestSingleNode(ctx, nodeSSHKey, targetURL, ipLookupURL, gostPath)
		if !resKey.Success || resKey.ExitIP != "203.0.113.88" {
			t.Fatalf("SSH private-key node failed: %+v", resKey)
		}
	})

	// Section 8.2 & 8.4 Diagnostic Requirement: SSH with AllowTcpForwarding disabled MUST report clear reason!
	t.Run("SSH_ForwardingDisabled_ClearDiagnostic", func(t *testing.T) {
		badSSH := &models.DecryptedNode{
			Node: models.Node{
				ID:       99,
				Name:     "SSH-NoForwarding",
				Protocol: models.ProtocolSSH,
				SSHMode:  models.SSHModeOpenSSH,
				Host:     "127.0.0.1",
				Port:     sshNoFwdPort,
				Username: "ubuntu",
			},
			PlainPassword: "ssh-pass-456",
		}
		res := network.TestSingleNode(ctx, badSSH, targetURL, ipLookupURL, gostPath)
		if res.Success {
			t.Fatalf("expected SSH without AllowTcpForwarding to fail proxy check, got success!")
		}
		if !res.TCPOK || !res.AuthOK || !strings.Contains(res.ErrorMsg, "端口转发") {
			t.Fatalf("expected clear diagnostic about TCP forwarding disabled, got: %+v", res)
		}
		t.Logf("Verified clear SSH forwarding diagnostic: %s", res.ErrorMsg)
	})

	// Section 8.4 Case 4: SOCKS5 -> HTTP
	t.Run("Chain_SOCKS5_To_HTTP", func(t *testing.T) {
		tracker.Reset()
		res := network.TestChainEndToEnd(ctx, 10, "SOCKS5->HTTP", []*models.DecryptedNode{nodeSocks5, nodeHTTP}, targetURL, ipLookupURL, gostPath)
		if !res.Success || res.ExitIP != "203.0.113.88" {
			t.Fatalf("SOCKS5->HTTP failed: %+v", res)
		}
		hops := tracker.Snapshot()
		if len(hops) < 2 || hops[0] != "VPS-A:SOCKS5" || hops[1] != "VPS-C:HTTP_CONNECT" {
			t.Fatalf("unexpected hop order: %v", hops)
		}
	})

	// Section 8.4 Case 5: SOCKS5 -> SSH
	t.Run("Chain_SOCKS5_To_SSH", func(t *testing.T) {
		tracker.Reset()
		res := network.TestChainEndToEnd(ctx, 11, "SOCKS5->SSH", []*models.DecryptedNode{nodeSocks5, nodeSSHKey}, targetURL, ipLookupURL, gostPath)
		if !res.Success || res.ExitIP != "203.0.113.88" {
			t.Fatalf("SOCKS5->SSH failed: %+v", res)
		}
		hops := tracker.Snapshot()
		if len(hops) < 2 || hops[0] != "VPS-A:SOCKS5" || hops[1] != "VPS-B:SSH" {
			t.Fatalf("unexpected hop order: %v", hops)
		}
	})

	// Section 8.1, 8.4 & 12 Core Priority: Windows -> SOCKS5 -> SSH -> HTTP CONNECT -> Target Website (plus GostManager Start/Stop & HTTP+SOCKS5 local listeners!)
	t.Run("FullEngine_SOCKS5_To_SSH_To_HTTPConnect_StartAndStop", func(t *testing.T) {
		tracker.Reset()
		localSocksPort, _ := engine.AllocateFreeLocalPort()
		localHTTPPort, _ := engine.AllocateFreeLocalPort()

		chain := &models.ProxyChain{
			ID:           100,
			Name:         "3-Hop-Mixed-Chain",
			LocalHost:    "127.0.0.1",
			LocalPort:    localSocksPort,
			HTTPHost:     "127.0.0.1",
			HTTPPort:     localHTTPPort,
			EnableSOCKS5: true,
			EnableHTTP:   true,
		}
		ordered := []*models.DecryptedNode{nodeSocks5, nodeSSHKey, nodeHTTP}

		gm := engine.GetGostManager()
		status, err := gm.StartChain(chain, ordered, &models.AppSettings{
			GostPath: gostPath,
			LogLevel: "info",
		})
		if err != nil {
			t.Fatalf("GostManager.StartChain failed: %v", err)
		}
		defer func() { _ = gm.Stop() }()

		if !status.Running || status.PID <= 0 {
			t.Fatalf("expected running GOST PID > 0, got %+v", status)
		}

		// 1) Test via local SOCKS5 listener
		socksClient, err := network.NewSOCKS5HTTPClient(status.Socks5Listen, 10*time.Second)
		if err != nil {
			t.Fatalf("NewSOCKS5HTTPClient: %v", err)
		}
		resp, err := socksClient.Get(targetURL)
		if err != nil {
			t.Fatalf("GET via local SOCKS5 failed: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK via SOCKS5, got %d", resp.StatusCode)
		}

		hops := tracker.Snapshot()
		t.Logf("3-Hop traversal sequence verified: %v", hops)
		if len(hops) != 3 || hops[0] != "VPS-A:SOCKS5" || hops[1] != "VPS-B:SSH" || hops[2] != "VPS-C:HTTP_CONNECT" {
			t.Fatalf("strict hop order violated! got %v, want [VPS-A:SOCKS5 VPS-B:SSH VPS-C:HTTP_CONNECT]", hops)
		}

		// 2) Test via local HTTP proxy listener as well!
		proxyURL, _ := url.Parse("http://" + status.HTTPListen)
		httpProxyClient := &http.Client{
			Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
			Timeout:   10 * time.Second,
		}
		resp2, err := httpProxyClient.Get(ipLookupURL)
		if err != nil {
			t.Fatalf("GET via local HTTP listener failed: %v", err)
		}
		body2, _ := io.ReadAll(resp2.Body)
		_ = resp2.Body.Close()
		if !strings.Contains(string(body2), "203.0.113.88") {
			t.Fatalf("unexpected body via local HTTP proxy: %s", string(body2))
		}

		// Wait 1.2s so pollStatsLoop collects live byte metrics from GOST v3 API
		time.Sleep(1200 * time.Millisecond)
		liveStatus := gm.GetStatus(gostPath)
		t.Logf("Live GOST stats: PID=%d Upload=%dB Download=%dB TotalConns=%d",
			liveStatus.PID, liveStatus.UploadBytes, liveStatus.DownloadBytes, liveStatus.TotalConns)
		if liveStatus.UploadBytes == 0 || liveStatus.DownloadBytes == 0 || liveStatus.TotalConns < 2 {
			t.Fatalf("expected non-zero live traffic stats from GOST API, got %+v", liveStatus)
		}

		// Stop GOST and verify PID stops cleanly
		if err := gm.Stop(); err != nil {
			t.Fatalf("GostManager.Stop failed: %v", err)
		}
		if gm.IsRunning() {
			t.Fatalf("expected GostManager to be stopped")
		}
	})
}
