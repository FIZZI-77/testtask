package schedule

import "errors"

var (
	ErrParentTaskIDRequired = errors.New("parent task id must be greater than zero")
	ErrFromAfterTo          = errors.New("from date cannot be after to date")
	ErrScheduleNotFound     = errors.New("schedule not found")
)
