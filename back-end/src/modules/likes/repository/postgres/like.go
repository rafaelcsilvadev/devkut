// Package postgres implements the likes repositories over PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"devkurt/back-end/src/modules/likes/model"
	"devkurt/back-end/src/modules/likes/repository"
	"devkurt/back-end/src/shared/apperr"
)

var _ repository.LikeRepository = (*LikeRepository)(nil)

const foreignKeyViolation = "23503"

// LikeRepository stores likes in the likes table.
type LikeRepository struct {
	pool *pgxpool.Pool
}

func NewLikeRepository(pool *pgxpool.Pool) *LikeRepository {
	return &LikeRepository{pool: pool}
}

func (r *LikeRepository) Add(ctx context.Context, userID, postID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO likes (user_id, post_id) VALUES ($1, $2) ON CONFLICT (user_id, post_id) DO NOTHING`,
		userID, postID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation && pgErr.ConstraintName == "likes_post_id_fkey" {
		return apperr.ErrPostNotFound
	}
	if err != nil {
		return fmt.Errorf("insert like: %w", err)
	}
	return nil
}

func (r *LikeRepository) Remove(ctx context.Context, userID, postID uuid.UUID) error {
	if _, err := r.pool.Exec(ctx,
		`DELETE FROM likes WHERE user_id = $1 AND post_id = $2`, userID, postID); err != nil {
		return fmt.Errorf("delete like: %w", err)
	}
	return nil
}

func (r *LikeRepository) State(ctx context.Context, userID, postID uuid.UUID) (model.LikeState, error) {
	var s model.LikeState
	err := r.pool.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM likes l WHERE l.post_id = p.id),
		        EXISTS (SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = $1)
		 FROM posts p WHERE p.id = $2`, userID, postID).Scan(&s.LikeCount, &s.LikedByMe)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.LikeState{}, apperr.ErrPostNotFound
	}
	if err != nil {
		return model.LikeState{}, fmt.Errorf("select like state: %w", err)
	}
	return s, nil
}
