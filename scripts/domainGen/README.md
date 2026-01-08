# Domain Generator

Este script automatiza a criação de arquivos CRUD para novos domínios no scaffold yby-go-scaffold.

## Como usar

```bash
make gen/crud name="<domainName>" public="<isPublic>"
```

### Parâmetros

- `domainName`: Nome do domínio (ex: `users`, `products`, `orders`)
- `isPublic`: `true` para rotas `/api/public` ou `false` para rotas privadas `/api/private` (padrão: `false`)

### Exemplos

```bash
# Criar um domínio privado (admin)
make gen/crud name=users

# Criar um domínio público
make gen/crud name=products public=true
```

## O que é gerado

O script cria automaticamente os seguintes arquivos em `pkg/domains/{domainName}/`:

- `model.go` - Estruturas de dados e modelos
- `service.go` - Interface e implementação do serviço
- `endpoint.go` - Endpoints do go-kit com documentação Swagger
- `transport/http.go` - Handlers HTTP usando chi router

## Configuração manual necessária

Após executar o gerador, você **DEVE** configurar manualmente os seguintes arquivos:

### 1. `internal/container/container.go`

Adicione o novo serviço na struct `Services` e inicialize-o na função `New()`:

```go
type Services struct {
    Settings settings.ServiceI
    // Adicione seu novo domínio aqui
    Users    users.ServiceI  // exemplo
}

func New(ctx context.Context) (context.Context, *Dependency, error) {
    // ...código existente...
    
    // Adicione a criação do repository e service
    usersRepository, err := crud.NewRepository(cmp.Database, crud.OnlyCreate, false, users.User{})
    if err != nil {
        return nil, nil, err
    }

    usersService, err := users.NewService(usersRepository)
    if err != nil {
        return nil, nil, err
    }

    srv := Services{
        Settings: settingsService,
        Users:    usersService,  // adicione aqui
    }
    
    // ...resto do código...
}
```

### 2. `internal/api/handler.go`

Adicione as rotas do novo domínio na função `Handler()`:

```go
func Handler(ctx context.Context, dep *container.Dependency, withDefaultMiddlewares bool) http.Handler {
    // ...código existente...
    
    r.Route("/api", func(r chi.Router) {
        // Para domínios privados /private
        r.With(coreMiddleware.IsSuperAdmin()).Route("/private", func(r chi.Router) {
            r.Mount("/settings", settingsTransport.NewHTTPHandler(dep.Services.Settings))
            r.Mount("/users", usersTransport.NewHTTPHandler(dep.Services.Users))  // adicione aqui
        })
        
        // Para domínios públicos
        r.Route("/public", func(r chi.Router) {
            r.Mount("/products", productsTransport.NewHTTPHandler(dep.Services.Products))  // exemplo público
        })
    })
    
    return r
}
```

### 3. Imports necessários

Não esqueça de adicionar os imports dos novos packages:

```go
// No container.go
import (
    // ...imports existentes...
    "github.com/tupi-fintech/yby-go-scaffold/pkg/domains/users"
)

// No handler.go
import (
    // ...imports existentes...
    usersTransport "github.com/tupi-fintech/yby-go-scaffold/pkg/domains/users/transport"
)
```

## Estrutura das rotas geradas

### Domínios privados (isPublic = false)
- `POST /api/admin/{domainName}` - Criar
- `GET /api/admin/{domainName}/{id}` - Buscar por ID
- `PUT /api/admin/{domainName}/{id}` - Atualizar
- `DELETE /api/admin/{domainName}/{id}` - Deletar
- `GET /api/admin/{domainName}` - Listar (com paginação)

### Domínios públicos (isPublic = true)
- `POST /api/public/{domainName}` - Criar
- `GET /api/public/{domainName}/{id}` - Buscar por ID
- `PUT /api/public/{domainName}/{id}` - Atualizar
- `DELETE /api/public/{domainName}/{id}` - Deletar
- `GET /api/public/{domainName}` - Listar (com paginação)

## Personalização

Após a geração, você pode personalizar:

1. **Model** (`model.go`): Adicione campos específicos do seu domínio
2. **Service** (`service.go`): Implemente regras de negócio específicas
3. **Endpoints** (`endpoint.go`): Adicione validações ou transformações
4. **Transport** (`transport/http.go`): Customize middlewares ou codificação

## Geração da documentação Swagger

Após adicionar o novo domínio, execute:

```bash
make generate
```

Isso irá atualizar a documentação Swagger com os novos endpoints.

## Verificação

Para verificar se tudo está funcionando:

1. Execute `make build` para verificar se não há erros de compilação
2. Execute `make generate` para atualizar o Swagger
3. Inicie a aplicação e acesse `/swagger` para ver a documentação