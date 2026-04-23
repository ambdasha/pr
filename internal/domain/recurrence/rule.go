package recurrence

import "time"

type Type string

const (
	TypeDaily         Type = "daily"
	TypeMonthly       Type = "monthly"
	TypeSpecificDates Type = "specific_dates"
	TypeEvenDays      Type = "even_days"
	TypeOddDays       Type = "odd_days"
)

type Rule struct {
	ID              int64
	TaskTemplateID  int64
	Type            Type
	DayOfMonth      *int
	SpecificDates   []time.Time
	IsActive        bool
	LastGeneratedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (t Type) Valid() bool {
	switch t {
	case TypeDaily, TypeMonthly, TypeSpecificDates, TypeEvenDays, TypeOddDays:
		return true
	default:
		return false
	}
}