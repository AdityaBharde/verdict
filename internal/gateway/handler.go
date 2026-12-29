package gateway

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"verdict/internal/model"
	"verdict/internal/provider"
)

const maxRequestBytes = 1 << 20

func completionHandler(p provider.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
		decoder := json.NewDecoder(r.Body)
		var req model.Request
		err := decoder.Decode(&req)
		if err == nil {
			var extra json.RawMessage
			err = decoder.Decode(&extra)
			if err == io.EOF {
				err = nil
			} else if err == nil {
				err = errors.New("unexpected data after request")
			}
		}
		if err != nil {
			var sizeErr *http.MaxBytesError
			if errors.As(err, &sizeErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "request body exceeds 1 MiB")
				return
			}
			writeError(w, http.StatusBadRequest, "expected a single JSON request object")
			return
		}
		if strings.TrimSpace(req.Model) == "" || len(req.Messages) == 0 {
			writeError(w, http.StatusBadRequest, "model and at least one message are required")
			return
		}
		if req.Stream {
			writeError(w, http.StatusBadRequest, "streaming is unsupported")
			return
		}

		resp, err := p.Complete(r.Context(), req)
		if err != nil {
			writeError(w, http.StatusBadGateway, "provider could not complete the request")
			return
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
