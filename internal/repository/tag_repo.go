package repository

import (
	"context"
	"task-tracker/internal/model"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TagRepository struct {
	pool *pgxpool.Pool
}

func NewTagRepository(pool *pgxpool.Pool) *TagRepository {
	return &TagRepository{pool: pool}
}

func (r *TagRepository) GetAll(ctx context.Context) ([]model.Tag, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, system FROM tags ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.System); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func (r *TagRepository) GetByID(ctx context.Context, id pgtype.UUID) (model.Tag, error) {
	query := `SELECT id, name, system FROM tags WHERE id = $1`
	var tag model.Tag
	err := r.pool.QueryRow(ctx, query, id).Scan(&tag.ID, &tag.Name, &tag.System)
	if err != nil {
		return model.Tag{}, err
	}
	return tag, nil
}

func (r *TagRepository) GetSystemTags(ctx context.Context) ([]model.Tag, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, system FROM tags WHERE system = true`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.System); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func (r *TagRepository) AddTagToTask(ctx context.Context, taskID, tagID pgtype.UUID) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO task_tags (task_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		taskID, tagID)
	return err
}

func (r *TagRepository) RemoveTagFromTask(ctx context.Context, taskID, tagID pgtype.UUID) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM task_tags WHERE task_id = $1 AND tag_id = $2`,
		taskID, tagID)
	return err
}

func (r *TagRepository) GetTagsForTask(ctx context.Context, taskID pgtype.UUID) ([]model.Tag, error) {
	query := `
		SELECT t.id, t.name, t.system FROM tags t
		JOIN task_tags tt ON tt.tag_id = t.id
		WHERE tt.task_id = $1
	`
	rows, err := r.pool.Query(ctx, query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.System); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func (r *TagRepository) Delete(ctx context.Context, id pgtype.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM tags WHERE id = $1 AND system = false`, id)
	return err
}
