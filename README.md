# Password Validator API

API web em Go para validação de senhas segundo seis regras de segurança. O projeto implementa três estratégias de validação distintas (Unicode e Regex) com uma arquitetura limpa, extensível e testável.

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
  main.go                    — ponto de entrada
internal/
  api/
    api.go                   — configuração do servidor HTTP/API
    api_test.go              — testes de integração
    handlers/
      password.go            — handler POST /password/validate
    utils/
      middleware.go          — filtro de método HTTP
      write.go               — helper de escrita JSON
  service/
    validation.go            — camada de serviço
  validators/
    unicode.go               — validação iterando runes (char) individualmente
    regex.go                 — validação via regex
    validators_test.go       — testes de unidade para as duas validações
  factory/
    factory.go               — instanciação do validador via configuração
    factory_test.go          — testes de unidade da factory
  domain/
    validator.go             — interface PasswordValidator
    result.go                — struct ValidateResult (Result + Warning)
    rule.go                  — struct Requirements e mensagens padronizadas de violação
    rule_test.go             — testes de unidade do Requirements
    password.go              — struct Password e métodos de domínio (IsASCII, ContainRepeatedRune)
    password_test.go         — testes de unidade para Password
```

### Design Patterns

- **Strategy:** disponível duas implementações (`UnicodeValidate`, `RegexValidate`) que podem ser trocadas através da variavel de ambiente `PASSWORD_VALIDATOR_TYPE`. Ambas as validações implementam a interface `PasswordValidator`, ou seja, possuem o mesmo contrado, podendo ter comportamentos diferentes. 
- **Factory:** `ValidatorFactory` instancia a implementação correta baseada na configuração

### Estratégias

#### Arquitetura
As interfaces em Go são contratos que encapsulam comportamentos, então foi utilizado o conceito de contrato de Interface para deixar o código adaptavel. Os validadores `UnicodeValidate` e `RegexValidate`, utilizam abordagens diferentes para realizar o mesmo tipo de ação, ambos implementam o metodo `Validate(password *Password) *ValidateResult` que é o contrato de comportamento da Interface.

A `factory` instancia o validador correto baseado na variável de ambiente `PASSWORD_VALIDATOR_TYPE`. O `service`, através de injeção de dependência, recebe apenas o contrato da interface PasswordValidator, não o tipo concreto, respeitando o encapsulamento do comportamento.

#### Testes
- Foi construido testes de **integração** a partir da camada de API
- Foi construido testes **unitários** para a camada `factory`, `validators` e `domain`

#### Validação das senhas
- Está sendo desconsiderado qualquer caracter não ASCII
- Mensagens de dominio retornadas:
  - a senha deve conter ao menos uma letra minúscula
  - a senha deve conter ao menos um número
  - a senha deve conter ao menos um caractere especial (!@#$%^&*()-+)
  - a senha deve conter ao menos uma letra maiúscula
  - a senha não pode conter espaços
  - a senha deve ter no mínimo 9 caracteres
  - a senha não pode conter caracteres repetidos
  - encontrado caracteres que não ASCII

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

O `mise.toml` atual define:

```toml
[env]
PASSWORD_VALIDATOR_TYPE = 'regex'
API_PORT = 8080
NODE_ENV = 'dev'
```

Você pode alterar o validador editando o `mise.toml` ou sobrescrevendo via linha de comando:

```bash
# Usar validador Unicode
PASSWORD_VALIDATOR_TYPE=unicode

# Usar validador Regex (padrão do mise.toml)
PASSWORD_VALIDATOR_TYPE=regex
```

> **Nota:** `mise` expande as variáveis de ambiente automaticamente para o shell e a aplicação. Isso elimina a necessidade de exportar manualmente ou criar múltiplos arquivos `.env`.

### 2. Usando Go diretamente (sem MISE)

```bash
# Clonar o repositório
git clone https://github.com/silasenrique/pass.git
cd pass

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
| POST   | `/password/validate` | `application/json` |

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
curl -sS -X POST http://localhost:8080/password/validate \
  -H "Content-Type: application/json" \
  -d '{"password":"AbTp9!fok"}'
```

**Saída esperada:**
```json
{"result":true,"warning":[]}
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

## Documentação

- [Contexto do domínio](CONTEXT.md)
- [Especificação do desafio](docs/spec/challenge.md)
- [ADRs — Architecture Decision Records](docs/adr/)
