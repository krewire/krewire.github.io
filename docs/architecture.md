# Ecosystem Architecture

Krewire is a Go-first polyglot SDLC ecosystem separated cleanly into:

1. **Krewire Libraries** — Unopinionated, zero-bloat modular libraries across Go (`https://github.com/krewire/go`, `pkg.krewire.com/go/*`), TypeScript (`https://github.com/krewire/ts`, `@krewire/*`), Rust (`https://github.com/krewire/rs`), PHP (`https://github.com/krewire/php`), and Python (`https://github.com/krewire/py`).
2. **Krewire Docs & App Runtime** (`https://github.com/krewire/krewire`, `pkg.krewire.com/go/app`) — Composite application runtime and documentation portal built on Krewire Libraries.
3. **Krewire Testing** (`testing` in `https://github.com/krewire/go`, `test` in `https://github.com/krewire/ts`) — PestPHP/Vitest-inspired polyglot testing framework.
4. **Krewire Krew** (`https://github.com/krewire/krew`) — Unified developer CLI built on Krewire TUI.
5. **Krewire UI & Krewire TUI** (the `ui` and `tui` directories of `https://github.com/krewire/go` and `https://github.com/krewire/ts`) — Polyglot UI and TUI systems. The former `krewire/ui` and `krewire/tui` repositories no longer exist.
