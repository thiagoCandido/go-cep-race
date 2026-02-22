package ceprace

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type viaCEPResp struct {
	CEP        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	UF         string `json:"uf"`
	Erro       bool   `json:"erro"`
}

func fetchViaCEP(ctx context.Context, client *http.Client, baseURL, cep string) (Address, error) {
	url := fmt.Sprintf("%s/ws/%s/json/", strings.TrimRight(baseURL, "/"), cep)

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
		return Address{}, fmt.Errorf("viacep status %d", resp.StatusCode)
	}

	var data viaCEPResp
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Address{}, err
	}
	if data.Erro {
		return Address{}, fmt.Errorf("viacep: cep not found")
	}

	return Address{
		CEP:          strings.ReplaceAll(strings.TrimSpace(data.CEP), "-", ""),
		Street:       strings.TrimSpace(data.Logradouro),
		Neighborhood: strings.TrimSpace(data.Bairro),
		City:         strings.TrimSpace(data.Localidade),
		State:        strings.TrimSpace(data.UF),
	}, nil
}
