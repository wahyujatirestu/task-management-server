package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wahyujatirestu/task-management-server/dto"
	"github.com/wahyujatirestu/task-management-server/service"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(userSvc service.UserService) *UserController {
	return &UserController{userService: userSvc}
}

// GET /users (list with search + pagination)
func (c *UserController) FindAll(ctx *gin.Context) {
	pageStr := ctx.DefaultQuery("page", "1")
    limitStr := ctx.DefaultQuery("limit", "20")

    page, err := strconv.Atoi(pageStr)
    if err != nil {
        page = 1
    }

    limit, err := strconv.Atoi(limitStr)
    if err != nil {
        limit = 20
    }

    search := ctx.DefaultQuery("search", "")

    users, pagination, err := c.userService.ListUsers(ctx.Request.Context(), search, page, limit)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "data":  users,
        "total": pagination,
    })
}

// GET /users/:id
func (c *UserController) FindByID(ctx *gin.Context) {
	id := ctx.Param("id")
	res, err := c.userService.GetUserByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, res)
}

// PUT /users/:id (for onboarding update)
func (c *UserController) Update(ctx *gin.Context) {
	var validate = validator.New()
	
	id := ctx.Param("id")

	var req dto.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := c.userService.UpdateUserProfile(ctx, id, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// DELETE /users/:id
func (c *UserController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.userService.DeleteUser(ctx, id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "user deleted"})
}
