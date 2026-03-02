package db

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"
)

type ClickHouseClient struct {
	baseURL string
	db      string
	client  *http.Client
	logger  *zap.Logger
}

func NewClickHouseClient(host, database string, logger *zap.Logger) *ClickHouseClient {
	return &ClickHouseClient{
		baseURL: "http://" + host,
		db:      database,
		client:  &http.Client{Timeout: 10 * time.Second},
		logger:  logger,
	}
}

func (c *ClickHouseClient) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/ping", nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("clickhouse ping returned %d", resp.StatusCode)
	}
	return nil
}

func (c *ClickHouseClient) Exec(ctx context.Context, query string) error {
	u := c.baseURL + "/?database=" + url.QueryEscape(c.db)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewBufferString(query))
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("clickhouse exec error (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *ClickHouseClient) InsertJSON(ctx context.Context, table string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	query := fmt.Sprintf("INSERT INTO %s FORMAT JSONEachRow", table)
	u := c.baseURL + "/?database=" + url.QueryEscape(c.db) + "&query=" + url.QueryEscape(query) + "&date_time_input_format=best_effort"

	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("clickhouse insert error (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *ClickHouseClient) QueryJSON(ctx context.Context, query string) ([]map[string]interface{}, error) {
	u := c.baseURL + "/?database=" + url.QueryEscape(c.db) + "&default_format=JSONEachRow"
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewBufferString(query))
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("clickhouse query error (%d): %s", resp.StatusCode, string(body))
	}

	var results []map[string]interface{}
	decoder := json.NewDecoder(bytes.NewReader(body))
	for decoder.More() {
		var row map[string]interface{}
		if err := decoder.Decode(&row); err != nil {
			break
		}
		results = append(results, row)
	}
	return results, nil
}
