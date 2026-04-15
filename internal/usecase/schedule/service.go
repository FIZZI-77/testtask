package schedule

import (
	"context"
	"errors"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type service struct {
	repo     Repository
	taskRepo TaskRepository
}

func NewService(repo Repository, taskRepo TaskRepository) Usecase {
	return &service{
		repo:     repo,
		taskRepo: taskRepo,
	}
}

func (s *service) Set(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	if schedule == nil {
		return nil, errors.New("schedule is required")
	}

	if err := schedule.Validate(); err != nil {
		return nil, err
	}

	if _, err := s.taskRepo.GetByID(ctx, schedule.ParentTaskID); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetByParentTaskID(ctx, schedule.ParentTaskID)
	if err != nil && !errors.Is(err, ErrScheduleNotFound) {
		return nil, err
	}

	if existing == nil {
		return s.repo.Create(ctx, schedule)
	}

	schedule.ID = existing.ID
	return s.repo.Update(ctx, schedule)
}

func (s *service) GetByParentTaskID(ctx context.Context, parentTaskID int64) (*scheduledomain.Schedule, error) {
	if parentTaskID <= 0 {
		return nil, ErrParentTaskIDRequired
	}

	schedule, err := s.repo.GetByParentTaskID(ctx, parentTaskID)
	if err != nil {
		return nil, err
	}

	if schedule.Type == scheduledomain.TypeSpecific {
		dates, err := s.repo.GetSpecificDates(ctx, schedule.ID)
		if err != nil {
			return nil, err
		}
		schedule.SpecificDates = dates
	}

	return schedule, nil
}

func (s *service) DeleteByParentTaskID(ctx context.Context, parentTaskID int64) error {
	if parentTaskID <= 0 {
		return ErrParentTaskIDRequired
	}

	return s.repo.DeleteByParentTaskID(ctx, parentTaskID)
}

func (s *service) GenerateForDate(ctx context.Context, date time.Time) error {
	date = normalizeDate(date)
	return s.GenerateForRange(ctx, date, date)
}

func (s *service) GenerateForRange(ctx context.Context, from, to time.Time) error {
	from = normalizeDate(from)
	to = normalizeDate(to)

	if to.Before(from) {
		return ErrFromAfterTo
	}

	schedules, err := s.repo.ListActive(ctx)
	if err != nil {
		return err
	}

	for i := range schedules {
		schedule := schedules[i]

		if schedule.Type == scheduledomain.TypeSpecific {
			dates, err := s.repo.GetSpecificDates(ctx, schedule.ID)
			if err != nil {
				return err
			}
			schedule.SpecificDates = dates
		}

		runDates := datesBetween(schedule, from, to)
		if len(runDates) == 0 {
			continue
		}

		parentTask, err := s.taskRepo.GetByID(ctx, schedule.ParentTaskID)
		if err != nil {
			return err
		}

		for _, runDate := range runDates {
			exists, err := s.repo.HasRunOnDate(ctx, schedule.ID, runDate)
			if err != nil {
				return err
			}
			if exists {
				continue
			}

			newTask := &taskdomain.Task{
				Title:       parentTask.Title,
				Description: parentTask.Description,
				Status:      taskdomain.StatusNew,
			}

			createdTask, err := s.taskRepo.Create(ctx, newTask)
			if err != nil {
				return err
			}

			if err := s.repo.SaveRun(ctx, schedule.ID, runDate, createdTask.ID); err != nil {
				return err
			}
		}
	}

	return nil
}

func normalizeDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func occursOn(schedule scheduledomain.Schedule, date time.Time) bool {
	date = normalizeDate(date)

	if schedule.StartDate != nil && date.Before(normalizeDate(*schedule.StartDate)) {
		return false
	}

	if schedule.EndDate != nil && date.After(normalizeDate(*schedule.EndDate)) {
		return false
	}

	switch schedule.Type {
	case scheduledomain.TypeDailyEveryN:
		start := normalizeDate(*schedule.StartDate)
		diffDays := int(date.Sub(start).Hours() / 24)
		return diffDays >= 0 && diffDays%schedule.IntervalDays == 0

	case scheduledomain.TypeMonthlyDay:
		return date.Day() == schedule.DayOfMonth

	case scheduledomain.TypeSpecific:
		for _, d := range schedule.SpecificDates {
			if normalizeDate(d).Equal(date) {
				return true
			}
		}
		return false

	case scheduledomain.TypeParityDays:
		if schedule.Parity == scheduledomain.ParityEven {
			return date.Day()%2 == 0
		}
		return date.Day()%2 != 0

	default:
		return false
	}
}

func datesBetween(schedule scheduledomain.Schedule, from, to time.Time) []time.Time {
	var result []time.Time

	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if occursOn(schedule, d) {
			result = append(result, d)
		}
	}

	return result
}
