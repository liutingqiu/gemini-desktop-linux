# Security and private data

This is an unofficial community client using desktop protocols that can change without notice. It does not bundle Google OAuth credentials, account tokens or official application binaries.

Local configuration and authentication data live under the user's configuration directory (`gemini-remote/`). Never commit or attach `config.json`, `token.json`, UI preferences, notebook/schedule/library data, raw protocol dumps or unredacted diagnostics. The ignore rules are a precaution, not a substitute for reviewing staged files.

New configurations disable remote execution; existing explicit settings are preserved. Remote features can execute shell/Python commands, read/write files, invoke MCP servers and operate the desktop with the current user's privileges. Folder selection is not an OS sandbox. Enable only capabilities you understand, for trusted sessions and workspaces.

Local IPC uses a user-only Unix socket. Processes running as the same user can access that user's data and IPC; this is not an isolation boundary against malicious local software. HTTP(S) external links are validated before opening. System notifications can reveal task names on the desktop or lock screen; use `GEMINI_DISABLE_NOTIFICATIONS=1` in the daemon environment to disable them.

Terms acceptance requires explicit confirmation of the current content and version. The app does not infer consent from login, synchronization or a failed request, and does not add optional consent flags.

For a possible vulnerability, avoid opening a public issue with credentials or a working exploit against a real account. Use GitHub private vulnerability reporting if available, or contact the maintainer privately. No support SLA or comprehensive security certification is implied.
