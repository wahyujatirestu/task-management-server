package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/wahyujatirestu/task-management-server/config"
	"github.com/wahyujatirestu/task-management-server/dto"
	"github.com/wahyujatirestu/task-management-server/model"
	"github.com/wahyujatirestu/task-management-server/service"
	serv "github.com/wahyujatirestu/task-management-server/utils/service"
)

type AuthController struct {
	authService service.AuthService
	userService service.UserService
	oauthCfg    config.OAuthConfig
	jwtServ		serv.JWTService
}

func NewAuthController(authSvc service.AuthService, userSvc service.UserService, oauthCfg config.OAuthConfig, jwtServ serv.JWTService) *AuthController {
	return &AuthController{authService: authSvc, userService: userSvc, oauthCfg: oauthCfg, jwtServ: jwtServ}
}

// POST /auth/signup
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

	// Daftarin user
	res, err := c.authService.Signup(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// === generate access_token ===
	userUUID, err := uuid.Parse(res.ID) // pastikan res.ID = userID string
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user id"})
		return
	}

	token, err := c.jwtServ.GenerateAccessToken(userUUID, res.SystemRole)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// === set cookie biar FE bisa baca ===
	// pakai nama "access_token" karena itu yang dicek di userRequired()
	ctx.SetCookie(
		"access_token",
		token,
		3600,             // 1 jam
		"/",
		"",      // sesuaikan kalau udah deploy
		false,            // secure = true kalau pakai https
		true,             // httpOnly
	)

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "signup success",
		"user":    res,
	})
}


// POST /auth/login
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

    // === generate JWT access token ===
    userUUID, err := uuid.Parse(res.ID) // pastikan res.ID itu userID
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user id"})
        return
    }

    accessToken, err := c.jwtServ.GenerateAccessToken(userUUID, res.SystemRole)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
        return
    }

    refreshToken, err := c.jwtServ.GenerateRefreshToken(ctx, userUUID)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
        return
    }   

    ctx.SetSameSite(http.SameSiteLaxMode)

    // === set cookie supaya FE bisa baca (Next.js `cookies()`) ===
    ctx.SetCookie("access_token", accessToken, 3600, "/", "", false, true)
    ctx.SetCookie("refresh_token", refreshToken, 60*60*24*7, "/", "", false, true)

    ctx.JSON(http.StatusOK, gin.H{
        "message": "login success",
        "user":    res,
    })
}


// controller/auth_controller.go
func (c *AuthController) GitHubLogin(ctx *gin.Context) {
    url := fmt.Sprintf(
        "https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=user:email",
        c.oauthCfg.GitHubClientID,
        c.oauthCfg.GitHubRedirectURL,
    )
    ctx.Redirect(http.StatusFound, url)
}

// controller/auth_controller.go
func (h *AuthController) GoogleLogin(c *gin.Context) {
    url := fmt.Sprintf(
        "https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid%%20email%%20profile",
        h.oauthCfg.GoogleClientID,
        h.oauthCfg.GoogleRedirectURL,
    )
    c.Redirect(http.StatusFound, url)
}

