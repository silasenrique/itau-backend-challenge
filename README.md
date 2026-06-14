# Password Validator API

API web em Go para validação de senhas segundo seis regras de segurança. O projeto implementa três estratégias de validação distintas (Unicode, Regex e Library) com uma arquitetura limpa, extensível e testável.

## Regras de Validação

Uma senha é considerada válida quando atende **simultaneamente** a:

1. Nove ou mais caracteres (contados como runes UTF-8)
2. Ao menos 1 dígito (ASCII `0-9`)
3. Ao menos 1 letra minúscula (ASCII `a-z`)
4. Ao menos 1 letra maiúscula (ASCII `A-Z`)
5. Ao menos 1 caractere especial dentre `!@#$%^&*()-+`
6. Nenhum caractere repetido na string inteira

> **Nota:** A presença de **qualquer espaço em branco** (espaço, tab, newline, etc.) em qualquer posição torna a senha imediatamente inválida.

## Arquitetura

```
cmd/
  main.go              — ponto de entrada (bootstrapping da API)
internal/
  api/
    api.go             — configuração do servidor HTTP (net/http)
    api_test.go        — testes de integração (httptest)
    handlers/
      password.go      — handler POST /password/
    utils/
      middleware.go    — filtro de método HTTP
      write.go         — helper de escrita JSON
  service/
    validation.go      — camada de serviço (orquestração)
  validators/
    validator.go       — interface PasswordValidator
    unicode.go         — validação iterando runes individualmente
    regex.go           — validação via expressões regulares
    result.go          — struct ValidateResult (Result + Warning)
    errors.go          — mensagens padronizadas de violação
  factory/
    factory.go         — instanciação do validador via configuração
```

### Design Patterns

- **Strategy:** as três implementações (`UnicodeValidate`, `RegexValidate`, `LibraryValidate`) são intercambiáveis através da interface `PasswordValidator`
- **Factory:** `ValidatorFactory` instancia a implementação correta baseada na configuração
- **Adapter (Library):** encapsula a biblioteca de terceiros por trás da interface própria

## Pré-requisitos

