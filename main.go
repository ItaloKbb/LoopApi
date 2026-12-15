// LoopApi é uma API HTTP que guarda seus dados no PostgreSQL.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

const endereco = ":8080"

func main() {
	if err := executar(context.Background()); err != nil {
		slog.Error("encerrar", "erro", err)
		os.Exit(1)
	}
}

// executar fica fora do main porque os.Exit não roda os defer.
func executar(ctx context.Context) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("variável DATABASE_URL não definida")
	}

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return fmt.Errorf("configurar banco: %w", err)
	}
	defer pool.Close()

	// New não espera a conexão; o Ping revela o problema já na partida.
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("conectar ao banco: %w", err)
	}

	// As rotas de cada assunto serão registradas aqui.
	mux := http.NewServeMux()

	slog.Info("iniciar servidor", "endereco", endereco)
	return http.ListenAndServe(endereco, mux)
}
