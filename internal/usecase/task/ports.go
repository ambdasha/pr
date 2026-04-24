package task

import (
	"context"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
	CreateGeneratedTask(ctx context.Context, templateTaskID int64, scheduledFor time.Time, ruleID int64) (*taskdomain.Task, error)
	ExistsGeneratedTask(ctx context.Context, ruleID int64, scheduledFor time.Time) (bool, error)
}

type RecurrenceRuleRepository interface {
	Create(ctx context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error)
	GetByTaskTemplateID(ctx context.Context, taskTemplateID int64) (*recurrencedomain.Rule, error)
	Update(ctx context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error)
	DeleteByTaskTemplateID(ctx context.Context, taskTemplateID int64) error
}

type TransactionManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type RecurrenceInput struct {
	Type          recurrencedomain.Type
	DayOfMonth    *int
	SpecificDates []time.Time
	IsActive      *bool
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  *RecurrenceInput
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  *RecurrenceInput
}
