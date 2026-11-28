# Community fork notes

Base: upstream `v0.2.1`, commit `30e2d6d798b597ab1cdc11ca384180ff69439a93`.

## Scope

The native Rust/iced GUI and Go daemon are retained. This fork adds Simplified Chinese alongside English and Korean. It does not repackage the Gemini website.

Notifications use the persisted UI language at daemon startup and after successful preference updates. System mode respects `LC_ALL`, `LC_MESSAGES`, then `LANG`. Notification delivery is asynchronous and time-limited; task names are escaped as text. Existing notifications and user/server-provided content are not translated retroactively.

On Wayland, `sctk-adwaita` uses the `crossfont` feature to enable Fontconfig/FreeType character fallback for window titles. This requires Linux development headers at build time and installed CJK fonts at runtime.

Startup socket connection retry is bounded to five seconds. SSE terminal events use awaited delivery so a full queue does not silently lose the final error. Cache invalidation prevents earlier in-flight requests from repopulating fresh caches. RPC payload bounds cover decompressed content as well as framed size. Invalid existing configuration returns an error without replacing the original file.

Go builds require 1.27.4 or newer for GO-2026-6859. The local cryoglyph dependency patch upgrades its LRU cache to 0.18.2 for RUSTSEC-2026-0253 while retaining iced 0.14's renderer API; source attribution and patch details are under `ui/vendor/cryoglyph/`.

The dependency audit also reports inherited unmaintained-package notices for bincode, paste, rustybuzz, ttf-parser, yaml-rust, zbus_names, zvariant and zvariant_derive. These notices are not suppressed or described as fixed. Replacing them safely may require an iced/D-Bus ecosystem migration and is outside these focused fixes.

The terms flow fetches server content, binds local review to a single-use expiring token, and revalidates the reviewed version and text immediately before the explicit acceptance RPC. It never auto-accepts terms or optional flags.

## Verification

Run `./scripts/perf-guard.sh --full` for the static performance guard, Go vet and race tests, Rust tests, and Clippy with warnings denied. Build with `./install.sh` after installing the documented system dependencies.

Manual checks should include mixed Latin/Chinese window titles, Chinese desktop notifications, preferences across restart, backend readiness and idle resource use on the target desktop. An idle sample is not a benchmark of long conversations, model generation, GPU usage or all supported desktop environments.

Before publication, review the exact staged tree for credentials, personal data, downloaded applications and build artifacts. Preserve the upstream MIT license. The original Korean documentation and website sources are retained as upstream material; upstream links do not imply that the original author maintains this fork.
