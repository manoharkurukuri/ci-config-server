package security

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"net/http"
	"os"

	"github.com/yaronf/httpsign"
)

const SignatureName = "woodpecker-ci-extensions"

// LoadPublicKey reads the public half of Woodpecker's signing key pair.
func LoadPublicKey(path string) (ed25519.PublicKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, errors.New("expected PEM PUBLIC KEY")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("expected Ed25519 public key")
	}
	return key, nil
}

// Verify authenticates the signed target and digest, then independently
// compares the digest with the actual bytes we will decode as JSON.
func Verify(key ed25519.PublicKey, r *http.Request, body []byte) error {
	v, err := httpsign.NewEd25519Verifier(key, httpsign.NewVerifyConfig(), httpsign.Headers("@request-target", "content-digest"))
	if err != nil {
		return err
	}
	if err := httpsign.VerifyRequest(SignatureName, *v, r); err != nil {
		return err
	}
	hash := sha256.Sum256(body)
	expected := "sha-256=:" + base64.StdEncoding.EncodeToString(hash[:]) + ":"
	values := r.Header.Values("Content-Digest")
	if len(values) != 1 || subtle.ConstantTimeCompare([]byte(values[0]), []byte(expected)) != 1 {
		return errors.New("content digest mismatch")
	}
	return nil
}
