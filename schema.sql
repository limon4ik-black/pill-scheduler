CREATE TABLE schedules (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id TEXT NOT NULL,
    drug_name TEXT NOT NULL,
    period_minutes INTEGER NOT NULL
        CHECK (period_minutes BETWEEN 60 AND 1440),
    period_days INTEGER
        CHECK (period_days > 0),
    start_date DATE NOT NULL
);

INSERT INTO schedules (
    user_id,
    drug_name,
    period_minutes,
    period_days,
    start_date
)
VALUES
    ('001234', 'Вазелин', 60, 14, CURRENT_DATE),
    ('001234', 'Лирика', 240, NULL, CURRENT_DATE),
    ('001234', 'Tree Gone Fludd', 1440, 7, CURRENT_DATE),
    ('005678', 'Парацетамол D', 100, 10, CURRENT_DATE),
    ('001234', 'Завершённый курс', 120, 2, CURRENT_DATE - 5)