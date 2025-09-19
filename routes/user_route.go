package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/wahyujatirestu/task-management-server/middleware"
	"github.com/wahyujatirestu/task-management-server/controller"
)

func UserRoute(r *gin.RouterGroup, userController *controller.UserController, authMw middleware.AuthMiddleware) {
	users := r.Group("/users")
	{
		users.GET("", authMw.RequireToken("SUPER_ADMIN", "STAFF", "USER"), userController.FindAll)
		users.GET("/:id", authMw.RequireToken("SUPER_ADMIN", "STAFF"), userController.FindByID)
		users.PUT("/:id", authMw.RequireToken("USER", "STAFF", "SUPER_ADMIN"), userController.Update)  
		users.DELETE("/:id", authMw.RequireToken("SUPER_ADMIN"), userController.Delete)
	}
}
	