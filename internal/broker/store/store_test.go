package store_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/synapsbranch-ux/yari.run/internal/broker/keys"
	"github.com/synapsbranch-ux/yari.run/internal/broker/store"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbtest"
)

func envelope(t *testing.T) *keys.Envelope {
	t.Helper()
	addr, token := os.Getenv("YARI_TEST_OPENBAO_ADDR"), os.Getenv("YARI_TEST_OPENBAO_TOKEN")
	if addr == "" || token == "" {
		t.Skip("YARI_TEST_OPENBAO_ADDR and YARI_TEST_OPENBAO_TOKEN are not set")
	}
	require.NoError(t, keys.EnsureTransitKey(context.Background(), addr, token, "transit", "yari-store-test"))
	w, err := keys.NewOpenBao(addr, "transit", "yari-store-test", token)
	require.NoError(t, err)
	return &keys.Envelope{W: w}
}

type fixture struct {
	app   *dbtest.Org
	store *store.Store
	plan  uuid.UUID
}

func setup(t *testing.T) fixture {
	t.Helper()
	appPool := dbtest.Pool(t)
	brokerPool := dbtest.BrokerPool(t)
	env := envelope(t)
	o := dbtest.SeedOrg(t, appPool)
	planID := db.NewID()
	err := db.WithTenant(context.Background(), appPool, o.ID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := dbsqlc.New(tx).CreatePlan(ctx, dbsqlc.CreatePlanParams{
			ID: planID, OrganizationID: o.ID, EnvironmentID: o.DevEnvID, CreatedBy: o.PrincipalID,
			Status: "applying", Changes: []byte("[]"), Risk: "low",
		})
		return err
	})
	require.NoError(t, err)
	return fixture{app: &o, store: &store.Store{Pool: brokerPool, Envelope: env}, plan: planID}
}

func setPlanStatus(t *testing.T, f fixture, status string) {
	t.Helper()
	err := db.WithTenant(context.Background(), dbtest.Pool(t), f.app.ID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := dbsqlc.New(tx).SetPlanStatus(ctx, dbsqlc.SetPlanStatusParams{ID: f.plan, Status: status})
		return err
	})
	require.NoError(t, err)
}

func TestConnectionLeaseRedeemRevoke(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	secret := []byte("railway-token-value-1")
	conn, err := f.store.CreateConnection(ctx, store.NewConnection{
		OrganizationID: f.app.ID, Provider: "railway", Name: "Railway team", AuthMethod: "token",
		Secret: secret, PrincipalID: f.app.PrincipalID,
	})
	require.NoError(t, err)
	require.Equal(t, make([]byte, len(secret)), secret, "the caller's copy of the secret is wiped")
	require.Equal(t, "openbao:transit/yari-store-test", conn.KmsKeyRef)

	_, err = f.store.IssueLease(ctx, store.LeaseRequest{
		OrganizationID: f.app.ID, PlanID: f.plan, Provider: "vercel", Operation: store.OpApply, Caller: "worker",
	})
	require.ErrorIs(t, err, store.ErrNoConnection)

	lease, err := f.store.IssueLease(ctx, store.LeaseRequest{
		OrganizationID: f.app.ID, PlanID: f.plan, Provider: "railway", Operation: store.OpApply, Caller: "worker",
	})
	require.NoError(t, err)
	require.Len(t, lease.Secret, 46)
	require.WithinDuration(t, time.Now().Add(store.DefaultLeaseTTL), lease.ExpiresAt, time.Minute)

	_, err = f.store.Redeem(ctx, lease.Secret, "api")
	require.ErrorIs(t, err, store.ErrLeaseInvalid, "a lease is bound to the service it was issued to")
	_, err = f.store.Redeem(ctx, lease.Secret+"x", "worker")
	require.ErrorIs(t, err, store.ErrLeaseInvalid)

	cred, err := f.store.Redeem(ctx, lease.Secret, "worker")
	require.NoError(t, err)
	require.Equal(t, "railway-token-value-1", string(cred.Token))
	require.Equal(t, f.app.PrincipalID, cred.PrincipalID)
	require.NoError(t, f.store.RecordUse(ctx, cred, store.Use{Method: "POST", Host: "backboard.railway.com", Path: "/graphql/v2", Status: 200}))
	cred.Wipe()
	require.Equal(t, make([]byte, len("railway-token-value-1")), cred.Token)

	// Rotation replaces the secret; the lease now yields the new one.
	require.NoError(t, f.store.RotateConnection(ctx, f.app.ID, conn.ID, f.app.PrincipalID, []byte("railway-token-value-2")))
	cred, err = f.store.Redeem(ctx, lease.Secret, "worker")
	require.NoError(t, err)
	require.Equal(t, "railway-token-value-2", string(cred.Token))

	// An apply lease dies with its plan.
	setPlanStatus(t, f, "applied")
	_, err = f.store.Redeem(ctx, lease.Secret, "worker")
	require.ErrorIs(t, err, store.ErrLeaseInvalid)
	_, err = f.store.IssueLease(ctx, store.LeaseRequest{
		OrganizationID: f.app.ID, PlanID: f.plan, Provider: "railway", Operation: store.OpApply, Caller: "worker",
	})
	require.ErrorIs(t, err, store.ErrPlanNotActive)

	// Revocation.
	setPlanStatus(t, f, "applying")
	_, err = f.store.Redeem(ctx, lease.Secret, "worker")
	require.NoError(t, err)
	require.NoError(t, f.store.RevokePlanLeases(ctx, f.app.ID, f.plan))
	_, err = f.store.Redeem(ctx, lease.Secret, "worker")
	require.ErrorIs(t, err, store.ErrLeaseInvalid)

	// Every step is in the audit log, and no audit row contains the secret.
	var actions []string
	err = db.WithTenant(ctx, dbtest.Pool(t), f.app.ID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT action, metadata::text FROM audit_events ORDER BY id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a, m string
			if err := rows.Scan(&a, &m); err != nil {
				return err
			}
			require.NotContains(t, m, "railway-token-value")
			require.NotContains(t, m, lease.Secret)
			actions = append(actions, a)
		}
		return rows.Err()
	})
	require.NoError(t, err)
	require.Subset(t, actions, []string{"connection.create", "credential.lease.grant", "credential.lease.use", "connection.rotate", "credential.lease.revoke"})
}

