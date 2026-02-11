package main

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// List endpoint
	r.GET("/sale-orders", func(c *gin.Context) {
		orderNumber := c.Query("orderNumber")
		mobileNumber := c.Query("mobileNumber")

		time.Sleep(50 * time.Millisecond)

		c.JSON(http.StatusOK, gin.H{
			"totalItems": 1,
			"orders": []gin.H{
				{
					"orderNumber":  orderNumber,
					"mobileNumber": mobileNumber,
					"status":       "completed",
				},
			},
		})
	})

	// Detail endpoint
	r.GET("/sale-orders/:orderNumber", func(c *gin.Context) {
		orderNumber := c.Param("orderNumber")

		time.Sleep(80 * time.Millisecond)

		c.JSON(http.StatusOK, gin.H{
			"orderNumber": orderNumber,
			"status":      "completed",
			"total":       1990,
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// สำคัญมากสำหรับ Render
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
