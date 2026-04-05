package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"test-backend-msgr04/internal/adapters/auth/jwt"
	"test-backend-msgr04/internal/adapters/auth/password"
	"test-backend-msgr04/internal/adapters/conference/mock"
	"test-backend-msgr04/internal/adapters/http/rest"
	"test-backend-msgr04/internal/adapters/storage/memory"
	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/slot"
	"test-backend-msgr04/internal/testutil"
)

// Проверка полного E2E-сценария создания брони:
// администратор создаёт переговорку и расписание, пользователь получает слот и создаёт бронь
func TestBookingCreationFlow(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	adminToken := loginByRole(t, server, "admin")
	userToken := loginByRole(t, server, "user")

	roomID := createRoom(t, server, adminToken)
	createSchedule(t, server, adminToken, roomID)
	slotID := firstSlotID(t, server, userToken, roomID)
	createBooking(t, server, userToken, slotID)
}

// Проверка сценария отмены брони:
// после создания переговорки, расписания, слота и брони пользователь отменяет бронь
func TestBookingCancelFlow(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	adminToken := loginByRole(t, server, "admin")
	userToken := loginByRole(t, server, "user")

	roomID := createRoom(t, server, adminToken)
	createSchedule(t, server, adminToken, roomID)
	slotID := firstSlotID(t, server, userToken, roomID)
	bookingID := createBooking(t, server, userToken, slotID)

	request, _ := http.NewRequest(http.MethodPost, server.URL+"/bookings/"+bookingID+"/cancel", nil)
	request.Header.Set("Authorization", "Bearer "+userToken)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("cancel booking request failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}
}

func newTestServer() *httptest.Server {
	clock := testutil.NewClock(time.Date(2026, time.April, 6, 8, 0, 0, 0, time.UTC))
	store := memory.NewStore(clock)
	roomRepository := memory.NewRoomRepository(store)
	scheduleRepository := memory.NewScheduleRepository(store)
	slotRepository := memory.NewSlotRepository(store)
	slotGenerator := memory.NewSlotGenerator(store)
	bookingRepository := memory.NewBookingRepository(store)
	userRepository := memory.NewUserRepository(store)
	tokenService := jwt.NewService("test-secret")
	passwordService := password.New()
	conferenceProvider := mock.New()

	handler := rest.NewRouter(rest.Dependencies{
		TokenParser:     tokenService,
		AuthService:     auth.NewService(tokenService, userRepository, passwordService),
		RoomService:     room.NewService(roomRepository),
		ScheduleService: schedule.NewService(scheduleRepository, roomRepository, slotGenerator, clock),
		SlotService:     slot.NewService(slotRepository, roomRepository, scheduleRepository, slotGenerator),
		BookingService:  booking.NewService(bookingRepository, slotRepository, conferenceProvider, clock),
	})

	return httptest.NewServer(handler)
}

func loginByRole(t *testing.T, server *httptest.Server, role string) string {
	t.Helper()

	body, _ := json.Marshal(map[string]string{"role": role})
	response, err := http.Post(server.URL+"/dummyLogin", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("dummy login failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var payload struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode token response: %v", err)
	}

	return payload.Token
}

func createRoom(t *testing.T, server *httptest.Server, token string) string {
	t.Helper()

	body, _ := json.Marshal(map[string]any{
		"name":        "Room A",
		"description": "Main room",
		"capacity":    4,
	})

	request, _ := http.NewRequest(http.MethodPost, server.URL+"/rooms/create", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", response.StatusCode)
	}

	var payload struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode room response: %v", err)
	}

	return payload.Room.ID
}

func createSchedule(t *testing.T, server *httptest.Server, token string, roomID string) {
	t.Helper()

	body, _ := json.Marshal(map[string]any{
		"roomId":     roomID,
		"daysOfWeek": []int{1},
		"startTime":  "09:00",
		"endTime":    "10:00",
	})

	request, _ := http.NewRequest(http.MethodPost, server.URL+"/rooms/"+roomID+"/schedule/create", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create schedule failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", response.StatusCode)
	}
}

func firstSlotID(t *testing.T, server *httptest.Server, token string, roomID string) string {
	t.Helper()

	request, _ := http.NewRequest(http.MethodGet, server.URL+"/rooms/"+roomID+"/slots/list?date=2026-04-06", nil)
	request.Header.Set("Authorization", "Bearer "+token)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("list slots failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	var payload struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode slots response: %v", err)
	}
	if len(payload.Slots) == 0 {
		t.Fatal("expected at least one slot")
	}

	return payload.Slots[0].ID
}

func createBooking(t *testing.T, server *httptest.Server, token string, slotID string) string {
	t.Helper()

	body, _ := json.Marshal(map[string]any{
		"slotId": slotID,
	})

	request, _ := http.NewRequest(http.MethodPost, server.URL+"/bookings/create", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create booking failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", response.StatusCode)
	}

	var payload struct {
		Booking struct {
			ID string `json:"id"`
		} `json:"booking"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode booking response: %v", err)
	}

	return payload.Booking.ID
}
