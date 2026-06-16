package api

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/silasenrique/pass/internal/api/handlers"
	"github.com/silasenrique/pass/internal/api/utils"
	"github.com/silasenrique/pass/internal/service"
)

type api struct {
	mux  *http.ServeMux
	port string
}

func NewAPI() *api {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	return &api{mux: http.NewServeMux(), port: port}
}

func (a *api) LoadRotes(svc *service.ValidationService) *api {
	a.mux.HandleFunc(
		"/password/validate",
		utils.MethodFilter(
			http.MethodPost,
			handlers.PasswordValidateHandler(svc),
		))

	return a
}

func (a *api) Run() {
	log.Fatal(http.ListenAndServe(
		fmt.Sprintf(":%s", a.port),
		a.Handler()))
}

func (a *api) Handler() http.Handler {
	return a.mux
}
