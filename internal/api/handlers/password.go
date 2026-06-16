package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/silasenrique/pass/internal/api/utils"
	"github.com/silasenrique/pass/internal/domain"
	"github.com/silasenrique/pass/internal/service"
)

func PasswordValidateHandler(svc *service.ValidationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payload := &domain.Password{}

		err := json.NewDecoder(r.Body).Decode(&payload)
		if err != nil {
			utils.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "JSON mal formatado",
			})
			return
		}

		if strings.TrimSpace(payload.Value) == "" {
			utils.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "senha nao informada",
			})
			return
		}

		var statusCode int
		result := svc.Validate(payload)
		if !result.Result {
			statusCode = http.StatusBadRequest
		} else {
			statusCode = http.StatusOK
		}

		utils.WriteJSON(w, statusCode, result)
	}
}
