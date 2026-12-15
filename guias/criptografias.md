# Criptografia e senhas

Como proteger valores antes de gravá-los no banco. A pergunta que decide tudo é:

> **Alguém vai precisar ler o valor original de novo?**

| Resposta | Técnica | Exemplos |
|---|---|---|
| **Não**, só conferir se é igual | **hash**: só vai, não volta | senha |
| **Sim**, vamos mostrar ou usar o valor | **criptografia**: vai e volta, com uma chave | CPF, chave de acesso a outro serviço |

```
Hash:          "minha senha" ──→ "$argon2id$v=19$..."          não há caminho de volta
Criptografia:  "123.456.789-09" ──chave──→ 8f3a… ──chave──→ "123.456.789-09"
```

É comum dizer "criptografar a senha", mas o certo é fazer o **hash** dela. Se a senha fosse criptografada, quem roubasse o banco e a chave leria todas. Com hash, nem nós sabemos a senha de alguém.

## Ferramentas

| Para | Use |
|---|---|
| Senha | [argon2id](https://pkg.go.dev/github.com/alexedwards/argon2id) |
| Valor que precisa ser lido depois | `crypto/aes` e `crypto/cipher`, da biblioteca padrão |

Para instalar a primeira:

```bash
go get github.com/alexedwards/argon2id@latest golang.org/x/crypto@latest
```

O segundo módulo é onde o cálculo acontece; citá-lo garante a versão mais nova.

**Por que argon2id?** É o algoritmo que a [OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), referência em segurança, recomenda primeiro para senhas. A biblioteca se resume a duas funções: `CreateHash` e `ComparePasswordAndHash`.

| Alternativa | Por que não |
|---|---|
| `golang.org/x/crypto/argon2` | é o mesmo algoritmo, mas teríamos que gerar o sal, montar o texto e comparar à mão |
| `bcrypt` | fácil e muito usado, mas só aceita senhas de até 72 bytes; a OWASP o indica para sistemas antigos |
| `crypto/sha256`, `crypto/md5` | **nunca para senha**: são rápidos, e um invasor testa bilhões por segundo |

A última versão da `argon2id` é de 2023. Aceitamos isso porque ela é pequena e só organiza a chamada ao `golang.org/x/crypto`, que o time do Go mantém atualizado.

**Nunca invente um algoritmo próprio.** Base64 também não protege nada: qualquer pessoa desfaz.

# Parte 1: senha de um usuário

## 1. O que é gravado

A senha `cavalo bateria grampo` vira um texto como este:

```
$argon2id$v=19$m=19456,t=2,p=1$<sal>$<resultado>
    │       │         │          │        └── o hash da senha
    │       │         │          └─────────── valor aleatório, diferente para cada senha
    │       │         └────────────────────── quanto custa calcular
    │       └──────────────────────────────── versão do algoritmo
    └──────────────────────────────────────── algoritmo
```

- **O sal** faz duas pessoas com a mesma senha terem hashes diferentes. Ele não é segredo e já vai dentro do texto: **não crie uma coluna para ele**.
- **O custo** deixa o cálculo lento de propósito. Para quem entra uma vez, são milésimos de segundo; para quem quer testar bilhões de senhas, é inviável.

## 2. A tabela

```sql
-- +goose Up
CREATE TABLE usuarios (
    id         uuid PRIMARY KEY,
    email      text NOT NULL UNIQUE,
    senha_hash text NOT NULL
);

-- +goose Down
DROP TABLE usuarios;
```

O nome `senha_hash` avisa a quem lê que ali não está a senha.

## 3. Os tipos

A senha só existe em `Dados`, que chega do cliente. `Usuario`, que é gravado e devolvido, só tem o hash:

```go
// Dados é o que o cliente informa no cadastro.
type Dados struct {
	Email string `json:"email"`
	Senha string `json:"senha"`
}

// Usuario é quem pode entrar no sistema.
type Usuario struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	SenhaHash string `json:"-"` // "-" impede que o hash saia no JSON
}
```

## 4. Cadastrar

```go
const (
	senhaMinima = 15
	senhaMaxima = 128
)

// parametros segue o mínimo recomendado pela OWASP.
var parametros = &argon2id.Params{
	Memory:      19 * 1024, // 19 MiB por cálculo
	Iterations:  2,
	Parallelism: 1,
	SaltLength:  16,
	KeyLength:   32,
}

// Validar confere os dados do cadastro.
func (d Dados) Validar() error {
	if strings.TrimSpace(d.Email) == "" {
		return ErrEmailVazio
	}

	tamanho := utf8.RuneCountInString(d.Senha)
	if tamanho < senhaMinima || tamanho > senhaMaxima {
		return ErrTamanhoSenha
	}
	return nil
}

// Novo cria um usuário com a senha já transformada em hash.
func Novo(d Dados) (Usuario, error) {
	hash, err := argon2id.CreateHash(d.Senha, parametros)
	if err != nil {
		return Usuario{}, fmt.Errorf("gerar hash da senha: %w", err)
	}

	return Usuario{
		ID:        uuid.New().String(),
		Email:     normalizarEmail(d.Email),
		SenhaHash: hash,
	}, nil
}

// normalizarEmail evita dois cadastros que só diferem em maiúsculas ou espaços.
func normalizarEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
```

- `Validar` é separado de `Novo` para o handler saber o que responder: erro de `Validar` é 400, e erro de `Novo` é 500.
- **Não use `argon2id.DefaultParams`.** A própria biblioteca avisa que ele serve para desenvolvimento e testes.
- **Tamanho protege mais que símbolos.** Peça uma senha longa, como uma frase, em vez de exigir maiúscula, número e símbolo. O mínimo de 15 é a recomendação do [NIST](https://pages.nist.gov/800-63-4/sp800-63b.html) quando a senha é a única proteção.
- **Não altere a senha recebida**: nada de `TrimSpace` ou `ToLower` nela.

O repositório grava `SenhaHash` como qualquer outro texto. Não há nada especial no SQL:

```go
// Salvar grava um usuário novo.
func (r *Repositorio) Salvar(ctx context.Context, u Usuario) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO usuarios (id, email, senha_hash)
		VALUES ($1, $2, $3)`,
		u.ID, u.Email, u.SenhaHash)
	if err != nil {
		return fmt.Errorf("salvar usuário %s: %w", u.ID, err)
	}
	return nil
}
```

E-mail repetido é tratado como no [guia de banco](../databasepatterns.md#6-erros-do-banco).

## 5. Entrar

Não dá para procurar pela senha com `WHERE senha_hash = $1`, porque o sal muda o resultado a cada cálculo. Busque pelo e-mail e deixe a biblioteca comparar:

```go
// Entrar devolve o usuário ou ErrLoginInvalido se o e-mail ou a senha não conferem.
func (r *Repositorio) Entrar(ctx context.Context, email, senha string) (Usuario, error) {
	u, err := r.BuscarPorEmail(ctx, normalizarEmail(email))
	if errors.Is(err, ErrNaoEncontrado) {
		// Calcula um hash à toa: uma resposta mais rápida revelaria que o e-mail não existe.
		if _, err := argon2id.CreateHash(senha, parametros); err != nil {
			return Usuario{}, fmt.Errorf("gerar hash da senha: %w", err)
		}
		return Usuario{}, ErrLoginInvalido
	}
	if err != nil {
		return Usuario{}, err
	}

	confere, err := argon2id.ComparePasswordAndHash(senha, u.SenhaHash)
	if err != nil {
		return Usuario{}, fmt.Errorf("conferir senha do usuário %s: %w", u.ID, err)
	}
	if !confere {
		return Usuario{}, ErrLoginInvalido
	}
	return u, nil
}
```

`BuscarPorEmail` segue o mesmo modelo do [`BuscarPorID`](../databasepatterns.md#ler-um-collectexactlyonerow).

- `confere` e `err` são coisas diferentes: senha errada é `false` **sem erro**; o erro indica um hash corrompido no banco.
- E-mail inexistente e senha errada dão o mesmo `ErrLoginInvalido`, que o handler transforma em [401](httpcodes.md#401-unauthorized-não-sei-quem-é-você).
- **Limite as tentativas de login** antes de publicar a API. O hash protege o banco roubado, não impede alguém de testar senhas pela rota.

## 6. Aumentar o custo no futuro

Basta mudar `parametros`. Os hashes antigos continuam funcionando, porque cada um guarda o próprio custo. Para atualizá-los, gere um hash novo quando a pessoa entrar, único momento em que temos a senha.

# Parte 2: valores que precisam ser lidos depois

Antes de criptografar, pergunte se você precisa mesmo guardar o valor. **O dado mais seguro é o que não está no banco.**

## 7. A chave

Quem tem a chave lê tudo. Por isso, ela fica **fora do código, do banco e do Git**, em uma variável de ambiente. Gere uma chave aleatória de 32 bytes:

```bash
openssl rand -base64 32
```

Guarde o resultado no `.env`:

```bash
CHAVE_CRIPTOGRAFIA='cole aqui o resultado do comando'
```

- Use uma chave diferente em cada ambiente.
- **Guarde uma cópia em lugar seguro.** Sem a chave, os dados são perdidos para sempre.
- Trocar a chave exige ler tudo com a antiga e gravar de novo com a nova.

## 8. O código

Usamos AES-GCM, que esconde o valor e também detecta se alguém o alterou:

```go
// Package cifra protege valores que precisam ser lidos depois.
package cifra

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

