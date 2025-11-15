package postgresql

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq" //nolint
)

type PostgresDB struct {
	db *sql.DB
}

type DBOperation interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func ProvidePostgresDB() (*PostgresDB, error) {
	sqlClient, err := sql.Open("postgres", "host=localhost port=5432 user=user password=password dbname=internal_transfer_system sslmode=disable")
	if err != nil {
		return nil, err
	}
	return &PostgresDB{
		db: sqlClient,
	}, nil
}

func (p *PostgresDB) Close() error {
	return p.db.Close()
}

func (p *PostgresDB) GetDBClient() *sql.DB {
	return p.db
}
