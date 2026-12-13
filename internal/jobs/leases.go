package jobs

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/synapsbranch-ux/yari.run/internal/broker/client"
	"github.com/synapsbranch-ux/yari.run/internal/orchestrator"
	"github.com/synapsbranch-ux/yari.run/internal/provider"
)

// PlanLeases gives a plan apply its provider leases and ends them when the apply finishes.
type PlanLeases interface {
	ForPlan(orgID, planID uuid.UUID) orchestrator.Leaser
	Release(ctx context.Context, orgID, planID uuid.UUID) error
}

// BrokerLeases gets leases from the credential broker. The worker never sees a provider token:
// each lease routes the adapter's requests through the broker.
type BrokerLeases struct{ Client *client.Client }

// ForPlan returns a leaser that asks the broker for an apply lease per provider the first time
// the plan needs that provider, and again when that lease is about to expire.
func (b BrokerLeases) ForPlan(orgID, planID uuid.UUID) orchestrator.Leaser {
	var mu sync.Mutex
	leases := map[string]*client.Lease{}
	return orchestrator.LeaserFunc(func(ctx context.Context, providerID string) (provider.Lease, error) {
		mu.Lock()
		defer mu.Unlock()
		if l, ok := leases[providerID]; ok && time.Until(l.ExpiresAt) > time.Minute {
			return l, nil
		}
		l, err := b.Client.IssueLease(ctx, client.LeaseRequest{
			OrganizationID: orgID, PlanID: planID, Provider: providerID, Operation: "apply",
		})
		if err != nil {
			return nil, err
		}
		leases[providerID] = l
		return l, nil
	})
}

// Release revokes every lease of the plan.
func (b BrokerLeases) Release(ctx context.Context, orgID, planID uuid.UUID) error {
	return b.Client.RevokePlanLeases(ctx, orgID, planID)
}
