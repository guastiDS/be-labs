/**
 * @description Generates a README template for a given domain package.
 * @param {string} packageName nome do pacote, ex: settings
 * @param {string} projectModule ex: github.com/tupi-fintech/yby-go-scaffold
 * @param {boolean} isPublic
 * @returns {string}
 */
export const genReadmeTemplate = (
    packageName, 
    projectModule = "github.com/tupi-fintech/yby-go-scaffold", 
    isPublic = false
) => {
    if (!packageName || typeof packageName !== "string") {
        throw new Error("Invalid package name");
    }

    const scope = isPublic ? "public" : "private";
    const scopeDescription = isPublic ? "público" : "privado";
    const sanitizedPackageName = packageName.replace(/[^a-zA-Z0-9_]/g, "_");
    const PascalCasePackageName = sanitizedPackageName.split("_").map((word, index) => {
        return word.charAt(0).toUpperCase() + word.slice(1);
    }).join("");
    
    return `# ${PascalCasePackageName} Domain

Este domínio foi gerado automaticamente pelo \`createDomainFiles\` e implementa operações CRUD completas para ${sanitizedPackageName}.

## ⚠️ CONFIGURAÇÃO OBRIGATÓRIA

**IMPORTANTE:** Após a geração automática, você **DEVE** configurar manualmente os seguintes arquivos para que o domínio funcione:

### 1. \`internal/container/container.go\`

Adicione o novo serviço na struct \`Services\` e inicialize-o na função \`New()\`:

\`\`\`go
// Adicione na struct Services
type Services struct {
    Settings settings.ServiceI
    ${PascalCasePackageName}  ${sanitizedPackageName}.ServiceI  // <- ADICIONE ESTA LINHA
}

// Adicione na função New(), após settingsService
func New(ctx context.Context) (context.Context, *Dependency, error) {
    // ...código existente...
    
    // Adicione estas linhas após settingsService
    // Inicialize o repositório (CRUD) e o serviço
    ${sanitizedPackageName}Repository, err := crud.NewRepository(cmp.Database, crud.OnlyCreate, false, ${sanitizedPackageName}.${PascalCasePackageName}{})
    if err != nil {
        return nil, nil, err
    }
        
    ${sanitizedPackageName}Service, err := ${sanitizedPackageName}.NewService(${sanitizedPackageName}Repository)
    if err != nil {
        return nil, nil, err
    }

    srv := Services{
        Settings: settingsService,
        ${PascalCasePackageName}: ${sanitizedPackageName}Service,  // <- ADICIONE ESTA LINHA
    }
    
    // ...resto do código...
}
\`\`\`

**Import necessário no container.go:**
\`\`\`go
import (
    // ...imports existentes...
    "${projectModule}/pkg/domains/${sanitizedPackageName}"
)
\`\`\`

### 2. \`internal/api/handler.go\`

Adicione as rotas do novo domínio na função \`Handler()\`:

\`\`\`go
func Handler(ctx context.Context, dep *container.Dependency, withDefaultMiddlewares bool) http.Handler {
    // ...código existente...
    
    r.Route("/api", func(r chi.Router) {
        ${isPublic ? `r.Route("/public", func(r chi.Router) {
            r.Mount("/${sanitizedPackageName}", ${sanitizedPackageName}Transport.NewHTTPHandler(dep.Services.${PascalCasePackageName}))  // <- ADICIONE ESTA LINHA
        })` : `r.With(coreMiddleware.IsSuperAdmin()).Route("/private", func(r chi.Router) {
            r.Mount("/settings", settingsTransport.NewHTTPHandler(dep.Services.Settings))
            r.Mount("/${sanitizedPackageName}", ${sanitizedPackageName}Transport.NewHTTPHandler(dep.Services.${PascalCasePackageName}))  // <- ADICIONE ESTA LINHA
        })`}
    })
    
    return r
}
\`\`\`

**Import necessário no handler.go:**
\`\`\`go
import (
    // ...imports existentes...
    ${sanitizedPackageName}Transport "${projectModule}/pkg/domains/${sanitizedPackageName}/transport"
)
\`\`\`

### 3. Verificação

Após as configurações:

1. Execute \`make build\` para verificar se não há erros de compilação
2. Execute \`make generate\` para atualizar o Swagger
3. Inicie a aplicação com debug (F5) ou \`make hot\` e acesse \`/swagger\` para ver os novos endpoints

---

## Escopo

**Tipo:** ${scopeDescription.charAt(0).toUpperCase() + scopeDescription.slice(1)}  
**Base URL:** \`/api/${scope}/${sanitizedPackageName}\`

## Arquivos Gerados

- \`model.go\` - Estruturas de dados e modelos
- \`service.go\` - Interface e implementação da lógica de negócio
- \`endpoint.go\` - Endpoints do go-kit com documentação Swagger
- \`transport/http.go\` - Handlers HTTP usando chi router
- \`README.md\` - Esta documentação


## Personalização

### 1. Modificar o Modelo (\`model.go\`)

Edite a struct \`${PascalCasePackageName}Data\` para adicionar os campos específicos do seu domínio:

\`\`\`go
type ${PascalCasePackageName}Data struct {
    // Seus campos personalizados aqui
    Name        string \`json:"name" validate:"required" gorm:"type:varchar(100);not null"\`
    Status      string \`json:"status" gorm:"type:varchar(20);default:'active'"\`
    // ... outros campos
}
\`\`\`

### 2. Customizar Validações (\`endpoint.go\`)

Adicione validações específicas nos endpoints conforme necessário:

\`\`\`go
func Create(svc ServiceI) endpoint.Endpoint {
    return func(ctx context.Context, request any) (any, error) {
        req, ok := request.(${PascalCasePackageName}Data) // <- Validação de request
        if !ok {
            return nil, errors.ErrDecodeBody // <- Tratamento de erro
        }

        // Adicione suas validações customizadas aqui
        if req.Key == "" {
            return nil, errors.New("key is required")
        }

        model := req.ToModel()
        return model, svc.Create(ctx, model)
    }
}
\`\`\`

### 3. Implementar Lógica de Negócio (\`service.go\`)

Adicione regras de negócio específicas no service:

\`\`\`go
func (s *Service) Create(ctx context.Context, param *${PascalCasePackageName}) error {
    // Adicione validações de negócio aqui
    
    // Exemplo: verificar duplicatas
    existing := ${PascalCasePackageName}{}
    err := s.repository.GetByField(ctx, &existing, "key", param.Key)
    if err == nil {
        return errors.New("key already exists")
    }
    
    return s.repository.Create(ctx, &param)
}
\`\`\`

### 4. Adicionar Middlewares (\`transport/http.go\`)

Customize middlewares específicos para este domínio:

\`\`\`go
func NewHTTPHandler(svc ${sanitizedPackageName}.ServiceI) stdHTTP.Handler {
    options := []http.ServerOption{
        http.ServerErrorEncoder(errs.ErrorHandler),
        // Adicione middlewares customizados aqui
    }
    
    // ... resto do código
}
\`\`\`

## Testando

### Via Swagger
Acesse \`/swagger\` na aplicação para testar os endpoints interativamente.

## Migrations

Se você modificou o modelo, gere e execute as migrations:

\`\`\`bash
# Gerar migration (se estiver usando atlas ou goose)
make migration/create name=create_${sanitizedPackageName}_table

# Aplicar migrations
make migration/up
\`\`\`

## Próximos Passos

1. **Customizar o modelo** - Adicione os campos específicos do seu domínio
2. **Implementar validações** - Adicione regras de validação nos endpoints
3. **Criar testes** - Implemente testes unitários e de integração
4. **Documentar APIs** - Atualize as anotações Swagger conforme necessário
5. **Adicionar índices** - Configure índices de banco de dados se necessário

## Observações

- Este domínio herda de \`crud.BaseOrganizationModel\`, incluindo campos padrão como \`id\`, \`created_at\`, \`updated_at\`, etc.
- ${isPublic ? 'Por ser público, certifique-se de implementar autenticação/autorização adequada se necessário.' : 'Por ser privado, já possui middleware de autenticação de super admin.'}
- Lembre-se de atualizar a documentação Swagger executando \`make generate\` após modificações.

## Links Úteis

- [Documentação yby-go-pkg/crud](https://github.com/tupi-fintech/yby-go-pkg/tree/main/crud)
- [Go-kit Documentation](https://gokit.io/)
- [Chi Router](https://github.com/go-chi/chi)
`.trim();
}