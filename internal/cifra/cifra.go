// Package cifra protege valores sensíveis antes de irem para o banco.
//
// Cada valor protegido usa duas colunas:
//   - o valor criptografado, que pode ser lido de volta com Descriptografar;
//   - o HMAC, que é sempre o mesmo para o mesmo valor e por isso permite
//     buscar e usar UNIQUE no banco, coisa que o valor criptografado não permite.
package cifra

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
)

// tamanhoChave é o tamanho, em bytes, de cada chave (AES-256 e HMAC-SHA256).
const tamanhoChave = 32

// Cifra criptografa, descriptografa e calcula o HMAC de valores.
// Crie uma só no main.go e passe-a a quem precisar, como o pool do banco:
// assim, uma chave errada derruba o servidor na partida, e não no meio do uso.
type Cifra struct {
	gcm       cipher.AEAD
	chaveHMAC []byte
}

// Nova lê as chaves das variáveis CHAVE_CRIPTOGRAFIA e CHAVE_HMAC.
// É o jeito comum de criar a Cifra, no main.go.
func Nova() (*Cifra, error) {
	return NovaComChaves(os.Getenv("CHAVE_CRIPTOGRAFIA"), os.Getenv("CHAVE_HMAC"))
}

// NovaComChaves recebe as chaves direto, cada uma com 32 bytes em base64.
// Serve para testes e para quando a chave não vem do ambiente, como na troca de chaves.
// Gere cada chave com: openssl rand -base64 32
func NovaComChaves(chaveCriptografia, chaveHMAC string) (*Cifra, error) {
	chave, err := lerChave("CHAVE_CRIPTOGRAFIA", chaveCriptografia)
	if err != nil {
		return nil, err
	}
	chaveH, err := lerChave("CHAVE_HMAC", chaveHMAC)
	if err != nil {
		return nil, err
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

	return &Cifra{gcm: gcm, chaveHMAC: chaveH}, nil
}

// Criptografar devolve os bytes que vão para o banco.
// O mesmo texto gera bytes diferentes a cada chamada.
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

// HMAC devolve sempre os mesmos bytes para o mesmo texto.
// Use-o para buscar ou impedir repetidos; ele não pode ser lido de volta.
func (c *Cifra) HMAC(texto string) []byte {
	h := hmac.New(sha256.New, c.chaveHMAC)
	h.Write([]byte(texto)) // Write de um hash nunca devolve erro.
	return h.Sum(nil)
}

// lerChave decodifica uma chave em base64 e confere o tamanho.
// A mensagem de erro cita o nome da chave, nunca o valor, que é secreto.
func lerChave(nome, chaveBase64 string) ([]byte, error) {
	if chaveBase64 == "" {
		return nil, fmt.Errorf("%s está vazia ou não foi definida", nome)
	}

	chave, err := base64.StdEncoding.DecodeString(chaveBase64)
	if err != nil {
		return nil, fmt.Errorf("%s não está em base64", nome)
	}
	if len(chave) != tamanhoChave {
		return nil, fmt.Errorf("%s deve ter %d bytes, tem %d", nome, tamanhoChave, len(chave))
	}
	return chave, nil
}
