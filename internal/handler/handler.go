package handler

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/manoharkurukuri/ci-config-server/internal/model"
	"github.com/manoharkurukuri/ci-config-server/internal/processor"
	"github.com/manoharkurukuri/ci-config-server/internal/security"
)

const maxBody = 2 << 20 // 2 MiB

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Print("response write failed")
	}
}

func New(p *processor.Processor, key ed25519.PublicKey) http.Handler {
	mux := http.NewServeMux()
	for _, path := range []string{"/_status", "/_ready"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) { reply(w, 200, map[string]string{"status": "ok"}) })
	}
	slots := make(chan struct{}, 1) // one evaluation at a time on a small EC2
	mux.HandleFunc("POST /ciconfig", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			reply(w, 400, map[string]string{"error": "invalid or oversized request"})
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		if err := security.Verify(key, r, body); err != nil {
			log.Print("signature rejected")
			reply(w, 403, map[string]string{"error": "invalid signature"})
			return
		}
		var req model.Request
		if err := json.Unmarshal(body, &req); err != nil {
			reply(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-r.Context().Done():
			return
		}
		files, mode, err := p.Process(req.Configuration)
		if err != nil {
			log.Printf("processing failed (%s)", mode)
			// Do not include raw source or secrets in logs or errors.
			reply(w, 422, map[string]string{"error": "pipeline processing failed: " + mode})
			return
		}
		log.Printf("processed mode=%s input_files=%d output_files=%d", mode, len(req.Configuration), len(files))
		reply(w, 200, model.Response{Configs: files})
	})
	return mux
}
