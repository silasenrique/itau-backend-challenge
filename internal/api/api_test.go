package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/silasenrique/pass/internal/api"
	"github.com/silasenrique/pass/internal/factory"
	"github.com/silasenrique/pass/internal/service"
	"github.com/silasenrique/pass/internal/validators"
)

func TestMethodFilter(t *testing.T) {
	validator := validators.NewUnicodeValidate()
	svc := service.NewValidationService(validator)
	api := api.NewAPI().LoadRotes(svc)

	server := httptest.NewServer(api.Handler())
	defer server.Close()

	cases := []struct {
		name       string
		method     string
		wantStatus int
	}{
		{"metodo get", http.MethodGet, 405},
		{"metodo put", http.MethodPut, 405},
		{"metodo post (valido)", http.MethodPost, 200},
		{"metodo path", http.MethodPatch, 405},
	}

	payload := map[string]string{"password": "AbTp9!fok"}
	jsonBody, _ := json.Marshal(payload)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {

			req, err := http.NewRequest(
				tc.method,
				server.URL+"/password/",
				bytes.NewReader(jsonBody))
			if err != nil {
				t.Fatalf("falha na construcao do request: %v", err)
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("falha na execucao do request: %v", err)
			}

			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf(
					"esperado o status %d, recebido status %d",
					tc.wantStatus,
					resp.StatusCode)
			}
		})
	}
}

func TestPasswordValidation_Integration(t *testing.T) {
	cases := []struct {
		name       string
		password   string
		wantStatus int
		wantResult bool
	}{
		{"case 1", "", 400, false},
		{"case 2", "aa", 400, false},
		{"case 3", "AAAbbbCc", 400, false},
		{"case 4", "AbTp9!foo", 400, false},
		{"case 5", "AbTp9!foA", 400, false},
		{"case 6", "AbTp9 fok", 400, false},
		{"case 7", "AbTp9!fok", 200, true},
	}

	for _, v := range []string{"unicode", "regex"} {
		err := os.Setenv("PASSWORD_VALIDATOR_TYPE", v)
		if err != nil {
			t.Fatalf("não foi possível definir o valor da variavel PASSWORD_VALIDATOR_TYPE = %s. err: %v", v, err)
		}

		validator, err := factory.NewValidatePasswordFactory()
		if err != nil {
			t.Fatalf("erro ao recuperar o validator para o env %s, err: %v", v, err)
		}

		svc := service.NewValidationService(validator)
		api := api.NewAPI().LoadRotes(svc)

		server := httptest.NewServer(api.Handler())

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {

				payload := map[string]string{"password": tc.password}
				jsonBody, _ := json.Marshal(payload)

				resp, err := http.Post(
					server.URL+"/password/",
					"application/json",
					bytes.NewReader(jsonBody),
				)

				if err != nil {
					t.Fatalf("env %s, falha no request: %v", v, err)
				}

				defer resp.Body.Close()

				if resp.StatusCode != tc.wantStatus {
					t.Errorf("env %s, status: got %d, want %d", v, resp.StatusCode, tc.wantStatus)
				}

				var got validators.ValidateResult
				if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
					t.Fatalf("env %s, falha ao decodificar JSON: %v", v, err)
				}

				if got.Result != tc.wantResult {
					t.Errorf("env %s, result: got %v, want %v", v, got.Result, tc.wantResult)
				}
			})
		}

		server.Close()
	}
}
