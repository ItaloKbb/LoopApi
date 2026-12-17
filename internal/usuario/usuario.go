// Package usuario cadastra, consulta, altera e remove as pessoas que usam o sistema.
package usuario

import (
	"errors"
	"slices"
	"strings"

	"loopapi/internal/documento"
)

const papelPadrao = "USER"

var todosPapeis = []string{
	"USER", "ADMIN", "OPERADOR", "SISTEMA", "PESQUISADOR",
	"GESTAO", "INVESTIDOR", "COMERCIAL", "TI", "FINANCEIRO",
	"DIRECAO", "FORNECEDOR", "MILITAR",
}

var (
	ErrNomeVazio              = errors.New("nome é obrigatório")
	ErrTelefoneVazio          = errors.New("telefone é obrigatório")
	ErrEmailInvalido          = errors.New("e-mail inválido")
	ErrCPFCNPJInvalido        = errors.New("CPF/CNPJ deve ter 11 ou 14 dígitos")
	ErrPapelInvalido          = errors.New("informe ao menos um papel, todos da lista de papéis")
	ErrDataNascimentoInvalida = errors.New("data_nascimento deve ser uma data passada no formato AAAA-MM-DD")
)

var (
	ErrNaoEncontrado   = errors.New("usuário não encontrado")
	ErrEmailRepetido   = errors.New("e-mail já cadastrado")
	ErrCPFCNPJRepetido = errors.New("CPF/CNPJ já cadastrado")
)

type Usuario struct {
	ID              string   `json:"id"               db:"id"`
	Papeis          []string `json:"papeis"           db:"papeis"`
	Nome            string   `json:"nome"             db:"nome"`
	NomeSocial      string   `json:"nome_social"      db:"nome_social"`
	Apelido         string   `json:"apelido"          db:"apelido"`
	CPFCNPJ         string   `json:"cpf_cnpj"         db:"-"`
	Telefone        string   `json:"telefone"         db:"telefone"`
	Email           string   `json:"email"            db:"email"`
	EmailVerificado bool     `json:"email_verificado" db:"email_verificado"`
	DataNascimento  string   `json:"data_nascimento"  db:"data_nascimento"`
	Genero          string   `json:"genero"           db:"genero"`
	CodigoIndicacao string   `json:"codigo_indicacao" db:"codigo_indicacao"`
	Banido          bool     `json:"banido"           db:"banido"`
	MotivoBanimento string   `json:"motivo_banimento" db:"motivo_banimento"`
	Bloqueado       bool     `json:"bloqueado"        db:"bloqueado"`
	MotivoBloqueio  string   `json:"motivo_bloqueio"  db:"motivo_bloqueio"`
}

type Dados struct {
	Papeis          []string `json:"papeis"`
	Nome            string   `json:"nome"`
	NomeSocial      string   `json:"nome_social"`
	Apelido         string   `json:"apelido"`
	CPFCNPJ         string   `json:"cpf_cnpj"`
	Telefone        string   `json:"telefone"`
	Email           string   `json:"email"`
	DataNascimento  string   `json:"data_nascimento"`
	Genero          string   `json:"genero"`
	CodigoIndicacao string   `json:"codigo_indicacao"`
}

type Alteracao struct {
	Papeis          []string `json:"papeis"`
	Nome            *string  `json:"nome"`
	NomeSocial      *string  `json:"nome_social"`
	Apelido         *string  `json:"apelido"`
	Telefone        *string  `json:"telefone"`
	Email           *string  `json:"email"`
	EmailVerificado *bool    `json:"email_verificado"`
	DataNascimento  *string  `json:"data_nascimento"`
	Genero          *string  `json:"genero"`
	CodigoIndicacao *string  `json:"codigo_indicacao"`
	Banido          *bool    `json:"banido"`
	MotivoBanimento *string  `json:"motivo_banimento"`
	Bloqueado       *bool    `json:"bloqueado"`
	MotivoBloqueio  *string  `json:"motivo_bloqueio"`
}

func (d Dados) Validar() (Dados, error) {
	d.Email = strings.ToLower(strings.TrimSpace(d.Email))
	d.CPFCNPJ = documento.Limpar(d.CPFCNPJ)
	if d.Papeis == nil {
		d.Papeis = []string{papelPadrao}
	}

	if strings.TrimSpace(d.Nome) == "" {
		return Dados{}, ErrNomeVazio
	}
	if strings.TrimSpace(d.Telefone) == "" {
		return Dados{}, ErrTelefoneVazio
	}
	if !documento.Valido(d.CPFCNPJ) {
		return Dados{}, ErrCPFCNPJInvalido
	}
	if !documento.EmailValido(d.Email) {
		return Dados{}, ErrEmailInvalido
	}
	if d.DataNascimento != "" && !documento.DataPassada(d.DataNascimento) {
		return Dados{}, ErrDataNascimentoInvalida
	}
	if !papeisValidos(d.Papeis) {
		return Dados{}, ErrPapelInvalido
	}
	return d, nil
}

func (a Alteracao) Validar() (Alteracao, error) {
	if a.Email != nil {
		a.Email = new(strings.ToLower(strings.TrimSpace(*a.Email)))
	}

	if a.Nome != nil && strings.TrimSpace(*a.Nome) == "" {
		return Alteracao{}, ErrNomeVazio
	}
	if a.Telefone != nil && strings.TrimSpace(*a.Telefone) == "" {
		return Alteracao{}, ErrTelefoneVazio
	}
	if a.Email != nil && !documento.EmailValido(*a.Email) {
		return Alteracao{}, ErrEmailInvalido
	}
	if a.DataNascimento != nil && *a.DataNascimento != "" && !documento.DataPassada(*a.DataNascimento) {
		return Alteracao{}, ErrDataNascimentoInvalida
	}
	if a.Papeis != nil && !papeisValidos(a.Papeis) {
		return Alteracao{}, ErrPapelInvalido
	}
	return a, nil
}

func papeisValidos(papeis []string) bool {
	if len(papeis) == 0 {
		return false
	}
	for _, papel := range papeis {
		if !slices.Contains(todosPapeis, papel) {
			return false
		}
	}
	return true
}
