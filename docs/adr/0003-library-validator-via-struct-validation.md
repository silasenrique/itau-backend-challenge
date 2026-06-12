# ADR 0003: Implementação do Library Validator via Biblioteca de Validação de Structs

## Status

Aceito

## Contexto

O desafio exige três implementações diferentes de `PasswordValidator` (unicode, regex, library). A implementação do `Library Validator` precisa delegar a verificação para uma biblioteca de terceiros, mas o desafio impõe 6 regras exatas que não são cobertas por bibliotecas genéricas de força de senha (zxcvbn, etc.).

Precisávamos decidir qual abordagem para o `Library Validator` respeita as 6 regras exatas do desafio enquanto realmente delega para uma biblioteca de terceiros.

## Decisão

Usar a biblioteca `go-playground/validator/v10` para implementar o `Library Validator`. O validador será um adapter que:
1. Converte a senha (`string`) para uma struct temporária com campos anotados com regras.
2. Delega a execução das regras para `validator/v10`, utilizando validadores customizados (`RegisterValidation`) para regras não nativas (ex: nenhum caractere repetido, caractere especial em `!@#$%^&*()-+`).
3. Retorna o resultado como `bool`.

## Consequências

### Positivas

- Os 3 validadores (unicode, regex, library) permanecem semanticamente equivalentes: aplicam as mesmas 6 regras, produzem o mesmo resultado para a mesma entrada.
- Demonstra o padrão Adapter/Strategy de forma clara: o `LibraryValidator` encapsula a biblioteca de terceiros atrás da interface `PasswordValidator`.
- Mostra o encapsulamento de regras por interfaces, que é um dos critérios de avaliação do desafio (abstração, acoplamento, extensibilidade).

### Negativas

- A abordagem é mais complexa e pesada do que os validadores unicode e regex: envolve criação de structs temporárias e overhead de reflexão da biblioteca de validação.
- A biblioteca de validação de structs pode não ter suporte nativo para todas as 6 regras (ex: "nenhum caractere repetido no conjunto"), exigindo validadores customizados ou workarounds.

## Alternativas consideradas

- **Opção B:** Usar biblioteca genérica de força de senha (zxcvbn). Rejeitado porque a biblioteca não verifica as 6 regras exatas do desafio (ex: não valida ausência de repetição de caracteres), o que quebraria a equivalência semântica entre os 3 validadores.
- **Opção C:** Criar uma mini-biblioteca interna (pacote `rules` com funções reutilizáveis) e chamar de "Library Validator". Rejeitado porque não atenderia ao critério de "delegar para uma biblioteca de terceiros".

## Relacionado

- [CONTEXT.md](../CONTEXT.md) — termos PasswordValidator, Library Validator
- [docs/spec/challenge.md](docs/spec/challenge.md)
- [ADR 0002: Seleção de Validador via Variável de Ambiente](0002-validator-selection-via-env-var.md)
