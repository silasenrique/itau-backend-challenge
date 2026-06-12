# ADR 0002: Seleção de Validador via Variável de Ambiente

## Status

Aceito

## Contexto

O desafio exige múltiplas implementações de validação de senha (unicode, regex, biblioteca) e a capacidade de trocar entre elas na inicialização. Precisamos definir como o operador seleciona o validador em tempo de deploy.

## Decisão

Usar a variável de ambiente `PASSWORD_VALIDATOR_TYPE` com valores aceitos: `unicode`, `regex`, `library`.

- Caso a variável esteja **ausente ou vazia**, o sistema assume o valor `unicode` como padrão.
- Caso a variável esteja **preenchida com um valor inválido** (diferente dos três aceitos), a aplicação falha no boot (fail-fast) com mensagem de erro clara listando os valores válidos.

## Consequências

### Positivas

- Variável de ambiente é o mecanismo mais universal para configuração em containers (Docker, Kubernetes, etc.), alinhando com a intenção de facilitar a instanciação via Docker.
- Valor `unicode` como default é seguro e não depende de bibliotecas externas.
- Ausência de configuração é tolerante (fail-soft), mas erro de digitação é rigoroso (fail-fast), evitando que a aplicação suba silenciosamente com o validador errado.

### Negativas

- Um operador pode subir a aplicação sem configurar a variável e nunca perceber que está usando `unicode` quando pretendia outro.
- Valores inválidos interrompem o boot, exigindo intervenção imediata.

## Alternativas consideradas

- Flag de linha de comando: Rejeitado porque é menos conveniente em ambientes containerizados.
- Fail-fast se a variável não estiver setada: Rejeitado porque o usuário preferiu um default (`unicode`) para facilitar o primeiro uso.

## Relacionado

- [CONTEXT.md](../CONTEXT.md) — termos PasswordValidator, Validator Factory
- [docs/spec/challenge.md](docs/spec/challenge.md)
