# Project working rules

The directory containing this file is the authoritative DeviceHub workspace. Keep source, scripts, tools, caches, runtime data and releases here. Read PRODUCT.md, DESIGN.md, CHANGELOG.md and docs/ROADMAP.md before changes.

Use PowerShell 7 on Windows. Do not install on or operate a remote device merely because it appears in SSH configuration. Do not inspect or copy unrelated credentials. Never commit data/, work/, API keys, enrollment tokens, task scripts or user artifacts.

Every release updates VERSION, web/package.json, internal/hub/engine.go's Version constant, CHANGELOG.md and a dated docs/iterations/ entry. scripts/Check-Version.ps1 enforces agreement. Use semantic versions and Git commits/tags. Record what was implemented, what was verified, and what remains unverified. Keep Markdown paragraphs on one source line.

Keep task and attempt records distinct. Do not retry unknown remote executions automatically. A disconnected Worker is not proof of task failure. Never fabricate devices, logs, performance or AI output. Default to loopback, require authentication, enforce Worker ownership and preserve host-key verification for SSH.

Run meaningful backend and end-to-end tests for authentication, scheduling, cancellation, restart recovery and artifact path containment. Build the frontend and cross-compile the Worker before claiming platform builds. Cross-compilation is not evidence of runtime verification on that platform.
