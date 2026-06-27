package main

import (
	"context"
	"fmt"
	"habits/database"
	"habits/repository"
)

func main() {

	ctx := context.Background()

	conn, err := database.Connect(ctx)

	if err != nil {
		panic(err)
	}

	if err := repository.CreateTable(ctx, conn); err != nil {
		panic(err)
	}

	// habit := models.Habit{
	// 	Title:  "Сделать домашку по sql",
	// 	IsDone: false,
	// 	ID:     6,
	// }

	// err = repository.InsertRow(ctx, conn, habit)
	// if err != nil {
	// 	panic(err)
	// }

	// err = repository.UpdateRow(ctx, conn, habit)
	// if err != nil {
	// 	panic(err)
	// }

	rows, err := repository.GetHabits(ctx, conn)

	if err != nil {
		panic(err)
	}

	for _, row := range rows {
		fmt.Println("--------")
		fmt.Println("ID:", row.ID)
		fmt.Println("Title:", row.Title)
		fmt.Println("Is_done:", row.IsDone)
		fmt.Println("")
	}

	// err = repository.DeleteRow(ctx, conn, 1)
	// if err != nil {
	// 	panic(err)

	// }

	fmt.Println("Успешно!")

	// svc := service.HabitService{}

	// habit, nextID, err := storage.LoadFromFile()
	// if err != nil {
	// 	fmt.Println("ошибка загрузки:", err)
	// 	return
	// }

	// svc.Load(habit, nextID)
	// svc.ResetDoneToday()
	// habits, nextID := svc.Data()
	// storage.SaveToFile(habits, nextID)

	// habitHandler := handlers.NewHabitHandler(&svc)

	// http.HandleFunc("/habits", habitHandler.HabitsHandler)
	// http.HandleFunc("/habits/", habitHandler.HabitByIDHandler)
	// http.HandleFunc("/stats", habitHandler.StatsHabit)

	// fmt.Println("Ожидаем ответа на сервера 8080...")

	// if err := http.ListenAndServe(":8080", nil); err != nil {
	// 	fmt.Println("Ошибка при запуске сервера:", err)
	// }
}
