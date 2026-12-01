# AGENTS.md — krewire.github.io Community Portal

Agent guide for AI agents working inside the `krewire.github.io` repository.

`krewire.github.io` is the community portal for contributors, guides, and sponsorships in the 12-repository Krewire ecosystem.
It is built using the `site` kind (zero-configuration conventions, `pages/`, `layouts/`, `lang/`, `docs/`) with `.kiw` DSL and deployed via GitHub Pages.

## Language

- **Write all stored artifacts in English** — pages, components, docs content, commit messages.
- If the human writes in Indonesian or another language, reply in the human's language in chat dialogue, but keep all repository files in English.

## Specs & Progress Tracking (GitHub Issues SSOT)

- Active specifications are tracked as GitHub Issues under `krewire/krewire.github.io` with label `spec`.
- Always verify changes via `krew build`.


---

## Krewire MCP (AI-Native Engineering)

All AI coding agents and contributors should use **Krewire MCP** to ground architectural decisions, `.kiw` UI usage, migrations, and documentation lookups in the authoritative ecosystem state:

- **Architecture & Layering**: `get_ecosystem()`, `get_architecture_rules()`, `check_layering_rule(from, to)`
- **Documentation**: `search_docs(query, locale, limit)`, `get_doc(path, locale)`, `list_docs(locale)`
- **UI Components**: `list_components(category)`, `get_component(name)`
- **CLI & Scaffolding**: `get_cli_commands()`, `generate_migration(table_name, migration_name)`, `scaffold_project_config(template, name)`

### Setup & Installation

#### Option A: Remote MCP Server (Recommended)
Connect any MCP-compatible client (Antigravity, Cursor `.cursor/mcp.json`, Claude Desktop `claude_desktop_config.json`) to `https://krewire.com/mcp/sse`:

```json
{
  "mcpServers": {
    "krewire": {
      "url": "https://krewire.com/mcp/sse"
    }
  }
}
```

#### Option B: Local Workspace MCP (`krew mcp --stdio`)
Install `krew` (`curl -fsSL https://krewire.com/scripts/install.sh | sh` or `go install github.com/krewire/krew/cli@latest`) and configure:

```json
{
  "mcpServers": {
    "krewire-local": {
      "command": "krew",
      "args": ["mcp", "--stdio"]
    }
  }
}
```

Full reference: `https://krewire.com/docs/getting-started/mcp-server`
