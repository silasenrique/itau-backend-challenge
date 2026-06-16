package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/silasenrique/pass/internal/api"
	"github.com/silasenrique/pass/internal/domain"
	"github.com/silasenrique/pass/internal/factory"
	"github.com/silasenrique/pass/internal/service"
)

const url = "/password/validate"

type badRequestErr struct {
	Err string `json:"error"`
}

func TestPasswordValidation_IntegrationInvalid(t *testing.T) {
	cases := []struct {
		name       string
		payload    string
		wantStatus int
		wantErr    badRequestErr
	}{
		{
			name: "senha vazia", wantStatus: 400,
			payload: `{"password": ""}`, wantErr: badRequestErr{Err: "senha nao informada"},
		},
		{
			name: "json invalido - 1", wantStatus: 400,
			payload: `{"password"}`, wantErr: badRequestErr{Err: "JSON mal formatado"},
		},
		{
			name: "json invalido - 2", wantStatus: 400,
			payload: `{"password: "AbTp9!fok"}`, wantErr: badRequestErr{Err: "JSON mal formatado"},
		},
		{
			name: "json vazio", wantStatus: 400,
			payload: `{}`, wantErr: badRequestErr{Err: "senha nao informada"},
		},
	}

	validator, err := factory.NewValidatePasswordFactory()
	if err != nil {
		t.Fatalf("erro ao recuperar o validator, err: [%s]", err)
	}

	svc := service.NewValidationService(validator)
	api := api.NewAPI().LoadRotes(svc)

	server := httptest.NewServer(api.Handler())
	defer server.Close()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {

			resp, err := http.Post(
				server.URL+url,
				"application/json",
				bytes.NewReader([]byte(tc.payload)),
			)
			if err != nil {
				t.Fatalf("falha na construcao do request [%s]", err)
			}

			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf(
					"esperado o status [%d], recebido status [%d]",
					tc.wantStatus,
					resp.StatusCode)
			}

			reqErr := badRequestErr{}
			err = json.NewDecoder(resp.Body).Decode(&reqErr)
			if err != nil {
				t.Fatalf("falha ao decodificar o erro [%s]", err)
			}

			if reqErr.Err != tc.wantErr.Err {
				t.Errorf("era esperado o erro [%s], erro retornado [%s]", tc.wantErr.Err, reqErr.Err)
			}
		})
	}
}

func TestAPI_MethodFilter(t *testing.T) {
	validator, err := factory.NewValidatePasswordFactory()
	if err != nil {
		t.Fatalf("erro ao recuperar o validator, err: [%s]", err)
	}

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
				server.URL+url,
				bytes.NewReader(jsonBody))
			if err != nil {
				t.Fatalf("falha na construcao do request [%s]", err)
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("falha na execucao do request [%v]", err)
			}

			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf(
					"esperado o status [%d], recebido status [%d]",
					tc.wantStatus,
					resp.StatusCode)
			}
		})
	}
}

type integrationTableTest struct {
	name             string
	password         string
	wantStatus       int
	wantResult       bool
	expectedWarnings int
}

func integrationTableTestData() []integrationTableTest {
	return []integrationTableTest{
		{name: "case 1", password: "aa", wantStatus: 400, wantResult: false, expectedWarnings: 5},
		{name: "case 2", password: "AAAbbbCc", wantStatus: 400, wantResult: false, expectedWarnings: 4},
		{name: "case 3", password: "AbTp9!foo", wantStatus: 400, wantResult: false, expectedWarnings: 1},
		{name: "case 4", password: "AbTp9!foA", wantStatus: 400, wantResult: false, expectedWarnings: 1},
		{name: "case 5", password: "AbTp9 fok", wantStatus: 400, wantResult: false, expectedWarnings: 2},
		{name: "case 6", password: "AbTp9!fok", wantStatus: 200, wantResult: true, expectedWarnings: 0},
		{name: "case 7", password: "ÁbTp9!fók", wantStatus: 400, wantResult: false, expectedWarnings: 1},
	}
}

func TestPasswordValidation_IntegrationUnicode(t *testing.T) {
	cases := integrationTableTestData()

	env := "unicode"
	t.Setenv("PASSWORD_VALIDATOR_TYPE", env)

	validator, err := factory.NewValidatePasswordFactory()
	if err != nil {
		t.Fatalf("erro ao recuperar o validator, err: [%s]", err)
	}

	svc := service.NewValidationService(validator)
	api := api.NewAPI().LoadRotes(svc)

	server := httptest.NewServer(api.Handler())
	defer server.Close()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {

			payload := map[string]string{"password": tc.password}
			jsonBody, _ := json.Marshal(payload)

			resp, err := http.Post(
				server.URL+url,
				"application/json",
				bytes.NewReader(jsonBody),
			)

			if err != nil {
				t.Fatalf("falha no request: [%s]", err)
			}

			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf("status esperado [%d], status recebido [%d]", tc.wantStatus, resp.StatusCode)
			}

			var result domain.ValidateResult
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatalf("falha ao decodificar JSON [%s]", err)
			}

			if result.Result != tc.wantResult {
				t.Errorf("result esperado [%t], recebido [%t]", tc.wantResult, result.Result)
			}

			if len(result.Warning) != tc.expectedWarnings {
				t.Errorf("esperado [%d] warnings, recebido [%d]", tc.expectedWarnings, len(result.Warning))
			}
		})
	}
}

func TestPasswordValidation_IntegrationRegex(t *testing.T) {
	cases := integrationTableTestData()

	env := "regex"
	t.Setenv("PASSWORD_VALIDATOR_TYPE", env)

	validator, err := factory.NewValidatePasswordFactory()
	if err != nil {
		t.Fatalf("erro ao recuperar o validator, err: [%s]", err)
	}

	svc := service.NewValidationService(validator)
	api := api.NewAPI().LoadRotes(svc)

	server := httptest.NewServer(api.Handler())
	defer server.Close()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {

			payload := map[string]string{"password": tc.password}
			jsonBody, _ := json.Marshal(payload)

			resp, err := http.Post(
				server.URL+url,
				"application/json",
				bytes.NewReader(jsonBody),
			)

			if err != nil {
				t.Fatalf("falha no request: [%s]", err)
			}

			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf("status esperado [%d], status recebido [%d]", tc.wantStatus, resp.StatusCode)
			}

			var result domain.ValidateResult
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatalf("falha ao decodificar JSON [%s]", err)
			}

			if result.Result != tc.wantResult {
				t.Errorf("result esperado [%t], recebido [%t]", tc.wantResult, result.Result)
			}

			if len(result.Warning) != tc.expectedWarnings {
				t.Errorf("esperado [%d] warnings, recebido [%d]", tc.expectedWarnings, len(result.Warning))
			}
		})
	}
}
