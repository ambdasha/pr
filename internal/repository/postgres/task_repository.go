package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status, generated_by_rule_id, scheduled_for, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, generated_by_rule_id, scheduled_for, created_at, updated_at
	`

	row := dbFromContext(ctx, r.pool).QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.GeneratedByRuleID,
		task.ScheduledFor,
		task.CreatedAt,
		task.UpdatedAt,
	)

	return scanTask(row)
}

func (r *Repository) CreateGeneratedTask(
	ctx context.Context,
	templateTaskID int64,
	scheduledFor time.Time,
	ruleID int64,
) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status, generated_by_rule_id, scheduled_for, created_at, updated_at
		)
		SELECT t.title, t.description, $1, $2, $3, $4, $4
		FROM tasks t
		WHERE t.id = $5
		ON CONFLICT (generated_by_rule_id, scheduled_for) DO NOTHING
		RETURNING id, title, description, status, generated_by_rule_id, scheduled_for, created_at, updated_at
	`

	now := time.Now().UTC()
	row := dbFromContext(ctx, r.pool).QueryRow(ctx, query, taskdomain.StatusNew, ruleID, scheduledFor, now, templateTaskID)
	created, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Either the template task is missing or a concurrent worker already created this occurrence.
			if _, getErr := r.GetByID(ctx, templateTaskID); getErr != nil {
				return nil, getErr
			}
			return nil, recurrencedomain.ErrDuplicateTask
		}
		return nil, err
	}

	return created, nil
}

func (r *Repository) ExistsGeneratedTask(ctx context.Context, ruleID int64, scheduledFor time.Time) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM tasks
			WHERE generated_by_rule_id = $1
			  AND scheduled_for = $2
		)
	`

	var exists bool
	if err := dbFromContext(ctx, r.pool).QueryRow(ctx, query, ruleID, scheduledFor).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, generated_by_rule_id, scheduled_for, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := dbFromContext(ctx, r.pool).QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4
		WHERE id = $5
		RETURNING id, title, description, status, generated_by_rule_id, scheduled_for, created_at, updated_at
	`

	row := dbFromContext(ctx, r.pool).QueryRow(ctx, query, task.Title, task.Description, task.Status, task.UpdatedAt, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := dbFromContext(ctx, r.pool).Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, generated_by_rule_id, scheduled_for, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := dbFromContext(ctx, r.pool).Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task              taskdomain.Task
		status            string
		generatedByRuleID *int64
		scheduledFor      *time.Time
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&generatedByRuleID,
		&scheduledFor,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.GeneratedByRuleID = generatedByRuleID
	task.ScheduledFor = scheduledFor

	return &task, nil
}
