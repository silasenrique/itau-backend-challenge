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
			writeJSON(w, http.StatusInternalServerError, fmt.Sprintf(`{"error": "%s"}`, err))
			return
		}

		payload := map[string]string{}
		json.NewDecoder(r.Body).Decode(&payload)

		var statusCode int
		result := svc.Validate(payload["password"])
		if !result.Result {
			statusCode = http.StatusBadRequest
		} else {
			statusCode = http.StatusOK
		}

		writeJSON(w, statusCode, result)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
