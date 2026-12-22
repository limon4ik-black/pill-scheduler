package storage

import (
	"context"
	"pill-scheduler/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	Pool *pgxpool.Pool
}

func (s *Storage) ListScheduleIDs(ctx context.Context, userID string) ([]int64, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id
		FROM schedules
		WHERE user_id = $1
		ORDER BY id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]int64, 0)

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}

func (s *Storage) GetSchedule(
	ctx context.Context,
	userID string,
	scheduleID int64,
) (model.Schedule, error) {
	var result model.Schedule

	err := s.Pool.QueryRow(ctx, `
		SELECT id, user_id, drug_name, period_minutes, period_days, start_date
		FROM schedules
		WHERE user_id = $1 AND id = $2
	`, userID, scheduleID).Scan(
		&result.ID,
		&result.UserID,
		&result.DrugName,
		&result.PeriodMinutes,
		&result.PeriodDays,
		&result.StartDate,
	)

	return result, err
}
