package api

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/authz"
	brokerclient "github.com/synapsbranch-ux/yari.run/internal/broker/client"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
)

// Secrets longer than this are refused; provider tokens are far shorter.
const maxConnectionSecret = 16 << 10

var connectionAuthMethods = map[string][]string{
	"railway":  {"token", "project_token"},
	"vercel":   {"token"},
	"supabase": {"token"},
}

func connectionInfoToProto(r dbsqlc.GetConnectionInfoRow) *yariv1.Connection {
	c := &yariv1.Connection{
		Id: r.ID.String(), OrganizationId: r.OrganizationID.String(), Provider: r.Provider, Name: r.Name,
		AuthMethod: r.AuthMethod, CreatedAt: ts(r.CreatedAt), RotatedAt: ts(r.RotatedAt),
	}
	if r.WorkspaceID.Valid {
		c.WorkspaceId = r.WorkspaceID.UUID.String()
	}
	return c
}

// connectionScope is the scope a Connection belongs to.
func connectionScope(org uuid.UUID, ws uuid.NullUUID) authz.Scope {
	if ws.Valid {
		return authz.Scope{Type: authz.ScopeWorkspace, ID: ws.UUID}
	}
	return authz.Scope{Type: authz.ScopeOrganization, ID: org}
}

// ListConnections lists the Connections the caller may use, without secrets.
func (s *Server) ListConnections(ctx context.Context, req *connect.Request[yariv1.ListConnectionsRequest]) (*connect.Response[yariv1.ListConnectionsResponse], error) {
	org, err := parseID("organization_id", req.Msg.OrganizationId)
	if err != nil {
		return nil, err
	}
	resp := &yariv1.ListConnectionsResponse{}
	// Members may hold grants only on a workspace, so each Connection is checked on its own scope.
	err = s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
		rows, err := t.Q.ListConnections(ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			d, err := t.Az.Can(ctx, t.P, authz.ConnectionUse, connectionScope(r.OrganizationID, r.WorkspaceID))
			if err != nil {
				return err
			}
			if d.Allowed {
				resp.Connections = append(resp.Connections, connectionInfoToProto(dbsqlc.GetConnectionInfoRow(r)))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

// CreateConnection validates the request, checks connection.manage and hands the secret to the
// credential broker, which encrypts and stores it. The API keeps no copy.
func (s *Server) CreateConnection(ctx context.Context, req *connect.Request[yariv1.CreateConnectionRequest]) (*connect.Response[yariv1.CreateConnectionResponse], error) {
	m := req.Msg
	org, err := parseID("organization_id", m.OrganizationId)
	if err != nil {
		return nil, err
	}
	ws := uuid.NullUUID{}
	if m.WorkspaceId != "" {
		id, err := parseID("workspace_id", m.WorkspaceId)
		if err != nil {
			return nil, err
		}
		ws = uuid.NullUUID{UUID: id, Valid: true}
	}
	methods, ok := connectionAuthMethods[m.Provider]
	if !ok {
		return nil, invalid("provider %q cannot be connected yet; supported: %s", m.Provider, strings.Join(brokerclient.Providers, ", "))
	}
	if !slices.Contains(methods, m.AuthMethod) {
		return nil, invalid("auth_method for %s must be one of: %s", m.Provider, strings.Join(methods, ", "))
	}
	name := strings.TrimSpace(m.Name)
	if name == "" || len(name) > 100 {
		return nil, invalid("name is required and at most 100 characters")
	}
	secret := strings.TrimSpace(m.Secret)
	if secret == "" || len(secret) > maxConnectionSecret {
		return nil, invalid("secret is required")
	}
	if s.Broker == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("the credential broker is not configured"))
	}

	var principal uuid.UUID
	err = s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
		scope := connectionScope(org, ws)
		if ws.Valid {
			ok, err := t.scopeExists(ctx, scope)
			if err != nil {
				return err
			}
			if !ok {
				return connect.NewError(connect.CodeNotFound, errors.New("workspace not found"))
			}
		}
		if _, err := t.check(ctx, authz.ConnectionManage, scope); err != nil {
			return err
		}
		principal = t.P.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	c, err := s.Broker.CreateConnection(ctx, brokerclient.CreateConnectionRequest{
		OrganizationID: org, WorkspaceID: ws.UUID, PrincipalID: principal, Provider: m.Provider,
		Name: name, AuthMethod: m.AuthMethod, Secret: secret,
	})
	if err != nil {
		return nil, brokerErr(err)
	}
	info, err := s.connectionInfo(ctx, org, c.ID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&yariv1.CreateConnectionResponse{Connection: info}), nil
}

// RotateConnection replaces the secret of a Connection through the broker.
func (s *Server) RotateConnection(ctx context.Context, req *connect.Request[yariv1.RotateConnectionRequest]) (*connect.Response[yariv1.RotateConnectionResponse], error) {
	id, err := parseID("connection_id", req.Msg.ConnectionId)
	if err != nil {
		return nil, err
	}
	secret := strings.TrimSpace(req.Msg.Secret)
	if secret == "" || len(secret) > maxConnectionSecret {
		return nil, invalid("secret is required")
	}
	if s.Broker == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("the credential broker is not configured"))
	}
	var org, principal uuid.UUID
	err = s.findOrg(ctx, "connection", func(ctx context.Context, t *tx) error {
		info, err := t.Q.GetConnectionInfo(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotHere
		}
		if err != nil {
			return err
		}
		if _, err := t.check(ctx, authz.ConnectionManage, connectionScope(info.OrganizationID, info.WorkspaceID)); err != nil {
			return err
		}
		org, principal = t.Org, t.P.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := s.Broker.RotateConnection(ctx, id, brokerclient.RotateConnectionRequest{
		OrganizationID: org, PrincipalID: principal, Secret: secret,
	}); err != nil {
		return nil, brokerErr(err)
	}
	info, err := s.connectionInfo(ctx, org, id)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&yariv1.RotateConnectionResponse{Connection: info}), nil
}

