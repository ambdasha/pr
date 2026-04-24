package recurrence

import (
	"context"
	"testing"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type fakeRecurrenceRepo struct {
	rules       []recurrencedomain.Rule
	lastRuleID  int64
	lastGenRule int64
	lastGenDate time.Time
}

func (f *fakeRecurrenceRepo) Create(_ context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error) {
	copyRule := *rule
	copyRule.ID = int64(len(f.rules) + 1)
	f.rules = append(f.rules, copyRule)
	return &copyRule, nil
}
func (f *fakeRecurrenceRepo) Update(_ context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error) {
	return rule, nil
}
func (f *fakeRecurrenceRepo) GetByID(_ context.Context, id int64) (*recurrencedomain.Rule, error) {
	for i := range f.rules {
		if f.rules[i].ID == id {
			return &f.rules[i], nil
		}
	}
	return nil, recurrencedomain.ErrNotFound
}
func (f *fakeRecurrenceRepo) GetByTaskTemplateID(_ context.Context, id int64) (*recurrencedomain.Rule, error) {
	return nil, recurrencedomain.ErrNotFound
}
func (f *fakeRecurrenceRepo) DeleteByTaskTemplateID(_ context.Context, _ int64) error { return nil }
func (f *fakeRecurrenceRepo) ListActive(_ context.Context) ([]recurrencedomain.Rule, error) {
	return f.rules, nil
}
func (f *fakeRecurrenceRepo) SetLastGeneratedAt(_ context.Context, ruleID int64, generatedAt time.Time) error {
	f.lastGenRule = ruleID
	f.lastGenDate = generatedAt
	return nil
}

type fakeTaskRepo struct {
	exists     bool
	created    int
	lastRuleID int64
	lastDate   time.Time
}

func (f *fakeTaskRepo) CreateGeneratedTask(_ context.Context, _ int64, scheduledFor time.Time, ruleID int64) (*taskdomain.Task, error) {
	f.created++
	f.lastRuleID = ruleID
	f.lastDate = scheduledFor
	return &taskdomain.Task{ID: 1}, nil
}
func (f *fakeTaskRepo) ExistsGeneratedTask(_ context.Context, _ int64, _ time.Time) (bool, error) {
	return f.exists, nil
}

func TestGenerateDueTasksDailyCreatesTask(t *testing.T) {
	repo := &fakeRecurrenceRepo{rules: []recurrencedomain.Rule{{ID: 10, TaskTemplateID: 1, Type: recurrencedomain.TypeDaily, IsActive: true}}}
	taskRepo := &fakeTaskRepo{}
	svc := NewService(repo, taskRepo)

	today := time.Date(2026, 4, 24, 15, 4, 5, 0, time.UTC)
	if err := svc.GenerateDueTasks(context.Background(), today); err != nil {
		t.Fatal(err)
	}

	if taskRepo.created != 1 {
		t.Fatalf("expected 1 generated task, got %d", taskRepo.created)
	}
	if !repo.lastGenDate.Equal(time.Date(2026, 4, 24, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected last generated date: %v", repo.lastGenDate)
	}
}

func TestGenerateDueTasksSpecificDatesSkipsWhenDateNotMatched(t *testing.T) {
	specific := []time.Time{time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC)}
	repo := &fakeRecurrenceRepo{rules: []recurrencedomain.Rule{{ID: 10, TaskTemplateID: 1, Type: recurrencedomain.TypeSpecificDates, SpecificDates: specific, IsActive: true}}}
	taskRepo := &fakeTaskRepo{}
	svc := NewService(repo, taskRepo)

	today := time.Date(2026, 4, 24, 0, 0, 0, 0, time.UTC)
	if err := svc.GenerateDueTasks(context.Background(), today); err != nil {
		t.Fatal(err)
	}

	if taskRepo.created != 0 {
		t.Fatalf("expected no generated task, got %d", taskRepo.created)
	}
}

func TestValidateCreateRuleInputRejectsMonthly31(t *testing.T) {
	day := 31
	_, err := validateCreateRuleInput(CreateRuleInput{TaskTemplateID: 1, Type: recurrencedomain.TypeMonthly, DayOfMonth: &day})
	if err == nil {
		t.Fatal("expected validation error")
	}
}
