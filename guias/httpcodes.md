# Códigos de status HTTP

Toda resposta HTTP começa com um número de três dígitos que resume o que aconteceu. É a primeira coisa que o cliente olha, antes mesmo de ler o corpo.

```
$ curl -i http://localhost:8080/v1/produtos/2704bb8f-22e2-4c69-9106-0d86a21505f4

HTTP/1.1 404 Not Found                  ← o status: para o programa decidir
Content-Type: application/json

{"erro":"produto não encontrado"}       ← o corpo: para a pessoa entender
```

Os exemplos usam `produtos` e `pedidos`; troque pelos assuntos reais da API. Os nomes das rotas estão no [rotas.md](rotas.md).

## 1. O primeiro dígito conta quase tudo

| Faixa | Significa | Em uma conversa |
|---|---|---|
| **2xx** | deu certo | "Pronto, aqui está." |
| **3xx** | está em outro lugar | "Mudou de endereço, vá até lá." |
| **4xx** | o **cliente** precisa corrigir algo | "Do jeito que você pediu, não dá." |
| **5xx** | o **servidor** falhou | "A culpa é minha." |

A diferença entre 4xx e 5xx é a mais importante: ela diz **quem precisa agir**. Em geral, repetir o mesmo pedido depois de um 4xx dá o mesmo erro; depois de um 5xx, pode funcionar.

Há também a faixa 1xx, que o servidor do Go cuida sozinho. Nossa API também não usa a 3xx.

## 2. Qual código usar?

Siga as perguntas na ordem e pare na primeira resposta "não":

```
O pedido está bem escrito e os dados são válidos?  não → 400
Sei quem está pedindo?                             não → 401  (só em rota protegida)
Essa pessoa tem permissão?                         não → 403  (só em rota protegida)
O item existe?                                     não → 404
A situação atual permite a operação?               não → 409
O servidor conseguiu fazer a parte dele?           não → 500

Tudo certo:
    criou algo?                  → 201
    não há nada para devolver?   → 204
    qualquer outro caso          → 200
```

As perguntas ajudam a **escolher** o código. No programa, a identidade e a permissão são conferidas antes dos dados, para não dar informações a quem não tem acesso.

## 3. Deu certo: 2xx

### 200 OK: aqui está

Para leituras e alterações que devolvem o item.

```
GET   /v1/produtos/{id}    → 200 e o produto
PATCH /v1/produtos/{id}    → 200 e o produto atualizado
GET   /v1/produtos?busca=x → 200 e "itens": [], mesmo sem resultado
```

Uma busca vazia não é erro: a pergunta foi respondida, e a resposta é "nenhum".

### 201 Created: criei

Para o `POST` que cria algo. Devolva o item, já com o `id`, e o endereço dele no cabeçalho `Location`.

```
POST /v1/produtos → 201
Location: /v1/produtos/2704bb8f-22e2-4c69-9106-0d86a21505f4
```

### 204 No Content: feito, e não há nada para mostrar

Para o `DELETE`. A resposta não pode ter corpo.

## 4. O cliente precisa corrigir: 4xx

### 400 Bad Request: não entendi ou não é válido

O problema está **no que foi enviado**. Dá para perceber sem consultar o banco.

| Enviado | Mensagem |
|---|---|
| `{"nome": "Café"` (falta `}`) | `JSON inválido` |
| `{"nome": "", "preco": 10}` | `nome é obrigatório` |
| `/v1/produtos/abc` | `id inválido` |
| `?pagina=-1` | `pagina deve ser um número entre 1 e 1000000` |

Algumas APIs usam 422 para JSON correto com valores inválidos. Aqui, usamos 400 nos dois casos: é uma regra a menos para lembrar.

### 401 Unauthorized: não sei quem é você

Faltou o login, ou ele expirou. Apesar do nome em inglês, é sobre **identidade**, não sobre permissão. A resposta deve trazer o cabeçalho `WWW-Authenticate`, que informa como se identificar.

No login, use a mesma mensagem para e-mail inexistente e senha errada: `e-mail ou senha incorretos`. Mensagens diferentes revelam quem tem cadastro.

### 403 Forbidden: sei quem é você, mas não pode

Entrar de novo com a mesma conta não resolve.

> **401 ou 403?** Pense em um prédio. 401: o porteiro pede seu documento. 403: ele viu o documento, mas seu nome não está na lista.

Se a simples existência do item for segredo, responda 404 em vez de 403.

### 404 Not Found: não existe

Para um item que não está no banco. O Go também responde 404 sozinho quando a rota não existe.

### 405 Method Not Allowed: essa rota não aceita esse método

Por exemplo, `DELETE /v1/produtos`, sem o `id`. O roteador do Go responde sozinho; não é preciso escrever nada.

### 409 Conflict: o pedido é válido, mas a situação não permite

O problema está **no estado atual dos dados**. O mesmo pedido poderia funcionar em outro momento.

| Pedido | Por que conflita |
|---|---|
| cadastrar um nome que já existe | o nome é único |
| vender 5 unidades | só há 2 no estoque |
| cancelar um pedido | ele já foi entregue |

> **400 ou 409?** Vender `-5` unidades nunca faz sentido: 400. Vender `5` faz sentido, mas hoje não há estoque: 409.

