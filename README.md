# Krewire Open Source Portal (`krewire.github.io`)

Official open-source community launchpad and ecosystem registry for **Krewire** ([https://open.krewire.com](https://open.krewire.com)).

## Polyglot Ecosystem Showcase

- **Krewire Libraries**: [krewire/go](https://github.com/krewire/go) (`pkg.krewire.com/go/*`), [krewire/ts](https://github.com/krewire/ts) (`@krewire/*`), [krewire/rs](https://github.com/krewire/rs), [krewire/php](https://github.com/krewire/php), [krewire/py](https://github.com/krewire/py)
- **Krewire Framework**: [krewire/krewire](https://github.com/krewire/krewire)
- **Krewire Testing**: [krewire/test](https://github.com/krewire/test)
- **Krewire Krew**: [krewire/krew](https://github.com/krewire/krew)
- **Krewire UI**: [krewire/ui](https://github.com/krewire/ui)
- **Krewire TUI**: [krewire/tui](https://github.com/krewire/tui)

## Build & Verify (100% Krewire Framework)

```bash
cd site && gofmt -l . && go vet ./... && CGO_ENABLED=0 go build ./... && go test -v ./... && go run ./cmd/site --root .. --build
cd .. && bash scripts/sh/verify_portal.sh
```
