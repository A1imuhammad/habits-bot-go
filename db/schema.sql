CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY,
    timezone TEXT DEFAULT 'UTC',
    is_first_start BOOLEAN DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS habits (
    id SERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    reminder_time TIME NOT NULL
);

CREATE TABLE habit_stats (
    id SERIAL PRIMARY KEY,
    habit_id INT NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
    completed_days INT DEFAULT 0,
    skipped_days INT DEFAULT 0,
    streak INT DEFAULT 0,
    last_completed_date DATE
);

CREATE UNIQUE INDEX unique_habit_stats ON habit_stats(habit_id);

CREATE TABLE habit_facts (
    id SERIAL PRIMARY KEY,
    fact TEXT NOT NULL
);



