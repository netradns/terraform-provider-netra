// Package client provides a minimal HTTP client for the Netra API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is a Netra API client authenticated with a Bearer token.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// New creates a new Netra API client.
func New(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// do executes an authenticated API request and decodes the JSON response.
func (c *Client) do(ctx context.Context, method, path string, body, out any) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(respBody, &apiErr)
		if apiErr.Error != "" {
			return resp, fmt.Errorf("API error %d: %s", resp.StatusCode, apiErr.Error)
		}
		// Not a Netra JSON error (for example a proxy error page): keep a short
		// excerpt of the body so the diagnostic is not just a status code.
		snippet := strings.TrimSpace(string(respBody))
		if len(snippet) > 200 {
			snippet = snippet[:200] + "..."
		}
		if snippet != "" {
			return resp, fmt.Errorf("API error %d: %s", resp.StatusCode, snippet)
		}
		return resp, fmt.Errorf("API error %d", resp.StatusCode)
	}

	if out != nil {
		if err := json.Unmarshal(respBody, out); err != nil {
			return resp, fmt.Errorf("decode response: %w", err)
		}
	}
	return resp, nil
}

// ── Domain ────────────────────────────────────────────────────

// Domain represents a managed DNS zone.
type Domain struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	ServerName string `json:"server_name"`
	Enabled    int    `json:"enabled"`
}

// ListDomains returns all managed domains.
func (c *Client) ListDomains(ctx context.Context) ([]Domain, error) {
	var domains []Domain
	if _, err := c.do(ctx, http.MethodGet, "/api/domains", nil, &domains); err != nil {
		return nil, err
	}
	return domains, nil
}

// ── DNS Apply ─────────────────────────────────────────────────

// ApplyRequest is the payload for POST /api/dns/apply.
type ApplyRequest struct {
	Domain   string `json:"domain"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Value    string `json:"value"`
	TTL      int    `json:"ttl,omitempty"`
	Action   string `json:"action"`
	Priority *int   `json:"priority,omitempty"`
}

// ApplyResponse is the response from POST /api/dns/apply.
type ApplyResponse struct {
	OK      bool   `json:"ok"`
	ID      int    `json:"id"`
	Status  string `json:"status"`
	Command string `json:"command"`
	Error   string `json:"error,omitempty"`
}

// ApplyDNS creates or deletes a DNS record immediately via WinRM.
func (c *Client) ApplyDNS(ctx context.Context, req ApplyRequest) (*ApplyResponse, error) {
	var resp ApplyResponse
	if _, err := c.do(ctx, http.MethodPost, "/api/dns/apply", req, &resp); err != nil {
		return nil, err
	}
	// A 2xx response that still reports a failure must not be treated as success.
	if !resp.OK && resp.Error != "" {
		return nil, fmt.Errorf("apply failed: %s", resp.Error)
	}
	return &resp, nil
}

// ── Health ────────────────────────────────────────────────────

// Health checks that the Netra API is reachable and the token is valid.
func (c *Client) Health(ctx context.Context) error {
	var out struct {
		Status string `json:"status"`
	}
	_, err := c.do(ctx, http.MethodGet, "/api/health", nil, &out)
	return err
}

// ── Zone Records ──────────────────────────────────────────────

// ZoneRecord represents a single DNS record from the zone browser.
type ZoneRecord struct {
	DomainID   int    `json:"domain_id"`
	DomainName string `json:"domain_name"`
	RecordType string `json:"record_type"`
	RecordName string `json:"record_name"`
	Value      string `json:"record_value"`
	TTL        int    `json:"record_ttl"`
}

// GetDomainRecords returns all imported DNS records for a specific domain.
func (c *Client) GetDomainRecords(ctx context.Context, domainID int) ([]ZoneRecord, error) {
	var records []ZoneRecord
	path := fmt.Sprintf("/api/domains/%d/records", domainID)
	if _, err := c.do(ctx, http.MethodGet, path, nil, &records); err != nil {
		return nil, err
	}
	return records, nil
}

// GetDomainByName looks up a domain by its zone name and returns its ID.
// Returns (0, nil) if the domain is not found.
func (c *Client) GetDomainByName(ctx context.Context, name string) (int, error) {
	domains, err := c.ListDomains(ctx)
	if err != nil {
		return 0, err
	}
	for _, d := range domains {
		if strings.EqualFold(d.Name, name) {
			return d.ID, nil
		}
	}
	return 0, nil
}
