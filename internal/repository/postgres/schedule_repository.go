package postgres

import (
	"context"
	"errors"
	"time"

	"example.com/taskservice/internal/domain/schedule"
	scheduleuc "example.com/taskservice/internal/usecase/schedule"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{pool: pool}
}

func (r *ScheduleRepository) GetByParentTaskID(ctx context.Context, parentTaskID int64) (*schedule.Schedule, error) {
	const query = `
		SELECT
			id,
			parent_task_id,
			type,
			start_date,
			end_date,
			interval_days,
			day_of_month,
			parity
		FROM schedules
		WHERE parent_task_id = $1
	`

	var s schedule.Schedule

	var startDate *time.Time
	var endDate *time.Time
	var intervalDays *int
	var dayOfMonth *int
	var parity *string

	err := r.pool.QueryRow(ctx, query, parentTaskID).Scan(
		&s.ID,
		&s.ParentTaskID,
		&s.Type,
		&startDate,
		&endDate,
		&intervalDays,
		&dayOfMonth,
		&parity,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduleuc.ErrScheduleNotFound
		}
		return nil, err
	}

	if startDate != nil {
		t := normalizeDate(*startDate)
		s.StartDate = &t
	}
	if endDate != nil {
		t := normalizeDate(*endDate)
		s.EndDate = &t
	}
	if intervalDays != nil {
		s.IntervalDays = *intervalDays
	}
	if dayOfMonth != nil {
		s.DayOfMonth = *dayOfMonth
	}
	if parity != nil {
		s.Parity = schedule.ParityType(*parity)
	}

	return &s, nil
}

func (r *ScheduleRepository) Create(ctx context.Context, sch *schedule.Schedule) (*schedule.Schedule, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const query = `
		INSERT INTO schedules (
			parent_task_id,
			type,
			start_date,
			end_date,
			interval_days,
			day_of_month,
			parity
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err = tx.QueryRow(
		ctx,
		query,
		sch.ParentTaskID,
		sch.Type,
		toNullDate(sch.StartDate),
		toNullDate(sch.EndDate),
		toNullInt(sch.IntervalDays),
		toNullInt(sch.DayOfMonth),
		toNullString(string(sch.Parity)),
	).Scan(&sch.ID)
	if err != nil {
		return nil, err
	}

	if err := r.replaceSpecificDatesTx(ctx, tx, sch.ID, sch.SpecificDates); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return sch, nil
}

func (r *ScheduleRepository) Update(ctx context.Context, sch *schedule.Schedule) (*schedule.Schedule, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const query = `
		UPDATE schedules
		SET
			type = $2,
			start_date = $3,
			end_date = $4,
			interval_days = $5,
			day_of_month = $6,
			parity = $7
		WHERE parent_task_id = $1
		RETURNING id
	`

	err = tx.QueryRow(
		ctx,
		query,
		sch.ParentTaskID,
		sch.Type,
		toNullDate(sch.StartDate),
		toNullDate(sch.EndDate),
		toNullInt(sch.IntervalDays),
		toNullInt(sch.DayOfMonth),
		toNullString(string(sch.Parity)),
	).Scan(&sch.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduleuc.ErrScheduleNotFound
		}
		return nil, err
	}

	if err := r.replaceSpecificDatesTx(ctx, tx, sch.ID, sch.SpecificDates); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return sch, nil
}

func (r *ScheduleRepository) DeleteByParentTaskID(ctx context.Context, parentTaskID int64) error {
	const query = `DELETE FROM schedules WHERE parent_task_id = $1`

	tag, err := r.pool.Exec(ctx, query, parentTaskID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return scheduleuc.ErrScheduleNotFound
	}

	return nil
}

func (r *ScheduleRepository) ListActive(ctx context.Context) ([]schedule.Schedule, error) {
	const query = `
		SELECT
			id,
			parent_task_id,
			type,
			start_date,
			end_date,
			interval_days,
			day_of_month,
			parity
		FROM schedules
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []schedule.Schedule

	for rows.Next() {
		var s schedule.Schedule

		var startDate *time.Time
		var endDate *time.Time
		var intervalDays *int
		var dayOfMonth *int
		var parity *string

		if err := rows.Scan(
			&s.ID,
			&s.ParentTaskID,
			&s.Type,
			&startDate,
			&endDate,
			&intervalDays,
			&dayOfMonth,
			&parity,
		); err != nil {
			return nil, err
		}

		if startDate != nil {
			t := normalizeDate(*startDate)
			s.StartDate = &t
		}
		if endDate != nil {
			t := normalizeDate(*endDate)
			s.EndDate = &t
		}
		if intervalDays != nil {
			s.IntervalDays = *intervalDays
		}
		if dayOfMonth != nil {
			s.DayOfMonth = *dayOfMonth
		}
		if parity != nil {
			s.Parity = schedule.ParityType(*parity)
		}

		result = append(result, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *ScheduleRepository) GetSpecificDates(ctx context.Context, scheduleID int64) ([]time.Time, error) {
	const query = `
		SELECT run_date
		FROM schedule_specific_dates
		WHERE schedule_id = $1
		ORDER BY run_date
	`

	rows, err := r.pool.Query(ctx, query, scheduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dates []time.Time

	for rows.Next() {
		var runDate time.Time
		if err := rows.Scan(&runDate); err != nil {
			return nil, err
		}
		dates = append(dates, normalizeDate(runDate))
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dates, nil
}

func (r *ScheduleRepository) HasRunOnDate(ctx context.Context, scheduleID int64, runDate time.Time) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM schedule_runs
			WHERE schedule_id = $1 AND run_date = $2
		)
	`

	var exists bool
	err := r.pool.QueryRow(ctx, query, scheduleID, normalizeDate(runDate)).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *ScheduleRepository) SaveRun(ctx context.Context, scheduleID int64, runDate time.Time, taskID int64) error {
	const query = `
		INSERT INTO schedule_runs (schedule_id, run_date, task_id)
		VALUES ($1, $2, $3)
	`

	_, err := r.pool.Exec(ctx, query, scheduleID, normalizeDate(runDate), taskID)
	return err
}

func (r *ScheduleRepository) replaceSpecificDatesTx(
	ctx context.Context,
	tx pgx.Tx,
	scheduleID int64,
	dates []time.Time,
) error {
	const deleteQuery = `DELETE FROM schedule_specific_dates WHERE schedule_id = $1`

	if _, err := tx.Exec(ctx, deleteQuery, scheduleID); err != nil {
		return err
	}

	if len(dates) == 0 {
		return nil
	}

	const insertQuery = `
		INSERT INTO schedule_specific_dates (schedule_id, run_date)
		VALUES ($1, $2)
	`

	for _, d := range dates {
		if _, err := tx.Exec(ctx, insertQuery, scheduleID, normalizeDate(d)); err != nil {
			return err
		}
	}

	return nil
}

func normalizeDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func toNullDate(t *time.Time) any {
	if t == nil {
		return nil
	}
	return normalizeDate(*t)
}

func toNullInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}

func toNullString(v string) any {
	if v == "" {
		return nil
	}
	return v
}
