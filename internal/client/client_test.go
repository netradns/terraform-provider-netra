package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTestClient starts a test server running h and returns a client pointed at it.
func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New(srv.URL+"/", "test-token")
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func TestRequestsSendBearerToken(t *testing.T) {
	var gotAuth, gotMethod, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotMethod = r.Method
		gotPath = r.URL.Path
		writeJSON(w, http.StatusOK, `{"authenticated":true,"username":"terraform","role":"admin"}`)
	})
	id, err := c.Health(context.Background())
	if err != nil {
		t.Fatalf("Health returned error: %v", err)
	}
	if id.Username != "terraform" || id.Role != "admin" {
		t.Errorf("identity = %+v, want terraform / admin", id)
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization header = %q, want %q", gotAuth, "Bearer test-token")
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/auth/me" {
		t.Errorf("path = %q, want /api/auth/me (trailing slash on base URL must be trimmed)", gotPath)
	}
}

func TestApplyDNSSendsJSONBody(t *testing.T) {
	var gotContentType, gotAuth, gotMethod, gotPath string
	var gotBody map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		gotAuth = r.Header.Get("Authorization")
		gotMethod = r.Method
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("request body is not valid JSON: %v", err)
		}
		writeJSON(w, http.StatusOK, `{"ok":true,"id":42,"status":"applied","command":"Add-DnsServerResourceRecordA"}`)
	})
	prio := 10
	resp, err := c.ApplyDNS(context.Background(), ApplyRequest{
		Domain:   "corp.local",
		Name:     "mail",
		Type:     "MX",
		Value:    "mx.corp.local",
		TTL:      300,
		Action:   "create",
		Priority: &prio,
	})
	if err != nil {
		t.Fatalf("ApplyDNS returned error: %v", err)
	}
	if resp.ID != 42 || !resp.OK || resp.Status != "applied" {
		t.Errorf("unexpected response: %+v", resp)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/dns/apply" {
		t.Errorf("request = %s %s, want POST /api/dns/apply", gotMethod, gotPath)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization header = %q, want %q", gotAuth, "Bearer test-token")
	}
	want := map[string]any{
		"domain":   "corp.local",
		"name":     "mail",
		"type":     "MX",
		"value":    "mx.corp.local",
		"ttl":      float64(300),
		"action":   "create",
		"priority": float64(10),
	}
	if len(gotBody) != len(want) {
		t.Errorf("body = %v, want %v", gotBody, want)
	}
	for k, v := range want {
		if gotBody[k] != v {
			t.Errorf("body[%q] = %v, want %v", k, gotBody[k], v)
		}
	}
}

func TestApplyDNSSendsChangeTicket(t *testing.T) {
	var gotBody map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		writeJSON(w, http.StatusOK, `{"ok":true,"id":5,"status":"applied"}`)
	})
	_, err := c.ApplyDNS(context.Background(), ApplyRequest{Domain: "corp.local", Name: "app", Type: "A", Value: "10.0.0.5", Action: "create", ChangeTicket: "CHG0012345"})
	if err != nil {
		t.Fatalf("ApplyDNS returned error: %v", err)
	}
	if gotBody["change_ticket"] != "CHG0012345" {
		t.Errorf("change_ticket = %v, want CHG0012345", gotBody["change_ticket"])
	}
}

func TestApplyDNSOmitsPriorityWhenUnset(t *testing.T) {
	var gotBody map[string]any
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		writeJSON(w, http.StatusOK, `{"ok":true,"id":1,"status":"applied"}`)
	})
	_, err := c.ApplyDNS(context.Background(), ApplyRequest{
		Domain: "corp.local",
		Name:   "app",
		Type:   "A",
		Value:  "10.0.0.5",
		Action: "delete",
	})
	if err != nil {
		t.Fatalf("ApplyDNS returned error: %v", err)
	}
	if _, ok := gotBody["priority"]; ok {
		t.Errorf("priority should be omitted when nil, body = %v", gotBody)
	}
	if _, ok := gotBody["ttl"]; ok {
		t.Errorf("ttl should be omitted when zero, body = %v", gotBody)
	}
	if _, ok := gotBody["change_ticket"]; ok {
		t.Errorf("change_ticket should be omitted when empty, body = %v", gotBody)
	}
}

func TestClientErrorIncludesAPIMessageAndStatus(t *testing.T) {
	msg := "Windows DNS server rejected the stored password; update it in Netra"
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusBadRequest, `{"error":"`+msg+`"}`)
	})
	_, err := c.ApplyDNS(context.Background(), ApplyRequest{Domain: "corp.local", Action: "create"})
	if err == nil {
		t.Fatal("expected an error for a 400 response")
	}
	if !strings.Contains(err.Error(), msg) {
		t.Errorf("error %q does not contain the API message %q", err.Error(), msg)
	}
	if !strings.Contains(err.Error(), "400") {
		t.Errorf("error %q does not contain the status code 400", err.Error())
	}
}

