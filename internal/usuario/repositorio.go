package usuario

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"loopapi/internal/banco"
	"loopapi/internal/cifra"
	"loopapi/internal/documento"
)

const colunas = `
	id, papeis, nome,
	COALESCE(nome_social, '')                          AS nome_social,
	COALESCE(apelido, '')                              AS apelido,
	cpf_cnpj_cifrado, telefone, email, email_verificado,
	COALESCE(to_char(data_nascimento, 'YYYY-MM-DD'), '') AS data_nascimento,
	COALESCE(genero, '')                               AS genero,
	COALESCE(codigo_indicacao, '')                     AS codigo_indicacao,
	banido,    COALESCE(motivo_banimento, '')          AS motivo_banimento,
	bloqueado, COALESCE(motivo_bloqueio, '')           AS motivo_bloqueio`

var errosPorColuna = map[string]error{
	"email":         ErrEmailRepetido,
	"cpf_cnpj_hmac": ErrCPFCNPJRepetido,
}

type Repositorio struct {
	pool  *pgxpool.Pool
	cifra *cifra.Cifra
}

func NovoRepositorio(pool *pgxpool.Pool, c *cifra.Cifra) *Repositorio {
	return &Repositorio{pool: pool, cifra: c}
}

type linha struct {
	Usuario
	CPFCNPJCifrado []byte `db:"cpf_cnpj_cifrado"`
}

func (l linha) usuario(c *cifra.Cifra) (Usuario, error) {
	doc, err := c.Descriptografar(l.CPFCNPJCifrado)
	if err != nil {
		return Usuario{}, fmt.Errorf("ler CPF/CNPJ do usuário %s: %w", l.ID, err)
	}

	u := l.Usuario
	u.CPFCNPJ = documento.Mascarar(doc)
	return u, nil
}

func (r *Repositorio) Criar(ctx context.Context, d Dados) (Usuario, error) {
	l, err := banco.UmaLinha[linha](ctx, r.pool, ErrNaoEncontrado, `
		INSERT INTO usuarios (
			id, papeis, nome, nome_social, apelido,
			cpf_cnpj_cifrado, cpf_cnpj_hmac,
			telefone, email, data_nascimento, genero, codigo_indicacao)
		VALUES (
			@id, @papeis, @nome, NULLIF(@nome_social, ''), NULLIF(@apelido, ''),
			@cpf_cnpj_cifrado, @cpf_cnpj_hmac,
			@telefone, @email, NULLIF(@data_nascimento, '')::date, NULLIF(@genero, ''), NULLIF(@codigo_indicacao, ''))
		RETURNING`+colunas,
		pgx.NamedArgs{
			"id":               uuid.New().String(),
			"papeis":           d.Papeis,
			"nome":             d.Nome,
			"nome_social":      d.NomeSocial,
			"apelido":          d.Apelido,
			"cpf_cnpj_cifrado": r.cifra.Criptografar(d.CPFCNPJ),
			"cpf_cnpj_hmac":    r.cifra.HMAC(d.CPFCNPJ),
			"telefone":         d.Telefone,
			"email":            d.Email,
			"data_nascimento":  d.DataNascimento,
			"genero":           d.Genero,
			"codigo_indicacao": d.CodigoIndicacao,
		})
	if err != nil {
		return Usuario{}, fmt.Errorf("criar usuário: %w", banco.TraduzirErro(err, errosPorColuna))
	}
	return l.usuario(r.cifra)
}

func (r *Repositorio) BuscarPorID(ctx context.Context, id string) (Usuario, error) {
	l, err := banco.UmaLinha[linha](ctx, r.pool, ErrNaoEncontrado, `SELECT`+colunas+` FROM usuarios WHERE id = $1`, id)
	if err != nil {
		return Usuario{}, fmt.Errorf("buscar usuário %s: %w", id, err)
	}
	return l.usuario(r.cifra)
}

func (r *Repositorio) Listar(ctx context.Context, pagina, limite int) ([]Usuario, int, error) {
	lidas, total, err := banco.VariasLinhasPaginada[linha](ctx, r.pool, pagina, limite, `
		SELECT`+colunas+`
		FROM usuarios
		ORDER BY nome, id`)
	if err != nil {
		return nil, 0, fmt.Errorf("listar usuários: %w", err)
	}

	usuarios := make([]Usuario, 0, len(lidas))
	for _, l := range lidas {
		u, err := l.usuario(r.cifra)
		if err != nil {
			return nil, 0, err
		}
		usuarios = append(usuarios, u)
	}
	return usuarios, total, nil
}

func (r *Repositorio) Alterar(ctx context.Context, id string, a Alteracao) (Usuario, error) {
	l, err := banco.UmaLinha[linha](ctx, r.pool, ErrNaoEncontrado, `
		UPDATE usuarios SET
			papeis           = COALESCE(@papeis, papeis),
			nome             = COALESCE(@nome, nome),
			nome_social      = NULLIF(COALESCE(@nome_social, nome_social), ''),
			apelido          = NULLIF(COALESCE(@apelido, apelido), ''),
			telefone         = COALESCE(@telefone, telefone),
			email            = COALESCE(@email, email),
			email_verificado = COALESCE(@email_verificado, email_verificado),
			data_nascimento  = NULLIF(COALESCE(@data_nascimento, to_char(data_nascimento, 'YYYY-MM-DD')), '')::date,
			genero           = NULLIF(COALESCE(@genero, genero), ''),
			codigo_indicacao = NULLIF(COALESCE(@codigo_indicacao, codigo_indicacao), ''),
			banido           = COALESCE(@banido, banido),
			motivo_banimento = NULLIF(COALESCE(@motivo_banimento, motivo_banimento), ''),
			bloqueado        = COALESCE(@bloqueado, bloqueado),
			motivo_bloqueio  = NULLIF(COALESCE(@motivo_bloqueio, motivo_bloqueio), '')
		WHERE id = @id
		RETURNING`+colunas,
		pgx.NamedArgs{
			"id":               id,
			"papeis":           a.Papeis,
			"nome":             a.Nome,
			"nome_social":      a.NomeSocial,
			"apelido":          a.Apelido,
			"telefone":         a.Telefone,
			"email":            a.Email,
			"email_verificado": a.EmailVerificado,
			"data_nascimento":  a.DataNascimento,
			"genero":           a.Genero,
			"codigo_indicacao": a.CodigoIndicacao,
			"banido":           a.Banido,
			"motivo_banimento": a.MotivoBanimento,
			"bloqueado":        a.Bloqueado,
			"motivo_bloqueio":  a.MotivoBloqueio,
		})
	if err != nil {
		return Usuario{}, fmt.Errorf("alterar usuário %s: %w", id, banco.TraduzirErro(err, errosPorColuna))
	}
	return l.usuario(r.cifra)
}

func (r *Repositorio) Remover(ctx context.Context, id string) error {
	resultado, err := r.pool.Exec(ctx, `DELETE FROM usuarios WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("remover usuário %s: %w", id, err)
	}
	if resultado.RowsAffected() == 0 {
		return ErrNaoEncontrado
	}
	return nil
}
