// Wire format types matching Go pkg/protocol/ exactly.

export const PROTOCOL_VERSION = 3;

// --- Frame types ---

export interface RequestFrame {
  type: "req";
  id: string;
  method: string;
  params?: Record<string, unknown>;
}

export interface ResponseFrame {
  type: "res";
  id: string;
  ok: boolean;
  payload?: unknown;
  error?: ErrorShape;
}

export interface EventFrame {
  type: "event";
  event: string;
  payload?: unknown;
  seq?: number;
  stateVersion?: { presence: number; health: number };
}

export interface ErrorShape {
  code: string;
  message: string;
  details?: unknown;
  retryable?: boolean;
  retryAfterMs?: number;
}

// --- RPC method names (from pkg/protocol/methods.go) ---

// Phase 1 - CRITICAL
export const Methods = {
  // System
  CONNECT: "connect",
  HEALTH: "health",
  STATUS: "status",

  // Agent
  AGENT: "agent",
  AGENT_WAIT: "agent.wait",
  AGENT_IDENTITY_GET: "agent.identity.get",

  // Chat
  CHAT_SEND: "chat.send",
  CHAT_HISTORY: "chat.history",
  CHAT_ABORT: "chat.abort",
  CHAT_INJECT: "chat.inject",
  CHAT_SESSION_STATUS: "chat.session.status",

  // Agents management
  AGENTS_LIST: "agents.list",
  AGENTS_CREATE: "agents.create",
  AGENTS_UPDATE: "agents.update",
  AGENTS_DELETE: "agents.delete",
  AGENTS_FILES_LIST: "agents.files.list",
  AGENTS_FILES_GET: "agents.files.get",
  AGENTS_FILES_SET: "agents.files.set",

  // Config
  CONFIG_GET: "config.get",
  CONFIG_APPLY: "config.apply",
  CONFIG_PATCH: "config.patch",
  CONFIG_SCHEMA: "config.schema",
  CONFIG_DEFAULTS: "config.defaults",
  CHAT_BEHAVIOR_PREVIEW: "chat_behavior.preview",

  // Sessions
  SESSIONS_LIST: "sessions.list",
  SESSIONS_PREVIEW: "sessions.preview",
  SESSIONS_PATCH: "sessions.patch",
  SESSIONS_DELETE: "sessions.delete",
  SESSIONS_RESET: "sessions.reset",
  RUN_TIMELINE_GET: "run.timeline.get",
  RUNS_LIST: "runs.list",
  RUNS_GET: "runs.get",
  RUNS_EVENTS: "runs.events",
  RUNS_RESUME: "runs.resume",
  RUNS_PAUSE: "runs.pause",
  RUNS_WAKE: "runs.wake",
  SESSIONS_COMPACT: "sessions.compact",
  SESSIONS_BRANCH: "sessions.branch",
  // Session archive (platform expansion Phase 8): soft-archive a finished
  // conversation out of the sidebar list; restore brings it back intact.
  SESSIONS_ARCHIVE: "sessions.archive",
  SESSIONS_RESTORE: "sessions.restore",

  // Subagent task tracking (platform expansion Phase 5, pkg/protocol/methods.go)
  SUBAGENTS_LIST: "subagents.list",
  SUBAGENTS_GET: "subagents.get",
  SUBAGENTS_ARCHIVE: "subagents.archive",
  SUBAGENTS_ARCHIVE_COMPLETED: "subagents.archive_completed",
  SUBAGENTS_CANCEL: "subagents.cancel",

  // Workspace registry (Paseo Phase 2) + file explorer (Phase 3 / §24)
  WORKSPACE_LIST: "workspace.list",
  WORKSPACE_GET: "workspace.get",
  WORKSPACE_CREATE: "workspace.create",
  WORKSPACE_SUGGEST_DIRS: "workspace.suggestDirs",
  WORKSPACE_UPDATE: "workspace.update",
  WORKSPACE_DELETE: "workspace.delete",
  WORKSPACE_FILES_LIST: "workspace.files.list",
  WORKSPACE_FILES_READ: "workspace.files.read",
  WORKSPACE_FILES_WRITE: "workspace.files.write",
  WORKSPACE_FILES_DELETE: "workspace.files.delete",
  WORKSPACE_FILES_MKDIR: "workspace.files.mkdir",

  // Agent jobs + task graph (Paseo Phase 2 / §21-§22)
  JOBS_LIST: "jobs.list",
  JOBS_GET: "jobs.get",
  JOBS_CANCEL: "jobs.cancel",
  TASKS_TREE: "tasks.tree",
  TASKS_CREATE: "tasks.create",
  TASKS_UPDATE_STATUS: "tasks.updateStatus",

  // Web terminal (Paseo plan Phase 4 / §25): one PTY per terminal tab,
  // streamed over WS events with a bounded in-memory replay buffer.
  TERMINAL_CREATE: "terminal.create",
  TERMINAL_LIST: "terminal.list",
  TERMINAL_ATTACH: "terminal.attach",
  TERMINAL_INPUT: "terminal.input",
  TERMINAL_RESIZE: "terminal.resize",
  TERMINAL_CLOSE: "terminal.close",

  // Client-side browsing: post the extracted page content back for a
  // browser.panel.invoke the gateway sent (correlated by browseId).
  BROWSER_PANEL_RESULT: "browser.panel.result",

  // Client-initiated navigation (URL bar, link click in the relay): the
  // gateway fetches + sanitizes + signs the page and returns the relay URL.
  BROWSER_PANEL_OPEN: "browser.panel.open",

  // Phase 2 - NEEDED
  SKILLS_LIST: "skills.list",
  SKILLS_GET: "skills.get",
  SKILLS_UPDATE: "skills.update",

  CRON_LIST: "cron.list",
  CRON_CREATE: "cron.create",
  CRON_UPDATE: "cron.update",
  CRON_DELETE: "cron.delete",
  CRON_TOGGLE: "cron.toggle",
  CRON_STATUS: "cron.status",
  CRON_RUN: "cron.run",
  CRON_RUNS: "cron.runs",

  // Scheduled periodic backup to cloud (user item 18)
  BACKUP_SCHEDULE_GET: "backup.schedule.get",
  BACKUP_SCHEDULE_SET: "backup.schedule.set",
  BACKUP_SCHEDULE_RUN: "backup.schedule.run",

  CHANNELS_LIST: "channels.list",
  CHANNELS_STATUS: "channels.status",
  CHANNELS_TOGGLE: "channels.toggle",

  // Channel instances
  CHANNEL_INSTANCES_LIST: "channels.instances.list",
  CHANNEL_INSTANCES_CREATE: "channels.instances.create",
  CHANNEL_INSTANCES_UPDATE: "channels.instances.update",
  CHANNEL_INSTANCES_DELETE: "channels.instances.delete",

  PAIRING_REQUEST: "device.pair.request",
  PAIRING_APPROVE: "device.pair.approve",
  PAIRING_DENY: "device.pair.deny",
  PAIRING_LIST: "device.pair.list",
  PAIRING_REVOKE: "device.pair.revoke",
  PAIRING_UPDATE: "device.pair.update",

  BROWSER_PAIRING_STATUS: "browser.pairing.status",

  APPROVALS_LIST: "exec.approval.list",
  APPROVALS_APPROVE: "exec.approval.approve",
  APPROVALS_DENY: "exec.approval.deny",

  // Node runtime (inheritance plan Phase 2)
  NODES_REGISTER: "nodes.register",
  NODES_LIST: "nodes.list",
  NODES_REVOKE: "nodes.revoke",
  NODES_RESULT: "nodes.result",

  // Routing rules (inheritance plan Phase 4)
  ROUTING_RULES_LIST: "routing.rules.list",
  ROUTING_RULES_SET: "routing.rules.set",
  ROUTING_RULES_DELETE: "routing.rules.delete",

  USAGE_GET: "usage.get",
  USAGE_SUMMARY: "usage.summary",

  QUOTA_USAGE: "quota.usage",

  LLM_COMPLETE: "llm.complete",

  SEND: "send",

  // Agent links (delegation)
  AGENTS_LINKS_LIST: "agents.links.list",
  AGENTS_LINKS_CREATE: "agents.links.create",
  AGENTS_LINKS_UPDATE: "agents.links.update",
  AGENTS_LINKS_DELETE: "agents.links.delete",

  // Agent teams
  TEAMS_LIST: "teams.list",
  TEAMS_CREATE: "teams.create",
  TEAMS_GET: "teams.get",
  TEAMS_DELETE: "teams.delete",
  TEAMS_TASK_LIST: "teams.tasks.list",
  TEAMS_TASK_GET: "teams.tasks.get",
  TEAMS_TASK_GET_LIGHT: "teams.tasks.get-light",
  TEAMS_TASK_APPROVE: "teams.tasks.approve",
  TEAMS_TASK_REJECT: "teams.tasks.reject",
  TEAMS_TASK_COMMENT: "teams.tasks.comment",
  TEAMS_TASK_COMMENTS: "teams.tasks.comments",
  TEAMS_TASK_EVENTS: "teams.tasks.events",
  TEAMS_TASK_CREATE: "teams.tasks.create",
  TEAMS_TASK_DELETE: "teams.tasks.delete",
  TEAMS_TASK_DELETE_BULK: "teams.tasks.delete-bulk",
  TEAMS_TASK_ASSIGN: "teams.tasks.assign",
  TEAMS_TASK_CANCEL: "teams.tasks.cancel",
  TEAMS_TASK_RETRY: "teams.tasks.retry",
  TEAMS_TASK_ACTIVE_BY_SESSION: "teams.tasks.active-by-session",
  TEAMS_MEMBERS_ADD: "teams.members.add",
  TEAMS_MEMBERS_REMOVE: "teams.members.remove",
  TEAMS_UPDATE: "teams.update",
  TEAMS_KNOWN_USERS: "teams.known_users",
  TEAMS_SCOPES: "teams.scopes",
  TEAMS_WORKSPACE_LIST: "teams.workspace.list",
  TEAMS_WORKSPACE_READ: "teams.workspace.read",
  TEAMS_WORKSPACE_DELETE: "teams.workspace.delete",
  TEAMS_EVENTS_LIST: "teams.events.list",

  // Heartbeat
  HEARTBEAT_GET: "heartbeat.get",
  HEARTBEAT_SET: "heartbeat.set",
  HEARTBEAT_TOGGLE: "heartbeat.toggle",
  HEARTBEAT_TEST: "heartbeat.test",
  HEARTBEAT_LOGS: "heartbeat.logs",
  HEARTBEAT_CHECKLIST_GET: "heartbeat.checklist.get",
  HEARTBEAT_CHECKLIST_SET: "heartbeat.checklist.set",
  HEARTBEAT_TARGETS: "heartbeat.targets",

  // Config permissions
  CONFIG_PERMISSIONS_LIST: "config.permissions.list",
  CONFIG_PERMISSIONS_CHECK: "config.permissions.check",
  CONFIG_PERMISSIONS_GRANT: "config.permissions.grant",
  CONFIG_PERMISSIONS_REVOKE: "config.permissions.revoke",

  // Tenants (multi-tenant)
  TENANTS_MINE: "tenants.mine",
  TENANTS_LIST: "tenants.list",
  TENANTS_GET: "tenants.get",
  TENANTS_CREATE: "tenants.create",
  TENANTS_UPDATE: "tenants.update",
  TENANTS_USERS_LIST: "tenants.users.list",
  TENANTS_USERS_ADD: "tenants.users.add",
  TENANTS_USERS_REMOVE: "tenants.users.remove",

  // Workstations (Standard edition only)
  WORKSTATIONS_LIST: "workstations.list",
  WORKSTATIONS_GET: "workstations.get",
  WORKSTATIONS_CREATE: "workstations.create",
  WORKSTATIONS_UPDATE: "workstations.update",
  WORKSTATIONS_DELETE: "workstations.delete",
  WORKSTATIONS_TEST: "workstations.test",
  WORKSTATIONS_LINK_AGENT: "workstations.link_agent",
  WORKSTATIONS_UNLINK_AGENT: "workstations.unlink_agent",
  // Phase 6: permissions
  WORKSTATIONS_PERMS_LIST: "workstations.permissions.list",
  WORKSTATIONS_PERMS_ADD: "workstations.permissions.add",
  WORKSTATIONS_PERMS_REMOVE: "workstations.permissions.remove",
  WORKSTATIONS_PERMS_TOGGLE: "workstations.permissions.toggle",
  // Phase 7: activity audit log
  WORKSTATIONS_LIST_ACTIVITY: "workstations.activity.list",

  // Phase 3+ - NICE TO HAVE
  LOGS_TAIL: "logs.tail",
} as const;

