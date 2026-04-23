CREATE TABLE IF NOT EXISTS task_recurrence_rules (
    id BIGSERIAL PRIMARY KEY,
    task_template_id BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    day_of_month INT NULL,
    specific_dates JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_generated_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE tasks
ADD COLUMN IF NOT EXISTS generated_by_rule_id BIGINT NULL REFERENCES task_recurrence_rules(id) ON DELETE SET NULL,
ADD COLUMN IF NOT EXISTS scheduled_for TIMESTAMPTZ NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_tasks_generated_rule_date
ON tasks (generated_by_rule_id, scheduled_for)
WHERE generated_by_rule_id IS NOT NULL AND scheduled_for IS NOT NULL;