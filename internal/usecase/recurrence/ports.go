package recurrence

import (
	"context"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error)
	Update(ctx context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error)
	GetByID(ctx context.Context, id int64) (*recurrencedomain.Rule, error)
	GetByTaskTemplateID(ctx context.Context, taskTemplateID int64) (*recurrencedomain.Rule, error)
	DeleteByTaskTemplateID(ctx context.Context, taskTemplateID int64) error
	ListActive(ctx context.Context) ([]recurrencedomain.Rule, error)
	SetLastGeneratedAt(ctx context.Context, ruleID int64, generatedAt time.Time) error
}

type TaskRepository interface {
	CreateGeneratedTask(ctx context.Context, templateTaskID int64, scheduledFor time.Time, ruleID int64) (*taskdomain.Task, error)
	ExistsGeneratedTask(ctx context.Context, ruleID int64, scheduledFor time.Time) (bool, error)
}

type Usecase interface {
	CreateRule(ctx context.Context, input CreateRuleInput) (*recurrencedomain.Rule, error)
	UpdateRule(ctx context.Context, id int64, input UpdateRuleInput) (*recurrencedomain.Rule, error)
	GenerateDueTasks(ctx context.Context, now time.Time) error
}

type CreateRuleInput struct {
	TaskTemplateID int64
	Type           recurrencedomain.Type
	DayOfMonth     *int
	SpecificDates  []time.Time
	IsActive       *bool
}

type UpdateRuleInput struct {
	Type          recurrencedomain.Type
	DayOfMonth    *int
	SpecificDates []time.Time
	IsActive      *bool
}