package task

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo           Repository
	recurrenceRepo RecurrenceRuleRepository
	txManager      TransactionManager
	now            func() time.Time
}

func NewService(repo Repository, recurrenceRepo RecurrenceRuleRepository, txManager TransactionManager) *Service {
	return &Service{
		repo:           repo,
		recurrenceRepo: recurrenceRepo,
		txManager:      txManager,
		now:            func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	var created *taskdomain.Task
	err = s.withTransaction(ctx, func(txCtx context.Context) error {
		now := s.now()
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		created, err = s.repo.Create(txCtx, model)
		if err != nil {
			return err
		}

		if normalized.Recurrence != nil {
			rule := buildRuleFromInput(created.ID, normalized.Recurrence, now)
			if _, err := s.recurrenceRepo.Create(txCtx, rule); err != nil {
				return fmt.Errorf("create recurrence rule: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	var updated *taskdomain.Task
	err = s.withTransaction(ctx, func(txCtx context.Context) error {
		existingRule, err := s.recurrenceRepo.GetByTaskTemplateID(txCtx, id)
		if err != nil && !errors.Is(err, recurrencedomain.ErrNotFound) {
			return err
		}

		now := s.now()
		model := &taskdomain.Task{
			ID:          id,
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			UpdatedAt:   now,
		}

		updated, err = s.repo.Update(txCtx, model)
		if err != nil {
			return err
		}

		if err := s.applyRecurrenceUpdate(txCtx, id, normalized.Recurrence, existingRule, now); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) applyRecurrenceUpdate(ctx context.Context, taskID int64, recurrence *RecurrenceInput, previousRule *recurrencedomain.Rule, now time.Time) error {
	switch {
	case recurrence == nil && previousRule != nil:
		return s.recurrenceRepo.DeleteByTaskTemplateID(ctx, taskID)
	case recurrence == nil && previousRule == nil:
		return nil
	case recurrence != nil && previousRule == nil:
		rule := buildRuleFromInput(taskID, recurrence, now)
		_, err := s.recurrenceRepo.Create(ctx, rule)
		return err
	case recurrence != nil && previousRule != nil:
		previousRule.Type = recurrence.Type
		previousRule.DayOfMonth = recurrence.DayOfMonth
		previousRule.SpecificDates = recurrence.SpecificDates
		previousRule.IsActive = resolveIsActive(recurrence.IsActive)
		previousRule.UpdatedAt = now
		_, err := s.recurrenceRepo.Update(ctx, previousRule)
		return err
	default:
		return nil
	}
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) withTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.txManager == nil {
		return fn(ctx)
	}
	return s.txManager.WithinTransaction(ctx, fn)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	return validateMutationInput(input, false)
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	normalized, err := validateMutationInput(CreateInput(input), true)
	if err != nil {
		return UpdateInput{}, err
	}
	return UpdateInput(normalized), nil
}

func validateMutationInput(input CreateInput, requireExplicitStatus bool) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		if requireExplicitStatus {
			return CreateInput{}, fmt.Errorf("%w: status is required", ErrInvalidInput)
		}
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		normalizedRecurrence, err := normalizeRecurrenceInput(*input.Recurrence)
		if err != nil {
			return CreateInput{}, err
		}
		input.Recurrence = &normalizedRecurrence
	}

	return input, nil
}

func normalizeRecurrenceInput(input RecurrenceInput) (RecurrenceInput, error) {
	if !input.Type.Valid() {
		return RecurrenceInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch input.Type {
	case recurrencedomain.TypeDaily, recurrencedomain.TypeEvenDays, recurrencedomain.TypeOddDays:
		if input.DayOfMonth != nil || len(input.SpecificDates) > 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: extra recurrence fields are not allowed for this type", ErrInvalidInput)
		}
	case recurrencedomain.TypeMonthly:
		if input.DayOfMonth == nil {
			return RecurrenceInput{}, fmt.Errorf("%w: day_of_month is required", ErrInvalidInput)
		}
		if *input.DayOfMonth < 1 || *input.DayOfMonth > 30 {
			return RecurrenceInput{}, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
		if len(input.SpecificDates) > 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: specific_dates are not allowed for monthly recurrence", ErrInvalidInput)
		}
	case recurrencedomain.TypeSpecificDates:
		if input.DayOfMonth != nil {
			return RecurrenceInput{}, fmt.Errorf("%w: day_of_month is not allowed for specific_dates recurrence", ErrInvalidInput)
		}
		if len(input.SpecificDates) == 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: specific_dates cannot be empty", ErrInvalidInput)
		}
	}

	input.SpecificDates = normalizeDates(input.SpecificDates)
	return input, nil
}

func normalizeDates(dates []time.Time) []time.Time {
	if len(dates) == 0 {
		return nil
	}

	result := make([]time.Time, 0, len(dates))
	seen := make(map[string]struct{}, len(dates))
	for _, d := range dates {
		normalized := normalizeDate(d)
		key := normalized.Format("2006-01-02")
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, normalized)
	}

	return result
}

func normalizeDate(t time.Time) time.Time {
	return time.Date(t.UTC().Year(), t.UTC().Month(), t.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

func buildRuleFromInput(taskID int64, recurrence *RecurrenceInput, now time.Time) *recurrencedomain.Rule {
	return &recurrencedomain.Rule{
		TaskTemplateID: taskID,
		Type:           recurrence.Type,
		DayOfMonth:     recurrence.DayOfMonth,
		SpecificDates:  recurrence.SpecificDates,
		IsActive:       resolveIsActive(recurrence.IsActive),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func resolveIsActive(value *bool) bool {
	if value == nil {
		return true
	}
	return *value
}