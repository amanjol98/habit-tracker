package repository

import (
	"context"
	"habits/models"

	"github.com/jackc/pgx/v5"
)

func UpdateRow(ctx context.Context, conn *pgx.Conn, habit models.Habit) error {
	sqlQuery := `
	UPDATE habits
	SET title=$1,is_done=$2
	WHERE id=$3;
	`

	_, err := conn.Exec(ctx, sqlQuery, habit.Title, habit.IsDone, habit.ID)
	return err
}
