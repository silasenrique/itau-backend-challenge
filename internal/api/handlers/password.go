package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/silasenrique/pass/internal/api/utils"
	"github.com/silasenrique/pass/internal/service"
)

func PasswordValidateHandler(svc *service.ValidationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payload := struct {
			Password string
		}{}

		err := json.NewDecoder(r.Body).Decode(&payload)
		if err != nil {
			utils.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
			return
		}

		var statusCode int
		result := svc.Validate(payload.Password)
		if !result.Result {
			statusCode = http.StatusBadRequest
		} else {
			statusCode = http.StatusOK
		}

		utils.WriteJSON(w, statusCode, result)
	}
}
