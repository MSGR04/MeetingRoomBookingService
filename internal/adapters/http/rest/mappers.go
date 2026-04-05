package rest

import (
	"fmt"
	"time"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/shared"
	"test-backend-msgr04/internal/core/slot"
)

func toRoomDTO(entity room.Room) roomDTO {
	dto := roomDTO{
		ID:          entity.ID,
		Name:        entity.Name,
		Description: entity.Description,
		Capacity:    entity.Capacity,
	}

	if !entity.CreatedAt.IsZero() {
		dto.CreatedAt = entity.CreatedAt.UTC().Format(time.RFC3339)
	}

	return dto
}

func toUserDTO(entity auth.User) userDTO {
	dto := userDTO{
		ID:    entity.ID,
		Email: entity.Email,
		Role:  string(entity.Role),
	}

	if !entity.CreatedAt.IsZero() {
		dto.CreatedAt = entity.CreatedAt.UTC().Format(time.RFC3339)
	}

	return dto
}

func toScheduleDTO(entity schedule.Schedule) scheduleDTO {
	days := make([]int, 0, len(entity.DaysOfWeek))
	for _, day := range entity.DaysOfWeek {
		days = append(days, int(day))
	}

	return scheduleDTO{
		ID:         entity.ID,
		RoomID:     entity.RoomID,
		DaysOfWeek: days,
		StartTime:  fmt.Sprintf("%02d:%02d", entity.StartTime.Hour, entity.StartTime.Minute),
		EndTime:    fmt.Sprintf("%02d:%02d", entity.EndTime.Hour, entity.EndTime.Minute),
	}
}

func toSlotDTO(entity slot.Slot) slotDTO {
	return slotDTO{
		ID:     entity.ID,
		RoomID: entity.RoomID,
		Start:  entity.Start.UTC().Format(time.RFC3339),
		End:    entity.End.UTC().Format(time.RFC3339),
	}
}

func toBookingDTO(entity booking.Booking) bookingDTO {
	dto := bookingDTO{
		ID:             entity.ID,
		SlotID:         entity.SlotID,
		UserID:         entity.UserID,
		Status:         string(entity.Status),
		ConferenceLink: entity.ConferenceLink,
	}

	if !entity.CreatedAt.IsZero() {
		dto.CreatedAt = entity.CreatedAt.UTC().Format(time.RFC3339)
	}

	return dto
}

func toPaginationDTO(entity shared.Pagination) paginationDTO {
	return paginationDTO{
		Page:     entity.Page,
		PageSize: entity.PageSize,
		Total:    entity.Total,
	}
}
