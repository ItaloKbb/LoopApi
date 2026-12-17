# Padrões de banco de dados

Como o LoopApi conversa com o banco. O projeto usa **sempre PostgreSQL**, e a conexão vem **sempre de uma connection string** na variável `DATABASE_URL`.

Regras gerais de escrita estão no [codepatterns.md](codepatterns.md); estrutura e comandos, no [CLAUDE.md](CLAUDE.md).

## Ferramentas

| Para | Use |
|---|---|
| Conectar e consultar | [pgx](https://pkg.go.dev/github.com/jackc/pgx/v5) (`pgxpool`) |
| Criar e alterar tabelas | [goose](https://pkg.go.dev/github.com/pressly/goose/v3), com arquivos `.sql` |

Não usamos ORM. O SQL fica à vista: quem lê vê exatamente o que o banco executa e aprende SQL junto com Go. O pgx já transforma linhas em structs, que é a parte repetitiva que um ORM resolveria.

| Alternativa | Por que não |
|---|---|
| Prisma | o cliente para Go foi arquivado em julho de 2025 |
| GORM | é o ORM mais usado em Go, mas esconde o SQL e tem regras próprias para aprender |
| ent | o esquema é escrito em Go e gera muito código |
| sqlc | boa opção: gera Go a partir de SQL. Acrescenta uma etapa de geração; reavalie se houver muitas consultas |
| `database/sql` | serve para qualquer banco; como só usamos Postgres, o pgx direto é mais simples |

Para instalar o pgx: `go get github.com/jackc/pgx/v5@latest`.

## 1. Connection string

```
postgres://usuario:senha@servidor:5432/banco?sslmode=require
```

- Use `sslmode=disable` só no banco da sua máquina. Em um servidor, prefira `verify-full`, que também confere o certificado; `require` apenas criptografa.
- Caracteres especiais na senha precisam ser codificados: `@` vira `%40`.
- **Nunca** escreva a connection string no código nem no log: ela contém a senha.

Na sua máquina, guarde as variáveis em um arquivo `.env`, que **não vai para o Git** (já está no `.gitignore`). Comece com `cp .env.example .env` e ajuste os valores:

```bash
DATABASE_URL='postgres://loopapi:loopapi@localhost:5432/loopapi?sslmode=disable'
GOOSE_DRIVER=postgres
GOOSE_DBSTRING="$DATABASE_URL"
GOOSE_MIGRATION_DIR=migracoes
```

O Go não lê o `.env` sozinho. Carregue-o no terminal antes de executar:

```bash
set -a; source .env; set +a
go run .
```

## 2. Conexão

Um único `pgxpool.Pool` para o programa inteiro, criado no `main.go` e passado aos repositórios. O pool guarda conexões abertas e pode ser usado por várias requisições ao mesmo tempo. Não abra uma conexão por requisição.

```go
func main() {
	if err := executar(context.Background()); err != nil {
		slog.Error("encerrar", "erro", err)
		os.Exit(1)
	}
}

// executar fica fora do main porque os.Exit não roda os defer.
func executar(ctx context.Context) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("variável DATABASE_URL não definida")
	}

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return fmt.Errorf("configurar banco: %w", err)
	}
	defer pool.Close()

	// New não espera a conexão; o Ping revela o problema já na partida.
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("conectar ao banco: %w", err)
	}

	mux := http.NewServeMux()
	produto.Registrar(mux, produto.NovoRepositorio(pool))
	return http.ListenAndServe(":8080", mux)
}
```

## 3. Migrações

Toda mudança em tabela é um arquivo `.sql` numerado em `migracoes/`. Assim, qualquer pessoa recria o banco do zero.

```sql
-- +goose Up
CREATE TABLE produtos (
    id      uuid   PRIMARY KEY,
    nome    text   NOT NULL,
    preco   bigint NOT NULL CHECK (preco >= 0), -- em centavos
    estoque bigint NOT NULL CHECK (estoque >= 0),
    status  text   NOT NULL
);

-- +goose Down
DROP TABLE produtos;
```

Com o `.env` carregado:

```bash
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 -s create criar_produtos sql   # cria o arquivo
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 up                             # aplica as pendentes
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 status                         # mostra o que já foi aplicado
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 down                           # desfaz a última
```

Aqui usamos `go run` com versão fixa em vez de `go get -tool`, que traria para o `go.mod` dependências de todos os bancos que o goose suporta.

- **Não edite uma migração já aplicada** em outro banco; crie outra. O goose não percebe a edição.
- `down` apaga dados. Use só na sua máquina.
- **Repita no banco as regras que não podem falhar** (`NOT NULL`, `CHECK`, `UNIQUE`). O Go dá a mensagem amigável; o banco é a última proteção.

| Dado | Tipo no Postgres | Tipo em Go |
|---|---|---|
| Identificador | `uuid` | `string` |
| Texto | `text` | `string` |
| Dinheiro, em centavos | `bigint` | `int64` |
| Quantidade | `bigint` | `int` |
| Sim ou não | `boolean` | `bool` |
| Data e hora | `timestamptz` | `time.Time` |

Tabelas no plural e colunas em `snake_case`, sem acento: `produtos`, `criado_em`.

## 4. Repositório

Só o `repositorio.go` conhece SQL. Cada método faz uma operação e recebe o `ctx`, que cancela a consulta se o cliente desistir.

```go
// Repositorio lê e grava produtos no Postgres.
type Repositorio struct {
	pool *pgxpool.Pool
}

// NovoRepositorio usa um pool já conectado.
func NovoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}
```

**Passe valores por `$1`, `$2`, nunca montando o texto.** É o que impede a injeção de SQL:

```go
// Evite: um nome como "'; DROP TABLE produtos; --" vira comando.
sql := "SELECT id FROM produtos WHERE nome = '" + nome + "'"

// Prefira: o valor viaja separado do comando.
sql := "SELECT id FROM produtos WHERE nome = $1"
```

**Com muitos valores, use nomes em vez de números.** Com um ou dois, `$1` e `$2` bastam. A partir de uns cinco, contar até o `$10` para achar o valor certo é fácil de errar, e trocar dois argumentos de lugar grava o dado na coluna errada sem erro nenhum. O `pgx.NamedArgs` troca a posição pelo nome (`@nome`), e o valor fica ao lado da coluna:

```go
p, err := banco.UmaLinha[Produto](ctx, r.pool, ErrNaoEncontrado, `
	INSERT INTO produtos (id, nome, preco, estoque, status)
	VALUES (@id, @nome, @preco, @estoque, @status)
	RETURNING id, nome, preco, estoque, status`,
	pgx.NamedArgs{
		"id":      uuid.New().String(),
		"nome":    d.Nome,
		"preco":   d.Preco,
		"estoque": d.Estoque,
		"status":  d.Status,
	})
```

O valor continua viajando separado do comando: `NamedArgs` só traduz `@nome` para `$1` antes de enviar.

### Gravar: `Exec`

```go
// Salvar grava um produto novo.
func (r *Repositorio) Salvar(ctx context.Context, p Produto) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO produtos (id, nome, preco, estoque, status)
		VALUES ($1, $2, $3, $4, $5)`,
		p.ID, p.Nome, p.Preco, p.Estoque, p.Status)
	if err != nil {
		return fmt.Errorf("salvar produto %s: %w", p.ID, err)
	}
	return nil
}
```

### Ler um: `banco.UmaLinha`

```go
// BuscarPorID devolve ErrNaoEncontrado se o produto não existir.
func (r *Repositorio) BuscarPorID(ctx context.Context, id string) (Produto, error) {
	p, err := banco.UmaLinha[Produto](ctx, r.pool, ErrNaoEncontrado, `
		SELECT id, nome, preco, estoque, status
		FROM produtos
		WHERE id = $1`, id)
	if err != nil {
		return Produto{}, fmt.Errorf("buscar produto %s: %w", id, err)
	}
	return p, nil
}
```

`banco.UmaLinha`, em [internal/banco](internal/banco/banco.go), executa o SQL, chama o `pgx.CollectExactlyOneRow` e troca o `pgx.ErrNoRows` pelo erro do assunto que você passar. O `[Produto]` diz em que tipo a linha deve ser colocada; ele é necessário porque cada assunto lê um tipo diferente.

`RowToStructByName` liga cada coluna ao campo de mesmo nome. Para nomes diferentes, use a tag `db:"nome_da_coluna"`. **Liste as colunas em vez de usar `SELECT *`**: com `*`, uma coluna nova no banco quebra a leitura.

**Confira o ID no handler, antes da consulta.** O Postgres recusa um `uuid` malformado, e um erro do cliente viraria 500:

```go
id := r.PathValue("id")
if _, err := uuid.Parse(id); err != nil {
	responderErro(w, http.StatusBadRequest, "id inválido")
	return
}
```

### Ler vários: `banco.VariasLinhas`

```go
// Listar devolve até limite produtos, em ordem de nome.
func (r *Repositorio) Listar(ctx context.Context, limite int) ([]Produto, error) {
	produtos, err := banco.VariasLinhas[Produto](ctx, r.pool, `
		SELECT id, nome, preco, estoque, status
		FROM produtos
		ORDER BY nome, id
		LIMIT $1`, limite)
	if err != nil {
		return nil, fmt.Errorf("listar produtos: %w", err)
	}
	return produtos, nil
}
```

`banco.UmaLinha` e `banco.VariasLinhas` executam o SQL e usam as funções `Collect...` do pgx, que percorrem as linhas, conferem os erros e fecham a consulta. Sem resultados, `VariasLinhas` devolve uma lista vazia, que vira `[]` no JSON.

- Toda listagem tem `LIMIT` e `ORDER BY`. Sem `ORDER BY`, o Postgres não garante a ordem.
- **Não consulte dentro de um `for`.** Cem produtos seriam cem viagens ao banco; use `JOIN` ou `WHERE id = ANY($1)`, que aceita uma lista.

### Ler uma página: `banco.VariasLinhasPaginada`

Quando o cliente navega por páginas, ele precisa dos itens da página e do total, para saber quantas páginas existem:

```go
// Listar devolve uma página de produtos e o total cadastrado.
func (r *Repositorio) Listar(ctx context.Context, pagina, limite int) ([]Produto, int, error) {
	produtos, total, err := banco.VariasLinhasPaginada[Produto](ctx, r.pool, pagina, limite, `
		SELECT id, nome, preco, estoque, status
		FROM produtos
		WHERE status = $1
		ORDER BY nome, id`, "ativo")
	if err != nil {
		return nil, 0, fmt.Errorf("listar produtos: %w", err)
	}
	return produtos, total, nil
}
```

Escreva o SQL **sem** `LIMIT` e `OFFSET`: a função acrescenta os dois. Ela faz duas consultas com o mesmo SQL:

1. `banco.Contar` conta as linhas com `SELECT count(*) FROM (<seu sql>)`. Por usar o mesmo SQL, o total respeita o `WHERE`;
2. `banco.VariasLinhas` lê só a página pedida.

`banco.Contar` também serve sozinho, quando você só precisa do número.

### Alterar: decida e grave no mesmo comando

Ler o estoque, calcular no Go e gravar depois permite que duas vendas simultâneas usem a mesma unidade. Deixe o banco conferir e descontar de uma vez:

```go
// BaixarEstoque devolve ErrSemEstoque se faltar estoque ou o produto não existir.
func (r *Repositorio) BaixarEstoque(ctx context.Context, id string, quantidade int) error {
	resultado, err := r.pool.Exec(ctx, `
		UPDATE produtos
		SET estoque = estoque - $2
		WHERE id = $1 AND estoque >= $2`, id, quantidade)
	if err != nil {
		return fmt.Errorf("baixar estoque do produto %s: %w", id, err)
	}
	if resultado.RowsAffected() == 0 {
		return ErrSemEstoque
	}
	return nil
}
```

Em `UPDATE` e `DELETE`, confira `RowsAffected()`: não encontrar a linha não é erro para o banco.

## 5. Transações

Use quando dois ou mais comandos precisam valer juntos ou não valer. `pgx.BeginFunc` confirma se a função devolver `nil` e desfaz tudo se devolver erro:

```go
// Transferir move estoque de um produto para outro.
func (r *Repositorio) Transferir(ctx context.Context, origem, destino string, quantidade int) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		saida, err := tx.Exec(ctx, `
			UPDATE produtos SET estoque = estoque - $2
			WHERE id = $1 AND estoque >= $2`, origem, quantidade)
		if err != nil {
			return fmt.Errorf("retirar do produto %s: %w", origem, err)
		}
		if saida.RowsAffected() == 0 {
			return ErrSemEstoque
		}

		entrada, err := tx.Exec(ctx, `
			UPDATE produtos SET estoque = estoque + $2
			WHERE id = $1`, destino, quantidade)
		if err != nil {
			return fmt.Errorf("adicionar ao produto %s: %w", destino, err)
		}
		if entrada.RowsAffected() == 0 {
			return ErrNaoEncontrado
		}
		return nil
	})
}
```

- Dentro da função, use `tx`, nunca `r.pool`: o que passa pelo pool fica fora da transação.
- Mantenha a transação curta e não chame outra API no meio dela, pois as linhas alteradas ficam travadas.
- Um comando sozinho já é tudo ou nada; não precisa de transação.

## 6. Erros do banco

Transforme em erro do domínio só o que o cliente pode resolver. Para um valor repetido em coluna `UNIQUE`, o assunto liga cada coluna ao seu erro, e `banco.TraduzirErro` faz a troca. Qualquer outro erro volta sem mudança:

```go
// errosPorColuna liga cada coluna UNIQUE de produtos ao erro que o cliente deve ver.
var errosPorColuna = map[string]error{
	"nome": ErrNomeRepetido,
}

