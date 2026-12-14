# Krewire Community Portal — krewire.github.io

Official community portal (published at **https://open.krewire.com/**) — the community launchpad, release distribution hub, contributor portal, and sponsorship information hub for the Krewire digital SDLC ecosystem: a canonical start path, contributor guidance, community channels, and sponsorship information.

- **Stack:** zero-configuration conventions (kind `site`, `build.base: "/"`) + `pages/*.kiw` + `layouts/*.kiw` → `krew build` → `.krewire/build` (pure site mode, no `go.mod` needed).
- **Design:** Contributor & sponsorship portal, theme toggle (`auto`/`light`/`dark`) via `localStorage`, bilingual i18n (`en`/`id`), scoped CSS (`data-kiw-*`), theme color tokens.
- **Purpose:** Start-here path to a first project, contributor onboarding, public repository matrix, quality gates, and transparent support information.

## Role in the 12-Repository Ecosystem

| Destination | What lives there |
| :--- | :--- |
| **This portal** (`krewire.github.io`) | Discovery and community: where to start, how to contribute, community channels, release distribution, and sponsorship information. |
| **[krewire.com](https://krewire.com)** (`krewire/krewire.com`) | Official website and canonical documentation ([docs](https://krewire.com/docs)): installation, quickstart, guides, CLI reference (EN/ID). |
| **[krewire/krewire](https://github.com/krewire/krewire)** | Foundational pure-Go core monorepo (35 domain modules without root `go.mod`). |
| **[krewire/hub](https://github.com/krewire/hub)** | Official Port & Adapter repository for third-party software and external database drivers. |

## Quality Gates

Verify site compilation before submitting changes:
```bash
krew build
```

## License

[MIT License](LICENSE) © 2026 Krewire Contributors

The MIT License applies to this repository only. Krewire is a mixed-license ecosystem: other repositories carry their own `LICENSE` files, and several are private and proprietary. See the verified repository inventory in the [Open-Source Core and Commercial Boundaries policy (GOV-001)](https://github.com/krewire/krewire/blob/main/docs/foundation/open-source-and-commercial-boundaries.md) and the [Licensing](https://krewire.com/docs/overview/licensing) overview.
