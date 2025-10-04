package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func handleStartCrawl(c *gin.Context) {
	var req struct {
		BaseURL string `json:"url"`
		MaxConcurrency int `json:"maxConcurrency"`
		MaxPages int `json:"maxPages"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return 
	}

	job := createJob(req.BaseURL, req.MaxConcurrency, req.MaxPages)

	c.JSON(http.StatusOK, gin.H{
		"message": "Crawl started",
		"jobId": job.ID,
	})
}

func handleJobStatus(c *gin.Context) {
	jobId := c.Param("jobId")
	job := getJob(jobId)
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobId": job.ID,
		"done": job.Done,
		"error": job.Error,
	})
}

func handleJobResults(c *gin.Context) {
	jobId := c.Param("jobId")
	job := getJob(jobId)
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return 
	}

	if !job.Done {
		c.JSON(http.StatusAccepted, gin.H{"message": "crawl still in progress"})
		return 
	}

	c.JSON(http.StatusOK, job.Pages)
}

func handleJobResultsCSV(c *gin.Context) {
	jobId := c.Param("jobId")
	job := getJob(jobId)
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return 
	}

	if !job.Done {
		c.JSON(http.StatusAccepted, gin.H{"message": "crawl still in progress"})
		return 
	}

	c.Header("Content-Disposition", "attachment; filename=report.csv")
	c.Header("Content-Type", "text/csv")

	writeCSVReport(job.Pages, c.Writer)
}

func handleJobResultsJSON(c *gin.Context) {
	jobId := c.Param("jobId")
	job := getJob(jobId)
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return 
	}

	if !job.Done {
		c.JSON(http.StatusAccepted, gin.H{"message": "crawl still in progress"})
		return 
	}

	c.Header("Content-Disposition", "attachment; filename=report.json")
	c.Header("Content-Type", "application/json")

	if err := writeJSONReport(job.Pages, c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}