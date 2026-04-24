package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
)

type RecurrenceRepository struct {
	pool *pgxpool.Pool
}

func NewRecurrenceRepository(pool *pgxpool.Pool) *RecurrenceRepository {
	return &RecurrenceRepository{pool: pool}
}

func (r *RecurrenceRepository) Create(ctx context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error) {
	const query = `
		INSERT INTO task_recurrence_rules
			(task_template_id, type, day_of_month, specific_dates, is_active, last_generated_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, task_template_id, type, day_of_month, specific_dates, is_active, last_generated_at, created_at, updated_at
	`

	row := dbFromContext(ctx, r.pool).QueryRow(ctx, query,
		rule.TaskTemplateID,
		rule.Type,
		rule.DayOfMonth,
		mustJSON(rule.SpecificDates),
		rule.IsActive,
		rule.LastGeneratedAt,
		rule.CreatedAt,
		rule.UpdatedAt,
	)

	return scanRule(row)
}

func (r *RecurrenceRepository) Update(ctx context.Context, rule *recurrencedomain.Rule) (*recurrencedomain.Rule, error) {
	const query = `
		UPDATE task_recurrence_rules
		SET type = $1,
			day_of_month = $2,
			specific_dates = $3,
			is_active = $4,
			updated_at = $5
		WHERE id = $6
		RETURNING id, task_template_id, type, day_of_month, specific_dates, is_active, last_generated_at, created_at, updated_at
	`

	row := dbFromContext(ctx, r.pool).QueryRow(ctx, query,
		rule.Type,
		rule.DayOfMonth,
		mustJSON(rule.SpecificDates),
		rule.IsActive,
		rule.UpdatedAt,
		rule.ID,
	)

	updated, err := scanRule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, recurrencedomain.ErrNotFound
		}
		return nil, err
	}

	return updated, nil
}

func (r *RecurrenceRepository) GetByID(ctx context.Context, id int64) (*recurrencedomain.Rule, error) {
	const query = `
		SELECT id, task_template_id, type, day_of_month, specific_dates, is_active, last_generated_at, created_at, updated_at
		FROM task_recurrence_rules
		WHERE id = $1
	`

	row := dbFromContext(ctx, r.pool).QueryRow(ctx, query, id)
	found, err := scanRule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, recurrencedomain.ErrNotFound
		}
		return nil, err
	}

	return found, nil
}

func (r *RecurrenceRepository) GetByTaskTemplateID(ctx context.Context, taskTemplateID int64) (*recurrencedomain.Rule, error) {
	const query = `
		SELECT id, task_template_id, type, day_of_month, specific_dates, is_active, last_generated_at, created_at, updated_at
		FROM task_recurrence_rules
		WHERE task_template_id = $1
	`

	row := dbFromContext(ctx, r.pool).QueryRow(ctx, query, taskTemplateID)
	found, err := scanRule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, recurrencedomain.ErrNotFound
		}
		return nil, err
	}

	return found, nil
}

func (r *RecurrenceRepository) DeleteByTaskTemplateID(ctx context.Context, taskTemplateID int64) error {
	const query = `DELETE FROM task_recurrence_rules WHERE task_template_id = $1`

	_, err := dbFromContext(ctx, r.pool).Exec(ctx, query, taskTemplateID)
	return err
}

func (r *RecurrenceRepository) ListActive(ctx context.Context) ([]recurrencedomain.Rule, error) {
	const query = `
		SELECT id, task_template_id, type, day_of_month, specific_dates, is_active, last_generated_at, created_at, updated_at
		FROM task_recurrence_rules
		WHERE is_active = TRUE
		ORDER BY id ASC
	`

	rows, err := dbFromContext(ctx, r.pool).Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []recurrencedomain.Rule
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rule)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *RecurrenceRepository) SetLastGeneratedAt(ctx context.Context, ruleID int64, generatedAt time.Time) error {
	const query = `
		UPDATE task_recurrence_rules
		SET last_generated_at = $1, updated_at = NOW()
		WHERE id = $2
	`

	_, err := dbFromContext(ctx, r.pool).Exec(ctx, query, generatedAt, ruleID)
	return err
}

type recurrenceScanner interface {
	Scan(dest ...any) error
}

func scanRule(scanner recurrenceScanner) (*recurrencedomain.Rule, error) {
	var (
		rule             recurrencedomain.Rule
		rawType          string
		rawSpecificDates []byte
	)

	if err := scanner.Scan(
		&rule.ID,
		&rule.TaskTemplateID,
		&rawType,
		&rule.DayOfMonth,
		&rawSpecificDates,
		&rule.IsActive,
		&rule.LastGeneratedAt,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	); err != nil {
		return nil, err
	}

	rule.Type = recurrencedomain.Type(rawType)
	if len(rawSpecificDates) > 0 {
		if err := json.Unmarshal(rawSpecificDates, &rule.SpecificDates); err != nil {
			return nil, err
		}
	}

	return &rule, nil
}

func mustJSON(v any) []byte {
	data, _ := json.Marshal(v)
	return data
}