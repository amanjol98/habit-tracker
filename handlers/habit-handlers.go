package handlers

import (
	"encoding/json"
	"fmt"
	"habits/service"
	"habits/storage"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type HabitHandler struct {
	svc *service.HabitService
	mtx sync.Mutex
}

func NewHabitHandler(svc *service.HabitService) *HabitHandler {
	return &HabitHandler{
		svc: svc,
	}
}

type createHabitRequest struct {
	Title string `json:"title"`
}

type updateHabitRequest struct {
	Title string `json:"title"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *HabitHandler) HabitsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetHabits(w, r)
	case http.MethodPost:
		h.CreateHabit(w, r)

	default:
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{
			Error: "метод не разрешен",
		})
	}
}

func (h *HabitHandler) HabitByIDHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/habits/")
	parts := strings.Split(path, "/")

	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "не указан ID привычки",
		})
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "ID должно быть числом",
		})
		return
	}

	if r.Method == http.MethodGet && len(parts) == 1 {
		h.GetHabitByID(w, r, id)
		return
	}

	if r.Method == http.MethodPatch && len(parts) == 1 {
		h.UpDateHabit(w, r, id)
		return
	}

	if r.Method == http.MethodPatch && len(parts) == 2 && parts[1] == "done" {
		h.CompleteHabit(w, r, id)
		return
	}

	if r.Method == http.MethodDelete && len(parts) == 1 {
		h.DeleteHabit(w, r, id)
		return
	}

	writeJSON(w, http.StatusNotFound, errorResponse{
		Error: "маршрут не найден",
	})
}

func (h *HabitHandler) GetHabits(w http.ResponseWriter, r *http.Request) {
	h.mtx.Lock()
	defer h.mtx.Unlock()

	writeJSON(w, http.StatusOK, h.svc.ListHabits())
}

func (h *HabitHandler) CreateHabit(w http.ResponseWriter, r *http.Request) {
	var req createHabitRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "неправильный JSON",
		})
		return
	}

	h.mtx.Lock()
	defer h.mtx.Unlock()

	habit, err := h.svc.AddHabit(req.Title)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: err.Error(),
		})
		return
	}

	if err := save(h.svc); err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "ошибка сохранения",
		})
	}

	writeJSON(w, http.StatusCreated, habit)
}

func (h *HabitHandler) CompleteHabit(w http.ResponseWriter, r *http.Request, id int) {
	h.mtx.Lock()
	defer h.mtx.Unlock()

	err := h.svc.CompleteHabit(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: err.Error(),
		})
		return
	}

	if err := save(h.svc); err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "ошибка сохранения",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "привычка выполнена",
	})
}

func (h *HabitHandler) GetHabitByID(w http.ResponseWriter, r *http.Request, id int) {
	h.mtx.Lock()
	defer h.mtx.Unlock()

	habit, err := h.svc.GetHabitByID(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: err.Error(),
		})

		return
	}

	writeJSON(w, http.StatusOK, habit)
}

func (h *HabitHandler) UpDateHabit(w http.ResponseWriter, r *http.Request, id int) {
	var req updateHabitRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "неправильный JSON",
		})
		return
	}

	h.mtx.Lock()
	defer h.mtx.Unlock()

	habit, err := h.svc.UpDateHabit(id, req.Title)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: err.Error(),
		})
		return
	}

	if err := save(h.svc); err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "ошибка сохранения",
		})
		return
	}

	writeJSON(w, http.StatusOK, habit)
}

func (h *HabitHandler) DeleteHabit(w http.ResponseWriter, r *http.Request, id int) {
	h.mtx.Lock()
	defer h.mtx.Unlock()

	err := h.svc.DeleteHabit(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: err.Error(),
		})
		return
	}

	if err := save(h.svc); err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "ошибка сохранения",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "привычка удалена",
	})
}

func (h *HabitHandler) StatsHabit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{
			Error: "метод не разрешен",
		})
		return
	}

	h.mtx.Lock()
	defer h.mtx.Unlock()

	total, completed := h.svc.StatsHabits()

	writeJSON(w, http.StatusOK, map[string]int{
		"total":     total,
		"completed": completed,
	})

}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Println("Ошибка записи ответа", err)
	}
}

func save(svc *service.HabitService) error {
	habits, nextID := svc.Data()
	return storage.SaveToFile(habits, nextID)
}
