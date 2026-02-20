package health

import "github.com/gin-gonic/gin"

// HandlerGin godoc
// @Summary      Health check
// @Description  Check if the API is running
// @Tags         health
// @Produce      json
// @Success      200 {object} map[string]string
// @Failure      405 {object} map[string]string
// @Router       /health [get]
func HandlerGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != "GET" {
			c.JSON(405, gin.H{"error": "Method not allowed"})
			return
		}
		c.JSON(200, gin.H{"status": "OK 🚀"})
	}
}
