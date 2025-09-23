package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/wahyujatirestu/task-management-server/controller"
	"github.com/wahyujatirestu/task-management-server/middleware"
)

func AuthRoutes(r *gin.RouterGroup, authMw middleware.AuthMiddleware, authController *controller.AuthController) {

	// Auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/signup", authController.Signup)
		auth.POST("/login", authController.Login)
		auth.POST("/login/:provider", authController.LoginOAuth)
		auth.GET("/github/login", authController.GitHubLogin)
		auth.GET("/github/callback", authController.GitHubCallback)
		auth.GET("/google/login", authController.GoogleLogin)
		auth.GET("/google/callback", authController.GoogleCallback)
		auth.POST("/refresh", authController.Refresh)
		auth.POST("/logout", authController.Logout)
		auth.POST("/change-password/:id", authMw.RequireToken("SUPER_ADMIN", "USER", "STAFF"), authController.ChangePassword)
		auth.GET("/me", authMw.RequireToken("SUPER_ADMIN", "USER", "STAFF"), authController.Me)
	}
}