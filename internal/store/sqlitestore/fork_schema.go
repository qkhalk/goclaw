//go:build sqlite || sqliteonly

package sqlitestore

// forkMigrations maps the fork ledger version to the SQL applied when upgrading
// FROM that version. It mirrors migrations/fork for PostgreSQL: the fork's
// SQLite patches used to share upstream's numbering (59 agent_runs, 60
// channel_message_archive, 61 artifacts, 62..89 fork-owned), which cannot be
// expressed in one chain because upstream 59 is channel_message_archive and
// upstream owns 59..60.
//
// Patch 60 is absent on purpose: it was channel_message_archive, byte-identical
// to upstream's patch 59, and upstream now carries it.
var forkMigrations = map[int]string{
	1: `CREATE TABLE IF NOT EXISTS agent_runs (
		id           TEXT NOT NULL PRIMARY KEY,
		tenant_id    TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		run_id       TEXT NOT NULL,
		session_key  TEXT NOT NULL,
		agent_id     TEXT REFERENCES agents(id) ON DELETE SET NULL,
		user_id      TEXT,
		channel      TEXT,
		chat_id      TEXT,
		status       TEXT NOT NULL DEFAULT 'pending',
		attempt      INT NOT NULL DEFAULT 1,
		checkpoint   TEXT,
		heartbeat_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		started_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		completed_at TEXT,
		error        TEXT,
		metadata     TEXT NOT NULL DEFAULT '{}',
		updated_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		UNIQUE (tenant_id, run_id)
	);
	CREATE INDEX IF NOT EXISTS idx_agent_runs_tenant_status ON agent_runs (tenant_id, status);
	CREATE INDEX IF NOT EXISTS idx_agent_runs_session ON agent_runs (tenant_id, session_key, created_at DESC);`,
	2: `CREATE TABLE IF NOT EXISTS artifacts (
		id           TEXT NOT NULL PRIMARY KEY,
		tenant_id    TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		run_id       TEXT,
		version      INT NOT NULL DEFAULT 1,
		author_agent TEXT,
		type         VARCHAR(40) NOT NULL,
		status       VARCHAR(40) NOT NULL DEFAULT 'draft',
		checksum     TEXT,
		parent_id    TEXT REFERENCES artifacts(id) ON DELETE SET NULL,
		title        TEXT,
		content      TEXT NOT NULL DEFAULT '',
		created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_artifacts_tenant_created ON artifacts(tenant_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_artifacts_run ON artifacts(run_id);
	CREATE INDEX IF NOT EXISTS idx_artifacts_tenant_parent ON artifacts(tenant_id, parent_id);`,
	3: `CREATE TABLE IF NOT EXISTS multi_agent_records (
		id           TEXT NOT NULL PRIMARY KEY,
		tenant_id    TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		run_id       TEXT,
		kind         VARCHAR(40) NOT NULL,
		body         TEXT NOT NULL DEFAULT '{}',
		status       VARCHAR(40) NOT NULL DEFAULT 'draft',
		created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_multi_agent_records_tenant_created ON multi_agent_records(tenant_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_multi_agent_records_run ON multi_agent_records(run_id);
	CREATE INDEX IF NOT EXISTS idx_multi_agent_records_tenant_kind ON multi_agent_records(tenant_id, kind);`,
	4: `CREATE TABLE IF NOT EXISTS run_checkpoint_snapshots (
		id         TEXT NOT NULL PRIMARY KEY,
		tenant_id  TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		run_id     TEXT NOT NULL,
		seq        INT NOT NULL,
		snapshot   TEXT NOT NULL DEFAULT '{}',
		status     VARCHAR(40) NOT NULL DEFAULT 'paused',
		iteration  INT NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_run_checkpoint_snapshots_tenant_run_seq
		ON run_checkpoint_snapshots(tenant_id, run_id, seq DESC);
	CREATE INDEX IF NOT EXISTS idx_run_checkpoint_snapshots_tenant_created
		ON run_checkpoint_snapshots(tenant_id, created_at DESC);`,
	5: `CREATE TABLE IF NOT EXISTS missions (
		id            TEXT NOT NULL PRIMARY KEY,
		tenant_id     TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		name          TEXT NOT NULL,
		goals         TEXT NOT NULL DEFAULT '[]',
		milestones    TEXT NOT NULL DEFAULT '[]',
		acceptance    TEXT NOT NULL DEFAULT '[]',
		status        VARCHAR(40) NOT NULL DEFAULT 'active',
		agent_id      TEXT REFERENCES agents(id) ON DELETE SET NULL,
		session_key   TEXT NOT NULL DEFAULT '',
		checkpoint_seq INT NOT NULL DEFAULT 0,
		metadata      TEXT NOT NULL DEFAULT '{}',
		created_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_missions_tenant_created
		ON missions(tenant_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_missions_tenant_status
		ON missions(tenant_id, status);`,
	6: `CREATE TABLE IF NOT EXISTS approval_requests (
		id              TEXT NOT NULL PRIMARY KEY,
		tenant_id       TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		agent_id        TEXT REFERENCES agents(id) ON DELETE SET NULL,
		requester_id    TEXT,
		requester_type  TEXT,
		action_type     TEXT NOT NULL,
		payload         TEXT NOT NULL DEFAULT '{}',
		command         TEXT,
		status          TEXT NOT NULL,
		decision        TEXT,
		decided_by      TEXT,
		allow_once      INTEGER,
		allow_always    INTEGER,
		created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		decided_at      TEXT,
		expired_at      TEXT,
		timeout_seconds INTEGER NOT NULL DEFAULT 120
	);
	CREATE INDEX IF NOT EXISTS idx_approval_requests_tenant_status
		ON approval_requests(tenant_id, status);
	CREATE INDEX IF NOT EXISTS idx_approval_requests_agent
		ON approval_requests(agent_id);`,
	7: usageCapTablesMigration,
	8: `ALTER TABLE skills
		ADD COLUMN IF NOT EXISTS reviewed_by TEXT;
		ALTER TABLE skills
		ADD COLUMN IF NOT EXISTS reviewed_at TEXT;
		ALTER TABLE skills
		ADD COLUMN IF NOT EXISTS review_note TEXT;
		UPDATE skills SET status = 'published' WHERE status = 'active';
		DROP INDEX IF EXISTS idx_skills_visibility;
		CREATE INDEX idx_skills_visibility ON skills(visibility) WHERE status = 'published';
		CREATE INDEX IF NOT EXISTS idx_skills_review_queue
			ON skills(tenant_id, status)
			WHERE status IN ('pending_review', 'approved', 'rejected', 'suspended', 'draft');`,
	9: `CREATE TABLE IF NOT EXISTS publisher_keys (
		id             TEXT NOT NULL PRIMARY KEY,
		publisher_id   TEXT NOT NULL,
		publisher_type TEXT NOT NULL DEFAULT 'tenant',
		public_key     TEXT NOT NULL,
		fingerprint    TEXT NOT NULL UNIQUE,
		status         TEXT NOT NULL DEFAULT 'active',
		created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_publisher_keys_publisher
		ON publisher_keys(publisher_id, status);
	ALTER TABLE skills
		ADD COLUMN IF NOT EXISTS signature TEXT;
	ALTER TABLE skills
		ADD COLUMN IF NOT EXISTS publisher_id TEXT;
	ALTER TABLE skills
		ADD COLUMN IF NOT EXISTS signed_at TEXT;`,
	10: `CREATE TABLE IF NOT EXISTS tenant_policies (
		id                 TEXT NOT NULL PRIMARY KEY,
		tenant_id          TEXT NOT NULL UNIQUE REFERENCES tenants(id) ON DELETE CASCADE,
		quota              TEXT NOT NULL DEFAULT '{}',
		allowed_providers  TEXT NOT NULL DEFAULT '[]',
		allowed_models     TEXT NOT NULL DEFAULT '[]',
		max_agents         INT,
		max_sessions       INT,
		max_teams          INT,
		status             TEXT NOT NULL DEFAULT 'active',
		updated_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_tenant_policies_tenant
		ON tenant_policies(tenant_id);`,
	11: `CREATE TABLE IF NOT EXISTS roles (
		id          TEXT NOT NULL PRIMARY KEY,
		tenant_id   TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		name        TEXT NOT NULL,
		description TEXT,
		builtin     BOOLEAN NOT NULL DEFAULT 0,
		created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		UNIQUE (tenant_id, name)
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_roles_tenant_name
		ON roles(tenant_id, name);
	CREATE TABLE IF NOT EXISTS role_permissions (
		id         TEXT NOT NULL PRIMARY KEY,
		role_id    TEXT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
		permission TEXT NOT NULL,
		effect     TEXT NOT NULL DEFAULT 'allow',
		UNIQUE (role_id, permission)
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_role_permissions_role_perm
		ON role_permissions(role_id, permission);
	CREATE TABLE IF NOT EXISTS member_role_assignments (
		id         TEXT NOT NULL PRIMARY KEY,
		tenant_id  TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		user_id    VARCHAR(255) NOT NULL,
		role_id    TEXT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
		created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		UNIQUE (tenant_id, user_id, role_id)
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_member_role_assignments_unique
		ON member_role_assignments(tenant_id, user_id, role_id);
	CREATE INDEX IF NOT EXISTS idx_member_role_assignments_role
		ON member_role_assignments(role_id);`,
	12: `CREATE TABLE IF NOT EXISTS node_leases (
		id            TEXT NOT NULL PRIMARY KEY,
		node_id       TEXT NOT NULL UNIQUE,
		client_id     TEXT NOT NULL DEFAULT '',
		user_id       VARCHAR(255) NOT NULL,
		tenant_id     TEXT REFERENCES tenants(id) ON DELETE CASCADE,
		resume_token  TEXT NOT NULL UNIQUE,
		session_epoch INTEGER NOT NULL DEFAULT 1,
		status        TEXT NOT NULL DEFAULT 'online'
		              CHECK (status IN ('online','reconnecting','offline_grace','expired')),
		issued_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		last_seen_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		expires_at    TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_node_leases_expires_at ON node_leases(expires_at);
	CREATE INDEX IF NOT EXISTS idx_node_leases_tenant_user ON node_leases(tenant_id, user_id);`,
	13: `CREATE TABLE IF NOT EXISTS workspaces (
		id            TEXT NOT NULL PRIMARY KEY,
		tenant_id     TEXT REFERENCES tenants(id) ON DELETE CASCADE,
		owner_id      VARCHAR(255) NOT NULL,
		name          TEXT NOT NULL,
		root_path     TEXT NOT NULL,
		description   TEXT,
		status        TEXT NOT NULL DEFAULT 'active'
		              CHECK (status IN ('active','archived')),
		repo_url      TEXT,
		branch        TEXT,
		worktree_path TEXT,
		created_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_workspaces_tenant_owner_name ON workspaces (
		COALESCE(tenant_id, '00000000-0000-0000-0000-000000000000'),
		owner_id, name
	);
	CREATE INDEX IF NOT EXISTS idx_workspaces_tenant_owner_status
		ON workspaces(tenant_id, owner_id, status);
	CREATE INDEX IF NOT EXISTS idx_workspaces_updated ON workspaces(updated_at DESC);`,
	14: `CREATE TABLE IF NOT EXISTS agent_jobs (
		id           TEXT PRIMARY KEY,
		tenant_id    TEXT REFERENCES tenants(id) ON DELETE CASCADE,
		workspace_id TEXT REFERENCES workspaces(id) ON DELETE SET NULL,
		session_key  TEXT NOT NULL DEFAULT '',
		agent_id     TEXT,
		kind         TEXT NOT NULL
		             CHECK (kind IN ('run','delegation','consolidation')),
		status       TEXT NOT NULL DEFAULT 'queued'
		             CHECK (status IN ('queued','starting','running','waiting_input',
		                               'waiting_approval','paused','completed',
		                               'failed','cancelled')),
		priority     INTEGER NOT NULL DEFAULT 0,
		title        TEXT NOT NULL DEFAULT '',
		result_ref   TEXT,
		error        TEXT,
		started_at   TEXT,
		completed_at TEXT,
		created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_agent_jobs_tenant_ws_status
		ON agent_jobs (tenant_id, workspace_id, status);
	CREATE INDEX IF NOT EXISTS idx_agent_jobs_session
		ON agent_jobs (session_key) WHERE session_key <> '';
	CREATE INDEX IF NOT EXISTS idx_agent_jobs_active
		ON agent_jobs (priority DESC, created_at DESC)
		WHERE status NOT IN ('completed','failed','cancelled');

	CREATE TABLE IF NOT EXISTS task_graph (
		id             TEXT PRIMARY KEY,
		tenant_id      TEXT REFERENCES tenants(id) ON DELETE CASCADE,
		workspace_id   TEXT REFERENCES workspaces(id) ON DELETE CASCADE,
		parent_id      TEXT REFERENCES task_graph(id) ON DELETE CASCADE,
		owner_agent_id TEXT,
		session_key    TEXT,
		title          TEXT NOT NULL,
		status         TEXT NOT NULL DEFAULT 'pending'
		               CHECK (status IN ('pending','running','blocked','done',
		                                 'failed','cancelled')),
		priority       INTEGER NOT NULL DEFAULT 0,
		depends_on     TEXT NOT NULL DEFAULT '[]',
		result_ref     TEXT,
		created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_task_graph_tenant_ws
		ON task_graph (tenant_id, workspace_id);
	CREATE INDEX IF NOT EXISTS idx_task_graph_parent ON task_graph (parent_id);
	CREATE INDEX IF NOT EXISTS idx_task_graph_updated ON task_graph (updated_at DESC);`,
	15: `CREATE TABLE IF NOT EXISTS memories (
		id                TEXT PRIMARY KEY,
		tenant_id         TEXT REFERENCES tenants(id) ON DELETE CASCADE,
		user_id           VARCHAR(255),
		agent_id          TEXT,
		workspace_id      TEXT REFERENCES workspaces(id) ON DELETE CASCADE,
		session_key       TEXT,
		scope             TEXT NOT NULL
		                  CHECK (scope IN ('global','user','agent','workspace',
		                                   'project','session','thread')),
		kind              TEXT NOT NULL
		                  CHECK (kind IN ('fact','preference','decision',
		                                  'instruction','constraint',
		                                  'project_context','task_state',
		                                  'conversation_summary','observation')),
		content           TEXT NOT NULL,
		source_type       TEXT NOT NULL DEFAULT 'manual'
		                  CHECK (source_type IN ('session','manual',
		                                         'consolidation','import')),
		source_ref        TEXT,
		confidence        REAL NOT NULL DEFAULT 0.8
		                  CHECK (confidence >= 0 AND confidence <= 1),
		authority         REAL NOT NULL DEFAULT 0.5
		                  CHECK (authority >= 0 AND authority <= 1),
		status            TEXT NOT NULL DEFAULT 'active'
		                  CHECK (status IN ('active','superseded','archived')),
		supersedes_id     TEXT REFERENCES memories(id) ON DELETE SET NULL,
		contradicts_id    TEXT REFERENCES memories(id) ON DELETE SET NULL,
		content_hash      TEXT,
		embedding_version TEXT,
		created_at        TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
		updated_at        TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	);
	CREATE INDEX IF NOT EXISTS idx_memories_scope_tuple
		ON memories (tenant_id, user_id, agent_id, workspace_id, scope);
	CREATE INDEX IF NOT EXISTS idx_memories_status_active
		ON memories (status) WHERE status = 'active';
	CREATE INDEX IF NOT EXISTS idx_memories_content_hash
		ON memories (content_hash) WHERE content_hash IS NOT NULL;
	CREATE INDEX IF NOT EXISTS idx_memories_supersedes
		ON memories (supersedes_id) WHERE supersedes_id IS NOT NULL;
	CREATE INDEX IF NOT EXISTS idx_memories_updated ON memories (updated_at DESC);`,
	16: `CREATE TABLE IF NOT EXISTS terminal_sessions (
	id           TEXT PRIMARY KEY,
	tenant_id    TEXT REFERENCES tenants(id) ON DELETE CASCADE,
	user_id      VARCHAR(255) NOT NULL,
	workspace_id TEXT REFERENCES workspaces(id) ON DELETE CASCADE,
	cwd          TEXT NOT NULL DEFAULT '',
	shell        TEXT NOT NULL DEFAULT '',
	status       TEXT NOT NULL DEFAULT 'running'
	             CHECK (status IN ('running','exited','closed')),
	exit_code    INT,
	created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_terminal_sessions_tenant_user
	ON terminal_sessions (tenant_id, user_id, status);
CREATE INDEX IF NOT EXISTS idx_terminal_sessions_workspace
	ON terminal_sessions (workspace_id);
CREATE INDEX IF NOT EXISTS idx_terminal_sessions_updated
	ON terminal_sessions (updated_at DESC);`,
	17: `CREATE INDEX IF NOT EXISTS idx_webhook_calls_running_heartbeat
        ON webhook_calls (status, last_heartbeat_at)
        WHERE status = 'running';`,
	18: `CREATE TABLE IF NOT EXISTS nodes (
    id            TEXT PRIMARY KEY,
    tenant_id     TEXT REFERENCES tenants(id) ON DELETE CASCADE,
    name          VARCHAR(255) NOT NULL,
    node_key_hash TEXT NOT NULL UNIQUE,
    platform      TEXT NOT NULL DEFAULT '',
    capabilities  TEXT NOT NULL DEFAULT '[]',
    trust         TEXT NOT NULL DEFAULT 'pending'
                  CHECK (trust IN ('pending','trusted','revoked')),
    last_seen_at  TEXT,
    created_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    updated_at    TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    revoked_at    TEXT
);
CREATE INDEX IF NOT EXISTS idx_nodes_tenant_trust
    ON nodes (tenant_id, trust);
CREATE INDEX IF NOT EXISTS idx_nodes_tenant_created
    ON nodes (tenant_id, created_at DESC);`,
	19: `ALTER TABLE approval_requests ADD COLUMN session_key TEXT NOT NULL DEFAULT '';
ALTER TABLE approval_requests ADD COLUMN args_digest TEXT NOT NULL DEFAULT '';
ALTER TABLE approval_requests ADD COLUMN grant_expires_at TEXT;`,
	20: `DROP INDEX IF EXISTS uq_hook_executions_dedup;
DROP INDEX IF EXISTS idx_hook_executions_session;
ALTER TABLE hook_executions RENAME TO hook_executions_old_ask;
CREATE TABLE hook_executions (
    id           TEXT NOT NULL PRIMARY KEY,
    hook_id      TEXT REFERENCES hooks(id) ON DELETE SET NULL,
    session_id   TEXT,
    event        TEXT NOT NULL,
    input_hash   TEXT,
    decision     TEXT NOT NULL CHECK (decision IN ('allow', 'block', 'error', 'timeout', 'ask', 'defer')),
    duration_ms  INTEGER NOT NULL DEFAULT 0,
    retry        INTEGER NOT NULL DEFAULT 0,
    dedup_key    TEXT,
    error        TEXT,
    error_detail BLOB,
    metadata     TEXT NOT NULL DEFAULT '{}',
    created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
INSERT INTO hook_executions (id, hook_id, session_id, event, input_hash, decision, duration_ms, retry, dedup_key, error, error_detail, metadata, created_at)
SELECT id, hook_id, session_id, event, input_hash, decision, duration_ms, retry, dedup_key, error, error_detail, metadata, created_at FROM hook_executions_old_ask;
DROP TABLE hook_executions_old_ask;
CREATE INDEX IF NOT EXISTS idx_hook_executions_session
    ON hook_executions (session_id, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS uq_hook_executions_dedup
    ON hook_executions (dedup_key)
    WHERE dedup_key IS NOT NULL;`,
	21: `CREATE TABLE IF NOT EXISTS routing_rules (
	id              TEXT PRIMARY KEY,
	tenant_id       TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
	priority        INT NOT NULL DEFAULT 100,
	match_config    TEXT NOT NULL DEFAULT '{}',
	target_agent_id TEXT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
	enabled         INT NOT NULL DEFAULT 1,
	created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_routing_rules_eval
	ON routing_rules (tenant_id, enabled, priority, created_at);`,
	22: `CREATE TABLE IF NOT EXISTS cloud_accounts (
	id               TEXT NOT NULL PRIMARY KEY,
	tenant_id        TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
	user_id          TEXT NOT NULL,
	provider         TEXT NOT NULL,
	email            TEXT NOT NULL,
	display_name     TEXT NOT NULL DEFAULT '',
	scopes           TEXT NOT NULL DEFAULT '[]',
	access_token     TEXT NOT NULL,
	refresh_token    TEXT NOT NULL DEFAULT '',
	token_expires_at TEXT,
	status           TEXT NOT NULL DEFAULT 'active',
	status_message   TEXT NOT NULL DEFAULT '',
	settings         TEXT NOT NULL DEFAULT '{}',
	created_at       TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at       TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
CREATE UNIQUE INDEX IF NOT EXISTS cloud_accounts_uq
	ON cloud_accounts (tenant_id, user_id, provider, email);
CREATE INDEX IF NOT EXISTS idx_cloud_accounts_lookup
	ON cloud_accounts (tenant_id, user_id, provider);`,
	23: `ALTER TABLE cloud_accounts ADD COLUMN shared INTEGER NOT NULL DEFAULT 0;
CREATE TABLE IF NOT EXISTS cloud_account_bindings (
	id          TEXT NOT NULL PRIMARY KEY,
	tenant_id   TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
	scope_type  TEXT NOT NULL CHECK (scope_type IN ('tenant', 'user', 'group')),
	scope_key   TEXT NOT NULL DEFAULT '',
	provider    TEXT NOT NULL,
	account_id  TEXT NOT NULL REFERENCES cloud_accounts(id) ON DELETE CASCADE,
	created_by  TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	CHECK ((scope_type = 'tenant' AND scope_key = '') OR (scope_type <> 'tenant' AND scope_key <> ''))
);
CREATE UNIQUE INDEX IF NOT EXISTS cloud_account_bindings_uq
	ON cloud_account_bindings (tenant_id, scope_type, scope_key, provider);
CREATE INDEX IF NOT EXISTS cloud_account_bindings_lookup
	ON cloud_account_bindings (tenant_id, scope_type);`,
	24: `ALTER TABLE cloud_account_bindings ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1;
ALTER TABLE cloud_account_bindings ADD COLUMN priority INTEGER NOT NULL DEFAULT 100;
CREATE INDEX IF NOT EXISTS cloud_account_bindings_resolve
	ON cloud_account_bindings (tenant_id, enabled, priority);`,
	25: `CREATE TABLE IF NOT EXISTS cloud_sync_pairs (
	id                 TEXT NOT NULL PRIMARY KEY,
	tenant_id          TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
	source_account_id  TEXT NOT NULL REFERENCES cloud_accounts(id) ON DELETE CASCADE,
	source_path        TEXT NOT NULL DEFAULT '/',
	target_account_id  TEXT NOT NULL REFERENCES cloud_accounts(id) ON DELETE CASCADE,
	target_path        TEXT NOT NULL DEFAULT '/',
	interval_minutes   INTEGER NOT NULL DEFAULT 0,
	enabled            INTEGER NOT NULL DEFAULT 1,
	last_run_at        TEXT,
	last_status        TEXT,
	last_error         TEXT,
	created_by         TEXT NOT NULL DEFAULT '',
	created_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at         TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
CREATE INDEX IF NOT EXISTS idx_cloud_sync_pairs_tenant
	ON cloud_sync_pairs (tenant_id);`,
	26: `CREATE TABLE IF NOT EXISTS cloud_starred (
	id         TEXT NOT NULL PRIMARY KEY,
	tenant_id  TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
	user_id    TEXT NOT NULL,
	account_id TEXT NOT NULL REFERENCES cloud_accounts(id) ON DELETE CASCADE,
	path       TEXT NOT NULL,
	name       TEXT NOT NULL,
	is_dir     INTEGER NOT NULL DEFAULT 0,
	starred_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_cloud_starred_path
	ON cloud_starred (tenant_id, user_id, account_id, path);
	CREATE INDEX IF NOT EXISTS idx_cloud_starred_user
		ON cloud_starred (tenant_id, user_id, starred_at DESC);`,
	27: `CREATE TABLE IF NOT EXISTS video_render_jobs (
	id                TEXT NOT NULL PRIMARY KEY,
	tenant_id         TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
	user_id           TEXT NOT NULL DEFAULT '',
	agent_id          TEXT NOT NULL DEFAULT '',
	session_key       TEXT NOT NULL DEFAULT '',
	status            TEXT NOT NULL DEFAULT 'queued',
	engine            TEXT NOT NULL DEFAULT 'ffmpeg',
	storyboard_json   TEXT NOT NULL,
	output_path       TEXT NOT NULL DEFAULT '',
	output_size_bytes INTEGER NOT NULL DEFAULT 0,
	error             TEXT NOT NULL DEFAULT '',
	created_at        TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at        TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	started_at        TEXT,
	finished_at       TEXT,
	expires_at        TEXT
);
CREATE INDEX IF NOT EXISTS idx_video_jobs_tenant_created
	ON video_render_jobs (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_video_jobs_status
	ON video_render_jobs (status);
CREATE INDEX IF NOT EXISTS idx_video_jobs_expires
	ON video_render_jobs (expires_at);`,
	28: `ALTER TABLE cloud_accounts ADD COLUMN agent_access TEXT NOT NULL DEFAULT 'read';`,
	29: `CREATE TABLE IF NOT EXISTS mcp_installed_packages (
	id          TEXT NOT NULL PRIMARY KEY,
	tenant_id   TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
	name        TEXT NOT NULL,
	display_name TEXT NOT NULL DEFAULT '',
	source      TEXT NOT NULL DEFAULT 'catalog',
	repo        TEXT NOT NULL,
	ref         TEXT NOT NULL,
	commit_sha  TEXT NOT NULL DEFAULT '',
	runtime     TEXT NOT NULL,
	entry       TEXT NOT NULL,
	install_dir TEXT NOT NULL,
	status      TEXT NOT NULL DEFAULT 'installing',
	error       TEXT,
	tool_count  INTEGER NOT NULL DEFAULT 0,
	created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	updated_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
	UNIQUE (tenant_id, name)
);
CREATE INDEX IF NOT EXISTS idx_mcp_installed_packages_tenant
	ON mcp_installed_packages (tenant_id);`,
	30: `ALTER TABLE sessions ADD COLUMN archived_at TEXT;`,
}