// Cifra criptografa e descriptografa com uma única chave.
type Cifra struct {
	gcm cipher.AEAD
}

// Nova recebe a chave de 32 bytes em base64.
func Nova(chaveBase64 string) (*Cifra, error) {
	chave, err := base64.StdEncoding.DecodeString(chaveBase64)
	if err != nil {
		return nil, errors.New("a chave não está em base64")
	}
	if len(chave) != 32 {
		return nil, errors.New("a chave deve ter 32 bytes")
	}

	bloco, err := aes.NewCipher(chave)
	if err != nil {
		return nil, fmt.Errorf("preparar chave: %w", err)
	}
	// Gera um valor aleatório a cada uso; repeti-lo quebraria a proteção.
	gcm, err := cipher.NewGCMWithRandomNonce(bloco)
	if err != nil {
		return nil, fmt.Errorf("preparar cifra: %w", err)
	}
	return &Cifra{gcm: gcm}, nil
}

// Criptografar devolve os bytes que vão para o banco.
func (c *Cifra) Criptografar(texto string) []byte {
	return c.gcm.Seal(nil, nil, []byte(texto), nil)
}

// Descriptografar falha se a chave for outra ou se o valor tiver sido alterado.
func (c *Cifra) Descriptografar(dados []byte) (string, error) {
	texto, err := c.gcm.Open(nil, nil, dados, nil)
	if err != nil {
		return "", fmt.Errorf("descriptografar: %w", err)
	}
	return string(texto), nil
}
```

Como usar:

```go
c, err := cifra.Nova(os.Getenv("CHAVE_CRIPTOGRAFIA"))
if err != nil {
	return fmt.Errorf("ler CHAVE_CRIPTOGRAFIA: %w", err)
}

