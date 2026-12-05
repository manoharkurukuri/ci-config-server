package handler

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"testing"

	"github.com/manoharkurukuri/ci-config-server/internal/processor"
	"github.com/manoharkurukuri/ci-config-server/internal/security"
	"github.com/yaronf/httpsign"
)

func TestSignedEndpoint(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := processor.New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	h := New(p, pub)
	original := []byte(`{"configuration":[{"name":"README.md","data":"original"}]}`)
	for _, test := range []struct {
		name             string
		signed, tampered bool
		status           int
	}{{"unsigned", false, false, 403}, {"signed", true, false, 200}, {"tampered", true, true, 403}} {
		t.Run(test.name, func(t *testing.T) {
			payload := original
			if test.tampered {
				payload = []byte(`{"configuration":[]}`)
			}
			req := httptest.NewRequest("POST", "http://ci-config-server:8080/ciconfig", bytes.NewReader(payload))
			if test.signed {
				signer, err := httpsign.NewEd25519Signer(priv, httpsign.NewSignConfig(), httpsign.Headers("@request-target", "content-digest"))
				if err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256(original)
				req.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
				input, sig, err := httpsign.SignRequest(security.SignatureName, *signer, req)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Signature-Input", input)
				req.Header.Set("Signature", sig)
			}
			recorder := httptest.NewRecorder()
			h.ServeHTTP(recorder, req)
			if recorder.Code != test.status {
				t.Fatalf("got %d want %d: %s", recorder.Code, test.status, recorder.Body.String())
			}
		})
	}
}
