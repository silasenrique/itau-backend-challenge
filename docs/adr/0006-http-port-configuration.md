# ADR 0006: Configuração de Porta do Servidor HTTP

## Status

Aceito

## Contexto

O desafio exige uma API web, mas não define a porta de escuta. Precisamos decidir a porta padrão e se ela deve ser configurável.

## Decisão

Usar a porta `8080` como padrão hardcoded no `main.go`. A aplicação inicia com `http.ListenAndServe(":8080", handler)` sem graceful shutdown. A porta pode ser tornada configurável no futuro se necessário, mas não justifica uma variável de ambiente para um desafio focado em validação de senha.

## Consequências

### Positivas

- Simplicidade: um `main.go` direto sem parsing de configuração extra.
- Porta `8080` é o padrão de facto para aplicações Go em desenvolvimento.
- Mantém o foco no domínio (password validation) e na abstração dos validadores, que são os critérios principais de avaliação.

### Negativas

- Sem graceful shutdown: encerramento abrupto pode deixar conexões pendentes. Não é um problema para o escopo do desafio.
- Porta fixa pode colidir com outra aplicação local. O operador precisaria alterar o código para mudar a porta.

## Alternativas consideradas

- Variável de ambiente `PORT`: Rejeitado porque adiciona complexidade de configuração sem benefício para o escopo do desafio.
- Graceful shutdown com `http.Server` e `signal.NotifyContext`: Rejeitado porque não é um requisito do desafio e adiciona boilerplate sem valor demonstrativo.

## Relacionado

- [CONTEXT.md](../CONTEXT.md) — termos PasswordValidator
- [docs/spec/challenge.md](docs/spec/challenge.md)
- [ADR 0004: Framework HTTP e Estrutura de Pacotes](0004-http-framework-and-package-structure.md)
