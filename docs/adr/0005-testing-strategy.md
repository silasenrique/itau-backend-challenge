# ADR 0005: Estratégia de Testes

## Status

Aceito

## Contexto

O desafio dá grande atenção a "Testes de unidade / integração" e avalia abstração, acoplamento, extensibilidade e coesão. Precisamos definir uma estratégia de testes que demonstre que a interface `PasswordValidator` realmente funciona e que os 3 validadores são semanticamente equivalentes.

## Decisão

Adotar três camadas de testes:

1. **Testes unitários:** Cada implementação de `PasswordValidator` (`unicode`, `regex`, `library`) tem testes próprios que verificam as 6 regras. A `ValidatorFactory` também tem testes unitários para verificar a instanciação correta baseada na configuração.
2. **Testes de integração:** O handler HTTP `POST /password/validate` é testado com `httptest` (servidor simulado sem porta real), verificando o contrato completo da API (request/response JSON, status codes, etc.).
3. **Testes de equivalência:** Uma suite compartilhada de casos de teste (os 7 exemplos do enunciado + edge cases) é executada contra os 3 validadores. Isso garante que nenhum deles diverge semanticamente das 6 regras.

## Consequências

### Positivas

- Testes unitários isolados permitem debug rápido quando um validador específico falha.
- Testes de integração garantem que o contrato da API (JSON, HTTP, handler) está funcionando como um todo.
- Testes de equivalência provam que a abstração `PasswordValidator` é realmente substituível (Liskov Substitution Principle), demonstrando extensibilidade e baixo acoplamento.

### Negativas

- Maior esforço de escrita: três camadas de testes para um domínio simples.
- Testes de equivalência são redundantes com os testes unitários, mas servem a um propósito diferente (garantir consistência entre implementações, não apenas correção individual).

## Alternativas consideradas

- **Apenas testes unitários:** Rejeitado porque não garante que o handler HTTP e a integração entre componentes funcionam.
- **Apenas testes de integração end-to-end:** Rejeitado porque não permite identificar qual validador está quebrado quando um teste falha.
- **Sem testes de equivalência:** Rejeitado porque não provaria que os 3 validadores são semanticamente equivalentes, enfraquecendo a justificativa para a abstração `PasswordValidator`.

## Relacionado

- [CONTEXT.md](../CONTEXT.md) — termos PasswordValidator, Unicode Validator, Regex Validator, Library Validator, Validator Factory
- [docs/spec/challenge.md](docs/spec/challenge.md)
- [ADR 0003: Implementação do Library Validator via Biblioteca de Validação de Structs](0003-library-validator-via-struct-validation.md)
- [ADR 0004: Framework HTTP e Estrutura de Pacotes](0004-http-framework-and-package-structure.md)
