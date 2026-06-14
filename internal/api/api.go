package api

import (
	"log"
	"net/http"

	"github.com/silasenrique/pass/internal/api/handlers"
	"github.com/silasenrique/pass/internal/api/utils"
	"github.com/silasenrique/pass/internal/service"
)

type api struct {
	mux *http.ServeMux
}

func NewAPI() *api {
	return &api{http.NewServeMux()}
}

func (a *api) LoadRotes(svc *service.ValidationService) *api {
	a.mux.HandleFunc(
		"/password/",
		utils.MethodFilter(
			http.MethodPost,
			handlers.PasswordValidateHandler(svc),
		))

	return a
}

func (a *api) Run() {
	log.Fatal(http.ListenAndServe(":8080", a.Handler()))
}

func (a *api) Handler() http.Handler {
	return a.mux
}
