package database

import (
	"context"
	"log"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(databaseURL string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database URL: %w", err)
	}
	config.MaxConns = 20
	config.MinConns = 2
	config.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}
	log.Println("Connected to PostgreSQL")
	return pool, nil
}

func RunMigrations(pool *pgxpool.Pool) error {
	sql := `
	CREATE EXTENSION IF NOT EXISTS "pgcrypto";
	CREATE TABLE IF NOT EXISTS tasks (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
		title TEXT NOT NULL,
		description TEXT DEFAULT '',
		recurrence_type TEXT NOT NULL DEFAULT 'none',
		recurrence_interval INT DEFAULT 1,
		recurrence_month_day INT DEFAULT 1,
		recurrence_specific_dates JSONB DEFAULT '[]',
		recurrence_even_odd TEXT DEFAULT '',
		recurrence_start_date DATE,
		recurrence_end_date DATE,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	);
	CREATE TABLE IF NOT EXISTS task_occurrences (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		scheduled_date DATE NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		notes TEXT DEFAULT '',
		is_exception BOOLEAN DEFAULT FALSE,
		exception_date DATE,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW(),
		UNIQUE (task_id, scheduled_date)
	);
	CREATE TABLE IF NOT EXISTS tags (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name TEXT UNIQUE NOT NULL,
		system BOOLEAN DEFAULT FALSE
	);
	CREATE TABLE IF NOT EXISTS task_tags (
		task_id UUID REFERENCES tasks(id) ON DELETE CASCADE,
		tag_id UUID REFERENCES tags(id) ON DELETE CASCADE,
		PRIMARY KEY (task_id, tag_id)
	);
	CREATE INDEX IF NOT EXISTS idx_task_occurrences_date ON task_occurrences(scheduled_date);
	CREATE INDEX IF NOT EXISTS idx_tasks_user_id ON tasks(user_id);
	`
	_, err := pool.Exec(context.Background(), sql)
	return err
}

func SeedSystemTags(pool *pgxpool.Pool) {
	tags := []string{"отчетность", "операции", "звонок"}
	for _, t := range tags {
		_, err := pool.Exec(context.Background(),
			`INSERT INTO tags (name, system) VALUES ($1, true) ON CONFLICT (name) DO NOTHING`, t)
		if err != nil {
			log.Printf("Error seeding tag %s: %v", t, err)
		}
	}
}
