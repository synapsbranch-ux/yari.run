package api_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	yariv1 "github.com/synapsbranch-ux/yari.run/gen/yari/v1"
	"github.com/synapsbranch-ux/yari.run/gen/yari/v1/yariv1connect"
	"github.com/synapsbranch-ux/yari.run/internal/audit"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbtest"
)

// watch opens a notification stream and returns its starting cursor and a channel of notifications.
func watch(t *testing.T, h *harness, a auth, org uuid.UUID, after int64) (int64, <-chan *yariv1.Notification) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := yariv1connect.NewNotificationServiceClient(h.client(), h.url, connect.WithInterceptors(a.intercept()))
	stream, err := c.WatchNotifications(ctx, connect.NewRequest(&yariv1.WatchNotificationsRequest{OrganizationId: org.String(), AfterId: after}))
	require.NoError(t, err)
	require.True(t, stream.Receive(), "first message: %v", stream.Err())
	require.Nil(t, stream.Msg().Notification, "the first message only carries the cursor")
	cursor := stream.Msg().Cursor
	out := make(chan *yariv1.Notification, 32)
	go func() {
		defer close(out)
		for stream.Receive() {
			out <- stream.Msg().Notification
		}
	}()
	return cursor, out
}

func next(t *testing.T, ch <-chan *yariv1.Notification) *yariv1.Notification {
	t.Helper()
	select {
	case n := <-ch:
		require.NotNil(t, n, "stream closed")
		return n
	case <-time.After(5 * time.Second):
		t.Fatal("no notification within 5s")
		return nil
	}
}

func none(t *testing.T, ch <-chan *yariv1.Notification) {
	t.Helper()
	select {
	case n := <-ch:
		t.Fatalf("unexpected notification %v", n)
	case <-time.After(150 * time.Millisecond):
	}
}

func record(t *testing.T, h *harness, e audit.Event) {
	t.Helper()
	require.NoError(t, db.WithTenant(context.Background(), h.pool, e.OrganizationID, func(ctx context.Context, tx pgx.Tx) error {
		return audit.Record(ctx, dbsqlc.New(tx), e)
	}))
}

func TestWatchNotificationsTellsEachPersonWhatConcernsThem(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	o := dbtest.SeedOrg(t, h.pool)
	dev := dbtest.AddMember(t, h.pool, o, "developer", "organization", o.ID)
	viewer := dbtest.AddMember(t, h.pool, o, "viewer", "organization", o.ID)
	dc, oc := h.as(asUser(dev.Subject)), h.as(asUser(o.Subject))

	_, ownerCh := watch(t, h, asUser(o.Subject), o.ID, 0)
	_, devCh := watch(t, h, asUser(dev.Subject), o.ID, 0)
	_, viewerCh := watch(t, h, asUser(viewer.Subject), o.ID, 0)

	// A developer asks to apply on production: the owner can approve and hears about it.
	cp, err := dc.Plan.CreatePlan(ctx, connect.NewRequest(&yariv1.CreatePlanRequest{EnvironmentId: o.ProdEnvID.String(), Changes: []*yariv1.PlanChange{webChange("web", "railway")}}))
	require.NoError(t, err)
	planID := cp.Msg.Plan.Id
	_, err = dc.Plan.ApplyPlan(ctx, connect.NewRequest(&yariv1.ApplyPlanRequest{PlanId: planID}))
	require.NoError(t, err)
	n := next(t, ownerCh)
	require.Equal(t, yariv1.NotificationKind_NOTIFICATION_KIND_APPROVAL_REQUESTED, n.Kind)
	require.Equal(t, planID, n.PlanId)
	require.Equal(t, o.ProdEnvID.String(), n.EnvironmentId)
	require.Equal(t, dev.PrincipalID.String(), n.ActorId)
	none(t, devCh)    // its own request
	none(t, viewerCh) // cannot approve

	// The owner approves: the developer hears it, the owner does not hear its own action.
	_, err = oc.Plan.ApprovePlan(ctx, connect.NewRequest(&yariv1.ApprovePlanRequest{PlanId: planID}))
	require.NoError(t, err)
	n = next(t, devCh)
	require.Equal(t, yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_APPROVED, n.Kind)
	none(t, ownerCh)

	// The worker records a failed apply: only the plan's author hears it, with the error.
	record(t, h, audit.Event{OrganizationID: o.ID, PrincipalID: dev.PrincipalID, Action: "plan.failed",
		ScopeType: "environment", ScopeID: o.ProdEnvID, Target: planID, PlanID: uuid.MustParse(planID),
		Metadata: map[string]any{"status": "failed", "system": true, "error": "railway: quota reached"}})
	n = next(t, devCh)
	require.Equal(t, yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_FAILED, n.Kind)
	require.Equal(t, "railway: quota reached", n.Detail)
	require.Empty(t, n.ActorId)
	none(t, ownerCh)
	none(t, viewerCh)

	// An agent session the owner started ends: the owner hears it.
	ss, err := oc.Agent.StartSession(ctx, connect.NewRequest(&yariv1.StartSessionRequest{EnvironmentId: o.DevEnvID.String(), Goal: "tidy up"}))
	require.NoError(t, err)
	sid := uuid.MustParse(ss.Msg.Session.Id)
	var agent uuid.UUID
	require.NoError(t, db.WithTenant(ctx, h.pool, o.ID, func(ctx context.Context, tx pgx.Tx) error {
		s, err := dbsqlc.New(tx).GetAgentSession(ctx, sid)
		agent = s.AgentPrincipalID
		return err
	}))
	record(t, h, audit.Event{OrganizationID: o.ID, PrincipalID: agent, Action: "agent.session.ended",
		ScopeType: "environment", ScopeID: o.DevEnvID, Target: sid.String(), AgentSessionID: sid,
		Metadata: map[string]any{"status": "succeeded"}})
	n = next(t, ownerCh)
	require.Equal(t, yariv1.NotificationKind_NOTIFICATION_KIND_SESSION_ENDED, n.Kind)
	require.Equal(t, "succeeded", n.Detail)
	require.Equal(t, sid.String(), n.AgentSessionId)
	none(t, devCh)
}

