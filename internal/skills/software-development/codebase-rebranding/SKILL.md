---
name: codebase-rebranding
description: Find all brand refs, categorize, patch in batches.
trigger: User needs to change project name, module path, brand references across a codebase.
---

# Codebase Rebranding

Systematic workflow for renaming a project (module path, binary name, config files, DB names, comments, User-Agent strings, etc.).

## Steps

1. **Discover all references**
   ```bash
   rg -t go "oldname" --glob '!go.mod' --glob '!go.sum'
   rg "oldname" --glob '*.json' --glob '*.yaml' --glob '*.yml' --glob '*.toml' --glob '*.md'
   ```

2. **Categorize findings** by type:
   - Module path (`go.mod` module line)
   - Binary/CLI name (Cobra `Use`, `AppName` constant)
   - Config file names (`.oldname.json`, env prefix `OLDNAME_`)
   - Database filenames (`oldname.db`)
   - User-Agent / HTTP headers (`oldname/1.0`, `oldname.ai`)
   - Commit message footers ("Generated with oldname")
   - Temp file prefixes (`oldname-stdout-`)
   - Theme/style names (`oldname-theme`)
   - Ignore patterns (`.oldname`)
   - Comments/typo references

3. **Patch in batches** by category (config → tools → providers → DB → misc)
   - Use `patch` tool with `mode=replace` for each unique string
   - Verify each batch compiles (`go build ./...`)

4. **Verify**
   - Build passes
   - Config loads with new names
   - DB creates with new filename
   - CLI binary reflects new name

## Pitfalls

- **go.mod module path** — must match import paths in all `.go` files; update imports too
- **Viper config** — `AppName` constant drives config filename, env prefix, XDG paths
- **Embedded defaults** — `viper.SetDefault` calls may hardcode old name
- **User-Agent strings** — often in HTTP client helpers, not main config
- **Commit message templates** — in git tooling, not obvious
- **Test files** — may have hardcoded expectations

## Example: opencode → ctrl-agent

| Category | Files | Pattern |
|----------|-------|---------|
| Module | `go.mod` | `github.com/sst/opencode` → `github.com/rzkyerl/ctrl-agent` |
| Binary | `cmd/root.go`, `config/config.go` | `Use: "opencode"`, `AppName = "opencode"` |
| Config file | `config/config.go` | `.opencode.json` → `.ctrl-agent.json` |
| Env prefix | `config/config.go` | `OPENCODE_` → `CTRL_` |
| DB | `db/connect.go` | `opencode.db` → `ctrl-agent.db` |
| User-Agent | `tools/fetch.go`, `tools/sourcegraph.go` | `opencode/1.0` → `ctrl-agent/1.0` |
| HTTP Referer | `provider/provider.go` | `opencode.ai` → `ctrl-agent.ai` |
| Commit footer | `tools/bash.go` | "Generated with opencode" |
| Temp files | `tools/shell/shell.go` | `opencode-stdout-` → `ctrl-agent-stdout-` |
| Theme | `diff/diff.go` | `opencode-theme` → `ctrl-agent-theme` |
| Ignore | `fileutil/fileutil.go` | `.opencode` → `.ctrl-agent` |

## References

- `references/opencode-to-ctrl-agent.md` — full audit transcript for this rebrand