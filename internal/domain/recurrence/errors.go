package recurrence

import "errors"

var (
	ErrNotFound       = errors.New("recurrence rule not found")
	ErrDuplicateTask  = errors.New("task for this date already generated")
	ErrInvalidRule    = errors.New("invalid recurrence rule")
)