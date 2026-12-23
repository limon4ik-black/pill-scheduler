package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"pill-scheduler/internal/model"
	"pill-scheduler/internal/schedule"
	"pill-scheduler/internal/storage"

	"github.com/jackc/pgx/v5"
)

type Handler struct {
	store      *storage.Storage
	nextPeriod time.Duration
}

func New(store *storage.Storage, nextPeriod time.Duration) *Handler {
	return &Handler{
		store:      store,
		nextPeriod: nextPeriod,
	}
}

func (h *Handler) ListSchedules(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id requaired", http.StatusBadRequest)
		return
	}

	ids, err := h.store.ListScheduleIDs(r.Context(), userID)
	if err != nil {
		log.Println("Error retrieving schedules: ", err)
		http.Error(w, "Ibternal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(ids); err != nil {
		log.Println("Error writing response: ", err)
	}
}

func (h *Handler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id requeired", http.StatusBadRequest)
		return
	}

	scheduleID, err := strconv.ParseInt(
		r.URL.Query().Get("schedule_id"), 10, 64,
	)
	if err != nil || scheduleID <= 0 {
		http.Error(w, "Incorrect schedule_id", http.StatusBadRequest)
		return
	}

	s, err := h.store.GetSchedule(r.Context(), userID, scheduleID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Schedule not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println("Error retrieving schedules: ", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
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
		Takings:       schedule.DailyTakings(s, time.Now().UTC()),
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Error writing response: ", err)
	}
}

func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	var request struct {
		UserID        string `json:"user_id"`
		DrugName      string `json:"drug_name"`
		PeriodMinutes int    `json:"period_minutes"`
		PeriodDays    *int   `json:"period_days"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "Expected a single JSON object", http.StatusBadRequest)
		return
	}

	request.UserID = strings.TrimSpace(request.UserID)
	request.DrugName = strings.TrimSpace(request.DrugName)

	if request.UserID == "" || request.DrugName == "" {
		http.Error(
			w,
			"user_id and drug_name are required",
			http.StatusBadRequest,
		)
		return
	}

	if request.PeriodMinutes < 60 || request.PeriodMinutes > 1440 {
		http.Error(
			w,
			"period_minutes must be between 60 and 1440",
			http.StatusBadRequest,
		)
		return
	}

	if request.PeriodDays != nil && *request.PeriodDays <= 0 {
		http.Error(w, "period_days must be positive", http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	startDate := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, time.UTC,
	)

	item := model.Schedule{
		UserID:        request.UserID,
		DrugName:      request.DrugName,
		PeriodMinutes: request.PeriodMinutes,
		PeriodDays:    request.PeriodDays,
		StartDate:     startDate,
	}

	id, err := h.store.CreateSchedule(r.Context(), item)
	if err != nil {
		log.Println("Error creating schedule: ", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(struct {
		ID int64 `json:"id"`
	}{ID: id}); err != nil {
		log.Println("Error writing response: ", err)
	}
}

func (h *Handler) NextTakings(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	items, err := h.store.ListSchedules(r.Context(), userID)
	if err != nil {
		log.Println("Error retrieving schedules: ", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	type taking struct {
		ScheduleID int64     `json:"schedule_id"`
		DrugName   string    `json:"drug_name"`
		Time       time.Time `json:"time"`
	}

	result := make([]taking, 0)

	now := time.Now().UTC()
	end := now.Add(h.nextPeriod)

	firstDay := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, time.UTC,
	)

	for _, item := range items {
		for day := firstDay; !day.After(end); day = day.AddDate(0, 0, 1) {
			for _, at := range schedule.DailyTakings(item, day) {
				if at.Before(now) || !at.Before(end) {
					continue
				}

				result = append(result, taking{
					ScheduleID: item.ID,
					DrugName:   item.DrugName,
					Time:       at,
				})
			}
		}
	}

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Time.Before(result[j].Time)
	})

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Println("Error writing response: ", err)
	}
}
