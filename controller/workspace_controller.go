package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wahyujatirestu/task-management-server/dto"
	"github.com/wahyujatirestu/task-management-server/service"
)

type WorkspaceController struct {
	wc service.WorkspaceService
}

func NewWorkspaceController(wc service.WorkspaceService) *WorkspaceController {
	return &WorkspaceController{wc: wc}
}

func (c *WorkspaceController) Create(ctx *gin.Context) {
	var req dto.CreateWorkspaceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := validator.New().Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	currentUserID := ctx.GetString("userId") // ambil dari middleware
	res, err := c.wc.Create(ctx.Request.Context(), req, currentUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "workspace created", "workspace": res})
}

func (c *WorkspaceController) FindByID(ctx *gin.Context) {
	id := ctx.Param("id")
	res, err := c.wc.GetByIDWithMembers(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if res == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"workspace": res})
}

func (c *WorkspaceController) FindAll(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	res, err := c.wc.GetAll(ctx.Request.Context(), page, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"workspaces": res})
}

func (c *WorkspaceController) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	var req dto.UpdateWorkspaceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := validator.New().Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	currentUserID := ctx.GetString("userId")
	res, err := c.wc.Update(ctx.Request.Context(), id, &req, currentUserID)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "workspace updated", "workspace": res})
}

func (c *WorkspaceController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	currentUserID := ctx.GetString("userId")
	if err := c.wc.Delete(ctx.Request.Context(), id, currentUserID); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "workspace deleted"})
}

func (c *WorkspaceController) AddMember(ctx *gin.Context) {
	workspaceId := ctx.Param("id")
	var req dto.AddMemberRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := validator.New().Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	currentUserID := ctx.GetString("userId")
	mem, err := c.wc.AddMember(ctx.Request.Context(), workspaceId, req, currentUserID)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "member added", "member": mem})
}

func (c *WorkspaceController) RemoveMember(ctx *gin.Context) {
	workspaceId := ctx.Param("id")
	memberId := ctx.Param("memberId")
	currentUserID := ctx.GetString("userId")
	if err := c.wc.RemoveMember(ctx.Request.Context(), workspaceId, memberId, currentUserID); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "member removed"})
}

func (c *WorkspaceController) UpdateMemberAccess(ctx *gin.Context) {
	workspaceId := ctx.Param("id")
	memberId := ctx.Param("memberId")
	var req dto.UpdateMemberAccessRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := validator.New().Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	currentUserID := ctx.GetString("userId")
	if err := c.wc.UpdateMemberAccess(ctx.Request.Context(), workspaceId, memberId, req, currentUserID); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "member access updated"})
}

func (c *WorkspaceController) ResetInviteCode(ctx *gin.Context) {
	workspaceId := ctx.Param("id")
	currentUserID := ctx.GetString("userId")
	if err := c.wc.ResetInviteCode(ctx.Request.Context(), workspaceId, currentUserID); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "invite code reset"})
}

func (c *WorkspaceController) UpdateProjectAccess(ctx *gin.Context) {
	workspaceId := ctx.Param("id")
	memberId := ctx.Param("memberId")
	var req dto.UpdateProjectAccessRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := validator.New().Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	currentUserID := ctx.GetString("userId")
	if err := c.wc.UpdateProjectAccess(ctx.Request.Context(), workspaceId, memberId, req.ProjectIDs, currentUserID); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "project access updated"})
}
