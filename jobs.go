package main

import (
	"sync"
	"github.com/google/uuid"
)

type CrawlJob struct {
	ID string
	URL string
	Pages map[string]PageData
	Done bool
	Error string
}

var (
	jobs = make(map[string]*CrawlJob)
	jobsMu sync.Mutex
)

func createJob(baseURL string, maxConcurrency, maxPages int) *CrawlJob {
	job := &CrawlJob{
		ID: uuid.New().String(),
		URL: baseURL,
		Pages: make(map[string]PageData),
		Done: false,
	}
	jobsMu.Lock()
	jobs[job.ID] = job
	jobsMu.Unlock()

	go runCrawl(job, maxConcurrency, maxPages)

	return job
}

func getJob(id string) *CrawlJob {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	return jobs[id]
}

func runCrawl(job *CrawlJob, maxConcurrency, maxPages int) {
	cfg, err := configure(job.URL, maxConcurrency, maxPages)
	if err != nil {
		job.Error = err.Error()
		job.Done = true
		return 
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(job.URL)
	cfg.wg.Wait()

	job.Pages = cfg.pages
	job.Done = true
}