package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/utils"
)

// PageFromQuery reads ?page= and ?limit= (default 20, max 50, NFR-P4).
func PageFromQuery(c *gin.Context) utils.Page {
	return utils.ParsePage(c.Query("page"), c.Query("limit"))
}

// CampaignListQuery reads the public campaign filters (FR-3.4). The service validates the values.
func CampaignListQuery(c *gin.Context) services.ListQuery {
	return services.ListQuery{
		Query: c.Query("q"), Category: c.Query("category"), Status: c.Query("status"),
		MinTarget: c.Query("min_target"), MaxTarget: c.Query("max_target"), Sort: c.Query("sort"),
		Page: PageFromQuery(c),
	}
}
