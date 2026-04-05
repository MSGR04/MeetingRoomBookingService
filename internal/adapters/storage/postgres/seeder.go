package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"test-backend-msgr04/internal/core/auth"
	"test-backend-msgr04/internal/core/schedule"
)

const (
	seedAdminID  = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	seedUserID   = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	seedRoomAID  = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	seedRoomBID  = "dddddddd-dddd-dddd-dddd-dddddddddddd"
	seedSchedAID = "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"
	seedSchedBID = "ffffffff-ffff-ffff-ffff-ffffffffffff"
)

func Seed(ctx context.Context, db *sql.DB, passwordManager auth.PasswordManager) error {
	adminHash, err := passwordManager.Hash("admin322")
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	userHash, err := passwordManager.Hash("user228")
	if err != nil {
		return fmt.Errorf("hash user password: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := upsertUser(ctx, tx, seedAdminID, "admin@aboba.com", adminHash, "admin"); err != nil {
		return err
	}
	if err := upsertUser(ctx, tx, seedUserID, "user@aboba.com", userHash, "user"); err != nil {
		return err
	}

	if err := upsertRoom(ctx, tx, seedRoomAID, "Blue Room", "Main meeting room", 8); err != nil {
		return err
	}
	if err := upsertRoom(ctx, tx, seedRoomBID, "Green Room", "Quiet room for syncs", 4); err != nil {
		return err
	}

	if err := upsertSchedule(ctx, tx, seedSchedAID, seedRoomAID, []int64{1, 2, 3, 4, 5}, "09:00:00", "18:00:00"); err != nil {
		return err
	}
	if err := upsertSchedule(ctx, tx, seedSchedBID, seedRoomBID, []int64{1, 3, 5}, "10:00:00", "17:00:00"); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}

	generator := NewSlotGenerator(db)
	startDate := normalizeDate(time.Now().UTC())
	endDate := startDate.AddDate(0, 0, 14)

	if err := generator.GenerateForRange(ctx, schedule.Schedule{
		ID:         seedSchedAID,
		RoomID:     seedRoomAID,
		DaysOfWeek: []schedule.DayOfWeek{1, 2, 3, 4, 5},
		StartTime:  schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 18, Minute: 0},
	}, startDate, endDate); err != nil {
		return fmt.Errorf("generate room A slots: %w", err)
	}

	if err := generator.GenerateForRange(ctx, schedule.Schedule{
		ID:         seedSchedBID,
		RoomID:     seedRoomBID,
		DaysOfWeek: []schedule.DayOfWeek{1, 3, 5},
		StartTime:  schedule.TimeOfDay{Hour: 10, Minute: 0},
		EndTime:    schedule.TimeOfDay{Hour: 17, Minute: 0},
	}, startDate, endDate); err != nil {
		return fmt.Errorf("generate room B slots: %w", err)
	}

	return nil
}

func upsertUser(ctx context.Context, tx *sql.Tx, id string, email string, passwordHash string, role string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE
		SET password_hash = EXCLUDED.password_hash,
		    role = EXCLUDED.role
	`, id, email, passwordHash, role)
	if err != nil {
		return fmt.Errorf("upsert user %s: %w", email, err)
	}

	return nil
}

func upsertRoom(ctx context.Context, tx *sql.Tx, id string, name string, description string, capacity int) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO rooms (id, name, description, capacity)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name,
		    description = EXCLUDED.description,
		    capacity = EXCLUDED.capacity
	`, id, name, description, capacity)
	if err != nil {
		return fmt.Errorf("upsert room %s: %w", name, err)
	}

	return nil
}

func upsertSchedule(ctx context.Context, tx *sql.Tx, id string, roomID string, days []int64, startTime string, endTime string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (room_id) DO UPDATE
		SET days_of_week = EXCLUDED.days_of_week,
		    start_time = EXCLUDED.start_time,
		    end_time = EXCLUDED.end_time
	`, id, roomID, toPGArray(days), startTime, endTime)
	if err != nil {
		return fmt.Errorf("upsert schedule for room %s: %w", roomID, err)
	}

	return nil
}

func toPGArray(values []int64) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, fmt.Sprintf("%d", value))
	}

	return "{" + strings.Join(parts, ",") + "}"
}
