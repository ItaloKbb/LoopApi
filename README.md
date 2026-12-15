# LoopApi

API em Go com PostgreSQL, feita para aprender: o código é simples e pode ser lido de cima a baixo.

O projeto está no começo. Por enquanto, ele conecta ao banco e inicia o servidor, ainda sem rotas.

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

O `.env` guarda a senha, por isso não vai para o Git.

### 3. Inicie o servidor

```bash
set -a; source .env; set +a
go run .
```

A primeira linha carrega o `.env` no terminal. Repita-a sempre que abrir um terminal novo ou mudar o arquivo. Na primeira execução, o Go baixa as dependências sozinho.

Deu certo se aparecer:

```
INFO iniciar servidor endereco=:8080
```

### 4. Confira

Em outro terminal:

```bash
curl http://localhost:8080/
```

A resposta é `404 page not found`. É o esperado: o servidor está funcionando, mas ainda não tem rotas.

Para parar o servidor, pressione `Ctrl+C`.

## Se der erro

| Mensagem | O que fazer |
|---|---|
| `variável DATABASE_URL não definida` | carregue o `.env` (passo 3) no mesmo terminal do `go run .` |
| `connection refused` | o PostgreSQL está desligado ou em outra porta |
| `password authentication failed` | confira usuário e senha no `.env` |
| `database "loopapi" does not exist` | crie o banco (passo 1) |
| `address already in use` | outro programa usa a porta 8080; encerre-o |

## Para contribuir

Leia antes de escrever código:

- [CLAUDE.md](CLAUDE.md): estrutura do projeto, comandos e regras gerais.
- [codepatterns.md](codepatterns.md): como escrever o código Go.
- [databasepatterns.md](databasepatterns.md): como usar o banco e criar tabelas.
- [guias/rotas.md](guias/rotas.md): como nomear e organizar as rotas da API.
- [guias/httpcodes.md](guias/httpcodes.md): qual status responder em cada caso.
- [guias/criptografias.md](guias/criptografias.md): como guardar senhas e dados sensíveis.