// --- Event names (from pkg/protocol/events.go) ---

export const Events = {
  AGENT: "agent",
  CHAT: "chat",
  HEALTH: "health",
  CRON: "cron",
  EXEC_APPROVAL_REQUESTED: "exec.approval.requested",
  EXEC_APPROVAL_RESOLVED: "exec.approval.resolved",
  PRESENCE: "presence",
  TICK: "tick",
  SHUTDOWN: "shutdown",
  NODE_PAIR_REQUESTED: "node.pair.requested",
  NODE_PAIR_RESOLVED: "node.pair.resolved",
  NODE_INVOKE: "node.invoke",
  NODE_STATE: "node.state",
  DEVICE_PAIR_REQUESTED: "device.pair.requested",
  DEVICE_PAIR_RESOLVED: "device.pair.resolved",
  VOICEWAKE_CHANGED: "voicewake.changed",
  CONNECT_CHALLENGE: "connect.challenge",
  TALK_MODE: "talk.mode",

  // Team tasks
  TEAM_TASK_CREATED: "team.task.created",
  TEAM_TASK_CLAIMED: "team.task.claimed",
  TEAM_TASK_COMPLETED: "team.task.completed",
  TEAM_TASK_CANCELLED: "team.task.cancelled",
  TEAM_TASK_FAILED: "team.task.failed",
  TEAM_TASK_REVIEWED: "team.task.reviewed",
  TEAM_TASK_APPROVED: "team.task.approved",
  TEAM_TASK_REJECTED: "team.task.rejected",
  TEAM_TASK_PROGRESS: "team.task.progress",
  TEAM_TASK_COMMENTED: "team.task.commented",
  TEAM_TASK_ASSIGNED: "team.task.assigned",
  TEAM_TASK_DISPATCHED: "team.task.dispatched",
  TEAM_TASK_DELETED: "team.task.deleted",
  TEAM_TASK_ATTACHMENT_ADDED: "team.task.attachment_added",

  // Team leader processing (bridges gap between last task.completed and announce run.started)
  TEAM_LEADER_PROCESSING: "team.leader.processing",

  // Team messages
  TEAM_MESSAGE_SENT: "team.message.sent",

  // Team CRUD
  TEAM_CREATED: "team.created",
  TEAM_UPDATED: "team.updated",
  TEAM_DELETED: "team.deleted",
  TEAM_MEMBER_ADDED: "team.member.added",
  TEAM_MEMBER_REMOVED: "team.member.removed",

  // Workspace
  WORKSPACE_FILE_CHANGED: "workspace.file.changed",

  // Web terminal (Paseo plan Phase 4 / §25)
  TERMINAL_OUTPUT: "terminal.output",
  TERMINAL_EXIT: "terminal.exit",

  // Agent links
  AGENT_LINK_CREATED: "agent_link.created",
  AGENT_LINK_UPDATED: "agent_link.updated",
  AGENT_LINK_DELETED: "agent_link.deleted",

  // Session lifecycle
  SESSION_UPDATED: "session.updated",

  // Trace lifecycle
  TRACE_UPDATED: "trace.updated",
  // Immediate status change (not flush-buffered; fired on every status write).
  TRACE_STATUS: "trace.status",

  // Skill dependency check (realtime progress during startup/rescan)
  SKILL_DEPS_CHECKED: "skill.deps.checked",
  SKILL_DEPS_COMPLETE: "skill.deps.complete",

  // Skill dependency install (triggered by POST /v1/skills/install-deps)
  SKILL_DEPS_INSTALLING: "skill.deps.installing",
  SKILL_DEPS_INSTALLED: "skill.deps.installed",

  HEARTBEAT: "heartbeat",

  // Client-side browsing: the gateway targets this client with a browse
  // request; the browser panel renders the relayed page and posts the
  // extracted content back (server pushes this event directly, not via bus).
  BROWSER_PANEL_INVOKE: "browser.panel.invoke",
  BROWSER_REMOTE_OPEN: "browser.remote.open",
  BROWSER_REMOTE_ACT: "browser.remote.act",
  BROWSER_REMOTE_SCREENSHOT: "browser.remote.screenshot",
} as const;

