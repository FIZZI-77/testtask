package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	scheduleuc "example.com/taskservice/internal/usecase/schedule"
)

type ScheduleHandler struct {
	uc scheduleuc.Usecase
}

func NewScheduleHandler(uc scheduleuc.Usecase) *ScheduleHandler {
	return &ScheduleHandler{uc: uc}
}

type scheduleRequest struct {
	Type          string      `json:"type"`
	StartDate     *time.Time  `json:"start_date"`
	EndDate       *time.Time  `json:"end_date"`
	IntervalDays  int         `json:"interval_days"`
	DayOfMonth    int         `json:"day_of_month"`
	Parity        string      `json:"parity"`
	SpecificDates []time.Time `json:"specific_dates"`
}

func (h *ScheduleHandler) Set(w http.ResponseWriter, r *http.Request) {
	taskID, err := parseTaskID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req scheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s := &scheduledomain.Schedule{
		ParentTaskID:  taskID,
		Type:          scheduledomain.Type(req.Type),
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		IntervalDays:  req.IntervalDays,
		DayOfMonth:    req.DayOfMonth,
		Parity:        scheduledomain.ParityType(req.Parity),
		SpecificDates: req.SpecificDates,
	}

	res, err := h.uc.Set(r.Context(), s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *ScheduleHandler) GetByParentTaskID(w http.ResponseWriter, r *http.Request) {
	taskID, err := parseTaskID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := h.uc.GetByParentTaskID(r.Context(), taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *ScheduleHandler) DeleteByParentTaskID(w http.ResponseWriter, r *http.Request) {
	taskID, err := parseTaskID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.uc.DeleteByParentTaskID(r.Context(), taskID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseTaskID(r *http.Request) (int64, error) {
	vars := mux.Vars(r)

	rawID, ok := vars["id"]
	if !ok {
		return 0, scheduleuc.ErrParentTaskIDRequired
	}

	taskID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		return 0, err
	}

	if taskID <= 0 {
		return 0, scheduleuc.ErrParentTaskIDRequired
	}

	return taskID, nil
}
