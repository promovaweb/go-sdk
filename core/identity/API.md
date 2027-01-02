# Referência Completa de API — `github.com/promovaweb/go-sdk/core/identity`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 2 tipo(s), 4 função(ões), 5 método(s), 0 constante(s), 0 variável(is)

## Pacote `identity`

```go
import "github.com/promovaweb/go-sdk/core/identity"
```

Package identity provides an immutable actor model and context propagation
helpers built exclusively on the Go standard library.

### Funções

```go
func WithActor(ctx context.Context, actor Actor) context.Context
```

- **Parâmetros:** `ctx context.Context`, `actor Actor`
- **Retornos:** `context.Context`

WithActor returns a derived context carrying a defensive copy of actor.
If ctx is nil, context.Background() is used.

### Tipos

#### `type Actor` (struct)

```go
type Actor struct {
	ID       string            `json:"id"`
	Type     ActorType         `json:"type"`
	TenantID string            `json:"tenant_id,omitempty"`
	Email    string            `json:"email,omitempty"`
	Name     string            `json:"name,omitempty"`
	Roles    []string          `json:"roles,omitempty"`
	Scopes   []string          `json:"scopes,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
```

Actor describes the authenticated or anonymous principal executing an operation.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Type` (`ActorType`) — tag ``json:"type"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `Email` (`string`) — tag ``json:"email,omitempty"``
- `Name` (`string`) — tag ``json:"name,omitempty"``
- `Roles` (`[]string`) — tag ``json:"roles,omitempty"``
- `Scopes` (`[]string`) — tag ``json:"scopes,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Construtores:**

```go
func Anonymous() Actor
```

- **Retornos:** `Actor`

Anonymous returns an unauthenticated anonymous actor.

```go
func FromContext(ctx context.Context) (Actor, bool)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Actor`, `bool`

FromContext retrieves a defensive copy of the actor stored in ctx.
If ctx is nil or contains no actor, it returns Anonymous() and false.

```go
func MustFromContext(ctx context.Context) Actor
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Actor`

MustFromContext retrieves the actor stored in ctx or panics if none is present.

**Métodos:**

```go
func (a Actor) Clone() Actor
```

- **Retornos:** `Actor`

Clone returns a deep copy of the actor with defensively cloned slices and metadata.

```go
func (a Actor) HasAnyRole(roles ...string) bool
```

- **Parâmetros:** `roles ...string`
- **Retornos:** `bool`

HasAnyRole reports whether the actor holds at least one of the given roles.

```go
func (a Actor) HasRole(role string) bool
```

- **Parâmetros:** `role string`
- **Retornos:** `bool`

HasRole reports whether the actor holds the given role.

```go
func (a Actor) HasScope(scope string) bool
```

- **Parâmetros:** `scope string`
- **Retornos:** `bool`

HasScope reports whether the actor holds the given scope.

```go
func (a Actor) IsAuthenticated() bool
```

- **Retornos:** `bool`

IsAuthenticated reports whether the actor represents an authenticated principal.

#### `type ActorType` (named)

```go
type ActorType string
```

ActorType identifies the category of an actor interacting with a system.

