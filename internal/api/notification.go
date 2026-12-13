package api

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/internal/authz"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
)

// notifiableActions are the audit actions that can become a notification for someone.
var notifiableActions = []string{
	"plan.apply.requested", "plan.approve", "plan.cancel", "plan.applied", "plan.failed", "agent.session.ended",
}

const (
	notificationPage = 200
	// lateWindow is how long after its insert an audit event is still looked for below the cursor.
	lateWindow = 15 * time.Second
)

// WatchNotifications streams what the caller should hear about in one Organization: plans that
// wait for an approval the caller can give, outcomes of the caller's plans, and the end of agent
// sessions the caller started. It reads the audit log, which every one of these writes in the
// same transaction as the change, so a notification never announces something that did not commit.
func (s *Server) WatchNotifications(ctx context.Context, req *connect.Request[yariv1.WatchNotificationsRequest], stream *connect.ServerStream[yariv1.WatchNotificationsResponse]) error {
	org, err := parseID("organization_id", req.Msg.OrganizationId)
	if err != nil {
		return err
	}
	if req.Msg.AfterId < 0 {
		return invalid("after_id must not be negative")
	}

	var start dbsqlc.AuditCursorRow
	err = s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
		var err error
		start, err = t.Q.AuditCursor(ctx)
		return err
	})
	if err != nil {
		return err
	}
	cursor := req.Msg.AfterId
	since := start.At
	if cursor == 0 || cursor > start.ID {
		// Start at the present. A cursor past the newest event belongs to another database.
		cursor = start.ID
	} else {
		// Resuming: events in the late window may already have been shown, clients drop known ids.
		since = time.Time{}
	}
	if err := stream.Send(&yariv1.WatchNotificationsResponse{Cursor: cursor}); err != nil {
		return err
	}

	seen := map[int64]time.Time{}
	ticker := time.NewTicker(s.WatchPoll)
	defer ticker.Stop()
	for {
		var out []*yariv1.Notification
		err := s.inOrg(ctx, org, func(ctx context.Context, t *tx) error {
			late, err := t.Q.ListLateNotifiableEvents(ctx, dbsqlc.ListLateNotifiableEventsParams{
				AfterID: cursor, Since: since, WindowSeconds: int32(lateWindow / time.Second), Actions: notifiableActions,
			})
			if err != nil {
				return err
			}
			var events []dbsqlc.AuditEvent
			for _, e := range late {
				if _, ok := seen[e.ID]; !ok {
					events = append(events, e)
				}
			}
			for {
				page, err := t.Q.ListNotifiableEventsAfter(ctx, dbsqlc.ListNotifiableEventsAfterParams{
					AfterID: cursor, Actions: notifiableActions, PageSize: notificationPage,
				})
				if err != nil {
					return err
				}
				events = append(events, page...)
				if len(page) > 0 {
					cursor = page[len(page)-1].ID
				}
				if len(page) < notificationPage {
					break
				}
			}
			for _, e := range events {
				seen[e.ID] = e.OccurredAt
				n, err := notificationFor(ctx, t, e)
				if err != nil {
					return err
				}
				if n != nil {
					out = append(out, n)
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		for _, n := range out {
			if err := stream.Send(&yariv1.WatchNotificationsResponse{Notification: n, Cursor: cursor}); err != nil {
				return err
			}
		}
		for id, at := range seen {
			if time.Since(at) > 2*lateWindow {
				delete(seen, id)
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// notificationFor decides whether the caller hears about one audit event, and how. Returns nil
// when the event is not for the caller.
func notificationFor(ctx context.Context, t *tx, e dbsqlc.AuditEvent) (*yariv1.Notification, error) {
	me := t.P.ID
	n := &yariv1.Notification{
		Id: e.ID, OccurredAt: ts(e.OccurredAt), OrganizationId: e.OrganizationID.String(),
		PlanId: idStr(e.PlanID), AgentSessionId: idStr(e.AgentSessionID), ActorId: e.PrincipalID.String(),
	}
	if e.ScopeType == string(authz.ScopeEnvironment) {
		n.EnvironmentId = e.ScopeID.String()
	}
	meta := map[string]any{}
	if len(e.Metadata) > 0 {
		if err := json.Unmarshal(e.Metadata, &meta); err != nil {
			return nil, err
		}
	}

	if e.Action == "agent.session.ended" {
		if !e.AgentSessionID.Valid {
			return nil, nil
		}
		sess, err := t.Q.GetAgentSession(ctx, e.AgentSessionID.UUID)
		if err != nil || sess.StartedBy != me {
			return nil, ignoreNoRows(err)
		}
		n.Kind = yariv1.NotificationKind_NOTIFICATION_KIND_SESSION_ENDED
		n.EnvironmentId = sess.EnvironmentID.String()
		n.ActorId = ""
		n.Detail, _ = meta["status"].(string)
		return n, nil
	}

	if !e.PlanID.Valid {
		return nil, nil
	}
	plan, err := t.Q.GetPlan(ctx, e.PlanID.UUID)
	if err != nil {
		return nil, ignoreNoRows(err)
	}
	n.EnvironmentId = plan.EnvironmentID.String()
	mine, err := ownsPlan(ctx, t, plan, me)
	if err != nil {
		return nil, err
	}
	envScope := authz.Scope{Type: authz.ScopeEnvironment, ID: plan.EnvironmentID}

	switch e.Action {
	case "plan.apply.requested":
		if e.PrincipalID == me || plan.Status != "pending_approval" {
			return nil, nil
		}
		d, err := t.Az.CanApprove(ctx, t.P, envScope, plan.CreatedBy)
		if err != nil || !d.Allowed {
			return nil, err
		}
		n.Kind = yariv1.NotificationKind_NOTIFICATION_KIND_APPROVAL_REQUESTED
		n.Detail, _ = meta["reason"].(string)
		return n, nil

	case "plan.approve", "plan.cancel":
		if e.PrincipalID == me {
			return nil, nil
		}
		if mine {
			n.Kind = yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_APPROVED
			if e.Action == "plan.cancel" {
				n.Kind = yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_CANCELLED
			}
			return n, nil
		}
		d, err := t.Az.CanApprove(ctx, t.P, envScope, plan.CreatedBy)
		if err != nil || !d.Allowed {
			return nil, err
		}
		n.Kind = yariv1.NotificationKind_NOTIFICATION_KIND_APPROVAL_RESOLVED
		return n, nil

	case "plan.applied", "plan.failed":
		if !mine {
			return nil, nil
		}
		n.ActorId = "" // the worker applied it
		n.Kind = yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_APPLIED
		if e.Action == "plan.failed" {
			n.Kind = yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_FAILED
			n.Detail, _ = meta["error"].(string)
		}
		return n, nil
	}
	return nil, nil
}

// ownsPlan reports whether a plan is the principal's: it created the plan, or an agent created it
// in a session the principal started.
func ownsPlan(ctx context.Context, t *tx, p dbsqlc.Plan, who uuid.UUID) (bool, error) {
	if p.CreatedBy == who {
		return true, nil
	}
	if !p.AgentSessionID.Valid {
		return false, nil
	}
	sess, err := t.Q.GetAgentSession(ctx, p.AgentSessionID.UUID)
	if err != nil {
		return false, ignoreNoRows(err)
	}
	return sess.StartedBy == who, nil
}

// ignoreNoRows turns a missing row into no error: a notification about something deleted since
// is dropped, not an error that ends the stream.
func ignoreNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