func TestReadLeaseAndExpiry(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	ws := uuid.NullUUID{UUID: f.app.WorkspaceID, Valid: true}
	_, err := f.store.CreateConnection(ctx, store.NewConnection{
		OrganizationID: f.app.ID, WorkspaceID: ws, Provider: "vercel", Name: "Vercel", AuthMethod: "token",
		Secret: []byte("vercel-token"), PrincipalID: f.app.PrincipalID,
	})
	require.NoError(t, err)

	_, err = f.store.IssueLease(ctx, store.LeaseRequest{
		OrganizationID: f.app.ID, Provider: "vercel", Operation: store.OpObserve, Caller: "worker",
	})
	require.ErrorIs(t, err, store.ErrBadRequest, "a read lease names a workspace and a principal")

	now := time.Now()
	f.store.Now = func() time.Time { return now }
	lease, err := f.store.IssueLease(ctx, store.LeaseRequest{
		OrganizationID: f.app.ID, WorkspaceID: f.app.WorkspaceID, PrincipalID: f.app.PrincipalID,
		Provider: "vercel", Operation: store.OpObserve, Caller: "worker", TTL: time.Hour,
	})
	require.NoError(t, err)
	require.WithinDuration(t, now.Add(store.DefaultLeaseTTL), lease.ExpiresAt, time.Second, "TTL is capped")

	_, err = f.store.Redeem(ctx, lease.Secret, "worker")
	require.NoError(t, err)
	f.store.Now = func() time.Time { return now.Add(store.DefaultLeaseTTL + time.Second) }
	_, err = f.store.Redeem(ctx, lease.Secret, "worker")
	require.ErrorIs(t, err, store.ErrLeaseInvalid)
}