func (c *AuthController) GitHubCallback(ctx *gin.Context) {
    code := ctx.Query("code")
    if code == "" {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "missing code"})
        return
    }

    // Tukar code dengan access_token
    tokenResp, err := http.PostForm("https://github.com/login/oauth/access_token",
        url.Values{
            "client_id":     {c.oauthCfg.GitHubClientID},
            "client_secret": {c.oauthCfg.GitHubClientSecret},
            "code":          {code},
            "redirect_uri":  {c.oauthCfg.GitHubRedirectURL},
        })
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "token exchange failed"})
        return
    }
    defer tokenResp.Body.Close()

    body, _ := io.ReadAll(tokenResp.Body)
    vals, _ := url.ParseQuery(string(body))
    accessToken := vals.Get("access_token")

    if accessToken == "" {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "invalid access token"})
        return
    }

    // Ambil data user dari GitHub
    req, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
    req.Header.Set("Authorization", "token "+accessToken)
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
        return
    }
    defer resp.Body.Close()

    var ghUser struct {
        ID    int    `json:"id"`
        Name  string `json:"name"`
        Email string `json:"email"`
        Login string `json:"login"`
        AvatarURL string `json:"avatar_url"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&ghUser); err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "decode user failed"})
        return
    }

    // === Hook ke service.AuthService.LoginOAuth ===
    user, err := c.authService.LoginOAuth(
        ctx.Request.Context(),
        "github",
        fmt.Sprint(ghUser.ID), // providerID
    )
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    ctx.JSON(http.StatusOK, user)
}

func (h *AuthController) GoogleCallback(c *gin.Context) {
    code := c.Query("code")
    if code == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "missing code"})
        return
    }

    // Tukar code -> token
    tokenResp, err := http.PostForm("https://oauth2.googleapis.com/token",
        url.Values{
            "client_id":     {h.oauthCfg.GoogleClientID},
            "client_secret": {h.oauthCfg.GoogleClientSecret},
            "code":          {code},
            "grant_type":    {"authorization_code"},
            "redirect_uri":  {h.oauthCfg.GoogleRedirectURL},
        })
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "token exchange failed"})
        return
    }
    defer tokenResp.Body.Close()

    var tokenData struct {
        AccessToken string `json:"access_token"`
        IdToken     string `json:"id_token"`
    }
    if err := json.NewDecoder(tokenResp.Body).Decode(&tokenData); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "decode token failed"})
        return
    }

    // Ambil data user
    req, _ := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
    req.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
        return
    }
    defer resp.Body.Close()

    var gUser struct {
        ID      string `json:"id"`
        Name    string `json:"name"`
        Email   string `json:"email"`
        Picture string `json:"picture"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&gUser); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "decode user failed"})
        return
    }

    // === Hook ke AuthService ===
    user, err := h.authService.LoginOAuth(
        c.Request.Context(),
        "google",
        gUser.ID, // providerID
    )
    if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userUUID, err := uuid.Parse(user.ID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID"})
        return
    }

    // generate access_token & refresh_token
    accessToken, err := h.jwtServ.GenerateAccessToken(userUUID, user.SystemRole)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate access token"})
        return
    }
    refreshToken, err := h.jwtServ.GenerateRefreshToken(c.Request.Context(), userUUID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate refresh token"})
        return
    }

    c.SetSameSite(http.SameSiteLaxMode)

    // set cookie untuk access_token
    c.SetCookie(
        "access_token",
        accessToken,
        3600, // 1 jam
        "/",
        "", // ganti kalau deploy
        false,
        true,
    )

    // set cookie untuk refresh_token
    c.SetCookie(
        "refresh_token",
        refreshToken,
        60*60*24*7, // 7 hari
        "/",
        "",
        false,
        true,
    )

    // redirect ke FE onboarding
    c.Redirect(http.StatusFound, fmt.Sprintf("%s/onboarding", h.oauthCfg.FrontendURL))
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
    refreshToken, err := ctx.Cookie("refresh_token")
    if err != nil || refreshToken == "" {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "refresh token required"})
        return
    }

    req := dto.RefreshTokenRequest{RefreshToken: refreshToken}
    res, err := c.authService.Refresh(ctx, req)
    if err != nil {
        ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }

    ctx.SetSameSite(http.SameSiteLaxMode)

    // set ulang access_token ke cookie
    ctx.SetCookie("access_token", res.AccessToken, 3600, "/", "", false, true)
    ctx.SetCookie("refresh_token", res.RefreshToken, 7*24*3600, "/", "", false, true)


    ctx.JSON(http.StatusOK, gin.H{
        "message": "token refreshed",
        "access_token": res.AccessToken,
    })
}



// POST /auth/logout
func (c *AuthController) Logout(ctx *gin.Context) {
    refreshToken, err := ctx.Cookie("refresh_token")
    if err == nil && refreshToken != "" {
        _ = c.authService.Logout(ctx, refreshToken)
    }

    // clear cookies
    ctx.SetCookie("access_token", "", -1, "/", "", false, true)
    ctx.SetCookie("refresh_token", "", -1, "/", "", false, true)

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