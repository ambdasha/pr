package handlers

import (
	"encoding/json"
	"fmt"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type DateOnly struct {
	time.Time
}

func (d *DateOnly) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == "" {
		return fmt.Errorf("date must not be empty")
	}

	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return fmt.Errorf("invalid date %q: %w", raw, err)
	}

	d.Time = parsed.UTC()
	return nil
}

func (d DateOnly) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Time.UTC().Format("2006-01-02"))
}

type recurrenceDTO struct {
	Type          recurrencedomain.Type `json:"type"`
	DayOfMonth    *int                  `json:"day_of_month,omitempty"`
	SpecificDates []DateOnly            `json:"specific_dates,omitempty"`
	IsActive      *bool                 `json:"is_active,omitempty"`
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