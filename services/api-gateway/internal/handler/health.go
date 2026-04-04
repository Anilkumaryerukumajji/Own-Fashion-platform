package handler

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type UpstreamHealth struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Status string `json:"status"`
}

func HealthHandler(upstreams map[string]string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var wg sync.WaitGroup
		results := make([]UpstreamHealth, 0, len(upstreams))
		mu := sync.Mutex{}

		client := &http.Client{Timeout: 3 * time.Second}

		for name, baseURL := range upstreams {
			wg.Add(1)
			go func(name, baseURL string) {
				defer wg.Done()
				status := "unhealthy"

				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()

				req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/health/live", nil)
				if err == nil {
					resp, err := client.Do(req)
					if err == nil && resp.StatusCode == http.StatusOK {
						status = "healthy"
					}
					if resp != nil {
						resp.Body.Close()
					}
				}

				mu.Lock()
				results = append(results, UpstreamHealth{
					Name:   name,
					URL:    baseURL,
					Status: status,
				})
				mu.Unlock()
			}(name, baseURL)
		}

		wg.Wait()

		allHealthy := true
		for _, r := range results {
			if r.Status != "healthy" {
				allHealthy = false
				break
			}
		}

		statusCode := http.StatusOK
		gatewayStatus := "healthy"
		if !allHealthy {
			statusCode = http.StatusPartialContent
			gatewayStatus = "degraded"
		}

		c.JSON(statusCode, gin.H{
			"gateway":   gatewayStatus,
			"upstreams": results,
			"timestamp": time.Now(),
		})
	}
}