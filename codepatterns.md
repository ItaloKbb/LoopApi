# Padrões de código

Os padrões de escrita do LoopApi, baseados nos [guias de referência da comunidade Go](#fontes). Cada um mostra o que evitar, o que preferir e o motivo.

Estrutura de pastas, escolha de bibliotecas e comandos estão no [CLAUDE.md](CLAUDE.md). Banco de dados está no [databasepatterns.md](databasepatterns.md).

## Princípios

Em ordem de importância, como no guia do Google. Quando dois entrarem em conflito, vale o que está mais acima.

1. **Clareza:** quem lê entende o que o código faz e por quê.
2. **Simplicidade:** o objetivo é alcançado do jeito mais simples possível.
3. **Concisão:** pouco ruído. Compacto é ter menos conceitos para entender, não espremer tudo em uma linha.
4. **Manutenção:** é fácil alterar sem quebrar. Código para um futuro imaginado é código a mais para manter.
5. **Consistência:** problemas iguais têm soluções com a mesma cara em todo o projeto.

### Use o mecanismo mais simples

Havendo várias formas de resolver, pare na primeira que bastar (*least mechanism*):

1. **A linguagem:** `for`, `if`, slice, map, struct.
2. **A biblioteca padrão:** `slices`, `strings`, `net/http`.
3. **Uma dependência** já usada no projeto ou, em último caso, uma nova.

```go
// Evite: instalar uma biblioteca de conjuntos para saber se um nome já apareceu.

// Prefira: um map resolve.
vistos := map[string]bool{}
for _, nome := range nomes {
	if vistos[nome] {
		return ErrNomeRepetido
	}
	vistos[nome] = true
}
```

Acrescentar complexidade depois é fácil; remover é difícil.

## 1. Ordem dentro do arquivo

Sempre a mesma, do mais importante para o detalhe:

1. comentário do pacote (em um só arquivo do pacote), `package` e `import`
2. constantes e erros
3. tipo principal
4. função que cria o tipo (`Novo...`)
5. métodos e funções exportados
6. funções internas, logo depois de quem as usa

## 2. Nomes

Quanto mais longe o nome é usado, mais descritivo ele deve ser.

| O quê | Padrão | Exemplo |
|---|---|---|
| Pacote | uma palavra, minúscula, singular | `produto` |
| Tipo | substantivo | `Produto`, `Repositorio` |
| Função que faz algo | verbo | `Salvar`, `BuscarPorID` |
| Função que responde sim ou não | pergunta | `EstaAtivo`, `TemEstoque` |
| Lista | plural | `produtos` |
| Variável de poucas linhas | curta | `p`, `i` |
| Receptor do método | uma letra, sempre a mesma | `(p Produto)` |
| Sigla | toda maiúscula ou toda minúscula | `ID`, `URL`, `idProduto` |
| Erro | começa com `Err` | `ErrNaoEncontrado` |

```go
// Evite: o nome não explica nada e obriga a ler a função inteira.
func Processar(d []Produto, f bool) []Produto

// Prefira: a chamada já conta o que acontece.
func FiltrarAtivos(produtos []Produto) []Produto
```

Não use `Get` em leituras simples: `p.Nome()`, não `p.GetNome()`. Se o campo pode ser público, nem crie o método.

## 3. Funções

Uma função faz uma coisa e cabe na tela. Se precisa de "e" para ser descrita, provavelmente são duas.

**Saia cedo.** Trate os problemas primeiro e deixe o caminho principal encostado na margem esquerda.

```go
// Evite: a regra principal está escondida no fundo.
func (p Produto) Vender(quantidade int) (Produto, error) {
	if quantidade > 0 {
		if p.Estoque >= quantidade {
			p.Estoque -= quantidade
			return p, nil
		} else {
			return Produto{}, ErrSemEstoque
		}
	} else {
		return Produto{}, ErrQuantidadeInvalida
	}
}

// Prefira: primeiro o que impede, depois o que interessa.
func (p Produto) Vender(quantidade int) (Produto, error) {
	if quantidade <= 0 {
		return Produto{}, ErrQuantidadeInvalida
	}
	if p.Estoque < quantidade {
		return Produto{}, ErrSemEstoque
	}

	p.Estoque -= quantidade
	return p, nil
}
```

**Evite `bool` como parâmetro.** `Listar(true)` não diz nada; `ListarAtivos()` diz.

**Com mais de três parâmetros, use uma struct.** Os campos dão nome a cada valor:

```go
p, err := produto.Novo(produto.Dados{Nome: "Café", Preco: 1590, Estoque: 10})
```

**Separe os passos com uma linha em branco**, como parágrafos. Não extraia uma função de duas linhas usada uma única vez, a não ser que o nome dela explique algo difícil.

## 4. Tipos

**Faça o valor zero ser útil** quando der, para dispensar uma função `Novo`.

**Crie `Novo` quando houver regra a garantir:**

```go
// Novo cria um produto válido.
func Novo(d Dados) (Produto, error) {
	nome := strings.TrimSpace(d.Nome)
	if nome == "" {
		return Produto{}, ErrNomeVazio
	}
	if d.Preco < 0 {
		return Produto{}, ErrPrecoNegativo
	}
	if d.Estoque < 0 {
		return Produto{}, ErrEstoqueNegativo
	}

	return Produto{
		ID:      uuid.New().String(),
		Nome:    nome,
		Preco:   d.Preco,
		Estoque: d.Estoque,
		Status:  StatusAtivo,
	}, nil
}
```

**Valor ou ponteiro?** Use valor para dados pequenos (`Produto`). Use ponteiro quando o método altera o original ou quando o tipo guarda um recurso, como uma conexão (`*Repositorio`). Não misture os dois nos métodos do mesmo tipo.

**Dê nome aos valores fixos:**

```go
type Status string

const (
	StatusAtivo   Status = "ativo"
	StatusInativo Status = "inativo"
)
```

**Dinheiro é inteiro, em centavos.** `float64` perde precisão em somas.

```go
type Produto struct {
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	Preco   int64  `json:"preco"` // em centavos
	Estoque int    `json:"estoque"`
	Status  Status `json:"status"`
}
```

**Declare listas vazias com `var`**, pois `append` funciona sem inicializar:

```go
var nomes []string
nomes = append(nomes, "Café")
```

A exceção é a lista enviada em JSON: use `[]string{}`, porque a lista declarada com `var` vira `null` em vez de `[]`.

## 5. Decisões e repetições

**Três ou mais opções: `switch`** em vez de uma escada de `else if`.

```go
switch status {
case StatusAtivo:
	return "à venda"
case StatusInativo:
	return "fora de linha"
default:
	return "desconhecido"
}
```

**Dê nome a condições longas:**

```go
podeVender := p.Status == StatusAtivo && p.Estoque > 0
if podeVender {
	// ...
}
```

**Use o laço mais simples que resolve:**

```go
for _, p := range produtos { // percorrer uma lista
for i := range 3 {           // repetir um número de vezes
```

**Para buscar e ordenar, use `slices`**; um `for` comum continua ótimo para filtrar e somar:

```go
existe := slices.Contains(nomes, "Café")

slices.SortFunc(produtos, func(a, b Produto) int {
	return strings.Compare(a.Nome, b.Nome)
})
```

## 6. Erros

Declare os erros esperados no topo do arquivo, para quem chama poder reconhecê-los:

```go
var (
	ErrNaoEncontrado = errors.New("produto não encontrado")
	ErrSemEstoque    = errors.New("estoque insuficiente")
)
```

A mensagem fica em minúsculas e sem ponto final, porque será juntada a outras. Ao repassar, diga o que estava sendo feito:

```go
// Evite: "falha ao" e "erro ao" se repetem a cada nível.
return fmt.Errorf("falha ao salvar: %w", err)

// Prefira: lido inteiro, vira uma frase: "salvar produto 42: conexão recusada"
return fmt.Errorf("salvar produto %s: %w", id, err)
```

Cada erro tem um único destino: **ou** é devolvido, **ou** é registrado no log. Fazer os dois duplica a mensagem.

**Só o `main` encerra o programa.** `os.Exit` e `log.Fatal` ficam em `main()`; as outras funções devolvem o erro.

**Libere o recurso logo depois de abri-lo**, com `defer`, para não esquecer:

```go
arquivo, err := os.Open(caminho)
if err != nil {
	return fmt.Errorf("abrir catálogo: %w", err)
}
defer arquivo.Close()
```

## 7. Dependências

O tipo recebe pronto aquilo de que precisa. Assim, lendo o `main.go`, dá para ver tudo o que está ligado:

```go
// Evite: a dependência está escondida em uma variável global.
var pool *pgxpool.Pool

// Prefira: a dependência está à vista.
type Repositorio struct {
	pool *pgxpool.Pool
}

func NovoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}
```

**Interface** só com duas implementações reais. Quando precisar, declare-a no pacote que **usa**, com o mínimo de métodos.

## 8. HTTP e JSON

Nomes de rotas, métodos e paginação estão no [guias/rotas.md](guias/rotas.md); a escolha do status, no [guias/httpcodes.md](guias/httpcodes.md).

**Dê nome aos campos do JSON com tags**, em minúsculas. Sem elas, `Nome` sai como `"Nome"`. O tipo recebido é separado do tipo salvo, para o cliente não escolher o `ID` nem o `Status`:

```go
// Dados é o que o cliente informa para criar um produto.
type Dados struct {
	Nome    string `json:"nome"`
	Preco   int64  `json:"preco"` // em centavos
	Estoque int    `json:"estoque"`
}
```

**Para receber dados, siga a ordem: ler, validar, salvar, responder.**

```go
func (h *Handler) criar(w http.ResponseWriter, r *http.Request) {
	var d Dados
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		responderErro(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	// Novo só devolve erros de validação, então a mensagem pode ir para o cliente.
	p, err := Novo(d)
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.Salvar(r.Context(), p); err != nil {
		slog.Error("criar produto", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}

	w.Header().Set("Location", "/v1/produtos/"+p.ID)
	responder(w, http.StatusCreated, p)
}
```

**Toda resposta é JSON**, inclusive a de erro. `http.Error` responde em texto puro, por isso usamos estas duas funções:

```go
// responder envia o valor em JSON com o status informado.
func responder(w http.ResponseWriter, status int, valor any) {
	// O cabeçalho precisa vir antes do status; depois dele, é ignorado.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(valor); err != nil {
		slog.Error("responder", "erro", err)
	}
}

// responderErro envia {"erro": "mensagem"}.
func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}
```

| Situação | Status |
|---|---|
| Leitura com sucesso | 200 `StatusOK` |
| Criado | 201 `StatusCreated` |
| JSON ou dados inválidos | 400 `StatusBadRequest` |
| Não existe | 404 `StatusNotFound` |
| Falha nossa | 500 `StatusInternalServerError` |

## 9. Concorrência

O padrão é código sequencial. O servidor HTTP já atende cada requisição em sua própria goroutine, então raramente é preciso criar outras.

Por isso mesmo, dados em memória compartilhados entre requisições precisam de `sync.Mutex`. Se criar uma goroutine, deixe claro no código quem espera ela terminar.

## 10. Comentários

O código diz **o que** faz; o comentário diz **por quê**.

```go
// Evite: repete o código.
// soma um ao estoque
p.Estoque++

// Prefira: conta o que o código não mostra.
// A devolução só volta ao estoque depois da conferência.
p.Estoque++
```

Em itens exportados, comece pelo nome do item, pois é o que aparece no `go doc`:

```go
// BuscarPorID devolve ErrNaoEncontrado se o produto não existir.
```

Apague código comentado em vez de guardá-lo: o histórico é papel do Git.

## 11. Testes

Um teste também ensina a usar o código. Siga três passos: preparar, executar, conferir.

```go
func TestVenderSemEstoque(t *testing.T) {
	p := Produto{Nome: "Café", Estoque: 1}

	_, err := p.Vender(2)

	if !errors.Is(err, ErrSemEstoque) {
		t.Errorf("recebido %v, esperado %v", err, ErrSemEstoque)
	}
}
```

## Medidas de referência

São sinais de alerta, não regras. Passou do valor? Pergunte se ainda está fácil de ler.

| Medida | Até |
|---|---|
| Linhas por função | 40 |
| Linhas por arquivo | 300 |
| Níveis de aninhamento | 2 |
| Parâmetros (sem contar `ctx`) | 3 |

## Revisão rápida

- [ ] Dá para entender a função só pelo nome e pelos parâmetros?
- [ ] O caminho principal está na margem esquerda?
- [ ] Todo erro é devolvido ou registrado, e nunca os dois?
- [ ] Existe algo aqui que a biblioteca padrão já faz?
- [ ] Alguma abstração tem um único uso e pode sair?
- [ ] Os comentários explicam o porquê?
- [ ] Quem está aprendendo Go entenderia sem ajuda?

## Fontes

Se este documento não responder à dúvida, consulte nesta ordem:

| Guia | Use para |
|---|---|
| [Google Go Style Guide](https://google.github.io/styleguide/go/) | princípios e decisões de estilo; é a nossa base |
| [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) ([pt-BR](https://github.com/alcir-junior-caju/uber-go-style-guide-pt-br)) | exemplos "ruim / bom" |
| [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) | erros comuns em revisão de código |
| [Effective Go](https://go.dev/doc/effective_go) | estudar a linguagem; é de 2009 e não cobre genéricos nem módulos |

Se um guia divergir deste documento, vale o que está aqui. As bibliotecas sugeridas pelo guia da Uber não fazem parte do nosso padrão.
