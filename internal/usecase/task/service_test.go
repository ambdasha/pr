package task

import (
	"context"
	"errors"
	"testing"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type fakeTaskRepository struct {
	created   *taskdomain.Task
	deletedID int64
	nextID    int64
}

func (f *fakeTaskRepository) Create(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	copyTask := *task
	if f.nextID == 0 {
		f.nextID = 1
	}
	copyTask.ID = f.nextID
	f.created = &copyTask
	return &copyTask, nil
}
func (f *fakeTaskRepository) GetByID(_ context.Context, id int64) (*taskdomain.Task, error) {
	return &taskdomain.Task{ID: id}, nil
}
func (f *fakeTaskRepository) Update(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}
func (f *fakeTaskRepository) Delete(_ context.Context, id int64) error          { f.deletedID = id; return nil }
func (f *fakeTaskRepository) List(_ context.Context) ([]taskdomain.Task, error) { return nil, nil }
func (f *fakeTaskRepository) CreateGeneratedTask(_ context.Context, _ int64, _ time.Time, _ int64) (*taskdomain.Task, error) {
	return nil, nil
}
func (f *fakeTaskRepository) ExistsGeneratedTask(_ context.Context, _ int64, _ time.Time) (bool, error) {
	return false, nil
}

type fakeRuleRepository struct {
	createErr error
	created   *recurrencedomain.Rule
}

func (f *fakeRuleRepository) Create(_ context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	copyRule := *rule
	f.created = &copyRule
	return &copyRule, nil
}
func (f *fakeRuleRepository) GetByTaskTemplateID(_ context.Context, _ int64) (*recurrencedomain.Rule, error) {
	return nil, recurrencedomain.ErrNotFound
}
func (f *fakeRuleRepository) Update(_ context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error) {
	return rule, nil
}
func (f *fakeRuleRepository) DeleteByTaskTemplateID(_ context.Context, _ int64) error { return nil }

type fakeTxManager struct{}

func (f fakeTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func TestCreateReturnsErrorWhenRecurrenceCreateFails(t *testing.T) {
	taskRepo := &fakeTaskRepository{}
	ruleRepo := &fakeRuleRepository{createErr: errors.New("boom")}
	svc := NewService(taskRepo, ruleRepo, fakeTxManager{})

	active := true
	_, err := svc.Create(context.Background(), CreateInput{
		Title:      "Daily",
		Status:     taskdomain.StatusNew,
		Recurrence: &RecurrenceInput{Type: recurrencedomain.TypeDaily, IsActive: &active},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if taskRepo.deletedID != 0 {
		t.Fatalf("expected no manual rollback delete when transaction manager is used, got delete for task %d", taskRepo.deletedID)
	}
}