### 429 Too Many Requests: devagar

O cliente fez pedidos demais em pouco tempo. Informe no cabeçalho `Retry-After` quantos segundos esperar. Use só se a API tiver limite de pedidos.

## 5. O servidor falhou: 5xx

### 500 Internal Server Error: algo quebrou aqui

O banco recusou a consulta ou aconteceu algo não previsto. O detalhe vai para o **log**; o cliente recebe só uma mensagem genérica:

```
Log:     ERROR buscar produto erro="buscar produto 42: connection refused"
Cliente: {"erro":"erro interno"}
```

O detalhe não ajudaria o cliente e poderia revelar a um invasor como o sistema funciona por dentro.

### 503 Service Unavailable: volte daqui a pouco

O servidor está fora do ar **por um tempo**, como em uma manutenção. Na dúvida, use 500.

Os códigos 502 e 504 costumam vir de um servidor intermediário (*proxy*) que não conseguiu falar com a API. Nosso código não os envia.

## 6. No código

O pacote devolve um erro do domínio, sem saber nada de HTTP. Só o **handler** traduz esse erro em status:

| Erro do domínio | Status | Constante em Go |
|---|---|---|
| erro de validação, devolvido por `Novo` | 400 | `http.StatusBadRequest` |
| `ErrNaoEncontrado` | 404 | `http.StatusNotFound` |
| `ErrSemEstoque`, `ErrNomeRepetido` | 409 | `http.StatusConflict` |
| qualquer outro | 500 | `http.StatusInternalServerError` |

Com vários erros possíveis, use um `switch`:

```go
err := h.repo.BaixarEstoque(r.Context(), id, quantidade)
switch {
case err == nil:
	w.WriteHeader(http.StatusNoContent)
case errors.Is(err, ErrNaoEncontrado):
	responderErro(w, http.StatusNotFound, "produto não encontrado")
case errors.Is(err, ErrSemEstoque):
	responderErro(w, http.StatusConflict, "estoque insuficiente")
default:
	slog.Error("baixar estoque", "erro", err)
	responderErro(w, http.StatusInternalServerError, "erro interno")
}
```

- **Use a constante, não o número:** `http.StatusConflict` se explica; `409` precisa ser decorado.
- **O `default` é sempre 500.** Um erro que ninguém previu é falha nossa, e é o único que vai para o log.
- As funções `responder` e `responderErro` estão no [codepatterns.md](../codepatterns.md#8-http-e-json).

## 7. Enganos comuns

**Responder 200 com um erro dentro.** O programa do cliente olha o status e acredita que deu certo:

```
Evite:   200 {"erro": "produto não encontrado"}
Prefira: 404 {"erro": "produto não encontrado"}
```

**Esquecer o `return` depois do erro.** `responderErro` não encerra o handler. Sem o `return`, o código continua e escreve uma segunda resposta junto da primeira:

```go
if err != nil {
	responderErro(w, http.StatusBadRequest, "JSON inválido")
	return // sem esta linha, o handler continua
}
```

**Definir o status tarde demais.** O status só pode ser enviado uma vez. Se você escrever o corpo primeiro, o Go envia 200 e ignora o `WriteHeader` que vier depois. A ordem é: cabeçalhos, status, corpo.

**Responder 500 para erro do cliente.** Um `id` malformado que chega até o banco vira erro de consulta e, depois, 500. Confira os dados antes de consultar.

## 8. Teste você mesmo

Qual código você responderia?

1. `GET /v1/produtos?status=inativo`, e nenhum produto está inativo.
2. `POST /v1/produtos` com `"preco": -10`.
3. `DELETE /v1/produtos/{id}` de um produto que já foi removido.
4. `POST /v1/pedidos/{id}/cancelamento` de um pedido já entregue.
5. O banco de dados desligou no meio de uma consulta.
6. Um cliente logado tenta remover um produto, o que só o administrador pode fazer.

<details>
<summary>Ver respostas</summary>

1. **200**, com `"itens": []`. A lista existe, só está vazia.
2. **400**. Um preço negativo nunca é válido.
3. **404**. O item não existe mais.
4. **409**. O pedido é válido, mas a situação não permite.
5. **500**. A falha é do servidor, e o detalhe vai para o log.
6. **403**. Sabemos quem é, mas essa pessoa não tem permissão.

</details>

## Resumo

| Código | Em uma frase | Quem envia |
|---|---|---|
| 200 | aqui está | handler |
| 201 | criei | handler |
| 204 | feito, nada a mostrar | handler |
| 400 | os dados enviados estão errados | handler |
| 401 | não sei quem é você | rotas protegidas |
| 403 | sei quem é, mas não pode | rotas protegidas |
| 404 | não existe | handler, ou o Go se a rota não existir |
| 405 | método errado para a rota | o Go |
| 409 | a situação atual não permite | handler |
| 429 | pedidos demais | só se houver limite |
| 500 | falha nossa | handler |
| 503 | fora do ar por um tempo | só em casos especiais |

Para consultar qualquer outro código: [lista da MDN em português](https://developer.mozilla.org/pt-BR/docs/Web/HTTP/Reference/Status) e, para as constantes do Go, `go doc net/http.StatusOK`.
