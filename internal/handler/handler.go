package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"pill-scheduler/internal/schedule"
	"pill-scheduler/internal/storage"

	"github.com/jackc/pgx/v5"
)

type Handler struct {
	store *storage.Storage
}

func New(store *storage.Storage) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ListSchedules(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id обязателен", http.StatusBadRequest)
		return
	}

	ids, err := h.store.ListScheduleIDs(r.Context(), userID)
	if err != nil {
		log.Println("Ошибка получения расписаний: ", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(ids); err != nil {
		log.Println("Ошибка записи ответа: ", err)
	}
}

func (h *Handler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id обязателен", http.StatusBadRequest)
		return
	}

	scheduleID, err := strconv.ParseInt(
		r.URL.Query().Get("schedule_id"), 10, 64,
	)
	if err != nil || scheduleID <= 0 {
		http.Error(w, "Некорректный schedule_id", http.StatusBadRequest)
		return
	}

	s, err := h.store.GetSchedule(r.Context(), userID, scheduleID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Расписание не найдено", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println("Ошибка получения расписания: ", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	response := struct {
		ID            int64       `json:"id"`
		UserID        string      `json:"user_id"`
		DrugName      string      `json:"drug_name"`
		PeriodMinutes int         `json:"period_minutes"`
		PeriodDays    *int        `json:"period_days"`
		StartDate     string      `json:"start_date"`
		Takings       []time.Time `json:"takings"`
	}{
		ID:            s.ID,
		UserID:        s.UserID,
		DrugName:      s.DrugName,
		PeriodMinutes: s.PeriodMinutes,
		PeriodDays:    s.PeriodDays,
		StartDate:     s.StartDate.Format("2006-01-02"),
		Takings:       schedule.DailyTakings(s, time.Now()),
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Ошибка записи ответа: ", err)
	}
}
