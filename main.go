package main

import (

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()


	r.POST("/crawl", handleStartCrawl)
	r.GET("/status/:jobId", handleJobStatus)
	r.GET("/results/:jobId", handleJobResults)
	r.GET("/results/:jobId/json", handleJobResults)

	r.Run(":8080")
}