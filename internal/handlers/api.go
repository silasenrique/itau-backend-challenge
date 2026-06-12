package handlers

import (
	"log"
	"net/http"
)

type api struct {
	mux *http.ServeMux
}

func NewAPI() *api {
	return &api{http.NewServeMux()}
}

func (a *api) LoadRotes() *api {
	a.mux.HandleFunc("/password/", passwordValidateHandler())

	return a
}

func (a *api) Run() {
	log.Fatal(http.ListenAndServe(":8080", a.mux))
}
