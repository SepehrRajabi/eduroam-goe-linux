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

// Package cacert parses, validates, compares and downloads the CA
// certificates used to verify the eduroam RADIUS server.
package cacert

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// MaxBundleSize limits how much is read from a CA file or URL.
const MaxBundleSize = 1 << 20

// Cert is one parsed certificate together with its PEM encoding.
type Cert struct {
	X509 *x509.Certificate
	PEM  string
}

// Fingerprint returns the colon-separated SHA-256 fingerprint of the
// certificate's DER encoding, as `openssl x509 -fingerprint -sha256` prints it.
func (c Cert) Fingerprint() string {
	sum := sha256.Sum256(c.X509.Raw)
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

// Parse decodes every CERTIFICATE block in data. Text outside PEM blocks is
// ignored; any other PEM block type is an error.
func Parse(data []byte) ([]Cert, error) {
	var out []Cert
	rest := data
	for {
		var b *pem.Block
		b, rest = pem.Decode(rest)
		if b == nil {
			break
		}
		if b.Type != "CERTIFICATE" {
			return nil, fmt.Errorf("unexpected PEM block %q", b.Type)
		}
		c, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			return nil, err
		}
		out = append(out, Cert{X509: c, PEM: strings.TrimSpace(string(pem.EncodeToMemory(b)))})
	}
	if len(out) == 0 {
		return nil, errors.New("no PEM certificates found")
	}
	return out, nil
}

// Validate checks that every certificate is a CA certificate and is valid
// at the given time.
func Validate(certs []Cert, now time.Time) error {
	for _, c := range certs {
		name := c.X509.Subject.String()
		switch {
		case !c.X509.IsCA:
			return fmt.Errorf("%s: not a CA certificate", name)
		case now.Before(c.X509.NotBefore):
			return fmt.Errorf("%s: not valid before %s", name, c.X509.NotBefore.Format(time.DateOnly))
		case now.After(c.X509.NotAfter):
			return fmt.Errorf("%s: expired on %s", name, c.X509.NotAfter.Format(time.DateOnly))
		}
	}
	return nil
}

// Bundle joins the certificates into one PEM bundle.
func Bundle(certs []Cert) string {
	pems := make([]string, len(certs))
	for i, c := range certs {
		pems[i] = c.PEM
	}
	return strings.Join(pems, "\n")
}

// Same reports whether a and b contain the same set of certificates,
// regardless of order.
func Same(a, b []Cert) bool {
	fp := func(cs []Cert) []string {
		out := make([]string, len(cs))
		for i, c := range cs {
			out[i] = c.Fingerprint()
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	return slices.Equal(fp(a), fp(b))
}

// Load reads, parses and validates a PEM bundle from a file.
func Load(path string) ([]Cert, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	certs, err := parseLimited(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := Validate(certs, time.Now()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return certs, nil
}

// Fetch downloads and parses a PEM bundle. Only HTTPS URLs are accepted,
// and the server certificate is verified against the system trust store.
func Fetch(ctx context.Context, client *http.Client, url string) ([]Cert, error) {
	if !strings.HasPrefix(url, "https://") {
		return nil, fmt.Errorf("refusing to fetch CA over a non-HTTPS URL: %s", url)
	}
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	certs, err := parseLimited(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	return certs, nil
}

func parseLimited(r io.Reader) ([]Cert, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBundleSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBundleSize {
		return nil, fmt.Errorf("larger than %d bytes", MaxBundleSize)
	}
	return Parse(data)
}
