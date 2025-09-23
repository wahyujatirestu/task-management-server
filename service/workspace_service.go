package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wahyujatirestu/task-management-server/dto"
	"github.com/wahyujatirestu/task-management-server/model"
	"github.com/wahyujatirestu/task-management-server/repository"
)

type WorkspaceService interface {
	Create(ctx context.Context, req dto.CreateWorkspaceRequest, currentUserID string) (*dto.WorkspaceResponse, error)
	GetAll(ctx context.Context, page, limit int) (*dto.PaginatedWorkspaceResponse, error)
	GetByIDWithMembers(ctx context.Context, id string) (*dto.WorkspaceWithMembersResponse, error)
	Update(ctx context.Context, workspaceId string, req *dto.UpdateWorkspaceRequest, currentUserID string) (*dto.WorkspaceResponse, error)
	ResetInviteCode(ctx context.Context, workspaceId, currentUserID string) error
	Delete(ctx context.Context, workspaceId, currentUserID string) error
	AddMember(ctx context.Context, workspaceId string, req dto.AddMemberRequest, currentUserID string) (*dto.MemberResponse, error)
	RemoveMember(ctx context.Context, workspaceId, workspaceMemberId, currentUserID string) error
	UpdateMemberAccess(ctx context.Context, workspaceId, workspaceMemberId string, req dto.UpdateMemberAccessRequest, currentUserID string) error
	UpdateProjectAccess(ctx context.Context, workspaceId, workspaceMemberId string, projectIDs []string, currentUserID string) error
}

type workspaceService struct {
	repo            repository.WorkspaceRepository
	memberRepo      repository.WorkspaceMemberRepository
	projectAccessRepo repository.ProjectAccessRepository
}

func NewWorkspaceService(r repository.WorkspaceRepository, mr repository.WorkspaceMemberRepository, par repository.ProjectAccessRepository) WorkspaceService {
	return &workspaceService{repo: r, memberRepo: mr, projectAccessRepo: par}
}

func (s *workspaceService) Create(ctx context.Context, req dto.CreateWorkspaceRequest, currentUserID string) (*dto.WorkspaceResponse, error) {
	now := time.Now()
	workspaceID := uuid.NewString()
	invite := uuid.NewString()

	ws := &model.Workspace{
		ID:          workspaceID,
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     currentUserID, // use currentUserID (auth)
		InviteCode:  invite,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	member := &model.WorkspaceMember{
		ID:          uuid.NewString(),
		WorkspaceID: workspaceID,
		UserID:      currentUserID,
		AccessLevel: "OWNER",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// repository will run transaction create both
	if err := s.repo.CreateWithMember(ctx, ws, member); err != nil {
		return nil, err
	}

	resp := &dto.WorkspaceResponse{
		ID:          ws.ID,
		Name:        ws.Name,
		Description: ws.Description,
		OwnerID:     &ws.OwnerID,
		InviteCode:  ws.InviteCode,
		CreatedAt:   ws.CreatedAt,
		UpdatedAt:   ws.UpdatedAt,
	}
	return resp, nil
}

func (s *workspaceService) GetAll(ctx context.Context, page, limit int) (*dto.PaginatedWorkspaceResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	ws, total, err := s.repo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*dto.WorkspaceResponse
	for _, w := range ws {
		resp := &dto.WorkspaceResponse{
			ID:          w.ID,
			Name:        w.Name,
			Description: w.Description,
			OwnerID:     &w.OwnerID,
			InviteCode:  w.InviteCode,
			CreatedAt:   w.CreatedAt,
			UpdatedAt:   w.UpdatedAt,
		}
		responses = append(responses, resp)
	}

	meta := dto.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: (total + limit - 1) / limit,
	}

	return &dto.PaginatedWorkspaceResponse{Data: responses, Meta: meta}, nil
}

func (s *workspaceService) GetByIDWithMembers(ctx context.Context, id string) (*dto.WorkspaceWithMembersResponse, error) {
	ws, members, err := s.repo.GetByIDWithMembers(ctx, id)
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, nil
	}

	wsResp := dto.WorkspaceResponse{
		ID:          ws.ID,
		Name:        ws.Name,
		Description: ws.Description,
		OwnerID:     &ws.OwnerID,
		InviteCode:  ws.InviteCode,
		CreatedAt:   ws.CreatedAt,
		UpdatedAt:   ws.UpdatedAt,
	}

	var memResp []dto.MemberResponse
	for _, m := range members {
		memResp = append(memResp, dto.MemberResponse{
			ID:          m.ID,
			UserID:      m.UserID,
			UserName:    m.UserName,
			UserEmail:   m.UserEmail,
			AccessLevel: m.AccessLevel,
			CreatedAt:   m.CreatedAt,
			UpdatedAt:   m.UpdatedAt,
		})
	}

	return &dto.WorkspaceWithMembersResponse{
		Workspace: wsResp,
		Members:   memResp,
	}, nil
}

func (s *workspaceService) Update(ctx context.Context, workspaceId string, req *dto.UpdateWorkspaceRequest, currentUserID string) (*dto.WorkspaceResponse, error) {
	// check membership
	member, err := s.memberRepo.GetByUserAndWorkspace(ctx, currentUserID, workspaceId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, errors.New("you are not a member of this workspace")
	}

	// apply updates
	now := time.Now()
	w, err := s.repo.GetByID(ctx, workspaceId)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errors.New("workspace not found")
	}
	if req.Name != nil {
		w.Name = *req.Name
	}
	if req.Description != nil {
		w.Description = *req.Description
	}
	w.UpdatedAt = now

	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}

	return &dto.WorkspaceResponse{
		ID:          w.ID,
		Name:        w.Name,
		Description: w.Description,
		OwnerID:     &w.OwnerID,
		InviteCode:  w.InviteCode,
		CreatedAt:   w.CreatedAt,
		UpdatedAt:   w.UpdatedAt,
	}, nil
}

