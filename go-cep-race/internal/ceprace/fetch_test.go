package ceprace_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/example/go-cep-race/internal/ceprace"
)

func TestFetchFastest_PicksFasterSource(t *testing.T) {
	// Slow server (simulates one API)
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cep":"01153000","state":"SP","city":"Sao Paulo","neighborhood":"Barra Funda","street":"Rua X"}`))
	}))
	defer slow.Close()

	// Fast server (simulates the other API)
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cep":"01153-000","logradouro":"Rua Y","bairro":"Barra Funda","localidade":"Sao Paulo","uf":"SP"}`))
	}))
	defer fast.Close()

	os.Setenv("BRASILAPI_BASE_URL", slow.URL)
	os.Setenv("VIACEP_BASE_URL", fast.URL)
	defer os.Unsetenv("BRASILAPI_BASE_URL")
	defer os.Unsetenv("VIACEP_BASE_URL")

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	res, err := ceprace.FetchFastest(ctx, "01153000", ceprace.DefaultSources())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if res.SourceName != "viacep" {
		t.Fatalf("expected viacep as fastest, got %s", res.SourceName)
	}
	if res.Address.Street != "Rua Y" {
		t.Fatalf("expected Rua Y, got %q", res.Address.Street)
	}
}

func TestFetchFastest_Timeout(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer slow.Close()

	os.Setenv("BRASILAPI_BASE_URL", slow.URL)
	os.Setenv("VIACEP_BASE_URL", slow.URL)
	defer os.Unsetenv("BRASILAPI_BASE_URL")
	defer os.Unsetenv("VIACEP_BASE_URL")

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	_, err := ceprace.FetchFastest(ctx, "01153000", ceprace.DefaultSources())
	if err == nil || err.Error() != "timeout" {
		t.Fatalf("expected timeout error, got %v", err)
	}
}