protegido := c.Criptografar("123.456.789-09")
cpf, err := c.Descriptografar(protegido)
```

Crie a `Cifra` uma vez no `main.go` e passe-a a quem precisa, como se faz com o `pool`.

## 9. No banco

O resultado são bytes, e não texto. Use `bytea` no Postgres e `[]byte` em Go:

```sql
ALTER TABLE usuarios ADD COLUMN cpf_cifrado bytea;
```

**O banco não consegue buscar nem comparar esse campo.** O mesmo CPF gera bytes diferentes a cada vez, então `WHERE` e `UNIQUE` não funcionam. Se precisar buscar por ele, decida isso antes de criptografar: a solução exige uma segunda coluna, calculada com `crypto/hmac` e outra chave.

## Cuidados que valem para tudo

- **Use HTTPS em produção.** Nada aqui protege a senha no caminho entre o cliente e a API.
- **Nunca registre no log** senha, hash, chave ou o `Dados` inteiro do cadastro.
- **Nunca envie a senha por e-mail** nem a mostre de volta. Quem esqueceu cria outra.

## Revisão rápida

- [ ] A senha vira hash, e não criptografia?
- [ ] O campo do hash tem `json:"-"`?
- [ ] E-mail inexistente e senha errada dão a mesma resposta?
- [ ] A chave está fora do código, do banco e do Git?
- [ ] Nenhum valor secreto vai para o log ou para a URL?
