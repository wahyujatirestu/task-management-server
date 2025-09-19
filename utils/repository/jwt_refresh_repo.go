package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/wahyujatirestu/task-management-server/utils/model"
)

type RefreshTokenRepository interface {
	Save(ctx context.Context, token *model.RefreshToken) error
	FindByToken(ctx context.Context, token string) (*model.RefreshToken, error)
	RevokeById(ctx context.Context, id uuid.UUID, revokedAt time.Time) error
	RevokeByToken(ctx context.Context, token string, revokedAt time.Time) error
	DeleteByToken(ctx context.Context, token string) error
	DeleteById(ctx context.Context, userID uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}

type refreshTokenRepository struct {
	db *sqlx.DB
}

func NewRefreshTokenRepository(db *sqlx.DB) RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Save(ctx context.Context, token *model.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (
			id, user_id, token, created_at, expires_at, revoked, revoked_at, replaced_by_token, updated_at
		) VALUES (
			:id, :user_id, :token, :created_at, :expires_at, :revoked, :revoked_at, :replaced_by_token, :updated_at
		)
	`
	_, err := r.db.NamedExecContext(ctx, query, token)
	return err
}

func (r *refreshTokenRepository) FindByToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	var t model.RefreshToken
	query := `
		SELECT 
			id, user_id, token, created_at, expires_at, revoked, revoked_at, replaced_by_token, updated_at
		FROM refresh_tokens
		WHERE token = $1
	`
	err := r.db.GetContext(ctx, &t, query, token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *refreshTokenRepository) RevokeById(ctx context.Context, id uuid.UUID, revokedAt time.Time) error {
	query := `
		UPDATE refresh_tokens
		SET revoked = TRUE, revoked_at = $2, updated_at = $3
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id, revokedAt, revokedAt)
	return err
}

func (r *refreshTokenRepository) RevokeByToken(ctx context.Context, token string, revokedAt time.Time) error {
	query := `
		UPDATE refresh_tokens
		SET revoked = TRUE, revoked_at = $2, updated_at = $3
		WHERE token = $1
	`
	_, err := r.db.ExecContext(ctx, query, token, revokedAt, revokedAt)
	return err
}

func (r *refreshTokenRepository) DeleteByToken(ctx context.Context, token string) error {
	query := `DELETE FROM refresh_tokens WHERE token = $1`
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}

func (r *refreshTokenRepository) DeleteById(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}

func (r *refreshTokenRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at < now()`
	_, err := r.db.ExecContext(ctx, query)
	return err
}
