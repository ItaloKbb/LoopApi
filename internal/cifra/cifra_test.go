package cifra

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// Chaves só para teste: 32 bytes repetidos, em base64.
var (
	chaveA = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("a"), 32))
	chaveB = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("b"), 32))
)

func novaParaTeste(t *testing.T, chaveCriptografia, chaveHMAC string) *Cifra {
	t.Helper()
	c, err := NovaComChaves(chaveCriptografia, chaveHMAC)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNovaLeAsChavesDoAmbiente(t *testing.T) {
	// t.Setenv devolve o valor antigo quando o teste termina.
	t.Setenv("CHAVE_CRIPTOGRAFIA", chaveA)
	t.Setenv("CHAVE_HMAC", chaveB)

	doAmbiente, err := Nova()
	if err != nil {
		t.Fatal(err)
	}
	manual := novaParaTeste(t, chaveA, chaveB)

	// Mesmas chaves dão o mesmo HMAC e leem o que a outra criptografou.
	if !bytes.Equal(doAmbiente.HMAC("x"), manual.HMAC("x")) {
		t.Error("Nova não usou as chaves do ambiente")
	}
	if _, err := manual.Descriptografar(doAmbiente.Criptografar("x")); err != nil {
		t.Error("Nova não usou a chave de criptografia do ambiente")
	}
}

func TestNovaSemAmbienteFalha(t *testing.T) {
	t.Setenv("CHAVE_CRIPTOGRAFIA", "")
	t.Setenv("CHAVE_HMAC", "")

	if _, err := Nova(); err == nil {
		t.Error("criou a Cifra sem chaves")
	}
}

func TestCriptografarEDescriptografar(t *testing.T) {
	c := novaParaTeste(t, chaveA, chaveB)

	recebido, err := c.Descriptografar(c.Criptografar("123.456.789-09"))
	if err != nil {
		t.Fatal(err)
	}
	if recebido != "123.456.789-09" {
		t.Errorf("recebido %q, esperado %q", recebido, "123.456.789-09")
	}
}

func TestMesmoTextoGeraBytesDiferentes(t *testing.T) {
	c := novaParaTeste(t, chaveA, chaveB)

	if bytes.Equal(c.Criptografar("x"), c.Criptografar("x")) {
		t.Error("duas criptografias do mesmo texto deram o mesmo resultado")
	}
}

func TestDescriptografarComOutraChaveFalha(t *testing.T) {
	cifrado := novaParaTeste(t, chaveA, chaveB).Criptografar("segredo")
	outra := novaParaTeste(t, chaveB, chaveB)

	if _, err := outra.Descriptografar(cifrado); err == nil {
		t.Error("descriptografou com a chave errada")
	}
}

func TestDescriptografarValorAlteradoFalha(t *testing.T) {
	c := novaParaTeste(t, chaveA, chaveB)
	cifrado := c.Criptografar("segredo")
	cifrado[len(cifrado)-1] ^= 1 // troca um bit

	if _, err := c.Descriptografar(cifrado); err == nil {
		t.Error("aceitou um valor alterado")
	}
}

func TestHMAC(t *testing.T) {
	c := novaParaTeste(t, chaveA, chaveB)
	outra := novaParaTeste(t, chaveA, chaveA)

	if !bytes.Equal(c.HMAC("12345678909"), c.HMAC("12345678909")) {
		t.Error("o mesmo texto deu HMACs diferentes")
	}
	if bytes.Equal(c.HMAC("12345678909"), c.HMAC("12345678900")) {
		t.Error("textos diferentes deram o mesmo HMAC")
	}
	if bytes.Equal(c.HMAC("12345678909"), outra.HMAC("12345678909")) {
		t.Error("chaves diferentes deram o mesmo HMAC")
	}
}

func TestNovaRecusaChaveInvalida(t *testing.T) {
	curta := base64.StdEncoding.EncodeToString([]byte("curta"))

	casos := []struct {
		nome              string
		chaveCriptografia string
		chaveHMAC         string
	}{
		{"chave de criptografia vazia", "", chaveB},
		{"chave de criptografia fora de base64", "não é base64!", chaveB},
		{"chave de criptografia curta", curta, chaveB},
		{"chave de HMAC vazia", chaveA, ""},
		{"chave de HMAC curta", chaveA, curta},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			if _, err := NovaComChaves(caso.chaveCriptografia, caso.chaveHMAC); err == nil {
				t.Error("aceitou uma chave inválida")
			}
		})
	}
}
