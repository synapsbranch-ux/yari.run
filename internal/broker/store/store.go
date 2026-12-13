// Package store keeps Connection secrets and credential leases for the credential broker. Only
// cmd/broker links it: it opens secrets, and it needs the yari_broker database role, which alone
// may read ciphertext and wrapped data keys (migration 00006).
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/synapsbranch-ux/yari.run/internal/audit"
	"github.com/synapsbranch-ux/yari.run/internal/broker/keys"
	"github.com/synapsbranch-ux/yari.run/internal/db"
	"github.com/synapsbranch-ux/yari.run/internal/db/dbsqlc"
)

// Operations a lease can be issued for. Only apply changes provider state, and only apply needs a
// Plan that is applying.
const (
	OpApply    = "apply"
	OpValidate = "validate"
	OpObserve  = "observe"
	OpLogs     = "logs"
	OpMetrics  = "metrics"
)

// DefaultLeaseTTL is how long a lease lives unless the caller asks for less (threat S2).
const DefaultLeaseTTL = 15 * time.Minute

// Errors returned to callers. Their text never contains a secret.
var (
	ErrNotFound      = errors.New("store: not found")
	ErrNoConnection  = errors.New("store: no Connection for this provider in this workspace")
	ErrPlanNotActive = errors.New("store: plan is not applying")
	ErrLeaseInvalid  = errors.New("store: lease is unknown, expired or revoked")
	ErrBadRequest    = errors.New("store: invalid request")
	ErrConflict      = errors.New("store: a Connection for this provider already exists in this scope")
)

// Store is the broker's persistence. Pool must connect as yari_broker.
type Store struct {
	Pool     *pgxpool.Pool
	Envelope *keys.Envelope
	Now      func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// ConnectionAAD binds a ciphertext to its row: moving or editing the row makes it fail to open
// (threat T1).
func ConnectionAAD(id, orgID uuid.UUID, workspaceID uuid.NullUUID, provider string) []byte {
	ws := ""
	if workspaceID.Valid {
		ws = workspaceID.UUID.String()
	}
	return []byte("yari.connection.v1|" + id.String() + "|" + orgID.String() + "|" + ws + "|" + provider)
}

// NewConnection is a Connection to store. Secret is wiped by CreateConnection.
type NewConnection struct {
	OrganizationID uuid.UUID
	WorkspaceID    uuid.NullUUID // invalid for an organization-wide Connection
	Provider       string
	Name           string
	AuthMethod     string
	Secret         []byte
	PrincipalID    uuid.UUID // who created it, for the audit log
}

// Connection is the descriptive part of a Connection. It never holds the secret.
type Connection = dbsqlc.InsertConnectionRow

// CreateConnection encrypts the secret and stores the Connection, with an audit row.
func (s *Store) CreateConnection(ctx context.Context, nc NewConnection) (Connection, error) {
	defer keys.Wipe(nc.Secret)
	if nc.OrganizationID == uuid.Nil || nc.PrincipalID == uuid.Nil || nc.Provider == "" || nc.Name == "" ||
		nc.AuthMethod == "" || len(nc.Secret) == 0 {
		return Connection{}, ErrBadRequest
	}
	id := db.NewID()
	sealed, err := s.Envelope.Seal(ctx, nc.Secret, ConnectionAAD(id, nc.OrganizationID, nc.WorkspaceID, nc.Provider))
	if err != nil {
		return Connection{}, err
	}
	var out Connection
	err = db.WithTenant(ctx, s.Pool, nc.OrganizationID, func(ctx context.Context, tx pgx.Tx) error {
		q := dbsqlc.New(tx)
		row, err := q.InsertConnection(ctx, dbsqlc.InsertConnectionParams{
			ID: id, OrganizationID: nc.OrganizationID, WorkspaceID: nc.WorkspaceID, Provider: nc.Provider,
			Name: nc.Name, AuthMethod: nc.AuthMethod, Ciphertext: sealed.Ciphertext,
			WrappedDataKey: sealed.WrappedDataKey, KmsKeyRef: sealed.KeyRef,
		})
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrConflict
		}
		if err != nil {
			return fmt.Errorf("store: insert connection: %w", err)
		}
		out = row
		return audit.Record(ctx, q, audit.Event{
			OrganizationID: nc.OrganizationID, PrincipalID: nc.PrincipalID, Action: "connection.create",
			ScopeType: "organization", ScopeID: nc.OrganizationID, Target: nc.Name,
			Metadata: map[string]any{"connection_id": id, "provider": nc.Provider, "auth_method": nc.AuthMethod},
		})
	})
	return out, err
}

