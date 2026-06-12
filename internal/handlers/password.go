package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/silasenrique/pass/internal/service"
)

func passwordValidateHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		svc, err := service.NewValidationService()
		if err != nil {
			writeJSON(w, 400, fmt.Sprintf(`{"error": "%s"}`, err))
			return
		}

		payload := map[string]string{}
		json.NewDecoder(r.Body).Decode(&payload)

		result := svc.Validate(payload["password"])

		writeJSON(w, 200, result)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
