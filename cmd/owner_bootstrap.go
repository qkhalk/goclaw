package cmd

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/permissions"
	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// ownerMembershipStore is the subset of store.TenantStore needed to
// bootstrap gateway owners into the master tenant.
type ownerMembershipStore interface {
	GetUserRole(ctx context.Context, tenantID uuid.UUID, userID string) (string, error)
	AddUser(ctx context.Context, tenantID uuid.UUID, userID, role string) error
}

// ensureOwnerTenantMemberships guarantees every configured gateway owner is a
// member of the master tenant.
//
// Migration 000027 seeds the master tenant row itself but cannot know the
// configured owner IDs, and nothing else inserts the membership — so fresh
// installs end up with an empty tenant_users table and the owner hits
// "no access to any tenant" once the onboarding session expires. AddUser is
// idempotent (ON CONFLICT DO UPDATE), so running this on every start is safe
// and also repairs existing broken installs.
func ensureOwnerTenantMemberships(ctx context.Context, ts ownerMembershipStore, ownerIDs []string) {
	for _, ownerID := range ownerIDs {
		if strings.TrimSpace(ownerID) == "" {
			continue
		}
		role, err := ts.GetUserRole(ctx, store.MasterTenantID, ownerID)
		if err != nil {
			slog.Warn("owner bootstrap: role lookup failed", "owner", ownerID, "error", err)
			continue
		}
		if role != "" {
			continue
		}
		if err := ts.AddUser(ctx, store.MasterTenantID, ownerID, string(permissions.RoleOwner)); err != nil {
			slog.Warn("owner bootstrap: membership insert failed", "owner", ownerID, "error", err)
			continue
		}
		slog.Info("owner bootstrap: added gateway owner to master tenant", "owner", ownerID)
	}
}
