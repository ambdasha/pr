package recurrence

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
)

type Service struct {
	repo     Repository
	taskRepo TaskRepository
	now      func() time.Time
}

func NewService(repo Repository, taskRepo TaskRepository) *Service {
	return &Service{
		repo:     repo,
		taskRepo: taskRepo,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) CreateRule(ctx context.Context, input CreateRuleInput) (*recurrencedomain.Rule, error) {
	normalized, err := validateCreateRuleInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	rule := &recurrencedomain.Rule{
		TaskTemplateID: normalized.TaskTemplateID,
		Type:           normalized.Type,
		DayOfMonth:     normalized.DayOfMonth,
		SpecificDates:  normalized.SpecificDates,
		IsActive:       resolveIsActive(normalized.IsActive),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	return s.repo.Create(ctx, rule)
}

func (s *Service) UpdateRule(ctx context.Context, id int64, input UpdateRuleInput) (*recurrencedomain.Rule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: invalid rule id", ErrInvalidInput)
	}

	normalized, err := validateUpdateRuleInput(input)
	if err != nil {
		return nil, err
	}

	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	current.Type = normalized.Type
	current.DayOfMonth = normalized.DayOfMonth
	current.SpecificDates = normalized.SpecificDates
	current.IsActive = resolveIsActive(normalized.IsActive)
	current.UpdatedAt = s.now()

	return s.repo.Update(ctx, current)
}

func (s *Service) GenerateDueTasks(ctx context.Context, now time.Time) error {
	today := normalizeDate(now)

	rules, err := s.repo.ListActive(ctx)
	if err != nil {
		return err
	}

	for i := range rules {
		rule := rules[i]

		if !shouldGenerateToday(rule, today) {
			continue
		}

		created, err := s.taskRepo.CreateGeneratedTask(ctx, rule.TaskTemplateID, today, rule.ID)
		if err != nil {
			if errors.Is(err, recurrencedomain.ErrDuplicateTask) {
				if err := s.repo.SetLastGeneratedAt(ctx, rule.ID, today); err != nil {
					return err
				}
				continue
			}
			return err
		}

		if created == nil {
			continue
		}

		if err := s.repo.SetLastGeneratedAt(ctx, rule.ID, today); err != nil {
			return err
		}
	}

	return nil
}

func shouldGenerateToday(rule recurrencedomain.Rule, today time.Time) bool {
	if !rule.IsActive {
		return false
	}

	switch rule.Type {
	case recurrencedomain.TypeDaily:
		return true
	case recurrencedomain.TypeMonthly:
		return rule.DayOfMonth != nil && today.Day() == *rule.DayOfMonth
	case recurrencedomain.TypeSpecificDates:
		for _, d := range rule.SpecificDates {
			if sameDate(today, d) {
				return true
			}
		}
		return false
	case recurrencedomain.TypeEvenDays:
		return today.Day()%2 == 0
	case recurrencedomain.TypeOddDays:
		return today.Day()%2 != 0
	default:
		return false
	}
}

func validateCreateRuleInput(input CreateRuleInput) (CreateRuleInput, error) {
	if input.TaskTemplateID <= 0 {
		return CreateRuleInput{}, fmt.Errorf("%w: task_template_id must be positive", ErrInvalidInput)
	}
	if !input.Type.Valid() {
		return CreateRuleInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
	if err := validateTypeSpecificFields(input.Type, input.DayOfMonth, input.SpecificDates); err != nil {
		return CreateRuleInput{}, err
	}
	input.SpecificDates = normalizeDates(input.SpecificDates)
	return input, nil
}

func validateUpdateRuleInput(input UpdateRuleInput) (UpdateRuleInput, error) {
	if !input.Type.Valid() {
		return UpdateRuleInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
	if err := validateTypeSpecificFields(input.Type, input.DayOfMonth, input.SpecificDates); err != nil {
		return UpdateRuleInput{}, err
	}
	input.SpecificDates = normalizeDates(input.SpecificDates)
	return input, nil
}

func validateTypeSpecificFields(t recurrencedomain.Type, dayOfMonth *int, specificDates []time.Time) error {
	switch t {
	case recurrencedomain.TypeDaily, recurrencedomain.TypeEvenDays, recurrencedomain.TypeOddDays:
		if dayOfMonth != nil || len(specificDates) > 0 {
			return fmt.Errorf("%w: extra fields are not allowed for this type", ErrInvalidInput)
		}
	case recurrencedomain.TypeMonthly:
		if dayOfMonth == nil {
			return fmt.Errorf("%w: day_of_month is required", ErrInvalidInput)
		}
		if *dayOfMonth < 1 || *dayOfMonth > 30 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
		if len(specificDates) > 0 {
			return fmt.Errorf("%w: specific_dates are not allowed for monthly", ErrInvalidInput)
		}
	case recurrencedomain.TypeSpecificDates:
		if dayOfMonth != nil {
			return fmt.Errorf("%w: day_of_month is not allowed for specific_dates", ErrInvalidInput)
		}
		if len(specificDates) == 0 {
			return fmt.Errorf("%w: specific_dates cannot be empty", ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}
	return nil
}

func normalizeDates(dates []time.Time) []time.Time {
	if len(dates) == 0 {
		return nil
	}

	result := make([]time.Time, 0, len(dates))
	for _, d := range dates {
		result = append(result, normalizeDate(d))
	}

	slices.SortFunc(result, func(a, b time.Time) int {
		if a.Before(b) {
			return -1
		}
		if a.After(b) {
			return 1
		}
		return 0
	})

	unique := make([]time.Time, 0, len(result))
	for _, d := range result {
		if len(unique) == 0 || !sameDate(unique[len(unique)-1], d) {
			unique = append(unique, d)
		}
	}

	return unique
}

func normalizeDate(t time.Time) time.Time {
	return time.Date(t.UTC().Year(), t.UTC().Month(), t.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

func sameDate(a, b time.Time) bool {
	return normalizeDate(a).Equal(normalizeDate(b))
}

func resolveIsActive(value *bool) bool {
	if value == nil {
		return true
	}
	return *value
}