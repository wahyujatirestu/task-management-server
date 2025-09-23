package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/wahyujatirestu/task-management-server/model"
)

type WorkspaceMemberRepository interface {
	Create(ctx context.Context, member *model.WorkspaceMember) error
	GetByUserAndWorkspace(ctx context.Context, userId, workspaceId string) (*model.WorkspaceMember, error)
	GetByID(ctx context.Context, id string) (*model.WorkspaceMember, error)
	Delete(ctx context.Context, id string) error
	UpdateAccessLevel(ctx context.Context, id, accessLevel string) error
	CountOwners(ctx context.Context, workspaceId string) (int, error)
	GetMembersByWorkspace(ctx context.Context, workspaceId string) ([]*model.WorkspaceMember, error)
}

type workspaceMemberRepo struct {
	db *sqlx.DB
}

func NewWorkspaceMemberRepository(db *sqlx.DB) WorkspaceMemberRepository {
	return &workspaceMemberRepo{db: db}
}

func (r *workspaceMemberRepo) Create(ctx context.Context, member *model.WorkspaceMember) error {
	query := `
		INSERT INTO "WorkspaceMember" (id, "workspaceId", "userId", "accessLevel", "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query, member.ID, member.WorkspaceID, member.UserID, member.AccessLevel, member.CreatedAt, member.UpdatedAt)
	return err
}

func (r *workspaceMemberRepo) GetByUserAndWorkspace(ctx context.Context, userId, workspaceId string) (*model.WorkspaceMember, error) {
	var m model.WorkspaceMember
	query := `
		SELECT id, "workspaceId", "userId", "accessLevel", "createdAt", "updatedAt"
		FROM "WorkspaceMember"
		WHERE "userId" = $1 AND "workspaceId" = $2
	`
	if err := r.db.GetContext(ctx, &m, query, userId, workspaceId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *workspaceMemberRepo) GetByID(ctx context.Context, id string) (*model.WorkspaceMember, error) {
	var m model.WorkspaceMember
	query := `SELECT id, "workspaceId", "userId", "accessLevel", "createdAt", "updatedAt" FROM "WorkspaceMember" WHERE id = $1`
	if err := r.db.GetContext(ctx, &m, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *workspaceMemberRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM "WorkspaceMember" WHERE id = $1`, id)
	return err
}

func (r *workspaceMemberRepo) UpdateAccessLevel(ctx context.Context, id, accessLevel string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE "WorkspaceMember" SET "accessLevel" = $1, "updatedAt" = $2 WHERE id = $3`, accessLevel, time.Now(), id)
	return err
}

func (r *workspaceMemberRepo) CountOwners(ctx context.Context, workspaceId string) (int, error) {
	var cnt int
	q := `SELECT COUNT(*) FROM "WorkspaceMember" WHERE "workspaceId" = $1 AND "accessLevel" = 'OWNER'`
	if err := r.db.GetContext(ctx, &cnt, q, workspaceId); err != nil {
		return 0, err
	}
	return cnt, nil
}

func (r *workspaceMemberRepo) GetMembersByWorkspace(ctx context.Context, workspaceId string) ([]*model.WorkspaceMember, error) {
	var list []*model.WorkspaceMember
	q := `SELECT id, "workspaceId", "userId", "accessLevel", "createdAt", "updatedAt" FROM "WorkspaceMember" WHERE "workspaceId" = $1 ORDER BY createdAt DESC`
	if err := r.db.SelectContext(ctx, &list, q, workspaceId); err != nil {
		return nil, err
	}
	return list, nil
}
