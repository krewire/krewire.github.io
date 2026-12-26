# Krewire Open Source Portal (`krewire.github.io`)

Official open-source community launchpad and ecosystem registry for **Krewire** ([https://open.krewire.com](https://open.krewire.com)).

## Polyglot Ecosystem Showcase

- **Krewire Libraries**: [krewire/go](https://github.com/krewire/go) (`pkg.krewire.com/go/*`), [krewire/ts](https://github.com/krewire/ts) (`@krewire/*`), [krewire/rs](https://github.com/krewire/rs), [krewire/php](https://github.com/krewire/php), [krewire/py](https://github.com/krewire/py)
- **Krewire Docs & Registry**: [krewire/krewire](https://github.com/krewire/krewire)
- **Krewire Testing**: [`testing` in krewire/go](https://github.com/krewire/go/tree/main/testing), [`test` in krewire/ts](https://github.com/krewire/ts/tree/main/test)
- **Krewire Krew**: [krewire/krew](https://github.com/krewire/krew)
- **Krewire UI**: [`ui` in krewire/go](https://github.com/krewire/go/tree/main/ui), [`ui` in krewire/ts](https://github.com/krewire/ts/tree/main/ui)
- **Krewire TUI**: [`tui` in krewire/go](https://github.com/krewire/go/tree/main/tui), [`tui` in krewire/ts](https://github.com/krewire/ts/tree/main/tui)

## Build & Verify (`pkg.krewire.com/go/app`)

```bash
gofmt -l . && GOWORK=off go vet ./... && GOWORK=off CGO_ENABLED=0 go build ./... && GOWORK=off go test -v ./...
bash scripts/sh/check-go-replaces.sh
go run ./cmd/site --root . --build
bash scripts/sh/verify_portal.sh
```
