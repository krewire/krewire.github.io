# Krewire Community Portal — Developer & Contributor Documentation

Welcome to the internal contributor documentation for **`krewire.github.io`**, the official community and contributor portal for the Krewire ecosystem.

The portal is published at **https://open.krewire.com/** (GitHub Pages hosting via the `gh-pages` branch) and serves as the community front door: a canonical start path that links to the docs at https://docs.krewire.com, contributor onboarding, the public repository directory, community channels, and support information.

---

## Repository Overview

- **App Runtime**: `pkg.krewire.com/go/app` (`cmd/site/`, `app/config/`, `app/providers/`, `routes/`, root `go.mod`).
- **Build Engine**: `krew build` (powered by `pkg.krewire.com/go/ui/kiw` and `krewire` Framework).
- **Target Platform**: GitHub Pages (`gh-pages` branch) and containerized static serving.

---

## Directory Layout

```text
krewire.github.io/
├── go.mod                 # Go module manifest (single-app layout)
├── krewire.yaml           # Portal metadata & build configuration
├── cmd/site/              # Thin portal entrypoint (serve & --build)
├── app/
│   ├── config/            # Typed configuration (pkg.krewire.com/go/config)
│   └── providers/         # AppProvider, DI bindings, lifecycle hooks
├── routes/                # JSON API routes
├── views/                 # Layouts and pages (.kiw)
├── lang/                  # Bilingual localization dictionaries (en/, id/)
├── public/                # Static assets (favicons, manifest, client assets)
├── deploy/docker/         # Container nginx config (with root Dockerfile & docker-compose.yml)
├── scripts/               # Parity, smoke, replace guard, and build scripts
├── docs/                  # Contributor and developer guides (this folder)
└── AGENTS.md              # AI agent guidelines for this repository
```

---

## Documentation Navigation

- [Getting Started](./getting-started.md) — Local setup, previewing with `krew serve`, and building with `krew build`.
- [Architecture](./architecture.md) — SSG rendering pipeline, layout model, i18n architecture, and GitHub Pages hosting.
- [Contributing](../CONTRIBUTING.md) — Guidelines for updating contributor pathways, community channels, and support information, including link-verification rules and review cadence.
- [AI-Assisted Contributions](./ai-contributions.md) — Safe, transparent, and accountable contribution policies for human and autonomous AI contributors.
