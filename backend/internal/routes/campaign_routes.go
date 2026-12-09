package routes

import "github.com/gin-gonic/gin"

// registerCampaignRoutes registers the campaign module (M3). Phase 2 only has the
// public category list, which proves the full MVC path; Phase 3 adds the rest.
func registerCampaignRoutes(api *gin.RouterGroup, d Dependencies) {
	api.GET("/categories", d.Category.List)
}
