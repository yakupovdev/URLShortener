package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func NewConnection(ctx context.Context, connString string) (*pgx.Conn, error) {
	return pgx.Connect(ctx, connString)
}