// RotateConnection replaces the secret of a Connection with a new one under a fresh data key.
func (s *Store) RotateConnection(ctx context.Context, orgID, id, principalID uuid.UUID, secret []byte) error {
	defer keys.Wipe(secret)
	if len(secret) == 0 || principalID == uuid.Nil {
		return ErrBadRequest
	}
	return db.WithTenant(ctx, s.Pool, orgID, func(ctx context.Context, tx pgx.Tx) error {
		q := dbsqlc.New(tx)
		cur, err := q.GetConnectionSecret(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("store: load connection: %w", err)
		}
		sealed, err := s.Envelope.Seal(ctx, secret, ConnectionAAD(cur.ID, cur.OrganizationID, cur.WorkspaceID, cur.Provider))
		if err != nil {
			return err
		}
		if _, err := q.RotateConnectionSecret(ctx, dbsqlc.RotateConnectionSecretParams{
			ID: id, Ciphertext: sealed.Ciphertext, WrappedDataKey: sealed.WrappedDataKey, KmsKeyRef: sealed.KeyRef,
		}); err != nil {
			return fmt.Errorf("store: rotate connection: %w", err)
		}
		return audit.Record(ctx, q, audit.Event{
			OrganizationID: orgID, PrincipalID: principalID, Action: "connection.rotate",
			ScopeType: "organization", ScopeID: orgID, Target: id.String(),
			Metadata: map[string]any{"connection_id": id, "provider": cur.Provider},
		})
	})
}

// LeaseRequest asks for a lease. An apply lease names a Plan that is applying; the Plan gives the
// workspace and the principal. A read lease names the workspace and the principal directly.
type LeaseRequest struct {
	OrganizationID uuid.UUID
	PlanID         uuid.UUID
	WorkspaceID    uuid.UUID
	PrincipalID    uuid.UUID
	Provider       string
	Operation      string
	Caller         string // the calling service, from its broker token
	TTL            time.Duration
}

// Lease is an issued lease. Secret is shown to the caller once and stored only as a hash.
type Lease struct {
	ID        uuid.UUID
	Secret    string
	Provider  string
	ExpiresAt time.Time
}

