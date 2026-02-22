# CEP Race (Go) — BrasilAPI vs ViaCEP

CLI que faz **duas requisições simultâneas** (multithreading) para consultar CEP e
**aceita a resposta mais rápida**, descartando a mais lenta.

APIs:
- BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
- ViaCEP: `http://viacep.com.br/ws/{cep}/json/`

## Requisitos atendidos

- Requests simultâneas
- Usa a resposta mais rápida e descarta a mais lenta (cancelamento via context)
- Timeout total de **1s** (configurável via `--timeout`)
- Exibe no terminal:
  - dados do endereço
  - qual API respondeu primeiro

## Rodar local

```bash
go run ./cmd/ceprace --cep=01153000
```

## Timeout

```bash
go run ./cmd/ceprace --cep=01153000 --timeout=1s
```

Se estourar o tempo, imprime:
```
timeout
```

## Testes

```bash
go test ./...
```

## Docker

Build:
```bash
docker build -t ceprace .
```

Run:
```bash
docker run --rm ceprace --cep=01153000
```

### Dica de testes locais (override de base URLs)

Para testes automatizados, o projeto suporta:
- `BRASILAPI_BASE_URL`
- `VIACEP_BASE_URL`
