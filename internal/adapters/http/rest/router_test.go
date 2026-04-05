package rest_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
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

func TestRouter_InfoEndpoint(t *testing.T) {
	server := newRestTestServer()
	defer server.Close()

	response, err := http.Get(server.URL + "/_info")
	if err != nil {
		t.Fatalf("info request failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.StatusCode)
	}
}

func TestRouter_RegisterAndLoginFlow(t *testing.T) {
	server := newRestTestServer()
	defer server.Close()

	registerBody, _ := json.Marshal(map[string]string{
		"email":    "tester@example.com",
		"password": "secret",
		"role":     "user",
	})

	registerResponse, err := http.Post(server.URL+"/register", "application/json", bytes.NewReader(registerBody))
	if err != nil {
		t.Fatalf("register request failed: %v", err)
	}
	defer registerResponse.Body.Close()

	if registerResponse.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", registerResponse.StatusCode)
	}

	loginBody, _ := json.Marshal(map[string]string{
		"email":    "tester@example.com",
		"password": "secret",
	})

	loginResponse, err := http.Post(server.URL+"/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	defer loginResponse.Body.Close()

	if loginResponse.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", loginResponse.StatusCode)
	}
}

func TestRouter_UnauthorizedRoomsList(t *testing.T) {
	server := newRestTestServer()
	defer server.Close()

	response, err := http.Get(server.URL + "/rooms/list")
	if err != nil {
		t.Fatalf("rooms request failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.StatusCode)
	}
}

func newRestTestServer() *httptest.Server {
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
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))

	handler := rest.NewRouter(rest.Dependencies{
		Logger:          logger,
		TokenParser:     tokenService,
		AuthService:     auth.NewService(tokenService, userRepository, passwordService),
		RoomService:     room.NewService(roomRepository),
		ScheduleService: schedule.NewService(scheduleRepository, roomRepository, slotGenerator, clock),
		SlotService:     slot.NewService(slotRepository, roomRepository, scheduleRepository, slotGenerator),
		BookingService:  booking.NewService(bookingRepository, slotRepository, conferenceProvider, clock),
	})

	return httptest.NewServer(handler)
}
