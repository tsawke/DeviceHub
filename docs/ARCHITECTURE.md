# Architecture

## Processes

The Hub serves an embedded React build, persists records in SQLite WAL mode, authenticates control requests, matches capabilities and schedules one execution at a time per device. The browser receives server-sent events and fetches incremental log bytes. Version 0.1 uses server-sent events rather than WebSocket because it has no interactive terminal session yet.

The standalone Worker owns task processes, writes a durable current assignment and local log spool, uploads declared artifacts and reports final status. The automatic local Worker is a separate process with its own identity and file lock, so a Hub restart does not terminate local execution or permit a duplicate local Worker. Worker reconnection uses the same task ID and attempt number.

The SSH adapter executes POSIX scripts through the Hub host's OpenSSH client with existing key configuration, BatchMode and strict host-key validation. It does not install or scan remote machines. SSH execution is a compatibility path; its cancellation and restart semantics are explicitly weaker than the Worker path.

## State and scheduling

Tasks transition from queued to running, then succeeded, failed or cancelled. An expired Worker heartbeat or Hub restart makes active execution unknown until the Worker reconciles. A Worker restart reports interrupted. Unknown executions retain their slot and cannot be retried. Explicit retries of terminal tasks increment the attempt counter and preserve prior log records. Logs use byte offsets for idempotent delivery.

Scheduling filters target ID, enabled state, heartbeat freshness, runtime, operating system, architecture, backend, free memory and tags. Eligible idle devices are ranked by free memory, core count and measured processor load. This transparent heuristic is not a learned completion-time model. Resource conditions are admission checks, not operating-system quotas. GPU backends are not portable by declaration; runtime compatibility must be verified independently.

## Boundaries

Administrative bearer tokens and signed HttpOnly sessions grant control-plane access. Worker tokens grant only Worker routes and its assigned attempts. Enrollment tokens are stored as hashes, expire after 24 hours and are single-use. Requests with a foreign browser origin are rejected. The default listener is loopback. TLS must be provided for untrusted-network access.

Task code runs as the Worker user with its inherited environment. A fresh task directory is organizational separation, not an untrusted-code sandbox. Artifact paths reject absolute paths and traversal, resolve symlinks and only collect regular files from the task root. Deeper multi-user isolation, per-project credentials, restricted execution policies and sandboxing are future work.

## AI boundary

The optional model adapter sends user-selected input with explicit UI consent and receives a structured candidate TaskSpec. The server validates the task shape and target existence; resource admission happens again at scheduling. Model output is never submitted as a task automatically. Original task scripts remain unchanged; generated plans have their own IDs and model metadata. This release has no claim of semantic equivalence checking for AI-generated programs.

## API outline

`/api/login`, `/api/state`, `/api/events`, `/api/tasks`, `/api/tasks/<id>/logs`, `/api/tasks/<id>/cancel`, `/api/tasks/<id>/retry`, `/api/tasks/<id>/artifact`, `/api/candidates`, `/api/enrollments`, `/api/devices/ssh`, `/api/devices/<id>/probe`, `/api/ai/plan` serve the control plane. `/api/worker/register`, `/api/worker/heartbeat`, `/api/worker/claim` and attempt-owned Worker task routes serve the execution plane. Mutating routes require their documented methods.
