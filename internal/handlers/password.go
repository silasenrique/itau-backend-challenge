package handlers

import (
	"net/http"
)

func passwordHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		passwordValidateHandler(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}

}

func passwordValidateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
}
