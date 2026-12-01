# AGENTS.md — krewire.github.io Community Portal

Agent guide for AI agents working inside the `krewire.github.io` repository.

`krewire.github.io` is the community portal for contributors, guides, and sponsorships in the 12-repository Krewire ecosystem.
It is built using the `site` kind (`krewire.yaml`, `pages/`, `layouts/`, `lang/`, `docs/`) with `.kiw` DSL and deployed via GitHub Pages.

## Language

- **Write all stored artifacts in English** — pages, components, docs content, commit messages.
- If the human writes in Indonesian or another language, reply in the human's language in chat dialogue, but keep all repository files in English.

## Specs & Progress Tracking (GitHub Issues SSOT)

- Active specifications are tracked as GitHub Issues under `krewire/krewire.github.io` with label `spec`.
- Always verify changes via `krew build`.
