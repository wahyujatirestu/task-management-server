package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/wahyujatirestu/task-management-server/model"
)

type UserProviderRepository interface {
	Create(ctx context.Context, up *model.UserProvider) error
	FindByProvider(ctx context.Context, provider, providerID string) (*model.UserProvider, error)
	FindByUserID(ctx context.Context, userID string) ([]model.UserProvider, error)
	Delete(ctx context.Context, id string) error
}

type userProviderRepo struct {
	db *sqlx.DB
}

func NewUserProviderRepository(db *sqlx.DB) UserProviderRepository {
	return &userProviderRepo{db: db}
}

// Create
func (r *userProviderRepo) Create(ctx context.Context, up *model.UserProvider) error {
	query := `
		INSERT INTO "UserProvider" (user_id, provider, provider_id)
		VALUES (:user_id, :provider, :provider_id)
		RETURNING id, created_at, updated_at
	`
	stmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	return stmt.QueryRowxContext(ctx, up).Scan(&up.ID, &up.CreatedAt, &up.UpdatedAt)
}

// FindByProvider
func (r *userProviderRepo) FindByProvider(ctx context.Context, provider, providerID string) (*model.UserProvider, error) {
	query := `SELECT * FROM "UserProvider" WHERE provider = $1 AND provider_id = $2`
	var up model.UserProvider
	err := r.db.GetContext(ctx, &up, query, provider, providerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &up, nil
}

// FindByUserID
func (r *userProviderRepo) FindByUserID(ctx context.Context, userID string) ([]model.UserProvider, error) {
	query := `SELECT * FROM "UserProvider" WHERE user_id = $1`
	var ups []model.UserProvider
	err := r.db.SelectContext(ctx, &ups, query, userID)
	if err != nil {
		return nil, err
	}
	return ups, nil
}

// Delete
func (r *userProviderRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM "UserProvider" WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("no rows deleted")
	}
	return nil
}
