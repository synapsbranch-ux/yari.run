package api

import (
	"context"
	"encoding/base64"
	"strconv"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/authz"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
)

const (
	defaultAuditPage = 50
	maxAuditPage     = 200
)

// ListAuditEvents lists audit events, newest first. Needs audit.read on the Organization.
func (s *Server) ListAuditEvents(ctx context.Context, req *connect.Request[yariv1.ListAuditEventsRequest]) (*connect.Response[yariv1.ListAuditEventsResponse], error) {
	org, err := parseID("organization_id", req.Msg.OrganizationId)
	if err != nil {
		return nil, err
	}
	size := int(req.Msg.PageSize)
	if size <= 0 {
		size = defaultAuditPage
	}
	if size > maxAuditPage {
		size = maxAuditPage
	}
	var before int64
	if req.Msg.PageToken != "" {
		raw, err := base64.RawURLEncoding.DecodeString(req.Msg.PageToken)
		if err == nil {
			before, err = strconv.ParseInt(string(raw), 10, 64)
		}
		if err != nil || before <= 0 {
			return nil, invalid("page_token is invalid")
		}
	}
	params, err := auditFilters(req.Msg)
	if err != nil {
		return nil, err
	}
	params.BeforeID = before
	params.PageSize = int32(size + 1)

	resp := &yariv1.ListAuditEventsResponse{}
	err = s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
		if _, err := t.check(ctx, authz.AuditRead, authz.Scope{Type: authz.ScopeOrganization, ID: org}); err != nil {
			return err
		}
		rows, err := t.Q.ListAuditEvents(ctx, params)
		if err != nil {
			return err
		}
		if len(rows) > size {
			rows = rows[:size]
			resp.NextPageToken = base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(rows[len(rows)-1].ID, 10)))
		}
		for _, r := range rows {
			e, err := auditToProto(r)
			if err != nil {
				return err
			}
			resp.Events = append(resp.Events, e)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

// auditPrincipalKinds are the kinds a principal_kind filter accepts.
var auditPrincipalKinds = map[string]bool{"human": true, "agent": true, "api_key": true, "ci": true}

// auditFilters turns the optional filters of a request into query parameters.
func auditFilters(m *yariv1.ListAuditEventsRequest) (dbsqlc.ListAuditEventsParams, error) {
	var p dbsqlc.ListAuditEventsParams
	if m.Scope != nil {
		sc, err := scopeFromProto(m.Scope)
		if err != nil {
			return p, err
		}
		p.ScopeType = pgtype.Text{String: string(sc.Type), Valid: true}
		p.ScopeID = uuid.NullUUID{UUID: sc.ID, Valid: true}
	}
	if len(m.ActionPrefix) > 100 {
		return p, invalid("action_prefix is too long")
	}
	p.ActionPrefix = m.ActionPrefix
	if m.PrincipalId != "" {
		id, err := parseID("principal_id", m.PrincipalId)
		if err != nil {
			return p, err
		}
		p.PrincipalID = uuid.NullUUID{UUID: id, Valid: true}
	}
	if m.PrincipalKind != "" && !auditPrincipalKinds[m.PrincipalKind] {
		return p, invalid("principal_kind must be human, agent, api_key or ci")
	}
	p.PrincipalKind = m.PrincipalKind
	if m.Since != nil {
		if err := m.Since.CheckValid(); err != nil {
			return p, invalid("since is invalid")
		}
		t := m.Since.AsTime()
		p.Since = &t
	}
	if m.Until != nil {
		if err := m.Until.CheckValid(); err != nil {
			return p, invalid("until is invalid")
		}
		t := m.Until.AsTime()
		p.Until = &t
	}
	if p.Since != nil && p.Until != nil && !p.Until.After(*p.Since) {
		return p, invalid("until must be after since")
	}
	return p, nil
}
