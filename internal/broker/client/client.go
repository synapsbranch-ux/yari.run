// Package client is how the API and the worker talk to the credential broker (cmd/broker). It
// holds no key code and never sees a provider token: Connection secrets go one way, from the API
// to the broker, and provider requests go through the broker's forward endpoint.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Providers the broker can hold Connections for. The broker's host allowlist covers exactly these
// (checked by a test in internal/broker/server).
var Providers = []string{"railway", "vercel", "supabase"}

// Headers of the forward endpoint.
const (
	HeaderLease      = "X-Yari-Lease"
	HeaderForwardURL = "X-Yari-Forward-Url"
	ForwardPath      = "/v1/forward"
)

// Errors the broker reports, by HTTP status.
var (
	ErrUnauthorized  = errors.New("broker: caller is not allowed")
	ErrNotFound      = errors.New("broker: not found")
	ErrNoConnection  = errors.New("broker: no Connection for this provider in this workspace")
	ErrPlanNotActive = errors.New("broker: plan is not applying")
	ErrBadRequest    = errors.New("broker: invalid request")
	ErrConflict      = errors.New("broker: a Connection for this provider already exists in this scope")
)

// Error codes in broker error bodies.
const (
	CodeUnauthorized  = "unauthorized"
	CodeNotFound      = "not_found"
	CodeNoConnection  = "no_connection"
	CodePlanNotActive = "plan_not_active"
	CodeBadRequest    = "bad_request"
	CodeConflict      = "conflict"
	CodeLeaseInvalid  = "lease_invalid"
	CodeHostRefused   = "host_refused"
	CodeUpstream      = "upstream_failed"
	CodeInternal      = "internal"
)

var codeErrors = map[string]error{
	CodeUnauthorized: ErrUnauthorized, CodeNotFound: ErrNotFound, CodeNoConnection: ErrNoConnection,
	CodePlanNotActive: ErrPlanNotActive, CodeBadRequest: ErrBadRequest, CodeConflict: ErrConflict,
}

// ErrorBody is every broker error response.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CreateConnectionRequest stores a new Connection. Secret is the provider token, sent once.
type CreateConnectionRequest struct {
	OrganizationID uuid.UUID `json:"organization_id"`
	WorkspaceID    uuid.UUID `json:"workspace_id,omitzero"`
	PrincipalID    uuid.UUID `json:"principal_id"`
	Provider       string    `json:"provider"`
	Name           string    `json:"name"`
	AuthMethod     string    `json:"auth_method"`
	Secret         string    `json:"secret"`
}

// Connection is a stored Connection, without its secret.
type Connection struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	WorkspaceID    uuid.UUID `json:"workspace_id,omitzero"`
	Provider       string    `json:"provider"`
	Name           string    `json:"name"`
	AuthMethod     string    `json:"auth_method"`
	CreatedAt      time.Time `json:"created_at"`
}

// RotateConnectionRequest replaces the secret of a Connection.
type RotateConnectionRequest struct {
	OrganizationID uuid.UUID `json:"organization_id"`
	PrincipalID    uuid.UUID `json:"principal_id"`
	Secret         string    `json:"secret"`
}

// LeaseRequest asks for a lease. See internal/broker/store.LeaseRequest.
type LeaseRequest struct {
	OrganizationID uuid.UUID `json:"organization_id"`
	PlanID         uuid.UUID `json:"plan_id,omitzero"`
	WorkspaceID    uuid.UUID `json:"workspace_id,omitzero"`
	PrincipalID    uuid.UUID `json:"principal_id,omitzero"`
	Provider       string    `json:"provider"`
	Operation      string    `json:"operation"`
	TTLSeconds     int       `json:"ttl_seconds,omitempty"`
}

// LeaseResponse is an issued lease.
type LeaseResponse struct {
	ID        uuid.UUID `json:"id"`
	Secret    string    `json:"secret"`
	Provider  string    `json:"provider"`
	ExpiresAt time.Time `json:"expires_at"`
}

// RevokePlanLeasesRequest ends the leases of a Plan.
type RevokePlanLeasesRequest struct {
	OrganizationID uuid.UUID `json:"organization_id"`
}

