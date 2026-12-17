# LoopApi

API em Go com objetivo **didático**: quem está aprendendo deve conseguir abrir qualquer arquivo e entendê-lo de cima a baixo. Entre duas soluções corretas, escolha a mais fácil de ler.

## Antes de criar código: já existe?

Não reescreva o que já está pronto. Procure nesta ordem e pare no primeiro que resolver:

1. **Neste projeto**: procure com `grep` antes de criar uma função nova.
2. **Na biblioteca padrão**: consulte com `go doc <pacote>` ou em https://pkg.go.dev/std.
3. **No pkg.go.dev**: `https://pkg.go.dev/search?q=<termo em inglês>`.
4. **Código próprio**: só se nada acima servir, ou se forem poucas linhas óbvias que não justificam uma dependência.

Antes de adicionar uma dependência, confira na página dela no pkg.go.dev:

- versão estável (`v1` ou maior) e publicação recente;
- licença identificada;
- uso por outros projetos ("Imported by");
- documentação com exemplos.

Diga ao usuário qual biblioteca escolheu e por quê **antes** de instalar com `go get`. Use a biblioteca diretamente, sem criar uma camada própria em volta dela.

### O que a biblioteca padrão já resolve

| Preciso de | Use |
|---|---|
| Rotas HTTP | `net/http`: `mux.HandleFunc("GET /v1/produtos/{id}", ...)` |
| JSON | `encoding/json` |
| Logs | `log/slog` |
| Listas e mapas | `slices`, `maps` |
| Menor, maior, limpar | `min`, `max`, `clear` (nativos da linguagem) |
| UUID | `uuid` |
| Criptografar um valor | `crypto/aes` e `crypto/cipher` |
| Configuração | `os.Getenv` |
| Testes | `testing`, `net/http/httptest` |

Para o banco de dados, o padrão é PostgreSQL com `pgx`, sem ORM, com a connection string em `DATABASE_URL`. Antes de mexer com banco, leia [databasepatterns.md](databasepatterns.md).

Para senhas, o padrão é o hash com `github.com/alexedwards/argon2id`. Antes de guardar senha ou dado sensível, leia [guias/criptografias.md](guias/criptografias.md).

Não adicione framework web, ORM, injeção de dependência ou biblioteca de asserts sem o usuário pedir.

## Estrutura de pacotes

Um pacote por **assunto**, não por camada técnica. Tudo sobre produtos fica em `produto`:

```
LoopApi/
├── main.go                  liga as peças e inicia o servidor
├── go.mod
├── migracoes/               mudanças nas tabelas, em .sql
└── internal/
    ├── banco/               o que todo repositório faz igual no Postgres
    ├── cifra/               criptografia e HMAC de valores sensíveis
    ├── documento/           dados pessoais: CPF/CNPJ, e-mail e datas
    └── produto/             um assunto = um pacote
        ├── produto.go       tipos, regras e erros do assunto
        ├── repositorio.go   leitura e gravação dos dados
        ├── http.go          rotas e handlers
        └── http_test.go     testes ao lado do código
```

(`produto` é um exemplo; use os assuntos reais da API, como `usuario`.)

- **Comece pequeno.** Um assunto novo pode ser um arquivo só. Divida quando ficar difícil de ler.
- **Crie a pasta só quando houver código para ela.** Sem pastas vazias "para o futuro".
- `main.go` só monta e inicia; regra de negócio fica nos pacotes.
- Sem `utils`, `helpers`, `common`, `models`, `controllers` ou `services`: esses nomes não dizem o que há dentro.
- **O que não é de um assunto só vai para um pacote com nome do que ele faz**, não para o repositório do assunto:
  - acesso genérico ao banco (ler uma linha, reconhecer valor repetido) fica em `internal/banco`. O SQL, as colunas e a tradução para os erros do assunto continuam no `repositorio.go` de cada assunto;
  - regras de dados pessoais usados por vários assuntos, como CPF/CNPJ, e-mail e datas, ficam em `internal/documento`. Regras que dependem de uma lista do assunto, como os papéis do usuário, ficam no assunto.

  Antes de escrever uma função no repositório, veja se `banco` já resolve. Esta regra vale mesmo antes da terceira repetição: o próximo assunto já nasce usando esses pacotes.
- Sem `pkg/`. `cmd/` só se surgir um segundo executável.
- O caminho de uma requisição deve ser curto: `main.go` → `http.go` → `repositorio.go`.

## Como escrever

Resumo das regras. Antes de escrever ou revisar código Go, leia os padrões com exemplos em [codepatterns.md](codepatterns.md).

