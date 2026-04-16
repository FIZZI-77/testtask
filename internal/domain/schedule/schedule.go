package schedule

import (
	"errors"
	"time"
)

type Type string

const (
	TypeDailyEveryN Type = "daily_every_n"
	TypeMonthlyDay  Type = "monthly_day"
	TypeSpecific    Type = "specific_dates"
	TypeParityDays  Type = "parity_days"
)

type ParityType string

const (
	ParityEven ParityType = "even"
	ParityOdd  ParityType = "odd"
)

type Schedule struct {
	ID           int64
	ParentTaskID int64
	Type         Type

	StartDate *time.Time
	EndDate   *time.Time

	IntervalDays int

	DayOfMonth int

	SpecificDates []time.Time

	Parity ParityType
}

func (t Type) Valid() bool {
	switch t {
	case TypeDailyEveryN, TypeMonthlyDay, TypeSpecific, TypeParityDays:
		return true
	default:
		return false
	}
}

func (p ParityType) Valid() bool {
	switch p {
	case ParityEven, ParityOdd:
		return true
	default:
		return false
	}
}

func (s Schedule) Validate() error {
	if s.ParentTaskID <= 0 {
		return errors.New("parent task id must be greater than zero")
	}

	if !s.Type.Valid() {
		return errors.New("invalid type")
	}

	if s.StartDate != nil && s.EndDate != nil && s.EndDate.Before(*s.StartDate) {
		return errors.New("end date cannot be before start date")
	}

	switch s.Type {
	case TypeDailyEveryN:
		if s.StartDate == nil {
			return errors.New("start date is required")
		}
		if s.IntervalDays <= 0 {
			return errors.New("interval days must be greater than zero")
		}

	case TypeMonthlyDay:
		if s.DayOfMonth < 1 || s.DayOfMonth > 30 {
			return errors.New("day of month must be between 1 and 30")
		}

	case TypeSpecific:
		if len(s.SpecificDates) == 0 {
			return errors.New("specific dates cannot be empty")
		}

	case TypeParityDays:
		if !s.Parity.Valid() {
			return errors.New("parity must be either 'even' or 'odd'")
		}
	}

	return nil
}
