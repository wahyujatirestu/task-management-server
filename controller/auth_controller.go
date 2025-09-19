package controller

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/wahyujatirestu/task-management-server/dto"
	"github.com/wahyujatirestu/task-management-server/model"
	"github.com/wahyujatirestu/task-management-server/service"
)

type AuthController struct {
	authService service.AuthService
	userService service.UserService
}

func NewAuthController(authSvc service.AuthService, userSvc service.UserService) *AuthController {
	return &AuthController{authService: authSvc, userService: userSvc}
}

// POST /auth/signup
func (c *AuthController) Signup(ctx *gin.Context) {
	var validate = validator.New()
	var req dto.SignupRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := c.authService.Signup(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, res)
}

// POST /auth/login
func (c *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := c.authService.Login(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// POST /auth/login/:provider (Google, GitHub, dll)
func (c *AuthController) LoginOAuth(ctx *gin.Context) {
	provider := ctx.Param("provider")

	var body struct {
		Token string `json:"token"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil || body.Token == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid oauth token"})
		return
	}

	res, err := c.authService.LoginOAuth(ctx, provider, body.Token)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// POST /auth/refresh
func (c *AuthController) Refresh(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := c.authService.Refresh(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// POST /auth/logout
func (c *AuthController) Logout(ctx *gin.Context) {
	var body struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil || body.RefreshToken == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "refresh token required"})
		return
	}

	if err := c.authService.Logout(ctx, body.RefreshToken); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "logout success"})
}


// AuthController.go
func (c *AuthController) Me(ctx *gin.Context) {
	fmt.Printf("[DEBUG] userService: %+v\n", c.userService)
    userRaw, exists := ctx.Get("user")
    if !exists || userRaw == nil {
        ctx.JSON(401, gin.H{
            "status": 401,
            "error":  "unauthorized",
        })
        return
    }

    currentUser, ok := userRaw.(*model.User)
    if !ok || currentUser == nil {
        ctx.JSON(401, gin.H{
            "status": 401,
            "error":  "unauthorized",
        })
        return
    }

    if currentUser.ID == "" { // ID kosong → token mungkin rusak
        ctx.JSON(401, gin.H{"error": "unauthorized: missing user id"})
        return
    }

    user, err := c.userService.GetUserByID(ctx.Request.Context(), currentUser.ID)

    if err != nil || user == nil {
        ctx.JSON(404, gin.H{
            "status": 404,
            "error":  "user not found",
        })
        return
    }

    ctx.JSON(200, gin.H{
        "status":  200,
        "data":    user,
        "message": "User retrieved successfully",
    })
}


func (c *AuthController	) ChangePassword(ctx *gin.Context) {
	userRaw, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	
	user := userRaw.(model.User)

	paramID := ctx.Param("id")
	if user.ID != paramID {
		ctx.JSON(403, gin.H{
			"status": 403,
			"error": "you can only change your own password"})
		return
	}
	var req dto.ChangePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uid, err := uuid.Parse(paramID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.authService.ChangePassword(ctx.Request.Context(), uid.String(), req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "password changed successfully"})
}