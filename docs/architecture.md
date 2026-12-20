# Ecosystem Architecture

Krewire is a Go-first polyglot SDLC ecosystem separated cleanly into:

1. **Krewire Libraries** — Unopinionated, zero-bloat modular libraries across Go (`https://github.com/krewire/go`, `pkg.krewire.com/go/*`), TypeScript (`https://github.com/krewire/ts`, `@krewire/*`), Rust (`https://github.com/krewire/rs`), PHP (`https://github.com/krewire/php`), and Python (`https://github.com/krewire/py`).
2. **Krewire Framework** (`https://github.com/krewire/krewire`) — Opinionated composite application framework built on Krewire Libraries.
3. **Krewire Testing** (`https://github.com/krewire/test`) — PestPHP/Vitest-inspired polyglot testing framework.
4. **Krewire Krew** (`https://github.com/krewire/krew`) — Unified developer CLI built on Krewire TUI.
5. **Krewire UI & Krewire TUI** (`https://github.com/krewire/ui`, `https://github.com/krewire/tui`) — Polyglot UI and TUI systems consuming `krewire/go` and `krewire/ts`.
