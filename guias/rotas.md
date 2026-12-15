# Padrões de rotas

Como nomear e organizar as URLs do LoopApi, seguindo REST: **a URL diz sobre o que é, e o método HTTP diz o que fazer.**

```
GET  /v1/produtos/{id}
 │    │     │       └── qual deles
 │    │     └────────── recurso, no plural
 │    └──────────────── versão da API
 └───────────────────── ação
```

O código dos handlers está no [codepatterns.md](../codepatterns.md#8-http-e-json). `produtos` é só um exemplo; use os assuntos reais da API.

## As rotas de um recurso

Todo recurso usa este mesmo conjunto. Crie só as rotas que a API precisa.

| Ação | Rota | Sucesso | Corpo da resposta |
|---|---|---|---|
| Listar | `GET /v1/produtos` | 200 | lista paginada |
| Buscar um | `GET /v1/produtos/{id}` | 200 | o produto |
| Criar | `POST /v1/produtos` | 201 | o produto criado |
| Substituir | `PUT /v1/produtos/{id}` | 200 | o produto atualizado |
| Alterar parte | `PATCH /v1/produtos/{id}` | 200 | o produto atualizado |
| Remover | `DELETE /v1/produtos/{id}` | 204 | vazio |

Na rota de um item, responda 404 se ele não existir.

## 1. Nomes na URL

| Regra | Evite | Prefira |
|---|---|---|
| Substantivo, nunca verbo | `/v1/criarProduto` | `POST /v1/produtos` |
| Sempre no plural | `/v1/produto/{id}` | `/v1/produtos/{id}` |
| Minúsculas e sem acento | `/v1/Avaliações` | `/v1/avaliacoes` |
| Hífen entre palavras | `/v1/formas_pagamento` | `/v1/formas-pagamento` |
| Sem barra no final | `/v1/produtos/` | `/v1/produtos` |
| Sem extensão | `/v1/produtos.json` | `/v1/produtos` |
| Nome do domínio, não da tabela | `/v1/tb-prod` | `/v1/produtos` |

**Nada secreto na URL.** Senha, token e CPF não vão no caminho nem depois do `?`, porque URLs ficam gravadas em logs e no histórico do navegador.

Campos do JSON e parâmetros depois do `?` usam `snake_case`, como as colunas do banco: `criado_em`.

## 2. Métodos

| Método | Para | Altera dados? | Pode repetir sem efeito extra? |
|---|---|---|---|
| `GET` | ler | não | sim |
| `POST` | criar ou executar uma operação | sim | **não**: repetir cria outro |
| `PUT` | substituir por inteiro | sim | sim |
| `PATCH` | alterar alguns campos | sim | não é garantido |
| `DELETE` | remover | sim | sim |

A última coluna importa quando a conexão cai e o cliente tenta de novo. Um método que pode ser repetido é chamado de *idempotente*. Repetir um `DELETE` pode responder 404, mas o resultado é o mesmo: o item não existe.

- **`GET` nunca altera dados.** Navegadores e caches podem repeti-lo sem avisar.
- **`PUT` recebe todos os campos editáveis**; um campo que falta é erro ou volta ao valor vazio. **`PATCH` recebe só o que muda.** Na dúvida, ofereça apenas o `PATCH`.
- **O servidor cria o ID**, então `PUT` em um ID que não existe responde 404 em vez de criar.

No `PATCH`, use ponteiros para diferenciar "não enviado" (`nil`) de "enviado com zero":

```go
// Alteracao traz só os campos que o cliente quer mudar.
type Alteracao struct {
	Nome    *string `json:"nome"`
	Preco   *int64  `json:"preco"` // em centavos
	Estoque *int    `json:"estoque"`
}
```

## 3. Recursos ligados a outros

Use a URL aninhada quando o item só faz sentido dentro do outro, com **no máximo um nível**:

```
GET  /v1/produtos/{id}/avaliacoes     avaliações deste produto
POST /v1/produtos/{id}/avaliacoes     avalia este produto
```

Quem já tem ID próprio é acessado direto:

```
Evite:   GET /v1/clientes/{id}/pedidos/{pedido}/itens/{item}
Prefira: GET /v1/itens/{id}
```

## 4. Ações que não são criar, ler, alterar ou remover

Tente nesta ordem:

1. **É uma mudança de campo?** Use `PATCH`: `PATCH /v1/produtos/{id}` com `{"status": "inativo"}`.
2. **É uma operação com regra própria?** Transforme a ação em substantivo e use `POST`:

| Evite | Prefira |
|---|---|
| `POST /v1/cancelarPedido` | `POST /v1/pedidos/{id}/cancelamento` |
| `GET /v1/pedidos/{id}/pagar` | `POST /v1/pedidos/{id}/pagamentos` |
| `POST /v1/login` | `POST /v1/sessoes` |

Use o plural se puder acontecer mais de uma vez (`pagamentos`) e o singular se acontecer só uma (`cancelamento`).

## 5. Listas: filtrar, ordenar e paginar

O caminho identifica o recurso; o que vem depois do `?` só muda **como a lista é vista**.

```
GET /v1/produtos?status=ativo&busca=cafe&ordem=-preco&pagina=2&limite=20
```

| Parâmetro | Significado | Padrão |
|---|---|---|
| nome do campo (`status`) | filtra pelo valor exato | sem filtro |
| `busca` | procura um texto | sem busca |
| `ordem` | campo da ordenação; `-` na frente inverte | definido por recurso |
| `pagina` | página, a partir de 1 | 1 |
| `limite` | itens por página, até 100 | 20 |

A resposta é um objeto, e não uma lista solta, para caber a informação das páginas:

```json
{
  "itens": [{"id": "2704bb8f-22e2-4c69-9106-0d86a21505f4", "nome": "Café"}],
  "pagina": 2,
  "limite": 20,
  "total": 57
}
```

- Lista sem resultado responde **200** com `"itens": []`, e não 404: a lista existe, só está vazia.
- Valor inválido (`pagina=abc`) responde 400. `limite` acima de 100 é reduzido para 100.
- **Não coloque o valor de `ordem` direto no SQL.** Nome de coluna não pode ir por `$1`; escolha a coluna com um `switch` entre as permitidas.

```go
// lerNumero lê um número da URL ou devolve o padrão se ele não foi enviado.
func lerNumero(r *http.Request, nome string, padrao int) (int, error) {
	texto := r.URL.Query().Get(nome)
	if texto == "" {
		return padrao, nil
	}

	numero, err := strconv.Atoi(texto)
	if err != nil || numero < 1 || numero > 1_000_000 {
		return 0, fmt.Errorf("%s deve ser um número entre 1 e 1000000", nome)
	}
	return numero, nil
}
```

## 6. Versão

Toda rota começa com `/v1`. Quem usa a API depende das URLs, e mudá-las depois quebraria o programa dessas pessoas.

| Mudança | Precisa de `/v2`? |
|---|---|
| Nova rota, novo campo na resposta ou novo parâmetro opcional | não |
| Remover ou renomear campo ou rota | sim |
| Mudar o tipo de um campo ou tornar um campo obrigatório | sim |

Crie `/v2` só para a rota que mudou; as outras continuam em `/v1`.

## 7. Respostas

Os formatos são sempre os mesmos:

| Caso | Corpo |
|---|---|
| Um item | o próprio objeto: `{"id": "...", "nome": "Café"}` |
| Lista | `{"itens": [...], "pagina": 1, "limite": 20, "total": 57}` |
| Erro | `{"erro": "produto não encontrado"}` |
| Removido | vazio, com status 204 |

Datas vão em UTC, no formato `2026-12-15T12:40:26Z`. Dinheiro vai em centavos, como número inteiro.

Ao criar, informe no cabeçalho `Location` o endereço do novo item:

```go
w.Header().Set("Location", "/v1/produtos/"+p.ID)
responder(w, http.StatusCreated, p)
```

Ao remover, não use `responder`, porque uma resposta 204 não pode ter corpo:

```go
w.WriteHeader(http.StatusNoContent)
```

## 8. No código

Cada assunto registra as próprias rotas em uma função `Registrar`, no topo do `http.go`. Escreva o caminho completo, para poder encontrá-lo com uma busca:

```go
// Registrar liga as rotas de produtos aos handlers.
func Registrar(mux *http.ServeMux, repo *Repositorio) {
	h := &Handler{repo: repo}

	mux.HandleFunc("GET /v1/produtos", h.listar)
	mux.HandleFunc("POST /v1/produtos", h.criar)
	mux.HandleFunc("GET /v1/produtos/{id}", h.buscar)
	mux.HandleFunc("PATCH /v1/produtos/{id}", h.alterar)
	mux.HandleFunc("DELETE /v1/produtos/{id}", h.remover)
}
```

O `main.go` só chama `produto.Registrar(mux, repo)`.

O que o roteador do Go já faz:

- **Método errado responde 405** sozinho, com os métodos aceitos no cabeçalho `Allow`.
- **A rota mais específica vence**, em qualquer ordem: `/v1/produtos/destaques` ganha de `/v1/produtos/{id}`.
- **Uma rota terminada em `/` aceita tudo o que vem depois dela**; mais um motivo para não usar a barra final.

O 404 de uma rota que não existe e o 405 são respondidos pelo próprio Go, em texto puro. São os únicos erros fora do formato JSON.

## O que não adotamos

O REST original também prevê links dentro das respostas, que indicam as próximas ações (*HATEOAS*). Poucos clientes usam esses links, e eles deixam a resposta e o código maiores. Por isso, ficam de fora.

## Revisão rápida

- [ ] A URL só tem substantivos, no plural, em minúsculas e com hífen?
- [ ] O método HTTP corresponde à ação?
- [ ] A rota começa com `/v1`?
- [ ] Há no máximo um nível de aninhamento?
- [ ] A lista tem paginação e responde `"itens": []` quando está vazia?
- [ ] Criar responde 201 com `Location`, e remover responde 204?
- [ ] Nenhum dado secreto aparece na URL?
