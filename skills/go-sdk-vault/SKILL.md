---
name: go-sdk-vault
description: Guia de uso de github.com/promovaweb/go-sdk/vault para cofre cifrado de credenciais com AES-256-GCM, rotação de chave mestra, mascaramento seguro via Mask() e configuração em settings.toml.
---

# Usar `vault`

O módulo `github.com/promovaweb/go-sdk/vault` armazena credenciais cifradas em
disco com AES-256-GCM, gerencia a chave mestra (arquivo com permissão `0600` ou
variável de ambiente), oferece rotação atômica de chave e leitura/escrita de
`settings.toml`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/vault
```

## Inicialização de caminhos e cofre

Crie os caminhos da aplicação com `vault.NewPaths` e abra o cofre com
`vault.NewStore`. O nome de cada credencial passa por `ValidateName`
(`[a-z0-9][a-z0-9_.-]{0,63}`), e chaves com prefixo `@` (`ReservedPrefix`) são
reservadas para estado interno.

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/vault"
)

func main() {
	paths := vault.NewPaths("myapp", "MYAPP")
	store := vault.NewStore(paths)

	if err := store.Set("api_token", "sk_live_secret_value"); err != nil {
		panic(err)
	}

	secret, ok, err := store.Get("api_token")
	if err != nil {
		panic(err)
	}
	if ok {
		fmt.Println("masked:", vault.Mask(secret))
	}
}
```

Para credenciais separadas por perfil ou conta, monte a chave canônica com
`vault.ProfileKey(profile, name)`.

## Chave mestra e rotação

- `store.MasterKeySource()` informa sem criar arquivos se a chave vem de variável de ambiente (`MasterKeyEnv`), do arquivo `master.key` (`MasterKeyFile`) ou ainda não existe (`MasterKeyNone`).
- `store.Status()` devolve `StatusInfo` (caminho, existência, origem da chave, quantidade e nomes das chaves) sem expor nenhum segredo.
- `store.RotateMasterKey()` gera uma nova chave mestra de 32 bytes, recifra o cofre de forma atômica com trava de arquivo e devolve `RotateResult`.

## Mascaramento seguro (`Mask`)

Nunca imprima, registre em log ou devolva em erro o valor bruto de uma
credencial. Use sempre `vault.Mask(secret)` ao exibir resumos em CLI, TUI, logs
ou respostas JSON.

## Configuração com `settings.toml`

O pacote também gerencia configurações não sensíveis no arquivo `settings.toml`
no diretório da aplicação, mantendo segredos exclusivamente no cofre cifrado e
preferências legíveis em TOML.

## Boas práticas e testes

- Mantenha segredos no `Store` cifrado e nunca os grave em `settings.toml`.
- Em testes automatizados, aponte `Paths` para `t.TempDir()` e nunca leia o diretório real do usuário.
- Teste criação de chave, leitura/escrita concorrente, rotação de chave mestra, mascaramento e tratamento de chave inválida 100% offline.
