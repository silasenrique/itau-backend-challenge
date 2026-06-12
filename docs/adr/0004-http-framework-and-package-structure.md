# ADR 0004: Framework HTTP e Estrutura de Pacotes

## Status

Aceito

## Contexto

O desafio exige uma API web com um único endpoint. Precisamos decidir qual framework HTTP usar e como organizar o código em pacotes.

## Decisão

Usar `net/http` da stdlib de Go para o servidor HTTP. Organizar o código em estrutura de pacotes **by-layer** dentro de `internal/`:

- `internal/validators/` — implementações de `PasswordValidator` (unicode, regex, library)
- `internal/factory/` — `ValidatorFactory` que instancia o validador correto
- `internal/handlers/` — handler HTTP para o endpoint `POST /password/validate`

## Consequências

### Positivas

- `net/http` da stdlib é suficiente para um único endpoint, não adiciona dependências externas e demonstra profundo conhecimento da linguagem.
- Estrutura by-layer separa claramente as responsabilidades (handlers, validadores, fábrica), facilitando navegação e manutenção.
- `internal/` impede que pacotes sejam importados por projetos externos, protegendo APIs internas.

### Negativas

- `net/http` da stdlib requer mais código boilerplate para routing, middleware e binding de JSON comparado a frameworks como `gin` ou `echo`.
- Estrutura by-layer pode dispersar a lógica de domínio (validação de senha) em múltiplos diretórios, em vez de concentrá-la.

## Alternativas consideradas

- **Gin/Echo:** Rejeitado porque um único endpoint não justifica a adição de dependências externas e a complexidade de um framework.
- **Estrutura by-feature:** Rejeitado porque, com apenas um domínio (password validation), a estrutura by-layer é mais simples e suficiente.
- **Pacotes na raiz (sem `internal/`):** Rejeitado porque expõe APIs internas publicamente, quebrando o encapsulamento.

## Relacionado

- [CONTEXT.md](../CONTEXT.md) — termos PasswordValidator, Validator Factory
- [docs/spec/challenge.md](docs/spec/challenge.md)
- [ADR 0001: API Endpoint para Validação de Senha](0001-api-endpoint-for-password-validation.md)
