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

const tamanhoChave = 32

type Cifra struct {
	gcm       cipher.AEAD
	chaveHMAC []byte
}

func Nova() (*Cifra, error) {
	return NovaComChaves(os.Getenv("CHAVE_CRIPTOGRAFIA"), os.Getenv("CHAVE_HMAC"))
}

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
	gcm, err := cipher.NewGCMWithRandomNonce(bloco)
	if err != nil {
		return nil, fmt.Errorf("preparar cifra: %w", err)
	}

	return &Cifra{gcm: gcm, chaveHMAC: chaveH}, nil
}

func (c *Cifra) Criptografar(texto string) []byte {
	return c.gcm.Seal(nil, nil, []byte(texto), nil)
}

func (c *Cifra) Descriptografar(dados []byte) (string, error) {
	texto, err := c.gcm.Open(nil, nil, dados, nil)
	if err != nil {
		return "", fmt.Errorf("descriptografar: %w", err)
	}
	return string(texto), nil
}

func (c *Cifra) HMAC(texto string) []byte {
	h := hmac.New(sha256.New, c.chaveHMAC)
	h.Write([]byte(texto))
	return h.Sum(nil)
}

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
