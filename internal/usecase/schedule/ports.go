package schedule

import (
	"context"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	GetByParentTaskID(ctx context.Context, parentTaskID int64) (*scheduledomain.Schedule, error)
	Create(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	DeleteByParentTaskID(ctx context.Context, parentTaskID int64) error

	ListActive(ctx context.Context) ([]scheduledomain.Schedule, error)
	GetSpecificDates(ctx context.Context, scheduleID int64) ([]time.Time, error)

	HasRunOnDate(ctx context.Context, scheduleID int64, runDate time.Time) (bool, error)
	SaveRun(ctx context.Context, scheduleID int64, runDate time.Time, taskID int64) error
}

type TaskRepository interface {
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
}

type Usecase interface {
	Set(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	GetByParentTaskID(ctx context.Context, parentTaskID int64) (*scheduledomain.Schedule, error)
	DeleteByParentTaskID(ctx context.Context, parentTaskID int64) error

	GenerateForDate(ctx context.Context, date time.Time) error
	GenerateForRange(ctx context.Context, from, to time.Time) error
}
