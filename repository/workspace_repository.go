package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/wahyujatirestu/task-management-server/model"
)

type WorkspaceRepository interface {
	CreateWithMember(ctx context.Context, workspace *model.Workspace, member *model.WorkspaceMember) error
	GetAll(ctx context.Context, limit, offset int) ([]*model.Workspace, int, error)
	GetByID(ctx context.Context, id string) (*model.Workspace, error)
	GetByIDWithMembers(ctx context.Context, id string) (*model.Workspace, []*model.WorkspaceMemberWithUser, error)
	Update(ctx context.Context, workspace *model.Workspace) error
	ResetInviteCode(ctx context.Context, id, inviteCode string) error
	Delete(ctx context.Context, id string) error
}

type workspaceRepo struct {
	db *sqlx.DB
}

func NewWorkspaceRepository(db *sqlx.DB) WorkspaceRepository {
	return &workspaceRepo{db: db}
}

func (r *workspaceRepo) CreateWithMember(ctx context.Context, workspace *model.Workspace, member *model.WorkspaceMember) error {
	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	queryW := `
		INSERT INTO "Workspace" (id, name, description, "ownerId", "inviteCode", "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, description, "ownerId", "inviteCode", "createdAt", "updatedAt"
	`
	if err := tx.GetContext(ctx, workspace, queryW,
		workspace.ID, workspace.Name, workspace.Description, workspace.OwnerID, workspace.InviteCode, workspace.CreatedAt, workspace.UpdatedAt); err != nil {
		tx.Rollback()
		return err
	}

	queryM := `
		INSERT INTO "WorkspaceMember" (id, "workspaceId", "userId", "accessLevel", "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.ExecContext(ctx, queryM, member.ID, member.WorkspaceID, member.UserID, member.AccessLevel, member.CreatedAt, member.UpdatedAt); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *workspaceRepo) GetAll(ctx context.Context, limit, offset int) ([]*model.Workspace, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM "Workspace"`); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, name, description, "ownerId", "inviteCode", "createdAt", "updatedAt"
		FROM "Workspace"
		ORDER BY "createdAt" DESC
		LIMIT $1 OFFSET $2
	`
	var workspaces []*model.Workspace
	if err := r.db.SelectContext(ctx, &workspaces, query, limit, offset); err != nil {
		return nil, 0, err
	}
	return workspaces, total, nil
}

func (r *workspaceRepo) GetByID(ctx context.Context, id string) (*model.Workspace, error) {
	var w model.Workspace
	query := `
		SELECT id, name, description, "ownerId", "inviteCode", "createdAt", "updatedAt"
		FROM "Workspace"
		WHERE id = $1
	`
	if err := r.db.GetContext(ctx, &w, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

func (r *workspaceRepo) GetByIDWithMembers(ctx context.Context, id string) (*model.Workspace, []*model.WorkspaceMemberWithUser, error) {
	w, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if w == nil {
		return nil, nil, nil
	}

	// join to user table for basic user info (name/email)
	membersQuery := `
		SELECT wm.id, wm."workspaceId", wm."userId", wm."accessLevel", wm."createdAt", wm."updatedAt",
		       u.name as user_name, u.email as user_email
		FROM "WorkspaceMember" wm
		LEFT JOIN "User" u ON u.id = wm."userId"
		WHERE wm."workspaceId" = $1
		ORDER BY wm."createdAt" DESC
	`
	var members []*model.WorkspaceMemberWithUser
	if err := r.db.SelectContext(ctx, &members, membersQuery, id); err != nil {
		return nil, nil, err
	}
	return w, members, nil
}

func (r *workspaceRepo) Update(ctx context.Context, workspace *model.Workspace) error {
	query := `
		UPDATE "Workspace"
		SET name = $1, description = $2, "updatedAt" = $3
		WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query, workspace.Name, workspace.Description, workspace.UpdatedAt, workspace.ID)
	return err
}

func (r *workspaceRepo) ResetInviteCode(ctx context.Context, id, inviteCode string) error {
	query := `UPDATE "Workspace" SET "inviteCode" = $1, "updatedAt" = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, inviteCode, time.Now(), id)
	return err
}

func (r *workspaceRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM "Workspace" WHERE id = $1`, id)
	return err
}
