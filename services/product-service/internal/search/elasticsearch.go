package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type ESClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

func NewESClient(baseURL string, logger *zap.Logger) *ESClient {
	return &ESClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		logger:     logger,
	}
}

type ProductDoc struct {
	ID          string   `json:"id"`
	TenantID    string   `json:"tenant_id"`
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Description string   `json:"description"`
	Brand       string   `json:"brand"`
	Status      string   `json:"status"`
	Tags        []string `json:"tags"`
	UpdatedAt   string   `json:"updated_at"`
}

func (c *ESClient) IndexProduct(ctx context.Context, tenantID string, doc ProductDoc) error {
	indexName := fmt.Sprintf("products_%s", tenantID)
	url := fmt.Sprintf("%s/%s/_doc/%s", c.baseURL, indexName, doc.ID)

	data, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("ESClient.IndexProduct marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("ESClient.IndexProduct request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Warn("es_index_failed",
			zap.String("product_id", doc.ID),
			zap.Error(err),
		)
		return nil // non-fatal
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		c.logger.Warn("es_index_bad_status",
			zap.String("product_id", doc.ID),
			zap.Int("status", resp.StatusCode),
		)
		return nil // non-fatal
	}

	c.logger.Info("es_indexed",
		zap.String("product_id", doc.ID),
		zap.String("index", indexName),
	)
	return nil
}

func (c *ESClient) DeleteProduct(ctx context.Context, tenantID, productID string) error {
	indexName := fmt.Sprintf("products_%s", tenantID)
	url := fmt.Sprintf("%s/%s/_doc/%s", c.baseURL, indexName, productID)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("ESClient.DeleteProduct: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Warn("es_delete_failed", zap.String("product_id", productID), zap.Error(err))
		return nil
	}
	defer resp.Body.Close()
	return nil
}