# Guia de Correção de Regras de Lint

Este documento explica como corrigir os erros de lint que estão atualmente excluídos na configuração `.golangci.yml`. O objetivo é ajudar desenvolvedores a entender e resolver esses problemas progressivamente.

## 📋 Índice

- [errcheck - Verificação de Erros](#errcheck---verificação-de-erros)
- [gosec - Segurança](#gosec---segurança)
- [revive - Estilo de Código](#revive---estilo-de-código)
- [staticcheck - Análise Estática](#staticcheck---análise-estática)
- [govet - Verificações do Go Vet](#govet---verificações-do-go-vet)
- [unparam - Parâmetros Não Utilizados](#unparam---parâmetros-não-utilizados)

---

## errcheck - Verificação de Erros

### 🔴 Problema: `Error return value is not checked`

**Por que isso é um problema:**
Ignorar valores de erro pode levar a bugs silenciosos, vazamento de recursos (arquivos não fechados, conexões abertas), perda de dados (flush não executado), e comportamento indefinido. Erros não tratados tornam debugging muito mais difícil, pois problemas só aparecem indiretamente em etapas posteriores.

### ✅ Como corrigir:

#### 1. Operações de Close

```go
// ❌ Incorreto
defer file.Close()

// ✅ Correto
defer func() {
    if err := file.Close(); err != nil {
        log.With(ctx, log.Err(err)).Error("failed to close file")
    }
}()
```

#### 2. Operações de Flush

```go
// ❌ Incorreto
writer.Flush()

// ✅ Correto
if err := writer.Flush(); err != nil {
    return fmt.Errorf("failed to flush writer: %w", err)
}
```

#### 3. Operações de RemoveAll

```go
// ❌ Incorreto
os.RemoveAll("/tmp/mydir")

// ✅ Correto
if err := os.RemoveAll("/tmp/mydir"); err != nil {
    log.With(ctx, log.Err(err)).Error("failed to remove directory")
    return fmt.Errorf("failed to remove directory: %w", err)
}
```

#### 4. Print functions (stdout/stderr)

```go
// ❌ Incorreto
fmt.Println("message")

// ✅ Correto - Se realmente pode ignorar
_ = fmt.Println("message")

// ✅ Melhor ainda - Use logging adequado
log.With(ctx).Info("message")
```

#### 5. Setenv/Unsetenv

```go
// ❌ Incorreto
os.Setenv("VAR", "value")

// ✅ Correto
if err := os.Setenv("VAR", "value"); err != nil {
    return fmt.Errorf("failed to set environment variable: %w", err)
}
```

---

## gosec - Segurança

### 🔴 G104: Audit errors not checked

**Por que isso é um problema:**
Não verificar erros é uma vulnerabilidade de segurança crítica. Operações de I/O, sistema de arquivos e rede podem falhar silenciosamente, levando a estados inconsistentes, corrupção de dados, ou comportamentos de segurança inesperados. Atacantes podem explorar falhas não detectadas para contornar validações ou causar comportamentos anômalos.

### ✅ Como corrigir:

Sempre verifique erros retornados, especialmente em operações de I/O e sistema:

```go
// ❌ Incorreto
file.Write(data)

// ✅ Correto
if _, err := file.Write(data); err != nil {
    return fmt.Errorf("failed to write to file: %w", err)
}
```

---

### 🔴 G113: Potential uncontrolled memory consumption

**Por que isso é um problema:**
Ler dados ilimitados de fontes externas (requisições HTTP, arquivos, streams) pode causar ataques de negação de serviço (DoS). Um atacante pode enviar payloads gigantescos que consomem toda a memória disponível, travando ou derrubando a aplicação. Isso é especialmente crítico em APIs públicas.

### ✅ Como corrigir:

Limite o tamanho de leitura de dados externos:

```go
// ❌ Incorreto
data, err := io.ReadAll(req.Body)

// ✅ Correto
const maxBodySize = 10 * 1024 * 1024 // 10MB
limitedReader := io.LimitReader(req.Body, maxBodySize)
data, err := io.ReadAll(limitedReader)
if err != nil {
    return fmt.Errorf("failed to read body: %w", err)
}
```

---

### 🔴 G204: Subprocess launched with a potential tainted input

**Por que isso é um problema:**
Executar comandos do sistema com inputs de usuário não validados é uma das vulnerabilidades mais críticas (command injection). Atacantes podem injetar comandos maliciosos usando caracteres especiais (`;`, `|`, `&&`, etc.) para executar código arbitrário no servidor, roubar dados, ou comprometer o sistema completamente.

### ✅ Como corrigir:

#### 1. Valide entradas antes de usar em comandos

```go
// ❌ Incorreto
cmd := exec.Command("sh", "-c", userInput)

// ✅ Correto - Validar entrada
func isValidCommand(cmd string) bool {
    allowedCommands := []string{"list", "info", "status"}
    for _, allowed := range allowedCommands {
        if cmd == allowed {
            return true
        }
    }
    return false
}

if !isValidCommand(userInput) {
    return errors.New("invalid command")
}
cmd := exec.Command("myapp", userInput)
```

#### 2. Use lista de argumentos ao invés de shell

```go
// ❌ Incorreto - usa shell
cmd := exec.Command("sh", "-c", fmt.Sprintf("ls %s", dir))

// ✅ Correto - argumentos separados
cmd := exec.Command("ls", dir)
```

#### 3. Sanitize e escape caracteres especiais

```go
import "github.com/kballard/go-shellquote"

// ✅ Correto
safeArg := shellquote.Join(userInput)
cmd := exec.Command("mycommand", safeArg)
```

---

### 🔴 G306: Expect WriteFile permissions to be 0600 or less

**Por que isso é um problema:**
Permissões de arquivo muito permissivas expõem dados sensíveis (configurações, credenciais, tokens) a outros usuários do sistema. Em ambientes compartilhados ou comprometidos, qualquer usuário local pode ler arquivos com permissões 0644 ou 0666. Isso viola o princípio do menor privilégio e pode levar a vazamento de informações críticas.

### ✅ Como corrigir:

Use permissões mais restritivas para arquivos:

```go
// ❌ Incorreto
err := os.WriteFile("/tmp/config.json", data, 0644)

// ✅ Correto - Apenas owner pode ler/escrever
err := os.WriteFile("/tmp/config.json", data, 0600)

// ✅ Para diretórios - máximo 0750
err := os.MkdirAll("/tmp/mydir", 0750)
```

**Permissões recomendadas:**

- Arquivos sensíveis: `0600` (rw-------)
- Arquivos de configuração: `0600`
- Diretórios privados: `0700` (rwx------)
- Diretórios compartilhados no grupo: `0750` (rwxr-x---)

---

### 🔴 G307: Deferring unsafe method

**Por que isso é um problema:**
Quando você usa `defer` para fechar recursos sem verificar o erro, falhas podem passar despercebidas. Isso é especialmente problemático com HTTP response bodies, arquivos e conexões de banco de dados. Erros ao fechar podem indicar dados não completamente lidos, transações incompletas, ou problemas de rede que precisam ser registrados para debugging.

### ✅ Como corrigir:

Verifique erros ao fechar recursos em defer:

```go
// ❌ Incorreto
defer resp.Body.Close()

// ✅ Correto
defer func() {
    if err := resp.Body.Close(); err != nil {
        log.With(ctx, log.Err(err)).Error("failed to close response body")
    }
}()
```

---

### 🔴 Use of unsafe calls should be audited

**Por que isso é um problema:**
O pacote `unsafe` bypassa as garantias de segurança de tipos e memória do Go. Uso incorreto pode causar corrupção de memória, crashes, comportamento indefinido, e vulnerabilidades de segurança. Código unsafe também quebra a portabilidade e pode falhar silenciosamente em diferentes arquiteturas ou versões do Go.

### ✅ Como corrigir:

Evite o uso do pacote `unsafe` sempre que possível:

```go
// ❌ Incorreto - uso desnecessário de unsafe
import "unsafe"
ptr := unsafe.Pointer(&myStruct)

// ✅ Correto - use reflexão ou conversões seguras
// Se realmente necessário, documente o motivo
// nolint:gosec // Necessário para integração com biblioteca C
ptr := unsafe.Pointer(&myStruct)
```

---

### 🔴 Subprocess launching should be audited

**Por que isso é um problema:**
Executar comandos do sistema baseados em variáveis dinâmicas sem whitelist ou validação rigorosa abre portas para command injection. Mesmo que os argumentos sejam validados, o comando base pode ser manipulado. Isso é especialmente perigoso em sistemas que processam input de usuários ou de fontes externas não confiáveis.

### ✅ Como corrigir:

```go
// ❌ Incorreto - comando dinâmico sem validação
cmd := exec.Command(userCommand, args...)

// ✅ Correto - whitelist de comandos permitidos
allowedCommands := map[string]bool{
    "git": true,
    "ls":  true,
}

if !allowedCommands[userCommand] {
    return errors.New("command not allowed")
}

cmd := exec.Command(userCommand, args...)
```

---

### 🔴 Potential file inclusion via variable

**Por que isso é um problema:**
Caminhos de arquivo fornecidos por usuários podem conter sequências de path traversal (`../`, `../../`) que permitem acessar arquivos fora do diretório permitido. Atacantes podem ler arquivos sensíveis do sistema (`/etc/passwd`, chaves SSH, código fonte, credenciais) ou sobrescrever arquivos críticos, comprometendo totalmente a aplicação.

### ✅ Como corrigir:

Valide e sanitize caminhos de arquivo:

```go
import "path/filepath"

// ❌ Incorreto
data, err := os.ReadFile(userProvidedPath)

// ✅ Correto - valide o caminho
func isValidPath(path string) error {
    // Limpe o caminho
    cleanPath := filepath.Clean(path)
    
    // Verifique se não tenta escapar do diretório base
    if !filepath.IsAbs(cleanPath) {
        cleanPath = filepath.Join("/base/dir", cleanPath)
    }
    
    // Verifique se está dentro do diretório permitido
    if !strings.HasPrefix(cleanPath, "/allowed/directory") {
        return errors.New("path outside allowed directory")
    }
    
    return nil
}

if err := isValidPath(userProvidedPath); err != nil {
    return err
}
data, err := os.ReadFile(userProvidedPath)
```

---

### 🔴 Expect directory permissions to be 0750 or less

**Por que isso é um problema:**
Diretórios com permissões excessivas (0777, 0755 para dados sensíveis) permitem que outros usuários listem, leiam ou até modifiquem conteúdo. Em servidores compartilhados ou ambientes multi-tenant, isso pode expor estrutura de dados, nomes de arquivos sensíveis, e permitir escalonamento de privilégios através de manipulação de diretórios.

### ✅ Como corrigir:

```go
// ❌ Incorreto
err := os.MkdirAll("/tmp/mydir", 0777)

// ✅ Correto
err := os.MkdirAll("/tmp/mydir", 0750)

// ✅ Para diretórios privados
err := os.MkdirAll("/tmp/private", 0700)
```

---

## revive - Estilo de Código

### 🔴 package-comments: should have a package comment

**Por que isso é um problema:**
Pacotes sem documentação são difíceis de entender e usar. Comentários de pacote aparecem no `go doc` e na documentação gerada, ajudando outros desenvolvedores (e você no futuro) a entender rapidamente o propósito e responsabilidades do pacote. Falta de documentação aumenta o tempo de onboarding e a probabilidade de uso incorreto.

### ✅ Como corrigir:

Adicione comentário de documentação no início de cada pacote:

```go
// ❌ Incorreto
package users

// ✅ Correto
// Package users provides functionality for user management
// including creation, authentication, and profile management.
package users
```

**Formato recomendado:**

```go
// Package [name] [descrição concisa do que o pacote faz].
//
// [Descrição mais detalhada se necessário, explicando:]
// - Responsabilidades principais
// - Padrões de uso
// - Dependências importantes
package [name]
```

**Exemplos práticos:**

```go
// Package settings handles organization and system settings management.
// It provides CRUD operations for settings with organization-scoped access control.
package settings

// Package transport provides HTTP transport layer for the API endpoints.
package transport

// Package errors defines common business errors used across all domains.
package errors
```

---

### 🔴 QF1008: could remove embedded field

**Por que isso é um problema:**
Campos embedded desnecessários adicionam complexidade ao código sem benefício real. Eles podem causar confusão sobre quais métodos estão disponíveis, conflitos de nomes, e tornar a estrutura menos clara. Se o embedding não está sendo usado para composição ou reutilização de comportamento, é melhor ser explícito.

### ✅ Como corrigir:

Esta regra sugere simplificar estruturas removendo campos embedded desnecessários:

```go
// ❌ Se o campo embedded não adiciona valor
type User struct {
    BaseModel // Apenas usado para herdar campos, mas não há polimorfismo
    Name string
}

// ✅ Melhor - seja explícito se necessário
type User struct {
    ID        id.ID
    CreatedAt time.Time
    UpdatedAt time.Time
    Name      string
}

// ✅ OK - embedded quando realmente compartilha comportamento
type User struct {
    BaseModel // Usa métodos de BaseModel
    Name string
}
```

**Nota:** No nosso projeto, mantemos `BaseModel` e `BaseOrganizationModel` embedded porque:

1. Padronizam campos comuns (ID, timestamps, soft delete)
2. São usados pelo GORM para auto-gerenciar esses campos
3. Facilitam manutenção centralizada

---

## govet - Verificações do Go Vet

### 🔴 shadow: declaration shadows declaration

**Por que isso é um problema:**
Variable shadowing cria bugs sutis e difíceis de detectar. Quando você redeclara `err` ou `ok` em um escopo interno, a variável externa mantém seu valor antigo, levando a comportamentos inesperados. Você pode pensar que está tratando um erro quando na verdade está verificando um erro diferente, ou ignorando completamente o erro real.

### ✅ Como corrigir:

Evite redeclarar variáveis `err` e `ok` em escopos aninhados:

```go
// ❌ Incorreto
err := doSomething()
if err != nil {
    // ...
}

if someCondition {
    err := doSomethingElse() // Shadow da variável err externa
    if err != nil {
        // Este err é diferente do err externo!
    }
}
// O err original continua com o primeiro valor

// ✅ Correto - Opção 1: Reutilizar a mesma variável
var err error
err = doSomething()
if err != nil {
    return fmt.Errorf("first operation failed: %w", err)
}

err = doSomethingElse()
if err != nil {
    return fmt.Errorf("second operation failed: %w", err)
}

// ✅ Correto - Opção 2: Usar nomes descritivos
err := doSomething()
if err != nil {
    return fmt.Errorf("failed to do something: %w", err)
}

if someCondition {
    err2 := doSomethingElse()
    if err2 != nil {
        return fmt.Errorf("failed to do something else: %w", err2)
    }
}

// ✅ Correto - Opção 3: Tratar imediatamente
if err := doSomething(); err != nil {
    return fmt.Errorf("failed: %w", err)
}

if someCondition {
    if err := doSomethingElse(); err != nil {
        return fmt.Errorf("failed: %w", err)
    }
}
```

**Exemplo comum com `ok`:**

```go
// ❌ Incorreto
value, ok := cache.Get("key1")
if !ok {
    // ...
}

if needsCheck {
    value, ok := cache.Get("key2") // Shadow de ok
    if !ok {
        // ...
    }
}

// ✅ Correto
value1, ok := cache.Get("key1")
if !ok {
    return errors.New("key1 not found")
}

if needsCheck {
    value2, ok := cache.Get("key2")
    if !ok {
        return errors.New("key2 not found")
    }
}
```

---

## unparam - Parâmetros Não Utilizados

### 🔴 parameter always receives the same value

**Por que isso é um problema:**
Parâmetros que sempre recebem o mesmo valor indicam design de API inadequado. Eles adicionam complexidade desnecessária, confundem usuários da API sobre quais valores são válidos, e tornam o código mais difícil de manter. Se um parâmetro nunca varia, ele não deveria ser um parâmetro.

### ✅ Como corrigir:

#### 1. Remova parâmetros que sempre recebem o mesmo valor

```go
// ❌ Incorreto - always passa true
func processUser(ctx context.Context, user User, validate bool) error {
    if validate {
        // validação...
    }
    // ...
}

// Todas as chamadas:
processUser(ctx, user, true)
processUser(ctx, otherUser, true)

// ✅ Correto - remova o parâmetro
func processUser(ctx context.Context, user User) error {
    // Sempre valida
    if err := validateUser(user); err != nil {
        return err
    }
    // ...
}
```

#### 2. Se realmente precisa do parâmetro (para testes), documente

```go
// ✅ Aceitável se necessário para testes
// skipValidation permite pular validação em testes
func processUser(ctx context.Context, user User, skipValidation bool) error {
    if !skipValidation {
        if err := validateUser(user); err != nil {
            return err
        }
    }
    // ...
}
```

#### 3. Use opções funcionais para parâmetros variáveis

```go
// ✅ Melhor para múltiplas opções
type ProcessOption func(*processConfig)

type processConfig struct {
    validate bool
    cache    bool
}

func WithValidation(v bool) ProcessOption {
    return func(c *processConfig) {
        c.validate = v
    }
}

func processUser(ctx context.Context, user User, opts ...ProcessOption) error {
    cfg := processConfig{validate: true, cache: true}
    for _, opt := range opts {
        opt(&cfg)
    }
    // ...
}

// Uso flexível
processUser(ctx, user) // defaults
processUser(ctx, user, WithValidation(false))
```

---

## 🎯 Estratégia de Correção Gradual

### Fase 1: Correções de Segurança (Prioridade Alta)

1. G104 - Verificação de erros
2. G204 - Subprocess com inputs validados
3. G306 - Permissões de arquivo
4. G307 - Erros em defer

### Fase 2: Qualidade de Código (Prioridade Média)

1. errcheck - Verificação de erros em Close, Flush, etc.
2. package-comments - Documentação de pacotes
3. shadow - Variáveis shadowing

### Fase 3: Refinamentos (Prioridade Baixa)

1. unparam - Parâmetros não utilizados
2. QF1008 - Campos embedded desnecessários
3. stutters - Nomes redundantes

### Como Aplicar

#### Execute o linter

```bash
make lint-fix
```

#### Identifique os erros pendentes

```bash
golangci-lint run --no-config --disable-all --enable=errcheck,gosec,revive,staticcheck,govet,unparam
```

#### Corrija por categoria Escolha uma categoria de cada vez e corrija todos os casos

#### Remova exclusões gradualmente Após corrigir todos os casos de uma regra, remova-a do `.golangci.yml`

#### Teste Execute os testes após cada correção

```bash
make test
```

---

## 📚 Recursos Adicionais

- [golangci-lint documentation](https://golangci-lint.run/)
- [gosec rules](https://github.com/securego/gosec#available-rules)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [yby-go-pkg documentation](https://github.com/tupi-fintech/yby-go-pkg)

---

## ⚠️ Notas Importantes

1. **Não ignore erros silenciosamente:** Se realmente precisa ignorar um erro, use `_ = ` e adicione um comentário explicando o motivo.

2. **Segurança primeiro:** Priorize correções das regras gosec, especialmente aquelas relacionadas a inputs de usuário.

3. **Testes:** Sempre execute testes após correções para garantir que a funcionalidade não foi afetada.

4. **Code Review:** Revise as mudanças com a equipe antes de remover exclusões do lint.

5. **Documentação:** Mantenha este documento atualizado conforme novas regras são adicionadas ou removidas.
