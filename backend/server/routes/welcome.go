package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"app.local/server/internal/infra/config"
)

// RegisterWelcome answers the root path with the app's name, so people can see that the server runs.
func RegisterWelcome(r *gin.Engine) {
	r.GET("/", func(c *gin.Context) {
		name := "Server"
		if config.GlobalConfig != nil && config.GlobalConfig.App.Name != "" {
			name = config.GlobalConfig.App.Name
		}
		c.String(http.StatusOK, "%s is running.\n", name)
	})
}