/** All event names relevant to team debug view */
export const TEAM_RELATED_EVENTS: Set<string> = new Set([
  Events.TEAM_TASK_CREATED, Events.TEAM_TASK_CLAIMED,
  Events.TEAM_TASK_COMPLETED, Events.TEAM_TASK_CANCELLED,
  Events.TEAM_TASK_REVIEWED, Events.TEAM_TASK_APPROVED,
  Events.TEAM_TASK_REJECTED, Events.TEAM_TASK_PROGRESS,
  Events.TEAM_TASK_COMMENTED, Events.TEAM_TASK_ASSIGNED, Events.TEAM_TASK_DISPATCHED, Events.TEAM_TASK_DELETED, Events.TEAM_TASK_ATTACHMENT_ADDED,
  Events.TEAM_MESSAGE_SENT,
  Events.TEAM_CREATED, Events.TEAM_UPDATED, Events.TEAM_DELETED,
  Events.TEAM_MEMBER_ADDED, Events.TEAM_MEMBER_REMOVED,
  Events.AGENT_LINK_CREATED, Events.AGENT_LINK_UPDATED,
  Events.AGENT_LINK_DELETED,
  Events.AGENT,
  Events.WORKSPACE_FILE_CHANGED,
]);

// Agent event subtypes (in payload.type)
export const AgentEventTypes = {
  RUN_STARTED: "run.started",
  RUN_COMPLETED: "run.completed",
  RUN_FAILED: "run.failed",
  RUN_CANCELLED: "run.cancelled",
  TOOL_CALL: "tool.call",
  TOOL_RESULT: "tool.result",
  BLOCK_REPLY: "block.reply",
} as const;

// Chat event subtypes (in payload.type)
export const ChatEventTypes = {
  CHUNK: "chunk",
  MESSAGE: "message",
  THINKING: "thinking",
} as const;
