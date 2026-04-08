# sdk-go — Flagly SDK para Go

SDK Go para a API de feature flags da Flagly.

## Instalação

```bash
go get github.com/useflagly/sdk-go@latest
```

## Uso

```go
package main

import (
    "context"
    "fmt"

    "github.com/useflagly/sdk-go"
    "github.com/useflagly/sdk-go/models"
)

func main() {
    client := flagly.New(flagly.Options{
        Token: "seu-api-token",
        // BaseURL padrão: https://api.useflagly.com.br
    })

    ctx := context.Background()

    // Validar flag
    result, err := client.ValidateFlag(ctx, "minha-flag", models.ValidateBody{
        Identifier: strPtr("00000000000"),
    }, "PRD")

    // Ler cache de flag
    cache, err := client.GetFlagCache(ctx, "minha-flag", "00000000000")

    // Validar flow
    result, err = client.ValidateFlow(ctx, "meu-flow", models.ValidateBody{
        Identifier: strPtr("00000000000"),
    }, "PRD")

    // Inicializar (producer)
    _, err = client.Initialize(ctx, models.ReceiveMessage{
        Identifier: "...",
        Slug:       "...",
    }, "PRD")

    _ = result
    _ = cache
    _ = err
}

func strPtr(s string) *string { return &s }
```

## Métodos

| Método | Descrição |
|---|---|
| `HealthCheck(ctx)` | Verifica saúde da API |
| `ValidateFlag(ctx, slug, body, environment)` | Valida uma feature flag |
| `GetFlagCache(ctx, slug, identifier)` | Lê o cache de uma flag |
| `ValidateFlow(ctx, slug, body, environment)` | Valida um flow |
| `GetFlowCache(ctx, slug, identifier)` | Lê o cache de um flow |
| `ValidateFlowPart(ctx, slug, body, environment)` | Valida um flow-part |
| `GetFlowPartCache(ctx, slug, identifier)` | Lê o cache de um flow-part |
| `ValidateScenario(ctx, slug, body, environment)` | Valida um scenario |
| `GetScenarioCache(ctx, slug, identifier)` | Lê o cache de um scenario |
| `Initialize(ctx, payload, environment)` | Inicializa flags (producer) |
| `GetResult(ctx, identifier)` | Busca resultado por identifier |




