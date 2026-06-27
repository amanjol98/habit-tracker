package storage

import (
	"encoding/json"
	"fmt"
	"habits/models"
	"io"
	"os"
)

type StorageHabit struct {
	Habits []models.Habit
	NextID int
}

const filePath = "data/habits.json"

func SaveToFile(habits []models.Habit, nextID int) error {
	data := StorageHabit{
		Habits: habits,
		NextID: nextID,
	}

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("ошибка при создании JSON")
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "    ")

	err = encoder.Encode(data)

	return err
}

func LoadFromFile() ([]models.Habit, int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return []models.Habit{}, 0, err
	}

	defer file.Close()

	var data StorageHabit

	err = json.NewDecoder(file).Decode(&data)

	if err == io.EOF {
		return []models.Habit{}, 0, nil
	}

	if err != nil {
		return []models.Habit{}, 0, err
	}

	return data.Habits, data.NextID, nil
}
