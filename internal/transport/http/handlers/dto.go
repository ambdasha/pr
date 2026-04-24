package handlers

import (
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type recurrenceDTO struct {
	Type          recurrencedomain.Type `json:"type"`
	DayOfMonth    *int                  `json:"day_of_month,omitempty"`
	SpecificDates []time.Time           `json:"specific_dates,omitempty"`
	IsActive      bool                  `json:"is_active"`
}

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID                int64             `json:"id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	Status            taskdomain.Status `json:"status"`
	GeneratedByRuleID *int64            `json:"generated_by_rule_id,omitempty"`
	ScheduledFor      *time.Time        `json:"scheduled_for,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:                task.ID,
		Title:             task.Title,
		Description:       task.Description,
		Status:            task.Status,
		GeneratedByRuleID: task.GeneratedByRuleID,
		ScheduledFor:      task.ScheduledFor,
		CreatedAt:         task.CreatedAt,
		UpdatedAt:         task.UpdatedAt,
	}
}