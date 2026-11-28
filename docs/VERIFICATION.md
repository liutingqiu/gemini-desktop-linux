# Local verification record

Date: 2026-11-28. Platform: Ubuntu 26.04.1, GNOME Wayland, x86_64. Build toolchains: Go 1.27.4 and Rust 1.100.1. This record describes the checks performed for the initial Chinese community-fork publication; it is not a guarantee for every account or desktop.

## Automated checks

- `./scripts/perf-guard.sh --full`: all 10 static performance guards, `go vet ./...`, `go test -race ./...`, 39 Rust release tests, and Clippy on all targets with warnings denied passed.
- Production Go and Rust release builds passed; the built binaries were installed locally.
- Go vulnerability scan: no vulnerabilities reported after moving to Go 1.27.4.
- Rust dependency audit: no vulnerability entries and no unsoundness notices after the local cryoglyph dependency patch; the lockfile resolves `lru` to 0.18.5. Eight inherited unmaintained-package notices remain, as listed in [the fork notes](FORK_NOTES.md).
- Gitleaks scanning and an exact private-value comparison of the staged publication tree found no credentials or local private data. Private configuration, logs, application downloads and compiled binaries were excluded.

Regression coverage includes saved Chinese preferences, notification language at startup and after preference changes, safe notification arguments, malformed configuration preservation, stale cache invalidation, decompressed payload limits, delayed daemon socket availability, streaming error handling and explicit terms consent requirements.

## Runtime checks

- The mixed-script conversation title that previously showed boxes now renders Chinese in the native Wayland titlebar.
- A Chinese desktop test notification was sent successfully through the system notification service. Automated integration tests cover the daemon's persisted UI language and live preference updates; historical notifications and user/server task names are not rewritten.
- After service and GUI restart, configuration and preferences were byte-for-byte unchanged and the previous explicit remote-control setting was preserved.
- The installed daemon's seven doctor checks passed: configuration/credentials, OAuth token, user status/models, conversations, devices, Punctual connection negotiation and local socket health. Sensitive account responses and diagnostic details are not included here.

## Idle sample and limits

With the existing conversation open, a 30-second sample measured average CPU as a percentage of one logical core and RSS from `/proc`:

| Process | Average CPU | RSS range |
| --- | ---: | ---: |
| Native GUI | 0.533% | 249.0–249.0 MiB |
| Daemon | 0.000% | 16.9–16.9 MiB |

This is a short idle observation, not a comprehensive benchmark. It excludes GPU memory and does not establish performance for long streams, large attachments or all models. The check did not exercise every remote tool, scheduler frequency, MCP server, screen-capture backend, account type or desktop environment. Google terms were not accepted automatically as part of this audit.
