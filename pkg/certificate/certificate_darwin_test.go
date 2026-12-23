//go:build darwin

package certificate

import (
	"bytes"
	"encoding/pem"
	"testing"
	"time"
)

// TestParseKeychainCertificatesSkipsMalformedEntries verifies that malformed or
// non-standard third-party certificates do not abort scanning valid certificates.
func TestParseKeychainCertificatesSkipsMalformedEntries(t *testing.T) {
	valid_pem, _, err := GenerateRootCA("test_local_ca", time.Hour)
	if err != nil {
		t.Fatalf("GenerateRootCA failed: %v", err)
	}
	malformed_pem := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: []byte("corrupted-or-duplicate-oid-der-bytes"),
	})

	var combined bytes.Buffer
	combined.Write(malformed_pem)
	combined.Write(valid_pem)

	certs, err := parse_keychain_certificates(combined.Bytes())
	if err != nil {
		t.Fatalf("expected malformed certificate to be skipped, got error: %v", err)
	}
	if len(certs) != 1 {
		t.Fatalf("expected 1 valid certificate, got %d", len(certs))
	}
	if certs[0].Subject.CN != "test_local_ca" {
		t.Fatalf("unexpected certificate CN: %q", certs[0].Subject.CN)
	}
}
