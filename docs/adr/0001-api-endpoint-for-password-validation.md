# ADR 0001: API Endpoint para Validação de Senha

## Status

Aceito

## Contexto

O desafio exige expor uma API web que valide se uma senha é válida. Precisamos decidir o método HTTP, o path e o formato de serialização.

## Decisão

Usar `POST /password/validate` com JSON no request body e response body.

- **Request body:** `{"password": "AbTp9!fok"}`
- **Response body (sucesso):** `{"valid": true}` ou `{"valid": false}` — sempre retorna `200 OK`, pois a validação de negócio é um resultado, não um erro.
- **Response body (erro de request):** `400 Bad Request` com `{"error": "..."}` quando o JSON é malformado, o campo `password` está ausente, ou o tipo é incorreto.
- **Tratamento de espaços:** Qualquer caractere de espaço em branco (Unicode whitespace) na senha torna a validação `false`, conforme a nota do desafio.

## Consequências

### Positivas

- A senha viaja no corpo da requisição, nunca na URL, evitando exposição em logs de acesso e histórico de navegador.
- O path `/password/validate` separa claramente a entidade (password) da ação (validate).
- JSON é o formato padrão mais esperado para APIs REST modernas.

### Negativas

- `POST` não é idempotente semanticamente (embora a validação seja pura), o que pode confundir puristas REST.
- Adiciona o overhead de `Content-Type: application/json` em vez de uma simples query string.

## Alternativas consideradas

- `GET /validate?password=AbTp9!fok`: Rejeitado porque expõe a senha na query string.
- `POST /validate`: Rejeitado porque é menos descritivo e não agrupa a operação sob a entidade `password`.

## Relacionado

- [docs/spec/challenge.md](docs/spec/challenge.md)
