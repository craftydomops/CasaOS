// K3s-compatible health service override implementation

package health

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

// HealthCheck represents the health check response
type HealthCheck struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// K3sHealthService is a handler for K3s health checks
func K3sHealthService(c *gin.Context) {
	healthCheck := HealthCheck{
		Status:  "ok",
		Version: "v1.0.0", // Update with your version
	}

	c.JSON(http.StatusOK, healthCheck)
}