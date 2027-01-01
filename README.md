<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/logo-light.svg" />
    <img src="assets/logo-light.svg" alt="Promovaweb Go SDK" width="280" />
  </picture>
</p>

<h1 align="center">Promovaweb Go SDK</h1>

<p align="center">
  <img src="assets/mascot.png" alt="Mascote Go Gopher com óculos da Promovaweb" width="96" />
</p>

Monorepo multi-módulo em Go da [Promovaweb](https://github.com/promovaweb), projetado com isolamento estrito de dependências por pacote (`go.mod` independente em cada subdiretório).

## Estrutura de módulos

| Módulo | Import path | Dependências externas | Descrição |
| --- | --- | --- | --- |
| `identity` | `github.com/promovaweb/go-sdk/identity` | Nenhuma (stdlib pura) | Modelo imutável de ator/identidade e helpers de `context.Context`. |
| `tenant` | `github.com/promovaweb/go-sdk/tenant` | Nenhuma (stdlib pura) | Contexto multi-tenant *fail-closed*, validação de ID e middleware `net/http`. |
| `vault` | `github.com/promovaweb/go-sdk/vault` | Mínimas (`toml`, `x/crypto`) | Cofre cifrado de credenciais (AES-256-GCM), rotação de chave, `Mask()` e `settings.toml`. |

## Requisitos

- Go `1.27` ou superior

## Instalação

```bash
go get github.com/promovaweb/go-sdk/identity
go get github.com/promovaweb/go-sdk/tenant
go get github.com/promovaweb/go-sdk/vault
```

## Desenvolvimento local

```bash
make modules   # Lista todos os módulos (go.mod) do monorepo
make test      # Executa go test -race ./... em cada módulo
make vet       # Executa go vet ./... em cada módulo
make fmt       # Executa gofmt em todos os arquivos Go
```

Consulte [CONTRIBUTING.md](CONTRIBUTING.md) para a política de colaboração (somente Issues).

## Licença

Distribuído sob a licença [MIT](LICENSE). Copyright (c) 2027 Promovaweb.
