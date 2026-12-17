# LoopApi

API em Go com PostgreSQL, feita para aprender: o código é simples e pode ser lido de cima a baixo.

O projeto está no começo. Por enquanto, ele tem o cadastro de usuários: criar, listar, buscar, alterar e remover.

## O que você precisa

- [Go](https://go.dev/dl/) 1.27.5 ou mais novo. Confira com `go version`.
- [PostgreSQL](https://www.postgresql.org/download/) 14 ou mais novo, instalado ou em [Docker](https://docs.docker.com/get-started/get-docker/).

Os comandos abaixo são para o terminal do Linux ou do macOS (no Windows, use o WSL). Baixe o projeto e entre na pasta:

```bash
git clone https://github.com/ItaloKbb/LoopApi.git
cd LoopApi
```

## Como rodar

### 1. Crie o banco

Escolha **uma** das opções. As duas criam o usuário `loopapi`, com a senha `loopapi`, e o banco `loopapi`. Essa senha serve só para a sua máquina.

**Com Docker:**

```bash
docker run --name loopapi-db -d -p 127.0.0.1:5432:5432 \
  -e POSTGRES_USER=loopapi -e POSTGRES_PASSWORD=loopapi -e POSTGRES_DB=loopapi \
  postgres:18
```

Nas próximas vezes, basta `docker start loopapi-db`.

**Com o PostgreSQL instalado:** abra o `psql` como administrador (no Linux, `sudo -u postgres psql`; no macOS com Homebrew, `psql postgres`) e execute:

```sql
CREATE USER loopapi WITH PASSWORD 'loopapi';
CREATE DATABASE loopapi OWNER loopapi;
```

Para sair do `psql`, digite `\q`.

### 2. Configure a conexão

Copie o arquivo de exemplo:

```bash
cp .env.example .env
```

Abra o `.env` e troque `usuario:senha` pelos dados do passo 1. A linha fica assim:

```bash
DATABASE_URL='postgres://loopapi:loopapi@localhost:5432/loopapi?sslmode=disable'
```

Depois, gere as duas chaves que protegem o CPF/CNPJ e cole cada resultado no lugar de `cole aqui`:

```bash
openssl rand -base64 32   # para CHAVE_CRIPTOGRAFIA
openssl rand -base64 32   # para CHAVE_HMAC
```

Guarde uma cópia das chaves em lugar seguro: sem elas, os documentos gravados não podem mais ser lidos.

O `.env` guarda a senha e as chaves, por isso não vai para o Git.

### 3. Aplique as migrações

As migrações, na pasta `migracoes/`, criam as tabelas no banco. Usamos o [goose](https://pkg.go.dev/github.com/pressly/goose/v3), que o `go run` baixa sozinho:

```bash
set -a; source .env; set +a
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 up
```

Deu certo se aparecer `successfully migrated database`. Rode o `up` de novo sempre que surgir uma migração nova; as já aplicadas são puladas.

Outros comandos úteis:

```bash
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 status   # mostra o que já foi aplicado
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 down     # desfaz a última (apaga dados; só na sua máquina)
```

Se o banco estiver no Neon, o `GOOSE_DBSTRING` do `.env` precisa usar o endereço **sem `-pooler`** no servidor. O pooler não aceita os comandos que o goose usa.

### 4. Inicie o servidor

```bash
set -a; source .env; set +a
go run .
```

A primeira linha carrega o `.env` no terminal. Repita-a sempre que abrir um terminal novo ou mudar o arquivo. Na primeira execução, o Go baixa as dependências sozinho.

Deu certo se aparecer:

```
INFO iniciar servidor endereco=:8080
```

### 5. Confira

Em outro terminal:

```bash
curl http://localhost:8080/v1/usuarios
```

Com o banco vazio, a resposta é `{"itens":[],"pagina":1,"limite":20,"total":0}`.

Para parar o servidor, pressione `Ctrl+C`.

## Se der erro

| Mensagem | O que fazer |
|---|---|
| `variável DATABASE_URL não definida` | carregue o `.env` (passo 4) no mesmo terminal do `go run .` |
| `CHAVE_CRIPTOGRAFIA está vazia ou não foi definida` | gere as chaves (passo 2) e carregue o `.env` de novo |
| `connection refused` | o PostgreSQL está desligado ou em outra porta |
| `password authentication failed` | confira usuário e senha no `.env` |
| `database "loopapi" does not exist` | crie o banco (passo 1) |
| `prepared statement name is already in use` | o goose está usando o pooler do Neon; veja o passo 3 |
| `address already in use` | outro programa usa a porta 8080; encerre-o |

## Para contribuir

Leia antes de escrever código:

- [CLAUDE.md](CLAUDE.md): estrutura do projeto, comandos e regras gerais.
- [codepatterns.md](codepatterns.md): como escrever o código Go.
- [databasepatterns.md](databasepatterns.md): como usar o banco e criar tabelas.
- [guias/rotas.md](guias/rotas.md): como nomear e organizar as rotas da API.
- [guias/httpcodes.md](guias/httpcodes.md): qual status responder em cada caso.
- [guias/criptografias.md](guias/criptografias.md): como guardar senhas e dados sensíveis.