// IssueLease checks the request against the database and issues a lease (threats S1, S2, R1).
func (s *Store) IssueLease(ctx context.Context, r LeaseRequest) (Lease, error) {
	if r.OrganizationID == uuid.Nil || r.Provider == "" || r.Caller == "" {
		return Lease{}, ErrBadRequest
	}
	switch r.Operation {
	case OpApply:
		if r.PlanID == uuid.Nil {
			return Lease{}, ErrBadRequest
		}
	case OpValidate, OpObserve, OpLogs, OpMetrics:
		if r.PlanID == uuid.Nil && (r.WorkspaceID == uuid.Nil || r.PrincipalID == uuid.Nil) {
			return Lease{}, ErrBadRequest
		}
	default:
		return Lease{}, ErrBadRequest
	}
	ttl := r.TTL
	if ttl <= 0 || ttl > DefaultLeaseTTL {
		ttl = DefaultLeaseTTL
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Lease{}, fmt.Errorf("store: lease secret: %w", err)
	}
	secret := "yl_" + base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(secret))
	expires := s.now().Add(ttl)

	var out Lease
	err := db.WithTenant(ctx, s.Pool, r.OrganizationID, func(ctx context.Context, tx pgx.Tx) error {
		q := dbsqlc.New(tx)
		workspace, principal := r.WorkspaceID, r.PrincipalID
		if r.PlanID != uuid.Nil {
			plan, err := q.GetPlanScope(ctx, r.PlanID)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return fmt.Errorf("store: load plan: %w", err)
			}
			if r.Operation == OpApply && plan.Status != "applying" {
				return ErrPlanNotActive
			}
			workspace, principal = plan.WorkspaceID, plan.CreatedBy
		}
		conn, err := q.ResolveConnection(ctx, dbsqlc.ResolveConnectionParams{
			Provider: r.Provider, WorkspaceID: uuid.NullUUID{UUID: workspace, Valid: true},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoConnection
		}
		if err != nil {
			return fmt.Errorf("store: resolve connection: %w", err)
		}
		row, err := q.InsertCredentialLease(ctx, dbsqlc.InsertCredentialLeaseParams{
			ID: db.NewID(), OrganizationID: r.OrganizationID, ConnectionID: conn.ID,
			PlanID: uuid.NullUUID{UUID: r.PlanID, Valid: r.PlanID != uuid.Nil}, Provider: r.Provider,
			PrincipalID: principal, Operation: r.Operation, Caller: r.Caller, SecretHash: hash[:], ExpiresAt: expires,
		})
		if err != nil {
			return fmt.Errorf("store: insert lease: %w", err)
		}
		out = Lease{ID: row.ID, Secret: secret, Provider: row.Provider, ExpiresAt: row.ExpiresAt}
		return audit.Record(ctx, q, audit.Event{
			OrganizationID: r.OrganizationID, PrincipalID: principal, Action: "credential.lease.grant",
			ScopeType: "workspace", ScopeID: workspace, Target: conn.Name, PlanID: r.PlanID,
			Metadata: map[string]any{
				"lease_id": row.ID, "connection_id": conn.ID, "provider": r.Provider,
				"operation": r.Operation, "caller": r.Caller, "expires_at": expires.UTC().Format(time.RFC3339),
			},
		})
	})
	return out, err
}

// Credential is a decrypted provider credential, valid for one forwarded request. Call Wipe when
// the request is done.
type Credential struct {
	LeaseID        uuid.UUID
	OrganizationID uuid.UUID
	PlanID         uuid.UUID
	ConnectionID   uuid.UUID
	Provider       string
	AuthMethod     string
	PrincipalID    uuid.UUID
	Operation      string
	Token          []byte
}

// Wipe zeroes the token.
func (c *Credential) Wipe() { keys.Wipe(c.Token) }

