package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func CreateTable(ctx context.Context, conn *pgx.Conn) error {
	sqlQuery := `
	CREATE TABLE IF NOT EXISTS habits (
	id SERIAL PRIMARY KEY,
	title VARCHAR(100) NOT NULL,
	is_done BOOLEAN NOT NULL,
	created_at TIMESTAMP DEFAULT NOW()
	);
	`

	_, err := conn.Exec(ctx, sqlQuery)
	return err
}