func TestServerErrorSurfacesMessage(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusInternalServerError, `{"error":"Something went wrong (reference abc123)","requestId":"abc123"}`)
	})
	_, err := c.ListDomains(context.Background())
	if err == nil {
		t.Fatal("expected an error for a 500 response")
	}
	if !strings.Contains(err.Error(), "Something went wrong (reference abc123)") {
		t.Errorf("error %q does not contain the server message and reference", err.Error())
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error %q does not contain the status code 500", err.Error())
	}
}

func TestNonJSONErrorBodyIsIncluded(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream timed out", http.StatusGatewayTimeout)
	})
	_, err := c.Health(context.Background())
	if err == nil {
		t.Fatal("expected an error for a 504 response")
	}
	if !strings.Contains(err.Error(), "504") || !strings.Contains(err.Error(), "upstream timed out") {
		t.Errorf("error %q should contain the status and a body excerpt", err.Error())
	}
}

func TestApplyDNSReportsFailureInSuccessResponse(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, `{"ok":false,"error":"zone is locked"}`)
	})
	_, err := c.ApplyDNS(context.Background(), ApplyRequest{Domain: "corp.local", Action: "create"})
	if err == nil || !strings.Contains(err.Error(), "zone is locked") {
		t.Errorf("expected an error containing %q, got %v", "zone is locked", err)
	}
}

func TestListDomainsAndGetDomainByName(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/domains" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, `[{"id":1,"name":"corp.local","server_name":"dc1","enabled":1},{"id":2,"name":"Example.com","server_name":"dc2","enabled":0}]`)
	})
	ctx := context.Background()

	domains, err := c.ListDomains(ctx)
	if err != nil {
		t.Fatalf("ListDomains returned error: %v", err)
	}
	if len(domains) != 2 {
		t.Fatalf("got %d domains, want 2", len(domains))
	}
	if domains[0].ID != 1 || domains[0].Name != "corp.local" || domains[0].ServerName != "dc1" || domains[0].Enabled != 1 {
		t.Errorf("unexpected first domain: %+v", domains[0])
	}
	if domains[1].Enabled != 0 {
		t.Errorf("second domain Enabled = %d, want 0", domains[1].Enabled)
	}

	id, err := c.GetDomainByName(ctx, "example.COM")
	if err != nil || id != 2 {
		t.Errorf("GetDomainByName(example.COM) = %d, %v; want 2, nil (case-insensitive)", id, err)
	}
	id, err = c.GetDomainByName(ctx, "missing.test")
	if err != nil || id != 0 {
		t.Errorf("GetDomainByName(missing.test) = %d, %v; want 0, nil", id, err)
	}
}

func TestGetDomainRecords(t *testing.T) {
	var gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		writeJSON(w, http.StatusOK, `[{"domain_id":7,"domain_name":"corp.local","record_type":"A","record_name":"app","record_value":"10.0.0.5","record_ttl":300}]`)
	})
	records, err := c.GetDomainRecords(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetDomainRecords returned error: %v", err)
	}
	if gotPath != "/api/domains/7/records" {
		t.Errorf("path = %q, want /api/domains/7/records", gotPath)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	r := records[0]
	if r.DomainID != 7 || r.RecordType != "A" || r.RecordName != "app" || r.Value != "10.0.0.5" || r.TTL != 300 {
		t.Errorf("unexpected record: %+v", r)
	}
}

func TestTimeoutOutlastsNetra(t *testing.T) {
	// Netra ends a request after 120 s; giving up earlier reports a failure
	// for a change Netra still makes.
	c := New("http://example.invalid", "t")
	if c.httpClient == nil {
		t.Fatal("http client is not set")
	}
	if c.httpClient.Timeout < 2*time.Minute {
		t.Errorf("http client timeout = %v, want at least 2m", c.httpClient.Timeout)
	}
}

func TestHealthRejectsATokenNetraDoesNotAccept(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, `{"authenticated":false}`)
	})
	if _, err := c.Health(context.Background()); err == nil || !strings.Contains(err.Error(), "not accepted") {
		t.Errorf("expected a token error, got %v", err)
	}
}

func TestApplyDNSHeldIsNotAnError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusAccepted, `{"ok":false,"id":77,"status":"approved","held":true,"error":"Outside the maintenance window; applied when it opens"}`)
	})
	resp, err := c.ApplyDNS(context.Background(), ApplyRequest{Domain: "corp.local", Name: "app", Type: "A", Value: "10.0.0.5", Action: "create"})
	if err != nil {
		t.Fatalf("a held change must not be an error (the next apply would submit it again): %v", err)
	}
	if !resp.Held || resp.ID != 77 || !strings.Contains(resp.Error, "maintenance window") {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestApplyDNSUnconfirmedIsAnError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, `{"ok":false}`)
	})
	if _, err := c.ApplyDNS(context.Background(), ApplyRequest{Domain: "corp.local", Action: "create"}); err == nil {
		t.Error("a 2xx response with ok:false and no error must still be an error")
	}
}
