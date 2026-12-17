package documento

import (
	"net/mail"
	"strings"
	"time"
)

const (
	tamanhoCPF  = 11
	tamanhoCNPJ = 14
)

func Limpar(texto string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, texto)
}

func Valido(documento string) bool {
	return len(documento) == tamanhoCPF || len(documento) == tamanhoCNPJ
}

func Mascarar(documento string) string {
	switch len(documento) {
	case tamanhoCPF:
		return "***." + documento[3:6] + "." + documento[6:9] + "-**"
	case tamanhoCNPJ:
		return documento[0:2] + "." + documento[2:5] + "." + documento[5:8] + "/****-**"
	default:
		return "***"
	}
}

func EmailValido(email string) bool {
	endereco, err := mail.ParseAddress(email)
	return err == nil && endereco.Address == email
}

func DataPassada(data string) bool {
	dia, err := time.Parse(time.DateOnly, data)
	return err == nil && dia.Before(time.Now())
}
