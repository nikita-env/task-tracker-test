CREATE TABLE IF NOT EXISTS tasks (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    
    -- НОВЫЕ ПОЛЯ ДЛЯ ПЕРИОДИЧНОСТИ
    recurrence_type TEXT NOT NULL DEFAULT 'none', -- тип: daily, monthly и т.д.
    interval INTEGER,                             -- n-й день
    day_of_month INTEGER,                        -- число месяца
    specific_dates JSONB,                        -- список дат
    parity TEXT,                                 -- even/odd
    
    -- Дата, на которую запланирован конкретный экземпляр задачи
    scheduled_for TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
-- Индекс по дате пригодится, когда врачи будут смотреть задачи на день
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);
