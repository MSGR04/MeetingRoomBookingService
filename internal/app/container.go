package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"test-backend-msgr04/internal/adapters/auth/jwt"
	"test-backend-msgr04/internal/adapters/auth/password"
	"test-backend-msgr04/internal/adapters/clock/system"
	"test-backend-msgr04/internal/adapters/conference/mock"
	"test-backend-msgr04/internal/adapters/http/rest"
	"test-backend-msgr04/internal/adapters/storage/postgres"
	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/booking"
	"test-backend-msgr04/internal/core/room"
	"test-backend-msgr04/internal/core/schedule"
	"test-backend-msgr04/internal/core/slot"
)

type Container struct {
	server *http.Server
	logger *slog.Logger
	db     *sql.DB
}

func NewContainer(cfg Config, logger *slog.Logger) (*Container, error) {
	if logger == nil {
		return nil, errors.New("logger is required")
	}

	clock := system.New()
	db, err := postgres.Open(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	if err := postgres.Migrate(context.Background(), db, "migrations"); err != nil {
		_ = db.Close()
		return nil, err
	}

	roomRepository := postgres.NewRoomRepository(db)
	scheduleRepository := postgres.NewScheduleRepository(db)
	slotRepository := postgres.NewSlotRepository(db)
	slotGenerator := postgres.NewSlotGenerator(db)
	bookingRepository := postgres.NewBookingRepository(db)
	userRepository := postgres.NewUserRepository(db)
	tokenService := jwt.NewService(cfg.JWTSecret)
	passwordService := password.New()
	conferenceProvider := mock.New()

	authService := auth.NewService(tokenService, userRepository, passwordService)
	roomService := room.NewService(roomRepository)
	scheduleService := schedule.NewService(scheduleRepository, roomRepository, slotGenerator, clock)
	slotService := slot.NewService(slotRepository, roomRepository, scheduleRepository, slotGenerator)
	bookingService := booking.NewService(bookingRepository, slotRepository, conferenceProvider, clock)

	router := rest.NewRouter(rest.Dependencies{
		Logger:          logger,
		TokenParser:     tokenService,
		AuthService:     authService,
		RoomService:     roomService,
		ScheduleService: scheduleService,
		SlotService:     slotService,
		BookingService:  bookingService,
	})
	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Container{
		server: server,
		logger: logger,
		db:     db,
	}, nil
}

func (c *Container) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		c.logger.Info("starting http server", "addr", c.server.Addr)
		if err := c.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("listen and serve: %w", err)
			return
		}

		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := c.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		if c.db != nil {
			if err := c.db.Close(); err != nil {
				return fmt.Errorf("close db: %w", err)
			}
		}

		return nil
	case err := <-errCh:
		if c.db != nil {
			_ = c.db.Close()
		}
		return err
	}
}
