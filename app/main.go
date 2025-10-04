package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	r.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	r.GET("/metrics", func(c *gin.Context) {
		c.String(http.StatusOK, "# Metrics placeholder\n")
	})


	r.POST("/crawl", handleStartCrawl)
	r.GET("/status/:jobId", handleJobStatus)
	r.GET("/results/:jobId", handleJobResults)
	r.GET("/results/:jobId/json", handleJobResults)

	r.Run(":8080")
}