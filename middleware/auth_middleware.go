package middleware

import (
	// "fmt"
	"strings"

	"github.com/gin-gonic/gin"
	// "github.com/google/uuid"
	"github.com/wahyujatirestu/task-management-server/model"
	"github.com/wahyujatirestu/task-management-server/utils/service"
)

type AuthMiddleware interface {
	RequireToken(roles ...string) gin.HandlerFunc
}

type auhtMiddleware struct {
	jwtService service.JWTService
}

type authHeader struct {
	Authorization string `header:"Authorization" binding:"required"`
}

func NewAuthMiddleware(jwtService service.JWTService) AuthMiddleware {
	return &auhtMiddleware{jwtService: jwtService}
}

func (a *auhtMiddleware) RequireToken(roles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 1️⃣ Coba ambil dari cookie
		token, _ := ctx.Cookie("access_token")

		// 2️⃣ Kalau kosong, coba ambil dari header
		if token == "" {
			authHeader := ctx.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				token = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		// 3️⃣ Kalau masih kosong → unauthorized
		if token == "" {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized: no token"})
			return
		}

		// 4️⃣ Validasi token pakai JWTService
		claims, err := a.jwtService.ValidateAccessToken(token)
		if err != nil {
			ctx.AbortWithStatusJSON(401, gin.H{"error": "unauthorized: invalid token"})
			return
		}

		// 5️⃣ Simpan user ke context
		ctx.Set("user", &model.User{
			ID:         claims.UserId,
			SystemRole: claims.Role,
		})

		// 6️⃣ Role check
		if len(roles) > 0 {
			validRole := false
			for _, role := range roles {
				if role == claims.Role {
					validRole = true
					break
				}
			}
			if !validRole {
				ctx.AbortWithStatusJSON(403, gin.H{"error": "forbidden: insufficient permissions"})
				return
			}
		}

		ctx.Next()
	}
}