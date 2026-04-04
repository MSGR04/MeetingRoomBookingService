package booking

import (
	"context"

	"test-backend-msgr04/internal/core/shared"
)

type Service struct {
	repository             Repository
	slotReader             SlotReader
	conferenceLinkProvider ConferenceLinkProvider
	clock                  shared.Clock
}

func NewService(repository Repository, slotReader SlotReader, conferenceLinkProvider ConferenceLinkProvider, clock shared.Clock) *Service {
	return &Service{
		repository:             repository,
		slotReader:             slotReader,
		conferenceLinkProvider: conferenceLinkProvider,
		clock:                  clock,
	}
}

func (s *Service) CreateBooking(ctx context.Context, actor shared.Actor, input CreateInput) (Booking, error) {
	if actor.Role != shared.RoleUser {
		return Booking{}, shared.ErrForbidden
	}

	if input.SlotID == "" {
		return Booking{}, shared.ErrInvalidInput
	}

	reservedSlot, err := s.slotReader.GetByID(ctx, input.SlotID)
	if err != nil {
		return Booking{}, err
	}
	if reservedSlot.Start.Before(s.clock.Now()) {
		return Booking{}, shared.ErrInvalidInput
	}

	conferenceLink := ""
	if input.CreateConferenceLink {
		if s.conferenceLinkProvider == nil {
			return Booking{}, shared.ErrConferenceProvider
		}

		conferenceLink, err = s.conferenceLinkProvider.CreateLink(ctx, reservedSlot)
		if err != nil {
			return Booking{}, shared.ErrConferenceProvider
		}
	}

	return s.repository.Create(ctx, Booking{
		SlotID:         input.SlotID,
		UserID:         actor.UserID,
		Status:         StatusActive,
		ConferenceLink: conferenceLink,
	})
}

func (s *Service) CancelBooking(ctx context.Context, actor shared.Actor, bookingID string) (Booking, error) {
	if actor.Role != shared.RoleUser {
		return Booking{}, shared.ErrForbidden
	}

	if bookingID == "" {
		return Booking{}, shared.ErrInvalidInput
	}

	existing, err := s.repository.GetByID(ctx, bookingID)
	if err != nil {
		return Booking{}, err
	}
	if existing.UserID != actor.UserID {
		return Booking{}, shared.ErrForbidden
	}
	if existing.Status == StatusCancelled {
		return existing, nil
	}

	return s.repository.Cancel(ctx, bookingID)
}

func (s *Service) ListMyBookings(ctx context.Context, actor shared.Actor) ([]Booking, error) {
	if actor.Role != shared.RoleUser {
		return nil, shared.ErrForbidden
	}

	return s.repository.ListByUserFuture(ctx, actor.UserID)
}

func (s *Service) ListAllBookings(ctx context.Context, actor shared.Actor, page int, pageSize int) ([]Booking, shared.Pagination, error) {
	if actor.Role != shared.RoleAdmin {
		return nil, shared.Pagination{}, shared.ErrForbidden
	}

	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return nil, shared.Pagination{}, shared.ErrInvalidInput
	}

	return s.repository.ListAll(ctx, page, pageSize)
}
