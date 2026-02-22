package ceprace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type brasilAPIResp struct {
	CEP          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

func fetchBrasilAPI(ctx context.Context, client *http.Client, baseURL, cep string) (Address, error) {
	url := fmt.Sprintf("%s/api/cep/v1/%s", strings.TrimRight(baseURL, "/"), cep)

	req, err := newJSONRequest(ctx, url)
	if err != nil {
		return Address{}, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return Address{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Address{}, fmt.Errorf("brasilapi status %d", resp.StatusCode)
	}

	var data brasilAPIResp
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Address{}, err
	}

	return Address{
		CEP:          strings.TrimSpace(data.CEP),
		Street:       strings.TrimSpace(data.Street),
		Neighborhood: strings.TrimSpace(data.Neighborhood),
		City:         strings.TrimSpace(data.City),
		State:        strings.TrimSpace(data.State),
	}, nil
}
