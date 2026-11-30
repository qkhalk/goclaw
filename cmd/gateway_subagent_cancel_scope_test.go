package cmd

import (
	"testing"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// The manager refuses to cancel a task whose origin session differs from the
// scope, so the gateway must pass the session it read from the task row. A
// scope built without it silently cancels nothing and falls back to declaring
// the row cancelled while the run keeps executing.
func TestSubagentCancelScope_CarriesTaskSession(t *testing.T) {
	task := &store.SubagentTaskData{
		TenantID:       uuid.New(),
		RootAgentID:    uuid.New(),
		ParentAgentKey: "lead",
		SessionKey:     strPtr("chat:alice"),
	}

	scope := subagentCancelScope(task)

	if scope.SessionKey != "chat:alice" {
		t.Fatalf("SessionKey = %q, want the task row's session", scope.SessionKey)
	}
	if scope.TenantID != task.TenantID || scope.RootAgentID != task.RootAgentID {
		t.Fatalf("scope identity = %s/%s, want %s/%s", scope.TenantID, scope.RootAgentID, task.TenantID, task.RootAgentID)
	}
	if scope.RootAgentKey != task.ParentAgentKey {
		t.Fatalf("RootAgentKey = %q, want %q", scope.RootAgentKey, task.ParentAgentKey)
	}
	if scope.Administrative {
		t.Fatal("scope must stay session-scoped; administrative cancels cross sessions")
	}
}

// A row without a session (spawned outside chat) stays empty rather than
// borrowing another session's key.
func TestSubagentCancelScope_NilSessionStaysEmpty(t *testing.T) {
	scope := subagentCancelScope(&store.SubagentTaskData{
		TenantID:       uuid.New(),
		RootAgentID:    uuid.New(),
		ParentAgentKey: "lead",
	})

	if scope.SessionKey != "" {
		t.Fatalf("SessionKey = %q, want empty", scope.SessionKey)
	}
}
