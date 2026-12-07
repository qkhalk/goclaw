package cmd

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

type fakeOwnerMembershipStore struct {
	roles        map[string]string // userID -> role in the master tenant
	added        []string
	lookupErrors map[string]error
	addErrors    map[string]error
}

func (f *fakeOwnerMembershipStore) GetUserRole(_ context.Context, _ uuid.UUID, userID string) (string, error) {
	if err, ok := f.lookupErrors[userID]; ok {
		return "", err
	}
	return f.roles[userID], nil
}

func (f *fakeOwnerMembershipStore) AddUser(_ context.Context, _ uuid.UUID, userID, role string) error {
	if err, ok := f.addErrors[userID]; ok {
		return err
	}
	f.roles[userID] = role
	f.added = append(f.added, userID)
	return nil
}

func TestEnsureOwnerTenantMembershipsAddsMissingOwners(t *testing.T) {
	fake := &fakeOwnerMembershipStore{roles: map[string]string{}}
	ensureOwnerTenantMemberships(context.Background(), fake, []string{"1490551986"})
	if len(fake.added) != 1 || fake.added[0] != "1490551986" {
		t.Fatalf("expected owner 1490551986 to be added, got %v", fake.added)
	}
	if fake.roles["1490551986"] != "owner" {
		t.Fatalf("expected role owner, got %q", fake.roles["1490551986"])
	}
}

func TestEnsureOwnerTenantMembershipsSkipsExisting(t *testing.T) {
	fake := &fakeOwnerMembershipStore{roles: map[string]string{"owner1": "owner"}}
	ensureOwnerTenantMemberships(context.Background(), fake, []string{"owner1"})
	if len(fake.added) != 0 {
		t.Fatalf("expected no inserts for existing member, got %v", fake.added)
	}
}

func TestEnsureOwnerTenantMembershipsSkipsBlankIDs(t *testing.T) {
	fake := &fakeOwnerMembershipStore{roles: map[string]string{}}
	ensureOwnerTenantMemberships(context.Background(), fake, []string{"", "   "})
	if len(fake.added) != 0 {
		t.Fatalf("expected blank ids to be skipped, got %v", fake.added)
	}
}

func TestEnsureOwnerTenantMembershipsContinuesOnErrors(t *testing.T) {
	fake := &fakeOwnerMembershipStore{
		roles:        map[string]string{},
		lookupErrors: map[string]error{"broken-lookup": context.DeadlineExceeded},
		addErrors:    map[string]error{"broken-add": context.DeadlineExceeded},
	}
	ensureOwnerTenantMemberships(context.Background(), fake, []string{"broken-lookup", "broken-add", "good-owner"})
	if len(fake.added) != 1 || fake.added[0] != "good-owner" {
		t.Fatalf("expected only good-owner to be added, got %v", fake.added)
	}
}