- **Nomes de domínio em português, sem acento** (`Produto`, `BuscarPorID`). Termos consagrados do Go ficam em inglês (`ctx`, `err`, `handler`).
- Não repita o pacote no nome: `produto.Novo`, não `produto.NovoProduto`.
- **Uma função, uma tarefa.** Trate o erro, retorne cedo e evite `else` e aninhamento.
- **Interface só quando houver duas implementações reais.** Até lá, use o tipo concreto.
- Genéricos, goroutines, canais e reflexão só quando o problema exigir, nunca por elegância.
- Passe dependências por parâmetro. Sem variáveis globais mutáveis e sem `init()`.
- `ctx context.Context` é o primeiro parâmetro de funções que acessam banco ou rede.
- Duas cópias pequenas são melhores que uma abstração confusa. Extraia na terceira repetição.
- **Comente o porquê**, não o que a linha já diz. Todo pacote e todo item exportado têm um comentário curto em português.

### Erros

Acrescente contexto ao erro e devolva. Registre no log uma única vez, no handler:

```go
p, err := repo.BuscarPorID(ctx, id)
if err != nil {
	return fmt.Errorf("buscar produto %s: %w", id, err)
}
```

- Não ignore erros com `_` e não use `panic` para erros esperados.
- Compare com `errors.Is`, nunca pelo texto da mensagem.
- Não mostre detalhes internos ao cliente: responda "erro interno" e deixe o detalhe no log.

### Handler: ler, executar, responder

```go
func (h *Handler) buscar(w http.ResponseWriter, r *http.Request) {
	p, err := h.repo.BuscarPorID(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNaoEncontrado) {
		responderErro(w, http.StatusNotFound, "produto não encontrado")
		return
	}
	if err != nil {
		slog.Error("buscar produto", "erro", err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
		return
	}

	responder(w, http.StatusOK, p)
}
```

Antes de criar ou mudar uma rota, leia [guias/rotas.md](guias/rotas.md). Para escolher o status da resposta, [guias/httpcodes.md](guias/httpcodes.md).

Toda resposta é JSON, inclusive a de erro: `{"erro": "produto não encontrado"}`. As funções `responder` e `responderErro` e o exemplo de `POST` estão em [codepatterns.md](codepatterns.md#8-http-e-json).

### Testes

- Teste o comportamento visível, com nomes que expliquem o caso ("produto não existe").
- Use tabela de casos quando houver vários parecidos; para um só, um teste direto.
- Compare com `if` e `t.Errorf("recebido %v, esperado %v", ...)`.

## Comandos: use a ferramenta `go`, não faça à mão

Se existe um comando `go` para a tarefa, use o comando. Na dúvida, consulte `go help <comando>` antes de improvisar.

| Tarefa | Comando | Não faça |
|---|---|---|
| Adicionar ou atualizar dependência | `go get <modulo>@latest` | editar `require` no `go.mod` |
| Remover dependência | `go get <modulo>@none` | apagar a linha no `go.mod` |
| Ajustar `go.mod` e `go.sum` | `go mod tidy` | editar o `go.sum`, nunca |
| Renomear o módulo | `go mod edit -module <nome>` | editar a linha `module` |
| Mudar a versão do Go | `go get go@<versão>` | editar a linha `go` |
| Adicionar ferramenta de desenvolvimento | `go get -tool <pacote>` e `go tool <nome>` | instalar por fora do projeto |
| Formatar | `go fmt ./...` | alinhar e ordenar à mão |
| Modernizar o código | `go fix ./...` | trocar formas antigas uma a uma |
| Ler documentação | `go doc <pacote>.<Nome>` | adivinhar a assinatura |
| Ver dependências | `go list -m all` | deduzir pelo `go.sum` |
| Entender por que uma dependência existe | `go mod why -m <modulo>` | supor |
| Gerar código | `go generate ./...` | editar arquivo gerado |

`go mod edit -module` não altera os imports: depois de renomear, atualize os que usam o nome antigo e confira com `go build ./...`.

No dia a dia:

```bash
go run .          # executa
go test ./...     # testa
go build ./...    # confere se tudo compila
```

Antes de dar uma tarefa por concluída, rode nesta ordem e corrija o que aparecer:

```bash
go mod tidy
go fix ./...
go fmt ./...
go vet ./...
go test ./...
```

Se o comando `go` não mostrar saída no terminal do agente (acontece com o Go instalado via Snap), passe-a pelo `cat`. O `pipefail` impede que o `cat` esconda uma falha:

```bash
set -o pipefail
go test ./... 2>&1 | cat
```

## Ao trabalhar neste projeto

- Faça só o que foi pedido, sem extras "por precaução".
- Explique em uma ou duas frases as decisões que um iniciante estranharia.
- Se a solução parece complicada, procure a versão simples antes de entregar.