- [Go](https://go.dev/) 1.26+ (ou versão compatível com `go.mod`)
- [mise](https://mise.jdx.dev/) (opcional — para gerenciamento de variáveis de ambiente de desenvolvimento)
- `curl` ou PowerShell (para testar a API)

## Como Executar

### 1. Usando MISE (recomendado para desenvolvimento)

O projeto inclui um arquivo `mise.toml` que já define as variáveis de ambiente de desenvolvimento. Com o `mise` instalado, basta:

```bash
# Entrar no diretório (o mise ativa automaticamente se .mise.toml estiver presente)
cd /path/to/pass

# Verificar variáveis carregadas
mise env

# Executar o servidor
mise exec go run ./cmd/main.go
```

O `mise.toml` atual define:

```toml
[env]
PASSWORD_VALIDATOR_TYPE = 'regex'
NODE_ENV = 'dev'
```

Você pode alterar o validador editando o `mise.toml` ou sobrescrevendo via linha de comando:

```bash
# Usar validador Unicode
PASSWORD_VALIDATOR_TYPE=unicode mise exec go run ./cmd/main.go

# Usar validador Regex (padrão do mise.toml)
PASSWORD_VALIDATOR_TYPE=regex mise exec go run ./cmd/main.go
```

> **Nota:** `mise` expande as variáveis de ambiente automaticamente para o shell e a aplicação. Isso elimina a necessidade de exportar manualmente ou criar múltiplos arquivos `.env`.

### 2. Usando Go diretamente (sem MISE)

```bash
# Clonar o repositório
git clone https://github.com/silasenrique/pass.git
cd pass

# Baixar dependências
go mod download

# Executar com validador padrão (unicode)
go run ./cmd/main.go

# Ou com um validador específico
PASSWORD_VALIDATOR_TYPE=regex go run ./cmd/main.go
PASSWORD_VALIDATOR_TYPE=library go run ./cmd/main.go
```

### 3. Compilando e executando binário

```bash
# Compilar
go build -o pass-validator ./cmd/main.go

# Executar
./pass-validator
```

## Testes

```bash
# Todos os testes
go test ./...

# Testes com verbose
go test -v ./...

# Testes de integração (API)
go test -v ./internal/api/
```

## Como Usar a API

A API expõe um único endpoint:

| Método | Endpoint | Content-Type |
|--------|----------|--------------|
| POST   | `/password/` | `application/json` |

### Request

```json
{
  "password": "AbTp9!fok"
}
```

### Response (sucesso — HTTP 200)

```json
{
  "result": true,
  "warning": []
}
```

### Response (senha inválida — HTTP 400)

```json
{
  "result": false,
  "warning": [
    "a senha deve ter no mínimo 9 caracteres",
    "a senha deve conter ao menos um número",
    "a senha deve conter ao menos uma letra maiúscula",
    "a senha deve conter ao menos um caractere especial (!@#$%^&*()-+)"
  ]
}
```

### Exemplos com curl

#### Senha válida

```bash
curl -X POST http://localhost:8080/password/ \
  -H "Content-Type: application/json" \
  -d '{"password":"AbTp9!fok"}'
```

**Saída esperada:**
```json
{"result":true,"warning":[]}
```

#### Senha inválida (muito curta + sem dígito)

```bash
curl -X POST http://localhost:8080/password/ \
  -H "Content-Type: application/json" \
  -d '{"password":"abc"}'
```

**Saída esperada:**
```json
{"result":false,"warning":["a senha deve ter no mínimo 9 caracteres","a senha deve conter ao menos um número","a senha deve conter ao menos uma letra maiúscula","a senha deve conter ao menos um caractere especial (!@#$%^&*()-+)"]}
```

#### Senha com espaço (inválida)

```bash
curl -X POST http://localhost:8080/password/ \
  -H "Content-Type: application/json" \
  -d '{"password":"AbTp9 fok"}'
```

**Saída esperada:**
```json
{"result":false,"warning":["a senha não pode conter espaços"]}
```

#### Senha com caracteres repetidos

```bash
curl -X POST http://localhost:8080/password/ \
  -H "Content-Type: application/json" \
  -d '{"password":"AbTp9!foo"}'
```

**Saída esperada:**
```json
{"result":false,"warning":["a senha não pode conter caracteres repetidos"]}
```

### Exemplos com PowerShell

#### Senha válida

```powershell
$body = @{ password = "AbTp9!fok" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/password/" -Method Post -ContentType "application/json" -Body $body
```

**Saída esperada:**
```
result warning
------ -------
  True {}
```

#### Senha inválida (sem maiúscula)

```powershell
$body = @{ password = "abtp9!fok" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/password/" -Method Post -ContentType "application/json" -Body $body
```

**Saída esperada:**
```
result warning
------ -------
 False {a senha deve conter ao menos uma letra maiúscula}
```

#### Senha com espaço (inválida)

```powershell
$body = @{ password = "AbTp9 fok" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/password/" -Method Post -ContentType "application/json" -Body $body
```

**Saída esperada:**
```
result warning
------ -------
 False {a senha não pode conter espaços}
```

#### Usando Invoke-WebRequest (alternativa)

Se preferir ter acesso ao status code completo:

```powershell
$body = @{ password = "AbTp9!fok" } | ConvertTo-Json
$response = Invoke-WebRequest -Uri "http://localhost:8080/password/" -Method Post -ContentType "application/json" -Body $body
$response.StatusCode  # 200
$response.Content     # {"result":true,"warning":[]}
```

## Decisões Técnicas

### 1. Interface `Validate(password string) *ValidateResult` ao invés de `IsValid(password string) bool`

A spec original do desafio sugere apenas um booleano, mas optamos por retornar uma struct (`ValidateResult`) com `Result` e `Warning[]`. Isso permite que a API retorne **feedback detalhado** sobre quais regras foram violadas, melhorando a experiência de quem consome a API. Essa mudança está documentada no [ADR 0007](docs/adr/0007-password-validator-interface-contract.md).

### 2. Três implementações de validação

- **Unicode:** iteramos rune por rune. É a mais performática para strings grandes e dá controle total sobre cada caractere.
- **Regex:** usamos expressões regulares pré-compiladas para as 5 primeiras regras. A regra 6 (sem repetição) ainda exige iteração.
- **Library:** delega para `go-playground/validator/v10` (não implementado no momento).

A equivalência semântica entre os três é garantida por testes de integração compartilhados.

### 3. `net/http` da stdlib

Não usamos frameworks como Gin ou Echo. Para um único endpoint, `net/http` da stdlib é suficiente, evita dependências externas e demonstra conhecimento profundo da linguagem.

### 4. Porta 8080 hardcoded

A porta foi mantida hardcoded (`:8080`) por simplicidade. Em ambiente de produção, a porta deveria ser configurável via variável de ambiente (ex: `PORT`).

### 5. Status code 400 para senha inválida

Retornamos `HTTP 400` quando a senha é inválida e `HTTP 200` quando é válida. Isso permite que clientes diferenciem visualmente sucesso e falha sem precisar inspecionar o JSON. O corpo sempre contém o `result` booleano e a lista de `warning`.

## Premissas Assumidas

Durante o desenvolvimento, algumas decisões foram tomadas baseadas em interpretações do enunciado:

1. **"Espaço em branco" inclui todos os caracteres Unicode de espaço:** não apenas o espaço simples (`0x20`), mas também tab, newline, carriage return, etc. Isso é mais rigoroso que a spec literal e evita ambiguidade.

2. **Caracteres especiais são exatamente `!@#$%^&*()-+`:** não usamos bibliotecas de categorização Unicode para definir "especial". O conjunto é fixo e literal.

3. **Dígitos, maiúsculas e minúsculas são ASCII:** `0-9`, `a-z`, `A-Z`. Caracteres acentuados ou de outros alfabetos não contam para essas regras.

4. **Regra 6 (sem repetição) aplica-se à string inteira:** qualquer caractere que apareça mais de uma vez torna a senha inválida. Não é apenas dentro do conjunto de especiais.

5. **O `Library Validator` não está implementado:** a factory retorna erro para `library`. O ADR 0003 define a estratégia, mas a implementação depende de uma biblioteca de validação de structs que não foi incluída para manter o projeto enxuto.

## Documentação

- [Contexto do domínio](CONTEXT.md)
- [Especificação do desafio](docs/spec/challenge.md)
- [ADRs — Architecture Decision Records](docs/adr/)
