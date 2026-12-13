// eduroam-goe-linux — a modified Go port of the eduroam CAT Linux installer.
//
// Based on the eduroam CAT Linux installer (https://github.com/GEANT/CAT),
// developed on behalf of the GÉANT project; copyright GEANT Association /
// GEANT Limited. Original authors: Tomasz Wolniewicz, Michał Gasewicz and
// contributors (see NOTICE).
//
// Modified by Sepehr Rajabi, 2026: ported to Go, with a Bubble Tea terminal
// UI and pluggable network backends. This is not the Original Work.
//
// Licensed under the GÉANT Standard Open Source Software Outward Licence.
// See the LICENSE and NOTICE files for the full licence text and the retained
// copyright and Attribution Notices.

package cacert

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SepehrRajabi/eduroam-goe-linux/internal/profile"
)

// gwdgFingerprint is the SHA-256 fingerprint of the embedded GWDG eduroam CA.
const gwdgFingerprint = "B8:8D:73:B8:64:CD:37:76:61:C7:01:17:EF:9F:42:98:01:3F:9C:2C:22:93:E3:30:DA:92:27:CA:AA:6D:41:ED"

func selfSigned(t *testing.T, cn string, isCA bool, notAfter time.Time) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: cn},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              notAfter,
		IsCA:                  isCA,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestParseEmbedded(t *testing.T) {
	certs, err := Parse([]byte(profile.Goettingen.CA))
	if err != nil {
		t.Fatal(err)
	}
	if len(certs) != 1 {
		t.Fatalf("got %d certs, want 1", len(certs))
	}
	if got := certs[0].Fingerprint(); got != gwdgFingerprint {
		t.Errorf("fingerprint = %s", got)
	}
	if err := Validate(certs, time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Error(err)
	}
	if err := Validate(certs, time.Date(2057, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("expected expiry error in 2057")
	}
	if Bundle(certs) != profile.Goettingen.CA {
		t.Error("Bundle does not round-trip the embedded CA")
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse([]byte("not a certificate")); err == nil {
		t.Error("expected error for non-PEM input")
	}
	key := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1}})
	if _, err := Parse(key); err == nil {
		t.Error("expected error for a non-certificate PEM block")
	}
}

func TestValidateRejectsLeaf(t *testing.T) {
	certs, err := Parse([]byte(selfSigned(t, "leaf", false, time.Now().Add(time.Hour))))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(certs, time.Now()); err == nil || !strings.Contains(err.Error(), "not a CA") {
		t.Errorf("err = %v, want not a CA", err)
	}
}

func TestSame(t *testing.T) {
	gwdg, _ := Parse([]byte(profile.Goettingen.CA))
	other, err := Parse([]byte(selfSigned(t, "other", true, time.Now().Add(time.Hour))))
	if err != nil {
		t.Fatal(err)
	}
	both := append(append([]Cert{}, gwdg...), other...)
	reversed := append(append([]Cert{}, other...), gwdg...)
	switch {
	case !Same(gwdg, gwdg):
		t.Error("same bundle reported different")
	case Same(gwdg, other):
		t.Error("different bundles reported same")
	case !Same(both, reversed):
		t.Error("order should not matter")
	case Same(gwdg, both):
		t.Error("subset reported same")
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "ca.pem")
	os.WriteFile(good, []byte("comment line\n"+profile.Goettingen.CA+"\n"), 0o600)
	if certs, err := Load(good); err != nil || len(certs) != 1 {
		t.Fatalf("Load = %v, %v", certs, err)
	}
	expired := filepath.Join(dir, "expired.pem")
	os.WriteFile(expired, []byte(selfSigned(t, "old", true, time.Now().Add(-time.Minute))), 0o600)
	if _, err := Load(expired); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Errorf("err = %v, want expired", err)
	}
	if _, err := Load(filepath.Join(dir, "missing.pem")); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestFetch(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ca.pem":
			w.Write([]byte(profile.Goettingen.CA))
		case "/big.pem":
			w.Write([]byte(strings.Repeat("x", MaxBundleSize+1)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ctx := context.Background()

	certs, err := Fetch(ctx, srv.Client(), srv.URL+"/ca.pem")
	if err != nil {
		t.Fatal(err)
	}
	if certs[0].Fingerprint() != gwdgFingerprint {
		t.Error("fetched certificate does not match")
	}
	if _, err := Fetch(ctx, srv.Client(), srv.URL+"/missing"); err == nil {
		t.Error("expected error for 404")
	}
	if _, err := Fetch(ctx, srv.Client(), srv.URL+"/big.pem"); err == nil {
		t.Error("expected error for oversized body")
	}
	if _, err := Fetch(ctx, nil, "http://example.com/ca.pem"); err == nil {
		t.Error("expected error for plain HTTP")
	}
	// The default client must not trust the test server's certificate.
	if _, err := Fetch(ctx, nil, srv.URL+"/ca.pem"); err == nil {
		t.Error("expected TLS verification error with the default client")
	}
}
