# Local dependency patch

Source: the published `cryoglyph` 0.1.0 crate from iced-rs, licensed under MIT OR Apache-2.0 OR Zlib. Original source files and all three licenses are retained unchanged. Examples, benchmarks and their development dependencies are omitted from this runtime-only copy.

The only production change is in `Cargo.toml`: `lru = "0.16"` becomes `lru = "0.18.2"`. This follows the dependency version used by upstream cryoglyph to address RUSTSEC-2026-0253 (panic-safety use-after-free in `LruCache::pop`). Using the entire newer upstream renderer would also require unrelated wgpu and text-layout API migrations.

Upstream: https://github.com/iced-rs/cryoglyph

Advisory: https://rustsec.org/advisories/RUSTSEC-2026-0253.html

Remove this patch when a compatible released iced/cryoglyph dependency includes the fixed cache. The application lockfile must resolve `lru` to 0.18.2 or newer.
