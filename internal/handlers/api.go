package handlers

import (
	"log"
	"net/http"

	"github.com/silasenrique/pass/internal/service"
)

type api struct {
	mux *http.ServeMux
}

func NewAPI() *api {
	return &api{http.NewServeMux()}
}

func (a *api) LoadRotes(svc *service.ValidationService) *api {
	a.mux.HandleFunc("/password/", passwordValidateHandler(svc))

	return a
}

func (a *api) Run() {
	log.Fatal(http.ListenAndServe(":8080", a.mux))
}
