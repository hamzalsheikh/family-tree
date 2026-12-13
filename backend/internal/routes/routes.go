package routes

import (
	"net/http"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

// Register attaches custom FamilyTree HTTP routes to PocketBase's router.
func Register(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/api/family/health", func(e *core.RequestEvent) error {
			return e.JSON(http.StatusOK, map[string]string{"status": "ok"})
		})

		family := se.Router.Group("/api/family")
		family.Bind(apis.RequireAuth())
		family.POST("/trees", handleCreateTree)
		family.GET("/trees/{treeId}/graph", handleGetTreeGraph)
		family.GET("/invites/{code}", handleGetInvite)
		family.POST("/invites/{code}/join", handleJoinInvite)

		return se.Next()
	})
}
