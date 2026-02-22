package ceprace

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"
)

type Source struct {
	Name    string
	BaseURL string
	Fetch   func(ctx context.Context, client *http.Client, baseURL, cep string) (Address, error)
}

func DefaultSources() []Source {
	// Allow override for tests:
	// BRASILAPI_BASE_URL=https://brasilapi.com.br
	// VIACEP_BASE_URL=http://viacep.com.br
	brasil := strings.TrimRight(env("BRASILAPI_BASE_URL", "https://brasilapi.com.br"), "/")
	viacep := strings.TrimRight(env("VIACEP_BASE_URL", "http://viacep.com.br"), "/")

	return []Source{
		{Name: "brasilapi", BaseURL: brasil, Fetch: fetchBrasilAPI},
		{Name: "viacep", BaseURL: viacep, Fetch: fetchViaCEP},
	}
}

func DefaultHTTPClient() *http.Client {
	// Per-source requests will still be governed by the shared parent context (1s).
	return &http.Client{
		Timeout: 900 * time.Millisecond,
	}
}

func env(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}
