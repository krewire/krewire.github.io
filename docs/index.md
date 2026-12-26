# Krewire Community Portal — Developer & Contributor Documentation

Welcome to the internal contributor documentation for **`krewire.github.io`**, the official community and contributor portal for the Krewire ecosystem.

The portal is published at **https://open.krewire.com/** (GitHub Pages hosting via the `gh-pages` branch) and serves as the community front door: a canonical start path that links to the docs at https://docs.krewire.com, contributor onboarding, the public repository directory, community channels, and support information.

---

## Repository Overview

- **App Runtime**: `pkg.krewire.com/go/app` (`site/cmd/site`, `site/go.mod`, `site/go.work`).
- **Build Engine**: `krew build` (powered by `pkg.krewire.com/go/ui/kiw` and `krewire` Framework).
- **Target Platform**: GitHub Pages (`gh-pages` branch) and containerized static serving.

---

## Directory Layout

```
krewire.github.io/
├── site/                  # Krewire App runtime & entrypoint (site/cmd/site, go.mod, go.work)
├── pages/                 # File-based routes (index.kiw → /)
├── layouts/               # Page layouts (Base.kiw shell, Landing.kiw, Redirect.kiw)
├── lang/                  # Bilingual localization dictionaries
│   ├── en/                # English translations
│   └── id/                # Indonesian translations
├── public/                # Static assets (favicons, manifest, client assets)
├── scripts/               # Parity, smoke, and build verification scripts
├── docker/                # Container nginx config (with Dockerfile & docker-compose.yml)
├── docs/                  # Contributor and developer guides (this folder)
└── AGENTS.md              # AI agent guidelines for this repository
```

---

## Documentation Navigation

- [Getting Started](./getting-started.md) — Local setup, previewing with `krew serve`, and building with `krew build`.
- [Architecture](./architecture.md) — SSG rendering pipeline, layout model, i18n architecture, and GitHub Pages hosting.
- [Contributing](../CONTRIBUTING.md) — Guidelines for updating contributor pathways, community channels, and support information, including link-verification rules and review cadence.
- [AI-Assisted Contributions](./ai-contributions.md) — Safe, transparent, and accountable contribution policies for human and autonomous AI contributors.
