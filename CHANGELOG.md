# Changelog

## 0.1.0 — 2026-11-10

First usable local release: React control surface, Go Hub, SQLite task persistence, independent desktop Worker, one-time enrollment, capability matching, Python/Shell execution, incremental logs, cancellation, attempt history and artifact downloads. POSIX SSH compatibility uses existing keys and strict host verification. Optional Responses/chat model adapters generate reviewable structured plans and diagnose selected task logs.

Verified on Windows amd64: real Python and PowerShell execution, CUDA matrix calculation on an RTX 5070 Ti Laptop GPU, Hub stop/start recovery with the same attempt, resource-constraint queuing, retries and prior logs. Thirteen backend tests and go vet pass. Six platform binaries compile. Responsive browser checks cover desktop and mobile; three scoped finish-review fixes address title wrapping, selection semantics and stale compatibility results.

Windows cancellation now uses the process Job Object first, with a native process-tree fallback. Unconfirmed termination reports interrupted. Native iPad execution, automatic architecture adaptation, interactive terminals, screen control and resource hard limits remain future work. Detailed evidence and verification limits are in docs/iterations/2026-11-10-v0.1.0.md.