func (s *workspaceService) ResetInviteCode(ctx context.Context, workspaceId, currentUserID string) error {
	member, err := s.memberRepo.GetByUserAndWorkspace(ctx, currentUserID, workspaceId)
	if err != nil {
		return err
	}
	if member == nil {
		return errors.New("you are not a member of this workspace")
	}

	newCode := uuid.NewString()
	return s.repo.ResetInviteCode(ctx, workspaceId, newCode)
}

func (s *workspaceService) Delete(ctx context.Context, workspaceId, currentUserID string) error {
	member, err := s.memberRepo.GetByUserAndWorkspace(ctx, currentUserID, workspaceId)
	if err != nil {
		return err
	}
	if member == nil {
		return errors.New("you are not a member of this workspace")
	}
	if member.AccessLevel != "OWNER" {
		return errors.New("only owner can delete workspace")
	}
	return s.repo.Delete(ctx, workspaceId)
}

func (s *workspaceService) AddMember(ctx context.Context, workspaceId string, req dto.AddMemberRequest, currentUserID string) (*dto.MemberResponse, error) {
	// only owner can add
	actor, err := s.memberRepo.GetByUserAndWorkspace(ctx, currentUserID, workspaceId)
	if err != nil {
		return nil, err
	}
	if actor == nil || actor.AccessLevel != "OWNER" {
		return nil, errors.New("you do not have permission to add member")
	}

	// create member
	now := time.Now()
	member := &model.WorkspaceMember{
		ID:          uuid.NewString(),
		WorkspaceID: workspaceId,
		UserID:      req.UserID,
		AccessLevel: req.AccessLevel,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.memberRepo.Create(ctx, member); err != nil {
		return nil, err
	}

	return &dto.MemberResponse{
		ID:          member.ID,
		UserID:      member.UserID,
		AccessLevel: member.AccessLevel,
		CreatedAt:   member.CreatedAt,
		UpdatedAt:   member.UpdatedAt,
	}, nil
}

func (s *workspaceService) RemoveMember(ctx context.Context, workspaceId, workspaceMemberId, currentUserID string) error {
	actor, err := s.memberRepo.GetByUserAndWorkspace(ctx, currentUserID, workspaceId)
	if err != nil {
		return err
	}
	if actor == nil || actor.AccessLevel != "OWNER" {
		return errors.New("you do not have permission to remove member")
	}

	// ensure not removing last owner
	toRemove, err := s.memberRepo.GetByID(ctx, workspaceMemberId)
	if err != nil {
		return err
	}
	if toRemove == nil {
		return errors.New("member not found")
	}

	if toRemove.AccessLevel == "OWNER" {
		count, err := s.memberRepo.CountOwners(ctx, workspaceId)
		if err != nil {
			return err
		}
		if count <= 1 {
			return errors.New("you cannot remove the last owner from the workspace")
		}
	}

	// actual delete
	return s.memberRepo.Delete(ctx, workspaceMemberId)
}

func (s *workspaceService) UpdateMemberAccess(ctx context.Context, workspaceId, workspaceMemberId string, req dto.UpdateMemberAccessRequest, currentUserID string) error {
	actor, err := s.memberRepo.GetByUserAndWorkspace(ctx, currentUserID, workspaceId)
	if err != nil {
		return err
	}
	if actor == nil || actor.AccessLevel != "OWNER" {
		return errors.New("you do not have permission to update member access")
	}

	return s.memberRepo.UpdateAccessLevel(ctx, workspaceMemberId, req.AccessLevel)
}

func (s *workspaceService) UpdateProjectAccess(ctx context.Context, workspaceId, workspaceMemberId string, projectIDs []string, currentUserID string) error {
	actor, err := s.memberRepo.GetByUserAndWorkspace(ctx, currentUserID, workspaceId)
	if err != nil {
		return err
	}
	if actor == nil || actor.AccessLevel != "OWNER" {
		return errors.New("you do not have permission to update project access")
	}

	oldAccess, err := s.projectAccessRepo.FindByWorkspaceMember(ctx, workspaceMemberId)
	if err != nil {
		return err
	}

	// Determine delete list (old that not in projectIDs OR hasAccess=false)
	var toDeleteIDs []string
	for _, o := range oldAccess {
		keep := false
		for _, p := range projectIDs {
			if o.ProjectID == p && o.HasAccess {
				keep = true
				break
			}
		}
		if !keep {
			toDeleteIDs = append(toDeleteIDs, o.ID)
		}
	}

	if len(toDeleteIDs) > 0 {
		if err := s.projectAccessRepo.DeleteManyByIDs(ctx, toDeleteIDs); err != nil {
			return err
		}
	}

	// Determine add list
	var toAdd []*model.ProjectAccess
	existingMap := make(map[string]bool)
	for _, o := range oldAccess {
		if o.HasAccess {
			existingMap[o.ProjectID] = true
		}
	}
	now := time.Now()
	for _, pid := range projectIDs {
		if !existingMap[pid] {
			toAdd = append(toAdd, &model.ProjectAccess{
				ID:                uuid.NewString(),
				WorkspaceMemberID: workspaceMemberId,
				ProjectID:         pid,
				HasAccess:         true,
				CreatedAt:         now,
				UpdatedAt:         now,
			})
		}
	}

	if len(toAdd) > 0 {
		if err := s.projectAccessRepo.CreateMany(ctx, toAdd); err != nil {
			return err
		}
	}

	return nil
}
