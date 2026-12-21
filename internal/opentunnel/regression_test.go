package opentunnel

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

func keyPEM(t *testing.T, key *ecdsa.PrivateKey) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

func selfSignedIdentity(t *testing.T, dnsNames []string) *identity {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: dnsNames, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return &identity{ID: "demo", Hostname: "demo.test", key: keyPEM(t, key), certificate: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}
}

func TestCertificatePEMShapesAndNormalizedStorage(t *testing.T) {
	r := newRelay(t)
	c := newTestClient(t, r)
	value, _, err := c.ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cert, err := c.store.read("certificate.pem"); err != nil || !bytes.HasSuffix(cert, []byte("\n")) {
		t.Fatalf("stored certificate is not newline-terminated: %v", err)
	}
	if chain, err := c.store.read("chain.pem"); err != nil || len(chain) == 0 || !bytes.HasSuffix(chain, []byte("\n")) {
		t.Fatalf("stored chain is empty or not newline-terminated: %v", err)
	}
	for name, mutate := range map[string]func(*identity){
		"trimmed cert and chain": func(v *identity) { v.certificate, v.chain = bytes.TrimSpace(v.certificate), bytes.TrimSpace(v.chain) },
		"empty chain":            func(v *identity) { v.chain = nil },
		"extra newlines": func(v *identity) {
			v.certificate = append(v.certificate, '\n')
			v.chain = append(append([]byte{}, v.chain...), '\n')
		},
	} {
		t.Run(name, func(t *testing.T) {
			copy := *value
			mutate(&copy)
			if _, err := certificate(&copy); err != nil {
				t.Fatal(err)
			}
		})
	}
	for name, mutate := range map[string]func(*identity){
		"garbage chain":  func(v *identity) { v.chain = []byte("not a certificate") },
		"non-cert block": func(v *identity) { v.chain = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("x")}) },
		"reversed chain": func(v *identity) {
			v.chain = bytes.Join([][]byte{bytes.TrimSpace(v.certificate), bytes.TrimSpace(v.chain)}, []byte("\n"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			copy := *value
			mutate(&copy)
			if _, err := certificate(&copy); err == nil {
				t.Fatal("accepted an invalid chain")
			}
		})
	}
}

func TestCertificateRequiresWildcardSAN(t *testing.T) {
	if _, err := certificate(selfSignedIdentity(t, []string{"demo.test", "probe.demo.test"})); err == nil {
		t.Fatal("accepted literal probe SAN without wildcard coverage")
	}
	if _, err := certificate(selfSignedIdentity(t, []string{"demo.test", "*.demo.test"})); err != nil {
		t.Fatal(err)
	}
}

func TestCertificateVerifiesIssuerOrder(t *testing.T) {
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caTemplate := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leafTemplate := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: []string{"demo.test", "*.demo.test"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, ca, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	leafPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	value := &identity{ID: "demo", Hostname: "demo.test", key: keyPEM(t, leafKey), certificate: leafPEM, chain: caPEM}
	if _, err := certificate(value); err != nil {
		t.Fatal(err)
	}
	reversed := *value
	reversed.chain = bytes.Join([][]byte{bytes.TrimSpace(leafPEM), bytes.TrimSpace(caPEM)}, []byte("\n"))
	if _, err := certificate(&reversed); err == nil {
		t.Fatal("accepted a reversed chain")
	}
}

func TestFutureDatedRenewalIsNotActivated(t *testing.T) {
	r := newRelay(t)
	c := newTestClient(t, r)
	value, _, err := c.ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	block, _ := pem.Decode([]byte(r.csr))
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		r.mu.Unlock()
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(4), DNSNames: csr.DNSNames, NotBefore: time.Now().Add(time.Hour), NotAfter: time.Now().Add(48 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, leaf, r.ca, csr.PublicKey, r.key)
	if err != nil {
		r.mu.Unlock()
		t.Fatal(err)
	}
	r.cert = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	r.mu.Unlock()
	if err := c.lock(context.Background()); err != nil {
		t.Fatal(err)
	}
	updated, pair, err := c.refresh(context.Background(), value)
	c.unlock()
	if err != nil || pair != nil {
		t.Fatalf("future-dated renewal was activated: pair=%v err=%v", pair, err)
	}
	stored, err := c.store.load()
	if err != nil || !bytes.Equal(stored.certificate, value.certificate) {
		t.Fatalf("future-dated renewal replaced stored certificate: %v", err)
	}
	_ = updated
}

func TestCancelledConnectDoesNotWaitForProvisioningLock(t *testing.T) {
	r := newRelay(t)
	c := newTestClient(t, r)
	if err := c.lock(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer c.unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := c.Connect(ctx, Routes{"api": echoTarget(t)}); err == nil || time.Since(started) > time.Second {
		t.Fatal("cancelled connect waited for another provisioning operation", err)
	}
}

func TestExpiredIdentityAttachesToTriggerServerRenewal(t *testing.T) {
	r := newRelay(t)
	c := newTestClient(t, r)
	value, _, err := c.ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	block, _ := pem.Decode([]byte(r.csr))
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		r.mu.Unlock()
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(3), DNSNames: csr.DNSNames, NotBefore: time.Now().Add(-2 * time.Hour), NotAfter: time.Now().Add(-time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, leaf, r.ca, csr.PublicKey, r.key)
	if err != nil {
		r.mu.Unlock()
		t.Fatal(err)
	}
	r.cert = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	value.certificate = []byte(r.cert)
	r.mu.Unlock()
	if err := c.store.save(value); err != nil {
		t.Fatal(err)
	}
	connectTest(t, c, Routes{"api": echoTarget(t)})
	session := nextSession(t, r)
	pipe := session.public(1, "api.demo.test")
	defer pipe.Close()
	select {
	case reset := <-session.resets:
		if reset.Code != "unknown_route" {
			t.Fatal(reset)
		}
	case <-time.After(time.Second):
		t.Fatal("expired certificate was allowed to serve")
	}
}

func TestTransientRouteCapacityRefusalReconnects(t *testing.T) {
	r := newRelay(t)
	r.refuse = "too_many_routes"
	c := newTestClient(t, r)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	connection, err := c.Connect(ctx, Routes{"api": echoTarget(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	select {
	case refusal := <-r.refusals:
		if refusal != "too_many_routes" {
			t.Fatal(refusal)
		}
	case <-ctx.Done():
		t.Fatal("relay did not exercise the capacity refusal")
	}
	r.mu.Lock()
	r.refuse = ""
	r.mu.Unlock()
	if err := connection.Ready(ctx); err != nil {
		t.Fatal("temporary capacity refusal was treated as fatal", err)
	}
}

func TestAPIErrorMessagesAreUsefulButDoNotLeakToken(t *testing.T) {
	message := apiDetail(429, []byte(`{"message":"rate limited test-only-token-not-a-credential\u001b[31m"}`), testToken)
	if strings.Contains(message, testToken) || strings.Contains(message, "\x1b") || !strings.Contains(message, "rate limited") {
		t.Fatal(message)
	}
	if message := apiDetail(525, []byte("<html>failure</html>"), ""); !strings.Contains(message, "SSL handshake") {
		t.Fatal(message)
	}
}
