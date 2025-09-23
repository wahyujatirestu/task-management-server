package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/wahyujatirestu/task-management-server/controller"
	"github.com/wahyujatirestu/task-management-server/middleware"
)

func WorkspaceRoute(
	route *gin.RouterGroup,
	authMw middleware.AuthMiddleware,
	controller *controller.WorkspaceController,
) {
	rg := route.Group("/workspaces")
	{
		// Workspace CRUD
		rg.POST("", authMw.RequireToken(), controller.Create)
		rg.GET("", authMw.RequireToken(), controller.FindAll)
		rg.GET("/:id", authMw.RequireToken(), controller.FindByID)
		rg.PUT("/:id", authMw.RequireToken(), controller.Update)
		rg.DELETE("/:id", authMw.RequireToken(), controller.Delete)

		// Workspace extra features
		rg.POST("/:id/reset-invite", authMw.RequireToken(), controller.ResetInviteCode)

		// Workspace Members
		rg.POST("/:id/members", authMw.RequireToken(), controller.AddMember)
		rg.DELETE("/:id/members/:memberId", authMw.RequireToken(), controller.RemoveMember)
		rg.PUT("/:id/members/:memberId/access", authMw.RequireToken(), controller.UpdateMemberAccess)

		// Project Access (opsional, kalau dipakai di schema kamu)
		rg.PUT("/:id/members/:memberId/projects", authMw.RequireToken(), controller.UpdateProjectAccess)
	}
}