// DeleteConnection removes a Connection. Its leases go with it (ON DELETE CASCADE), so any
// apply using it stops at its next provider request.
func (s *Server) DeleteConnection(ctx context.Context, req *connect.Request[yariv1.DeleteConnectionRequest]) (*connect.Response[yariv1.DeleteConnectionResponse], error) {
	id, err := parseID("connection_id", req.Msg.ConnectionId)
	if err != nil {
		return nil, err
	}
	err = s.findOrg(ctx, "connection", func(ctx context.Context, t *tx) error {
		info, err := t.Q.GetConnectionInfo(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotHere
		}
		if err != nil {
			return err
		}
		scope := connectionScope(info.OrganizationID, info.WorkspaceID)
		if _, err := t.check(ctx, authz.ConnectionManage, scope); err != nil {
			return err
		}
		if _, err := t.Q.DeleteConnection(ctx, id); err != nil {
			return err
		}
		return t.audit(ctx, "connection.delete", scope, info.Name,
			map[string]any{"connection_id": id, "provider": info.Provider}, uuid.Nil, uuid.Nil)
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&yariv1.DeleteConnectionResponse{}), nil
}

func (s *Server) connectionInfo(ctx context.Context, org, id uuid.UUID) (*yariv1.Connection, error) {
	var out *yariv1.Connection
	err := s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
		r, err := t.Q.GetConnectionInfo(ctx, id)
		if err != nil {
			return err
		}
		out = connectionInfoToProto(r)
		return nil
	})
	return out, err
}

// brokerErr turns a broker error into a Connect error without any detail from the request.
func brokerErr(err error) error {
	switch {
	case errors.Is(err, brokerclient.ErrConflict):
		return connect.NewError(connect.CodeAlreadyExists, errors.New("a Connection for this provider already exists in this scope; rotate it instead"))
	case errors.Is(err, brokerclient.ErrBadRequest):
		return connect.NewError(connect.CodeInvalidArgument, errors.New("the credential broker refused the request"))
	case errors.Is(err, brokerclient.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, errors.New("connection not found"))
	}
	return connect.NewError(connect.CodeUnavailable, fmt.Errorf("credential broker unavailable"))
}
