package banco

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const codigoRepetido = "23505"

func UmaLinha[T any](ctx context.Context, pool *pgxpool.Pool, naoEncontrado error, sql string, args ...any) (T, error) {
	linhas, err := pool.Query(ctx, sql, args...)
	if err != nil {
		var vazio T
		return vazio, err
	}

	valor, err := pgx.CollectExactlyOneRow(linhas, pgx.RowToStructByName[T])
	if errors.Is(err, pgx.ErrNoRows) {
		return valor, naoEncontrado
	}
	return valor, err
}

func VariasLinhas[T any](ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) ([]T, error) {
	linhas, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByName[T])
}

func Contar(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) (int, error) {
	var total int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM (`+sql+`) AS consulta`, args...).Scan(&total)
	return total, err
}

func VariasLinhasPaginada[T any](ctx context.Context, pool *pgxpool.Pool, pagina, limite int, sql string, args ...any) ([]T, int, error) {
	total, err := Contar(ctx, pool, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("contar linhas: %w", err)
	}

	paginado := fmt.Sprintf("%s LIMIT %d OFFSET %d", sql, limite, (pagina-1)*limite)
	itens, err := VariasLinhas[T](ctx, pool, paginado, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("ler página: %w", err)
	}
	return itens, total, nil
}

func TraduzirErro(err error, errosPorColuna map[string]error) error {
	erroDoAssunto, ok := errosPorColuna[colunaRepetida(err)]
	if !ok {
		return err
	}
	return erroDoAssunto
}

func colunaRepetida(err error) string {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != codigoRepetido {
		return ""
	}

	coluna := strings.TrimPrefix(pgErr.ConstraintName, pgErr.TableName+"_")
	return strings.TrimSuffix(coluna, "_key")
}
