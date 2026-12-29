package gateway

import (
	"net/http"
	"time"

	"verdict/internal/provider"
)

// NewServer creates an HTTP server that routes completion requests to p.
func NewServer(addr string, p provider.Provider) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/complete", completionHandler(p))

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
