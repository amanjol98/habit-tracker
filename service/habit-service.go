package service

import (
	"fmt"
	"habits/models"
	"strings"
	"time"
)

type HabitService struct {
	habits []models.Habit
	nextID int
}

func (h *HabitService) Load(habit []models.Habit, nextID int) {
	h.habits = habit
	h.nextID = nextID
}

func (h *HabitService) AddHabit(title string) (models.Habit, error) {
	trimmedTitle := strings.TrimSpace(title)

	if trimmedTitle == "" {
		return models.Habit{}, fmt.Errorf("вы ввели пустое значение!")
	}

	h.nextID++

	habit := models.Habit{
		Title: trimmedTitle,
		ID:    h.nextID,
	}

	h.habits = append(h.habits, habit)

	return habit, nil
}

func (h *HabitService) GetHabitByID(id int) (models.Habit, error) {
	if id <= 0 {
		return models.Habit{}, fmt.Errorf("введите число выше 0")
	}

	for _, habit := range h.habits {
		if habit.ID == id {
			return habit, nil
		}
	}

	return models.Habit{}, fmt.Errorf("нет привычки с таким ID")
}

func (h *HabitService) UpDateHabit(id int, title string) (models.Habit, error) {
	trimmedTitle := strings.TrimSpace(title)

	if trimmedTitle == "" {
		return models.Habit{}, fmt.Errorf("вы ввели пустое значение")
	}

	for i := range h.habits {
		if h.habits[i].ID == id {
			h.habits[i].Title = title
			return h.habits[i], nil
		}
	}

	return models.Habit{}, fmt.Errorf("нет привычки с таким ID")
}

func (h *HabitService) ListHabits() []models.Habit {
	return h.habits
}

func (h *HabitService) CompleteHabit(id int) error {
	if id <= 0 {
		return fmt.Errorf("введите число выше 0")
	}

	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	for i := range h.habits {
		if h.habits[i].ID == id {
			if h.habits[i].IsDone && h.habits[i].LastCompleteDate == today {
				return fmt.Errorf("привычка уже выполнена")
			}

			if h.habits[i].LastCompleteDate == yesterday {
				h.habits[i].Streak++
			} else {
				h.habits[i].Streak = 1
			}

			h.habits[i].IsDone = true
			h.habits[i].LastCompleteDate = today
			return nil
		}

	}

	return fmt.Errorf("нет привычки с таким ID")
}

func (h *HabitService) StatsHabits() (int, int) {
	total := len(h.habits)

	completed := 0

	for _, habit := range h.habits {
		if habit.IsDone == true {
			completed++
		}
	}

	return total, completed
}

func (h *HabitService) DeleteHabit(id int) error {
	if id <= 0 {
		return fmt.Errorf("введите число выше 0")
	}

	for i := range h.habits {
		if h.habits[i].ID == id {
			h.habits = append(h.habits[:i], h.habits[i+1:]...)
			return nil
		}

	}

	return fmt.Errorf("нет привычки с таким ID")
}

func (h *HabitService) Data() ([]models.Habit, int) {
	return h.habits, h.nextID
}

func (h *HabitService) ResetDoneToday() {
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	for i := range h.habits {
		if h.habits[i].LastCompleteDate == today {
			h.habits[i].IsDone = true
			continue
		}

		h.habits[i].IsDone = false

		if h.habits[i].LastCompleteDate != yesterday {
			h.habits[i].Streak = 0
		}
	}
}
