package repository

import (
	"context"
	"habits/models"

	"github.com/jackc/pgx/v5"
)

func GetHabits(ctx context.Context, conn *pgx.Conn) ([]models.Habit, error) {
	sqlQuery := `
	SELECT id, title, is_done
	FROM habits
	ORDER BY id ASC
	`

	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	habits := make([]models.Habit, 0)

	for rows.Next() {
		var habit models.Habit

		err := rows.Scan(
			&habit.ID,
			&habit.Title,
			&habit.IsDone,
		)

		if err != nil {
			return nil, err
		}
		habits = append(habits, habit)

	}

	return habits, nil
}