// no repositório, depois de gravar:
if err != nil {
	return fmt.Errorf("criar produto: %w", banco.TraduzirErro(err, errosPorColuna))
}
```

O Postgres informa o nome do `UNIQUE` violado, e `TraduzirErro` tira dele a coluna. Isso depende do nome que o Postgres dá sozinho a um `UNIQUE` de uma coluna (`<tabela>_<coluna>_key`), então **não dê nome próprio ao `UNIQUE`** na migração.

Não consulte antes para saber se o nome existe: outra requisição pode gravá-lo entre a consulta e o `INSERT`. Os demais erros seguem com contexto até o handler, que responde "erro interno".

Os códigos estão na [documentação do Postgres](https://www.postgresql.org/docs/current/errcodes-appendix.html).

## 7. Testes

Teste o repositório em um **Postgres de verdade**: um banco simulado não encontra erro de SQL. Use um banco separado, com as migrações aplicadas, indicado em `DATABASE_URL_TESTE`:

```go
func TestSalvarEBuscar(t *testing.T) {
	url := os.Getenv("DATABASE_URL_TESTE")
	if url == "" {
		t.Skip("defina DATABASE_URL_TESTE para testar o repositório")
	}

	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repo := NovoRepositorio(pool)

	esperado, err := Novo(Dados{Nome: "Café", Preco: 1590, Estoque: 10})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Salvar(t.Context(), esperado); err != nil {
		t.Fatal(err)
	}

	recebido, err := repo.BuscarPorID(t.Context(), esperado.ID)
	if err != nil {
		t.Fatal(err)
	}
	if recebido != esperado {
		t.Errorf("recebido %v, esperado %v", recebido, esperado)
	}
}
```

Cada teste cria os próprios dados, com ID novo, e não depende do que já está no banco. Sem a variável, o teste é **pulado**, não aprovado: confira com `go test -v ./...`.

## Revisão rápida

- [ ] Todo valor vai por `$1`, `$2` ou `@nome`, nunca montado no texto?
- [ ] As colunas estão listadas, sem `SELECT *`?
- [ ] A listagem tem `ORDER BY` e `LIMIT`?
- [ ] `UPDATE` e `DELETE` conferem `RowsAffected()`?
- [ ] Comandos que dependem um do outro estão na mesma transação?
- [ ] A mudança de tabela tem uma migração nova?
- [ ] A connection string está fora do código, do log e do Git?
