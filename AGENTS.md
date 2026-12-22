# AGENTS.md — krewire.github.io

Community portal for contributors, guides, and sponsorships (`https://krewire.com`).
Global rules, 7-layer pyramid, and Git/quality invariants live in root `../AGENTS.md` and `../CONVENTIONS.md`.

## Layout

- `site/cmd/site`: Portal entrypoint and static builder.
- `pages/`, `layouts/`, `lang/`, `docs/`: `.kiw` DSL pages, templates, and documentation deployed via `krew build` / GitHub Pages.

## Local Rules

- Active specs are tracked as GitHub Issues under `krewire/krewire.github.io` with label `spec`.
- Always verify changes via `krew build`.
- All stored artifacts strictly in English.

## Closing Replies

- End every task reply with a concise, actionable **Next Steps** recommendation (1–3 concrete follow-ups relevant to the completed work).
