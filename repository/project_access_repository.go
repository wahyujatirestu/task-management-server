package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/wahyujatirestu/task-management-server/model"
)

type ProjectAccessRepository interface {
	FindByWorkspaceMember(ctx context.Context, workspaceMemberId string) ([]*model.ProjectAccess, error)
	DeleteManyByIDs(ctx context.Context, ids []string) error
	CreateMany(ctx context.Context, entries []*model.ProjectAccess) error
}

type projectAccessRepo struct {
	db *sqlx.DB
}

func NewProjectAccessRepository(db *sqlx.DB) ProjectAccessRepository {
	return &projectAccessRepo{db: db}
}

func (r *projectAccessRepo) FindByWorkspaceMember(ctx context.Context, workspaceMemberId string) ([]*model.ProjectAccess, error) {
	var list []*model.ProjectAccess
	q := `SELECT id, "workspaceMemberId", "projectId", "hasAccess", "createdAt", "updatedAt" FROM "ProjectAccess" WHERE "workspaceMemberId" = $1`
	if err := r.db.SelectContext(ctx, &list, q, workspaceMemberId); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *projectAccessRepo) DeleteManyByIDs(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	// using sqlx.In
	query, args, err := sqlx.In(`DELETE FROM "ProjectAccess" WHERE id IN (?)`, ids)
	if err != nil {
		return err
	}
	query = r.db.Rebind(query)
	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *projectAccessRepo) CreateMany(ctx context.Context, entries []*model.ProjectAccess) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	q := `INSERT INTO "ProjectAccess" (id, "workspaceMemberId", "projectId", "hasAccess", "createdAt", "updatedAt") VALUES ($1, $2, $3, $4, $5, $6)`
	for _, e := range entries {
		if _, err := tx.ExecContext(ctx, q, e.ID, e.WorkspaceMemberID, e.ProjectID, e.HasAccess, e.CreatedAt, e.UpdatedAt); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}
