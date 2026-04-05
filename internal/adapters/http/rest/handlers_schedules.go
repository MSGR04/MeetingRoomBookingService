package rest

import (
	"net/http"
	"strconv"
	"strings"

	"test-backend-msgr04/internal/adapters/http/middleware"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
)

// CreateSchedule godoc
// @Summary Create room schedule
// @Description Creates a weekly room schedule and pre-generates slots.
// @Tags schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID"
// @Param request body createScheduleRequest true "Schedule payload"
// @Success 201 {object} scheduleResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 409 {object} errorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (s *Server) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.ActorFromContext(r.Context())
	if !ok {
		writeDomainError(w, shared.ErrUnauthorized)
		return
	}

	var request createScheduleRequest
	if err := decodeJSON(r, &request); err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	startTime, err := parseTimeOfDay(request.StartTime)
	if err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}
	endTime, err := parseTimeOfDay(request.EndTime)
	if err != nil {
		writeDomainError(w, shared.ErrInvalidInput)
		return
	}

	days := make([]schedule.DayOfWeek, 0, len(request.DaysOfWeek))
	for _, day := range request.DaysOfWeek {
		days = append(days, schedule.DayOfWeek(day))
	}

	createdSchedule, err := s.scheduleService.CreateSchedule(r.Context(), actor, schedule.CreateInput{
		RoomID:     r.PathValue("roomId"),
		DaysOfWeek: days,
		StartTime:  startTime,
		EndTime:    endTime,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, scheduleResponse{Schedule: toScheduleDTO(createdSchedule)})
}

func parseTimeOfDay(value string) (schedule.TimeOfDay, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return schedule.TimeOfDay{}, shared.ErrInvalidInput
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return schedule.TimeOfDay{}, err
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return schedule.TimeOfDay{}, err
	}

	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return schedule.TimeOfDay{}, shared.ErrInvalidInput
	}

	return schedule.TimeOfDay{
		Hour:   hour,
		Minute: minute,
	}, nil
}
