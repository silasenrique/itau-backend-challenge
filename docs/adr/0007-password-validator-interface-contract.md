# ADR 0007: Mudança do Contrato da Interface PasswordValidator

## Status

Aceito

## Contexto

A interface `PasswordValidator` foi inicialmente especificada no [CONTEXT.md](../CONTEXT.md) com a assinatura `IsValid(password string) bool`. Durante a implementação, a necessidade de retornar não apenas um booleano, mas também informações sobre quais regras foram violadas, tornou o contrato original insuficiente para o propósito da API e da diagnóstico de validação.

## Decisão

Alterar o contrato da interface `PasswordValidator` de:

```go
IsValid(password string) bool
```

Para:

```go
Validate(password string) *ValidateResult
```

Onde `ValidateResult` é uma struct que encapsula:

- `Result bool` — indica se a senha é válida.
- `Warning []string` — lista de mensagens descrevendo quais regras foram violadas.

## Consequências

### Positivas

- A API agora pode retornar feedback detalhado ao cliente, indicando exatamente quais regras a senha não atendeu.
- Facilita debugging e integração com frontends que desejam mostrar mensagens específicas de erro por campo/regra.
- Mantém a interface extensível: novos campos podem ser adicionados a `ValidateResult` sem quebrar implementações existentes.

### Negativas

- A mudança quebra qualquer consumidor que esperava um `bool` simples.
- Adiciona complexidade de serialização (JSON) para um resultado que, em sua essência, é um booleano.
- O handler HTTP precisa decidir como mapear `ValidateResult` para status codes e response body.

## Alternativas consideradas

- **Manter `IsValid(password string) bool` e adicionar um método separado `Validate(password string) *ValidateResult`:** Rejeitado porque criaria duas formas de fazer a mesma coisa, confundindo qual método usar em cada contexto.
- **Retornar `(bool, []string)` como tupla:** Rejeitado porque Go não tem tuplas nomeadas; o retorno `(*ValidateResult)` é mais idiomático e permite extensibilidade futura.
- **Usar um `error` com múltiplas violações:** Rejeitado porque violações de regras de senha não são erros de execução, mas resultados de negócio. Usar `error` para fluxo de controle normal seria anti-idiomático em Go.

## Relacionado

- [CONTEXT.md](../CONTEXT.md) — termos PasswordValidator, ValidateResult
- [docs/spec/challenge.md](docs/spec/challenge.md)
- [ADR 0001: API Endpoint para Validação de Senha](0001-api-endpoint-for-password-validation.md)
- [ADR 0005: Estratégia de Testes](0005-testing-strategy.md)
