# Contexto

## Glossary

### Password

Uma string candidata a ser avaliada segundo regras de segurança.

### Password Validation

Processo de verificar se uma Password atende simultaneamente a seis regras:

1. Nove ou mais caracteres (contados como runes UTF-8)
2. Ao menos 1 dígito (ASCII `0-9`)
3. Ao menos 1 letra minúscula (ASCII `a-z`)
4. Ao menos 1 letra maiúscula (ASCII `A-Z`)
5. Ao menos 1 caractere especial dentre `!@#$%^&*()-+`
6. Nenhum caractere repetido dentro do conjunto

Espaços em branco não são considerados caracteres válidos. A presença de qualquer espaço em branco em qualquer posição da senha torna a validação imediatamente `false`.

### PasswordValidator (interface)

Contrato que recebe uma Password e retorna um `*ValidateResult` contendo o resultado booleano e, opcionalmente, uma lista de violações de regras.

- `Validate(password string) *ValidateResult`

### Unicode Validator

Implementação de PasswordValidator que verifica as regras iterando runes individualmente.

### Regex Validator

Implementação de PasswordValidator que verifica as regras usando expressões regulares.

### Library Validator

Implementação de PasswordValidator que delega a verificação para uma biblioteca especializada.

### Validator Factory

Componente responsável por instanciar o PasswordValidator apropriado com base em uma configuração.

## Related

- [docs/spec/challenge.md](docs/spec/challenge.md)
