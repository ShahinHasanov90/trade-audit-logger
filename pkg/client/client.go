package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/trade-audit-logger/internal/model"
)

// Client is a Go client library for the Trade Audit Logger service.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// New creates a new audit logger client.
func New(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// LogEvent sends an audit event to the logger service.
func (c *Client) LogEvent(req model.WriteRequest) (*model.AuditEvent, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.HTTPClient.Post(
		c.BaseURL+"/api/v1/events",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(respBody))
	}

	var event model.AuditEvent
	if err := json.NewDecoder(resp.Body).Decode(&event); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &event, nil
}

// QueryEvents queries audit events with optional filters.
func (c *Client) QueryEvents(entityID string, eventType model.EventType, start, end *time.Time) ([]model.AuditEvent, error) {
	params := url.Values{}
	if entityID != "" {
		params.Set("entity_id", entityID)
	}
	if eventType != "" {
		params.Set("event_type", string(eventType))
	}
	if start != nil {
		params.Set("start", start.Format(time.RFC3339))
	}
	if end != nil {
		params.Set("end", end.Format(time.RFC3339))
	}

	reqURL := c.BaseURL + "/api/v1/events"
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}

	resp, err := c.HTTPClient.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(respBody))
	}

	var events []model.AuditEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return events, nil
}

// QueryByEntity queries events for a specific entity ID.
func (c *Client) QueryByEntity(entityID string) ([]model.AuditEvent, error) {
	resp, err := c.HTTPClient.Get(c.BaseURL + "/api/v1/events/entity/" + entityID)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(respBody))
	}

	var events []model.AuditEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return events, nil
}

// Verify checks the integrity of the audit log chain.
func (c *Client) Verify() (*model.VerifyResult, error) {
	resp, err := c.HTTPClient.Get(c.BaseURL + "/api/v1/verify")
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	var result model.VerifyResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result, nil
}

// Export retrieves an export of audit events in the specified format.
func (c *Client) Export(format string, entityID string, eventType model.EventType) ([]byte, error) {
	params := url.Values{}
	if format != "" {
		params.Set("format", format)
	}
	if entityID != "" {
		params.Set("entity_id", entityID)
	}
	if eventType != "" {
		params.Set("event_type", string(eventType))
	}

	reqURL := c.BaseURL + "/api/v1/export"
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}

	resp, err := c.HTTPClient.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return data, nil
}
