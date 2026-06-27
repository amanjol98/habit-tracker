package repository

import (
	"context"
	"habits/models"

	"github.com/jackc/pgx/v5"
)

func InsertRow(ctx context.Context, conn *pgx.Conn, habit models.Habit) error {
	sqlQuery := `
	INSERT INTO habits(title, is_done)
	VALUES($1, $2);
	`

	_, err := conn.Exec(
		ctx,
		sqlQuery,
		habit.Title,
		habit.IsDone,
	)

	return err
}