// Redeem checks a lease secret and returns the Connection's credential. The lease must belong to
// caller, be unexpired and unrevoked, and for apply its Plan must still be applying.
func (s *Store) Redeem(ctx context.Context, secret, caller string) (*Credential, error) {
	if secret == "" {
		return nil, ErrLeaseInvalid
	}
	hash := sha256.Sum256([]byte(secret))
	orgID, err := dbsqlc.New(s.Pool).CredentialLeaseOrganization(ctx, hash[:])
	if err != nil || orgID == uuid.Nil {
		return nil, ErrLeaseInvalid
	}
	var cred *Credential
	err = db.WithTenant(ctx, s.Pool, orgID, func(ctx context.Context, tx pgx.Tx) error {
		q := dbsqlc.New(tx)
		l, err := q.GetCredentialLeaseBySecret(ctx, hash[:])
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLeaseInvalid
		}
		if err != nil {
			return fmt.Errorf("store: load lease: %w", err)
		}
		if l.RevokedAt != nil || !s.now().Before(l.ExpiresAt) || l.Caller != caller {
			return ErrLeaseInvalid
		}
		if l.Operation == OpApply {
			plan, err := q.GetPlanScope(ctx, l.PlanID.UUID)
			if err != nil || plan.Status != "applying" {
				return ErrLeaseInvalid
			}
		}
		info, err := q.GetConnectionInfo(ctx, l.ConnectionID)
		if err != nil {
			return fmt.Errorf("store: load connection: %w", err)
		}
		row, err := q.GetConnectionSecret(ctx, l.ConnectionID)
		if err != nil {
			return fmt.Errorf("store: load connection secret: %w", err)
		}
		token, err := s.Envelope.Open(ctx, keys.Sealed{
			Ciphertext: row.Ciphertext, WrappedDataKey: row.WrappedDataKey, KeyRef: row.KmsKeyRef,
		}, ConnectionAAD(row.ID, row.OrganizationID, row.WorkspaceID, row.Provider))
		if err != nil {
			return err
		}
		cred = &Credential{
			LeaseID: l.ID, OrganizationID: l.OrganizationID, PlanID: l.PlanID.UUID, ConnectionID: l.ConnectionID,
			Provider: l.Provider, AuthMethod: info.AuthMethod, PrincipalID: l.PrincipalID, Operation: l.Operation,
			Token: token,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cred, nil
}

// Use is one forwarded request, for the audit log. It never holds headers or bodies.
type Use struct {
	Method string
	Host   string
	Path   string
	Status int
}

// RecordUse writes an audit row for one forwarded request (threat R1).
func (s *Store) RecordUse(ctx context.Context, c *Credential, u Use) error {
	return db.WithTenant(ctx, s.Pool, c.OrganizationID, func(ctx context.Context, tx pgx.Tx) error {
		return audit.Record(ctx, dbsqlc.New(tx), audit.Event{
			OrganizationID: c.OrganizationID, PrincipalID: c.PrincipalID, Action: "credential.lease.use",
			ScopeType: "organization", ScopeID: c.OrganizationID, Target: u.Host, PlanID: c.PlanID,
			Metadata: map[string]any{
				"lease_id": c.LeaseID, "connection_id": c.ConnectionID, "provider": c.Provider,
				"method": u.Method, "host": u.Host, "path": u.Path, "status": u.Status,
			},
		})
	})
}

// RevokePlanLeases ends every lease of a Plan, when the Plan finishes.
func (s *Store) RevokePlanLeases(ctx context.Context, orgID, planID uuid.UUID) error {
	return db.WithTenant(ctx, s.Pool, orgID, func(ctx context.Context, tx pgx.Tx) error {
		q := dbsqlc.New(tx)
		plan, err := q.GetPlanScope(ctx, planID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("store: load plan: %w", err)
		}
		n, err := q.RevokeCredentialLeasesForPlan(ctx, uuid.NullUUID{UUID: planID, Valid: true})
		if err != nil {
			return fmt.Errorf("store: revoke: %w", err)
		}
		if n == 0 {
			return nil
		}
		return audit.Record(ctx, q, audit.Event{
			OrganizationID: orgID, PrincipalID: plan.CreatedBy, Action: "credential.lease.revoke",
			ScopeType: "workspace", ScopeID: plan.WorkspaceID, PlanID: planID,
			Metadata: map[string]any{"revoked": n},
		})
	})
}

// RewrapResult counts what RewrapAll did.
type RewrapResult struct {
	Rewrapped int
	Skipped   int // wrapped by another key reference than the broker's
}

// RewrapAll moves every Connection's wrapped data key to the newest version of the key encryption
// key, after a rotation. Connection ciphertexts do not change, and no data key or secret is ever
// decrypted here.
func (s *Store) RewrapAll(ctx context.Context, rw keys.Rewrapper) (RewrapResult, error) {
	var res RewrapResult
	orgs, err := dbsqlc.New(s.Pool).ConnectionOrganizations(ctx)
	if err != nil {
		return res, fmt.Errorf("store: list organizations: %w", err)
	}
	for _, org := range orgs {
		err := db.WithTenant(ctx, s.Pool, org, func(ctx context.Context, tx pgx.Tx) error {
			q := dbsqlc.New(tx)
			rows, err := q.ListConnectionWrappedKeys(ctx)
			if err != nil {
				return fmt.Errorf("store: list wrapped keys: %w", err)
			}
			for _, r := range rows {
				if r.KmsKeyRef != rw.Ref() {
					res.Skipped++
					continue
				}
				wrapped, err := rw.Rewrap(ctx, r.WrappedDataKey)
				if err != nil {
					return err
				}
				if _, err := q.SetConnectionWrappedKey(ctx, dbsqlc.SetConnectionWrappedKeyParams{
					ID: r.ID, WrappedDataKey: wrapped, KmsKeyRef: r.KmsKeyRef,
				}); err != nil {
					return fmt.Errorf("store: save wrapped key: %w", err)
				}
				res.Rewrapped++
			}
			return nil
		})
		if err != nil {
			return res, err
		}
	}
	return res, nil
}