func TestTamperedRowFailsToOpen(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	a, err := f.store.CreateConnection(ctx, store.NewConnection{
		OrganizationID: f.app.ID, Provider: "railway", Name: "A", AuthMethod: "token",
		Secret: []byte("token-a"), PrincipalID: f.app.PrincipalID,
	})
	require.NoError(t, err)
	b, err := f.store.CreateConnection(ctx, store.NewConnection{
		OrganizationID: f.app.ID, WorkspaceID: uuid.NullUUID{UUID: f.app.WorkspaceID, Valid: true},
		Provider: "railway", Name: "B", AuthMethod: "token", Secret: []byte("token-b"), PrincipalID: f.app.PrincipalID,
	})
	require.NoError(t, err)

	// Copy A's ciphertext into B, as an attacker with write access to the table could.
	err = db.WithTenant(ctx, f.store.Pool, f.app.ID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE connections SET ciphertext = a.ciphertext, wrapped_data_key = a.wrapped_data_key
			FROM connections a WHERE a.id = $1 AND connections.id = $2`, a.ID, b.ID)
		return err
	})
	require.NoError(t, err)

	lease, err := f.store.IssueLease(ctx, store.LeaseRequest{
		OrganizationID: f.app.ID, PlanID: f.plan, Provider: "railway", Operation: store.OpApply, Caller: "worker",
	})
	require.NoError(t, err)
	_, err = f.store.Redeem(ctx, lease.Secret, "worker")
	require.ErrorIs(t, err, keys.ErrDecrypt, "the workspace Connection B wins and its moved ciphertext fails")
}

func TestAppRoleCannotReadSecrets(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	_, err := f.store.CreateConnection(ctx, store.NewConnection{
		OrganizationID: f.app.ID, Provider: "supabase", Name: "Supabase", AuthMethod: "token",
		Secret: []byte("sb-token"), PrincipalID: f.app.PrincipalID,
	})
	require.NoError(t, err)

	app := dbtest.Pool(t)
	for _, q := range []string{
		`SELECT ciphertext FROM connections`,
		`SELECT wrapped_data_key FROM connections`,
		`SELECT * FROM connections`,
		`SELECT secret_hash FROM credential_leases`,
		`INSERT INTO connections (id, organization_id, provider, name, auth_method, ciphertext, wrapped_data_key, kms_key_ref)
		 VALUES (gen_random_uuid(), current_setting('yari.organization_id')::uuid, 'x', 'x', 'x', '', '', '')`,
		`SELECT credential_lease_organization('\x00')`,
	} {
		err := db.WithTenant(ctx, app, f.app.ID, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, q)
			return err
		})
		require.ErrorContains(t, err, "permission denied", q)
	}

	// The descriptive columns stay readable for the API.
	err = db.WithTenant(ctx, app, f.app.ID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := dbsqlc.New(tx).ListConnections(ctx)
		require.Len(t, rows, 1)
		b, _ := json.Marshal(rows)
		require.NotContains(t, string(b), "sb-token")
		return err
	})
	require.NoError(t, err)
}

func TestRewrapAfterKeyRotation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	conn, err := f.store.CreateConnection(ctx, store.NewConnection{
		OrganizationID: f.app.ID, Provider: "railway", Name: "Railway", AuthMethod: "token",
		Secret: []byte("token-before-rotation"), PrincipalID: f.app.PrincipalID,
	})
	require.NoError(t, err)

	addr, token := os.Getenv("YARI_TEST_OPENBAO_ADDR"), os.Getenv("YARI_TEST_OPENBAO_TOKEN")
	require.NoError(t, keys.RotateTransitKey(ctx, addr, token, "transit", "yari-store-test"))

	version := func() string {
		var w []byte
		require.NoError(t, db.WithTenant(ctx, f.store.Pool, f.app.ID, func(ctx context.Context, tx pgx.Tx) error {
			row, err := dbsqlc.New(tx).GetConnectionSecret(ctx, conn.ID)
			w = row.WrappedDataKey
			return err
		}))
		return string(w[:len("vault:vN")+3])
	}
	before := version()
	res, err := f.store.RewrapAll(ctx, f.store.Envelope.W.(keys.Rewrapper))
	require.NoError(t, err)
	require.GreaterOrEqual(t, res.Rewrapped, 1)
	require.NotEqual(t, before, version(), "the wrapped key moved to the new key version")

	lease, err := f.store.IssueLease(ctx, store.LeaseRequest{
		OrganizationID: f.app.ID, PlanID: f.plan, Provider: "railway", Operation: store.OpApply, Caller: "worker",
	})
	require.NoError(t, err)
	cred, err := f.store.Redeem(ctx, lease.Secret, "worker")
	require.NoError(t, err)
	require.Equal(t, "token-before-rotation", string(cred.Token))
}
