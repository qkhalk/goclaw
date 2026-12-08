package pg

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// TestApprovePairingRemovesSiblingRequests pins the cleanup of stale sibling
// pending requests (same sender+channel) when one code is approved - otherwise
// stale codes keep listing on the approval UI after the device is paired.
func TestApprovePairingRemovesSiblingRequests(t *testing.T) {
	s, ctx := newTestPGPairingStore(t)
	tenantID := store.TenantIDFromContext(ctx)

	code, err := s.RequestPairing(ctx, "sib-user", "telegram", "chat-1", "default", nil)
	if err != nil {
		t.Fatalf("RequestPairing: %v", err)
	}

	// Mint a sibling pending row (same sender+channel, different code) - e.g.
	// left over from a per-connection browser sender or a racing double-submit.
	sibID := uuid.Must(uuid.NewV7())
	_, err = s.db.Exec(
		`INSERT INTO pairing_requests (id, code, sender_id, channel, chat_id, account_id, expires_at, created_at, metadata, tenant_id)
		 VALUES ($1, $2, $3, $4, 'chat-1', 'default', $5, $6, '{}'::jsonb, $7)`,
		sibID, "SIBCODE1", "sib-user", "telegram",
		time.Now().Add(10*time.Minute), time.Now(), tenantID,
	)
	if err != nil {
		t.Fatalf("seed sibling: %v", err)
	}

	if _, err := s.ApprovePairing(ctx, code, "operator"); err != nil {
		t.Fatalf("ApprovePairing: %v", err)
	}

	var n int
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM pairing_requests WHERE sender_id = $1 AND channel = $2 AND tenant_id = $3",
		"sib-user", "telegram", tenantID,
	).Scan(&n); err != nil {
		t.Fatalf("count after approve: %v", err)
	}
	if n != 0 {
		t.Fatalf("approve left %d sibling pending requests, want 0", n)
	}
}

// TestDenyPairingRemovesSiblingRequests mirrors the approve cleanup for deny.
func TestDenyPairingRemovesSiblingRequests(t *testing.T) {
	s, ctx := newTestPGPairingStore(t)
	tenantID := store.TenantIDFromContext(ctx)

	code, err := s.RequestPairing(ctx, "sib-deny", "telegram", "chat-1", "default", nil)
	if err != nil {
		t.Fatalf("RequestPairing: %v", err)
	}

	sibID := uuid.Must(uuid.NewV7())
	_, err = s.db.Exec(
		`INSERT INTO pairing_requests (id, code, sender_id, channel, chat_id, account_id, expires_at, created_at, metadata, tenant_id)
		 VALUES ($1, $2, $3, $4, 'chat-1', 'default', $5, $6, '{}'::jsonb, $7)`,
		sibID, "SIBCODE2", "sib-deny", "telegram",
		time.Now().Add(10*time.Minute), time.Now(), tenantID,
	)
	if err != nil {
		t.Fatalf("seed sibling: %v", err)
	}

	if err := s.DenyPairing(ctx, code); err != nil {
		t.Fatalf("DenyPairing: %v", err)
	}

	var n int
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM pairing_requests WHERE sender_id = $1 AND channel = $2 AND tenant_id = $3",
		"sib-deny", "telegram", tenantID,
	).Scan(&n); err != nil {
		t.Fatalf("count after deny: %v", err)
	}
	if n != 0 {
		t.Fatalf("deny left %d sibling pending requests, want 0", n)
	}

	// Denying an unknown code still errors.
	if err := s.DenyPairing(ctx, "NOSUCHCODE"); err == nil {
		t.Fatal("DenyPairing(unknown code) = nil, want error")
	}
}
