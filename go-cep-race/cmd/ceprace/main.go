package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"regexp"
	"time"

	"github.com/example/go-cep-race/internal/ceprace"
)

var cepRe = regexp.MustCompile(`^\d{8}$`)

func main() {
	cep := flag.String("cep", "", "CEP para consulta (8 dígitos), ex: 01153000")
	timeout := flag.Duration("timeout", 1*time.Second, "Timeout total (ex: 1s)")
	flag.Parse()

	if *cep == "" {
		fmt.Fprintln(os.Stderr, "Erro: --cep é obrigatório")
		flag.PrintDefaults()
		os.Exit(2)
	}
	if !cepRe.MatchString(*cep) {
		fmt.Fprintln(os.Stderr, "Erro: CEP inválido (use 8 dígitos)")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	result, err := ceprace.FetchFastest(ctx, *cep, ceprace.DefaultSources())
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	fmt.Printf("API vencedora: %s\n", result.SourceName)
	fmt.Printf("CEP: %s\n", result.Address.CEP)
	fmt.Printf("Logradouro: %s\n", result.Address.Street)
	fmt.Printf("Bairro: %s\n", result.Address.Neighborhood)
	fmt.Printf("Cidade: %s\n", result.Address.City)
	fmt.Printf("UF: %s\n", result.Address.State)
}
