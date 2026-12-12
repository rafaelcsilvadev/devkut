// Package postgres implements the posts repositories over PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"devkurt/back-end/src/modules/posts/model"
	"devkurt/back-end/src/modules/posts/repository"
	"devkurt/back-end/src/shared/apperr"
)

var _ repository.PostRepository = (*PostRepository)(nil)

const viewSelect = `
SELECT p.id, p.text, p.created_at, u.id, u.username,
       (SELECT count(*) FROM likes l WHERE l.post_id = p.id) AS like_count,
       EXISTS (SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = $1) AS liked_by_me
FROM posts p JOIN users u ON u.id = p.author_id`

// PostRepository stores posts in the posts table.
type PostRepository struct {
	pool *pgxpool.Pool
}

func NewPostRepository(pool *pgxpool.Pool) *PostRepository {
	return &PostRepository{pool: pool}
}

func (r *PostRepository) Create(ctx context.Context, p model.Post) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO posts (id, author_id, text, created_at) VALUES ($1, $2, $3, $4)`,
		p.ID, p.AuthorID, p.Text, p.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert post: %w", err)
	}
	return nil
}

func (r *PostRepository) GetView(ctx context.Context, postID, viewerID uuid.UUID) (model.PostView, error) {
	row := r.pool.QueryRow(ctx, viewSelect+` WHERE p.id = $2`, viewerID, postID)
	v, err := scanView(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.PostView{}, apperr.ErrPostNotFound
	}
	if err != nil {
		return model.PostView{}, fmt.Errorf("select post: %w", err)
	}
	return v, nil
}

func (r *PostRepository) Feed(ctx context.Context, viewerID uuid.UUID, after *model.FeedCursor, limit int) ([]model.PostView, error) {
	var rows pgx.Rows
	var err error
	const order = ` ORDER BY p.created_at DESC, p.id DESC LIMIT `
	if after == nil {
		rows, err = r.pool.Query(ctx, viewSelect+order+`$2`, viewerID, limit)
	} else {
		rows, err = r.pool.Query(ctx,
			viewSelect+` WHERE (p.created_at, p.id) < ($2, $3)`+order+`$4`,
			viewerID, after.CreatedAt, after.ID, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("select feed: %w", err)
	}
	defer rows.Close()

	views := []model.PostView{}
	for rows.Next() {
		v, err := scanView(rows)
		if err != nil {
			return nil, fmt.Errorf("scan feed: %w", err)
		}
		views = append(views, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read feed: %w", err)
	}
	return views, nil
}

func scanView(row pgx.Row) (model.PostView, error) {
	var v model.PostView
	err := row.Scan(&v.ID, &v.Text, &v.CreatedAt, &v.Author.ID, &v.Author.Username, &v.LikeCount, &v.LikedByMe)
	return v, err
}
