package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"loopapi/internal/cifra"
	"loopapi/internal/usuario"
)

const endereco = ":8080"

func main() {
	if err := executar(context.Background()); err != nil {
		slog.Error("encerrar", "erro", err)
		os.Exit(1)
	}
}

func executar(ctx context.Context) error {
	pool, err := conectarBanco(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	c, err := cifra.Nova()
	if err != nil {
		return fmt.Errorf("preparar cifra: %w", err)
	}

	mux := http.NewServeMux()
	usuario.Registrar(mux, usuario.NovoRepositorio(pool, c))

	slog.Info("iniciar servidor", "endereco", endereco)
	return http.ListenAndServe(endereco, mux)
}

func conectarBanco(ctx context.Context) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("variável DATABASE_URL não definida")
	}

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("configurar banco: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar ao banco: %w", err)
	}
	return pool, nil
}
