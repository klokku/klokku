package current_event

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/klokku/klokku/internal/rest"
	"github.com/klokku/klokku/pkg/calendar"
	log "github.com/sirupsen/logrus"
)

type CurrentEventDTO struct {
	PlanItem  PlanItemDTO `json:"planItem"`
	StartTime string      `json:"startTime"`
	Notes     string      `json:"notes"`
}

type CurrentEventNotesPatchDTO struct {
	Notes *string `json:"notes"`
}

type PlanItemDTO struct {
	BudgetItemId   int    `json:"budgetItemId"`
	Name           string `json:"name"`
	WeeklyDuration int    `json:"weeklyDuration"`
}

type EventUpdateRequest struct {
	Status *string `json:"status"`
}

type EventHandler struct {
	eventService Service
}

func NewEventHandler(eventService Service) *EventHandler {
	return &EventHandler{eventService}
}

// StartEvent godoc
// @Summary Start a new event
// @Description Start a new event with the given budget item id
// @Tags CurrentEvent
// @Accept json
// @Produce json
// @Param event body object{budgetItemId=int,name=string,weeklyDuration=int,notes=string} true "Event start details"
// @Success 201 {object} CurrentEventDTO
// @Failure 403 {string} string "User not found"
// @Router /api/event [post]
// @Security XUserId
func (e *EventHandler) StartEvent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Trace("Starting new current event")

	var startEventRequest struct {
		BudgetItemId   int    `json:"budgetItemId"`
		Name           string `json:"name"`
		WeeklyDuration int    `json:"weeklyDuration"`
		Notes          string `json:"notes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&startEventRequest); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encodeErr := json.NewEncoder(w).Encode(rest.ErrorResponse{
			Error: "Invalid request body format",
		})
		if encodeErr != nil {
			http.Error(w, encodeErr.Error(), http.StatusInternalServerError)
			return
		}
		return
	}

	log.Debug("New current event request: ", startEventRequest)

	startTime := time.Now()

	event := &CurrentEvent{
		StartTime: startTime,
		Notes:     startEventRequest.Notes,
		PlanItem: PlanItem{
			BudgetItemId:   startEventRequest.BudgetItemId,
			Name:           startEventRequest.Name,
			WeeklyDuration: time.Duration(startEventRequest.WeeklyDuration) * time.Second,
		},
	}

	storedEvent, err := e.eventService.StartNewEvent(r.Context(), *event)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, calendar.ErrNotesTooLong) {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}

	eventResponse := eventToDTO(storedEvent)

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(eventResponse); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetCurrentEvent godoc
// @Summary Get the current running event
// @Description Retrieve the currently active event
// @Tags CurrentEvent
// @Produce json
// @Success 200 {object} CurrentEventDTO
// @Failure 403 {string} string "User not found"
// @Failure 404 {string} string "No current event"
// @Router /api/event/current [get]
// @Security XUserId
func (e *EventHandler) GetCurrentEvent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	event, err := e.eventService.FindCurrentEvent(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if event.Id == 0 {
		http.Error(w, "No current event", http.StatusNotFound)
		return
	}
	eventResponse := eventToDTO(event)
	if err := json.NewEncoder(w).Encode(eventResponse); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// ModifyCurrentEventStartTime godoc
// @Summary Modify current event start time
// @Description Update the start time of the currently running event
// @Tags CurrentEvent
// @Accept json
// @Produce json
// @Param startTime body object{startTime=string} true "Start time in RFC3339 format"
// @Success 200 {object} CurrentEventDTO
// @Failure 400 {object} rest.ErrorResponse "Invalid request"
// @Failure 403 {string} string "User not found"
// @Failure 404 {string} string "No current event"
// @Router /api/event/current/start [patch]
// @Router /api/event/current/start [put]
// @Security XUserId
func (e *EventHandler) ModifyCurrentEventStartTime(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Trace("Modifying current event start time")
	var modifyEventStartTimeRequest struct {
		StartTime string `json:"startTime"`
	}
	if err := json.NewDecoder(r.Body).Decode(&modifyEventStartTimeRequest); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encodeErr := json.NewEncoder(w).Encode(rest.ErrorResponse{
			Error: "Invalid request body format",
		})
		if encodeErr != nil {
			http.Error(w, encodeErr.Error(), http.StatusInternalServerError)
			return
		}
		return
	}
	startTime, err := time.Parse(time.RFC3339, modifyEventStartTimeRequest.StartTime)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encodeErr := json.NewEncoder(w).Encode(rest.ErrorResponse{
			Error:   "Invalid startTime format",
			Details: "Start time must be in RFC3339 format",
		})
		if encodeErr != nil {
			http.Error(w, encodeErr.Error(), http.StatusInternalServerError)
			return
		}
		return
	}
	modifiedEvent, err := e.eventService.ModifyCurrentEventStartTime(r.Context(), startTime)
	if err != nil {
		if errors.Is(err, ErrNoCurrentEvent) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(eventToDTO(modifiedEvent)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// ModifyCurrentEventNotes godoc
// @Summary Modify current event notes
// @Description Set or clear notes on the currently running event. Notes are optional and do not affect time tracking.
// @Tags CurrentEvent
// @Accept json
// @Produce json
// @Param notes body CurrentEventNotesPatchDTO true "Notes text (empty string clears the note)"
// @Success 200 {object} CurrentEventDTO
// @Failure 400 {object} rest.ErrorResponse "Invalid request"
// @Failure 403 {string} string "User not found"
// @Failure 404 {string} string "No current event"
// @Router /api/event/current/notes [patch]
// @Security XUserId
func (e *EventHandler) ModifyCurrentEventNotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	log.Trace("Modifying current event notes")
	var modifyNotesRequest CurrentEventNotesPatchDTO
	if err := json.NewDecoder(r.Body).Decode(&modifyNotesRequest); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encodeErr := json.NewEncoder(w).Encode(rest.ErrorResponse{
			Error: "Invalid request body format",
		})
		if encodeErr != nil {
			http.Error(w, encodeErr.Error(), http.StatusInternalServerError)
			return
		}
		return
	}
	if modifyNotesRequest.Notes == nil {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(rest.ErrorResponse{Error: "notes field is required"}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	modifiedEvent, err := e.eventService.ModifyCurrentEventNotes(r.Context(), *modifyNotesRequest.Notes)
	if err != nil {
		if errors.Is(err, ErrNoCurrentEvent) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if errors.Is(err, calendar.ErrNotesTooLong) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(eventToDTO(modifiedEvent)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func eventToDTO(event CurrentEvent) CurrentEventDTO {
	return CurrentEventDTO{
		PlanItem:  planItemToDTO(event.PlanItem),
		StartTime: event.StartTime.Format(time.RFC3339),
		Notes:     event.Notes,
	}
}

func planItemToDTO(planItem PlanItem) PlanItemDTO {
	return PlanItemDTO{
		BudgetItemId:   planItem.BudgetItemId,
		Name:           planItem.Name,
		WeeklyDuration: int(planItem.WeeklyDuration.Seconds()),
	}
}