func TestWatchNotificationsCatchesEventsThatCommitLate(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	o := dbtest.SeedOrg(t, h.pool)
	dev := dbtest.AddMember(t, h.pool, o, "developer", "organization", o.ID)
	_, devCh := watch(t, h, asUser(dev.Subject), o.ID, 0)

	cp, err := h.as(asUser(dev.Subject)).Plan.CreatePlan(ctx, connect.NewRequest(&yariv1.CreatePlanRequest{EnvironmentId: o.DevEnvID.String(), Changes: []*yariv1.PlanChange{webChange("web", "railway")}}))
	require.NoError(t, err)
	plan := uuid.MustParse(cp.Msg.Plan.Id)
	event := func(action string) audit.Event {
		return audit.Event{OrganizationID: o.ID, PrincipalID: dev.PrincipalID, Action: action, ScopeType: "environment",
			ScopeID: o.DevEnvID, Target: plan.String(), PlanID: plan, Metadata: map[string]any{"system": true}}
	}

	// A slow transaction takes the lower id, a fast one commits a higher id first.
	inserted, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- db.WithTenant(ctx, h.pool, o.ID, func(ctx context.Context, tx pgx.Tx) error {
			if err := audit.Record(ctx, dbsqlc.New(tx), event("plan.failed")); err != nil {
				return err
			}
			close(inserted)
			<-release
			return nil
		})
	}()
	<-inserted
	record(t, h, event("plan.applied"))
	require.Equal(t, yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_APPLIED, next(t, devCh).Kind)

	close(release)
	require.NoError(t, <-done)
	require.Equal(t, yariv1.NotificationKind_NOTIFICATION_KIND_PLAN_FAILED, next(t, devCh).Kind)
	none(t, devCh) // and nothing is delivered twice
}

func TestWatchNotificationsNeedsMembership(t *testing.T) {
	h := newHarness(t)
	o := dbtest.SeedOrg(t, h.pool)
	other := dbtest.SeedOrg(t, h.pool)
	c := yariv1connect.NewNotificationServiceClient(h.client(), h.url, connect.WithInterceptors(asUser(other.Subject).intercept()))
	stream, err := c.WatchNotifications(context.Background(), connect.NewRequest(&yariv1.WatchNotificationsRequest{OrganizationId: o.ID.String()}))
	require.NoError(t, err)
	require.False(t, stream.Receive())
	require.Error(t, stream.Err())
	require.NotEqual(t, connect.CodeUnknown, connect.CodeOf(stream.Err()))
}