// Client calls the broker as one service. Token is that service's broker token.
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

// New returns a client for the broker at baseURL.
func New(baseURL, token string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("broker client: invalid broker URL")
	}
	if token == "" {
		return nil, fmt.Errorf("broker client: missing service token")
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), Token: token, HTTP: &http.Client{}}, nil
}

// CreateConnection stores a Connection.
func (c *Client) CreateConnection(ctx context.Context, r CreateConnectionRequest) (Connection, error) {
	var out Connection
	err := c.call(ctx, http.MethodPost, "/v1/connections", r, &out)
	return out, err
}

// RotateConnection replaces the secret of a Connection.
func (c *Client) RotateConnection(ctx context.Context, id uuid.UUID, r RotateConnectionRequest) error {
	return c.call(ctx, http.MethodPut, "/v1/connections/"+id.String()+"/secret", r, nil)
}

// RevokePlanLeases ends every lease of a Plan.
func (c *Client) RevokePlanLeases(ctx context.Context, orgID, planID uuid.UUID) error {
	return c.call(ctx, http.MethodPost, "/v1/plans/"+planID.String()+"/revoke-leases", RevokePlanLeasesRequest{OrganizationID: orgID}, nil)
}

// IssueLease asks for a lease and returns it as a provider lease whose transport goes through the
// broker.
func (c *Client) IssueLease(ctx context.Context, r LeaseRequest) (*Lease, error) {
	var out LeaseResponse
	if err := c.call(ctx, http.MethodPost, "/v1/leases", r, &out); err != nil {
		return nil, err
	}
	return &Lease{client: c, secret: out.Secret, provider: out.Provider, ID: out.ID, ExpiresAt: out.ExpiresAt}, nil
}

func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("broker client: encode: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("broker client: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("broker client: %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return decodeError(resp)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return fmt.Errorf("broker client: decode: %w", err)
	}
	return nil
}

func decodeError(resp *http.Response) error {
	var e ErrorBody
	_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&e)
	if known, ok := codeErrors[e.Code]; ok {
		return known
	}
	if e.Message == "" {
		e.Message = http.StatusText(resp.StatusCode)
	}
	return fmt.Errorf("broker: %s (HTTP %d)", e.Message, resp.StatusCode)
}

// Lease is a broker lease. It implements provider.Lease. The lease secret stays inside this value
// and is sent only to the broker.
type Lease struct {
	client    *Client
	secret    string
	provider  string
	ID        uuid.UUID
	ExpiresAt time.Time
}

// Scope implements provider.Lease.
func (l *Lease) Scope() string { return l.provider }

// Transport implements provider.Lease.
func (l *Lease) Transport() http.RoundTripper { return forwardTransport{l: l} }

type forwardTransport struct{ l *Lease }

// RoundTrip rewrites a provider request into a broker forward request.
func (t forwardTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL == nil || !req.URL.IsAbs() {
		return nil, errors.New("broker transport: provider requests must use absolute URLs")
	}
	if req.Header.Get("Authorization") != "" {
		return nil, errors.New("broker transport: provider requests must not carry credentials; the broker adds them")
	}
	out := req.Clone(req.Context())
	u, err := url.Parse(t.l.client.BaseURL + ForwardPath)
	if err != nil {
		return nil, err
	}
	out.URL = u
	out.Host = ""
	out.RequestURI = ""
	out.Header.Set(HeaderForwardURL, req.URL.String())
	out.Header.Set(HeaderLease, t.l.secret)
	out.Header.Set("Authorization", "Bearer "+t.l.client.Token)
	rt := t.l.client.HTTP.Transport
	if rt == nil {
		rt = http.DefaultTransport
	}
	resp, err := rt.RoundTrip(out)
	if err != nil {
		return nil, err
	}
	// A broker-side refusal is reported as an error, not as if the provider had answered.
	if resp.Header.Get("X-Yari-Broker-Error") != "" {
		defer func() { _ = resp.Body.Close() }()
		return nil, decodeError(resp)
	}
	return resp, nil
}
